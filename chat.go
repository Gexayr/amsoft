package main

// Website AI chat: POST /api/chat.
//
// The conversation itself lives in the visitor's localStorage and is sent with every
// request. The server persists only counters (keyed by a hash, never a raw IP) and
// Telegram message IDs. The transcript shown in Telegram is kept in memory, because
// editing a Telegram message requires resending its full text.

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
	"unicode/utf8"
)

//go:embed build/chat_instructions.md
var chatInstructions string

//go:embed build/chat_rules.md
var chatRules string

//go:embed build/chat_business_info.md
var businessInfo string

const (
	sessionMessages = 10
	sessionTTL      = 5 * 24 * time.Hour
	ipTTL           = 24 * time.Hour
	maxUserChars    = 1000
	maxReplyChars   = 2500
	tgSoftLimit     = 3900 // Telegram allows 4096 UTF-16 units per message
)

var (
	sessionRe = regexp.MustCompile(`^[0-9a-f]{32}$`)
	emailRe   = regexp.MustCompile(`[\w.+-]+@[\w-]+(\.[\w-]+)+`)
	phoneRe   = regexp.MustCompile(`\+?\d[\d\s().-]{7,}\d`)
)

type chatTurn struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

type counter struct {
	Count int       `json:"n"`
	Since time.Time `json:"since"`
}

type session struct {
	counter
	TgID    int64 `json:"tg,omitempty"`
	Contact bool  `json:"contact,omitempty"`

	tgMu   sync.Mutex
	tgText string // HTML of the current Telegram message, memory only
	tgLen  int    // visible length in UTF-16 units
}

type chatServer struct {
	mu       sync.Mutex
	Sessions map[string]*session `json:"sessions"`
	IPs      map[string]*counter `json:"ips"`
	Day      counter             `json:"day"`

	file, secret, origin                       string
	openaiURL, openaiKey, model, effort        string
	telegramURL, telegramToken, telegramChatID string
	ipLimit, dayLimit                          int
	client                                     *http.Client
}

func envOr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return def
}

func newChatServer() *chatServer {
	c := &chatServer{
		file:           envOr("CHAT_STATE_FILE", "/data/chat-state.json"),
		secret:         os.Getenv("CHAT_IP_SECRET"),
		origin:         envOr("CHAT_ORIGIN", "https://amsoft.am"),
		openaiURL:      envOr("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		openaiKey:      strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		model:          envOr("OPENAI_MODEL", "gpt-5.4-mini"),
		effort:         envOr("OPENAI_EFFORT", "low"),
		telegramURL:    envOr("TELEGRAM_API_BASE", "https://api.telegram.org"),
		telegramToken:  os.Getenv("TELEGRAM_BOT_TOKEN"),
		telegramChatID: os.Getenv("TELEGRAM_CHAT_ID"),
		ipLimit:        envInt("CHAT_IP_LIMIT", 30),
		dayLimit:       envInt("CHAT_DAY_LIMIT", 300),
		client:         &http.Client{Timeout: 50 * time.Second},
	}
	if b, err := os.ReadFile(c.file); err == nil {
		if err := json.Unmarshal(b, c); err != nil {
			log.Printf("chat: state file unreadable, starting empty: %v", err)
		}
	}
	if c.Sessions == nil {
		c.Sessions = map[string]*session{}
	}
	if c.IPs == nil {
		c.IPs = map[string]*counter{}
	}
	if c.openaiKey == "" || c.secret == "" {
		log.Println("chat: disabled, OPENAI_API_KEY or CHAT_IP_SECRET is not set")
	}
	go func() {
		for range time.Tick(time.Hour) {
			c.mu.Lock()
			c.prune(time.Now())
			c.save()
			c.mu.Unlock()
		}
	}()
	return c
}

// prune and save must be called with c.mu held.
func (c *chatServer) prune(now time.Time) {
	for k, s := range c.Sessions {
		if now.Sub(s.Since) > sessionTTL {
			delete(c.Sessions, k)
		}
	}
	for k, v := range c.IPs {
		if now.Sub(v.Since) > ipTTL {
			delete(c.IPs, k)
		}
	}
	if now.Sub(c.Day.Since) > ipTTL {
		c.Day = counter{Since: now}
	}
}

func (c *chatServer) save() {
	b, err := json.Marshal(c)
	if err == nil {
		tmp := c.file + ".tmp"
		if err = os.MkdirAll(filepath.Dir(c.file), 0o700); err == nil {
			if err = os.WriteFile(tmp, b, 0o600); err == nil {
				err = os.Rename(tmp, c.file)
			}
		}
	}
	if err != nil {
		log.Printf("chat: cannot save state: %v", err)
	}
}

func (c *chatServer) hash(s string) string {
	m := hmac.New(sha256.New, []byte(c.secret))
	m.Write([]byte(s))
	return hex.EncodeToString(m.Sum(nil))[:24]
}

// ipKey hashes the address nginx reports. IPv6 is grouped by /64, the usual size of one client network.
func (c *chatServer) ipKey(r *http.Request) string {
	raw := r.Header.Get("X-Real-IP")
	if raw == "" {
		raw, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	if ip := net.ParseIP(raw); ip != nil && ip.To4() == nil {
		raw = ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return c.hash("ip:" + raw)
}

// reserve counts the message and returns the reason when a limit is already reached.
func (c *chatServer) reserve(sid, ip string) (*session, string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	c.prune(now)
	s := c.Sessions[sid]
	if s != nil && s.Count >= sessionMessages {
		return nil, "session"
	}
	v := c.IPs[ip]
	if (v != nil && v.Count >= c.ipLimit) || c.Day.Count >= c.dayLimit {
		return nil, "server"
	}
	if s == nil {
		s = &session{counter: counter{Since: now}}
		c.Sessions[sid] = s
	}
	if v == nil {
		v = &counter{Since: now}
		c.IPs[ip] = v
	}
	s.Count++
	v.Count++
	c.Day.Count++
	c.save()
	return s, ""
}

// refund gives the visitor the message back after an AI failure. The IP and daily
// counters stay, so failures cannot be used to get around them.
func (c *chatServer) refund(s *session) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s.Count > 0 {
		s.Count--
	}
	c.save()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (c *chatServer) handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method"})
		return
	}
	if r.Header.Get("Origin") != c.origin {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "origin"})
		return
	}
	if c.openaiKey == "" || c.secret == "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable"})
		return
	}
	var req struct {
		Session string     `json:"session"`
		Message string     `json:"message"`
		Page    string     `json:"page"`
		History []chatTurn `json:"history"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 128<<10)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "json"})
		return
	}
	msg := strings.TrimSpace(req.Message)
	if !sessionRe.MatchString(req.Session) || msg == "" || utf8.RuneCountInString(msg) > maxUserChars {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "input"})
		return
	}

	s, limit := c.reserve(c.hash("s:"+req.Session), c.ipKey(r))
	if limit != "" {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "limit", "limit": limit})
		return
	}

	label := strings.ToUpper(req.Session[:4])
	page := clip(strings.Map(dropControl, req.Page), 200)
	reply, err := c.ask(r.Context(), req.History, msg)
	if err != nil {
		log.Printf("chat: OpenAI error: %v", err)
		c.refund(s)
		go c.report(s, label, page, msg, "")
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "ai"})
		return
	}
	go c.report(s, label, page, msg, reply)
	writeJSON(w, http.StatusOK, map[string]string{"reply": reply})
}

func dropControl(r rune) rune {
	if r < 32 {
		return -1
	}
	return r
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "..."
	}
	return s
}

// ask calls the OpenAI Responses API with store=false.
func (c *chatServer) ask(ctx context.Context, history []chatTurn, msg string) (string, error) {
	if len(history) > 2*sessionMessages {
		history = history[len(history)-2*sessionMessages:]
	}
	input := []map[string]string{}
	for _, t := range history {
		text := strings.TrimSpace(t.Text)
		if text == "" || (t.Role != "user" && t.Role != "assistant") {
			continue
		}
		input = append(input, map[string]string{"role": t.Role, "content": clip(text, maxReplyChars)})
	}
	input = append(input, map[string]string{"role": "user", "content": msg})

	body, err := json.Marshal(map[string]any{
		"model":             c.model,
		"instructions":      chatInstructions + "\n" + chatRules + "\n" + businessInfo,
		"input":             input,
		"max_output_tokens": 1200,
		"reasoning":         map[string]string{"effort": c.effort},
		"store":             false,
	})
	if err != nil {
		return "", err
	}
	hr, err := http.NewRequestWithContext(ctx, http.MethodPost, c.openaiURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	hr.Header.Set("Content-Type", "application/json")
	hr.Header.Set("Authorization", "Bearer "+c.openaiKey)
	resp, err := c.client.Do(hr)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, clip(string(b), 400))
	}
	var out struct {
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, o := range out.Output {
		for _, p := range o.Content {
			if o.Type == "message" && p.Type == "output_text" {
				sb.WriteString(p.Text)
			}
		}
	}
	text := strings.TrimSpace(strings.NewReplacer(" — ", ", ", "—", "-", "–", "-").Replace(sb.String()))
	if text == "" {
		return "", errors.New("empty reply")
	}
	return clip(text, maxReplyChars), nil
}

func utf16Len(s string) int { return len(utf16.Encode([]rune(s))) }

// report mirrors the exchange to Telegram: one message per chat, edited as the chat goes on.
func (c *chatServer) report(s *session, label, page, msg, reply string) {
	if c.telegramToken == "" || c.telegramChatID == "" {
		return
	}
	s.tgMu.Lock()
	defer s.tgMu.Unlock()

	if reply == "" {
		reply = "⚠️ ответ не получен, клиенту показан email"
	}
	block := "\n\n👤 <b>Клиент:</b> " + html.EscapeString(msg) +
		"\n🤖 <b>AMSoft AI:</b> " + html.EscapeString(reply)
	blockLen := utf16Len(msg) + utf16Len(reply) + 40

	c.mu.Lock()
	tgID := s.TgID
	c.mu.Unlock()

	edited := false
	if tgID != 0 && s.tgText != "" && s.tgLen+blockLen <= tgSoftLimit {
		if _, err := c.telegram("editMessageText", map[string]any{"message_id": tgID, "text": s.tgText + block}); err != nil {
			log.Printf("chat: telegram edit: %v", err)
		} else {
			s.tgText += block
			s.tgLen += blockLen
			edited = true
		}
	}
	if !edited {
		title := "Новый чат"
		if tgID != 0 {
			title = "Продолжение чата"
		}
		text := fmt.Sprintf("💬 <b>%s #%s</b>\nСтраница: %s", title, label, html.EscapeString(page)) + block
		id, err := c.telegram("sendMessage", map[string]any{"text": text})
		if err != nil {
			log.Printf("chat: telegram send: %v", err)
			return
		}
		s.tgText, s.tgLen, tgID = text, utf16Len(page)+60+blockLen, id
		c.mu.Lock()
		s.TgID = id
		c.save()
		c.mu.Unlock()
	}

	contact := emailRe.FindString(msg)
	if contact == "" {
		contact = strings.TrimSpace(phoneRe.FindString(msg))
	}
	if contact != "" && !s.Contact {
		_, err := c.telegram("sendMessage", map[string]any{
			"text":             fmt.Sprintf("🔥 <b>Клиент оставил контакт</b> в чате #%s: %s", label, html.EscapeString(contact)),
			"reply_parameters": map[string]any{"message_id": tgID, "allow_sending_without_reply": true},
		})
		if err != nil {
			log.Printf("chat: telegram contact alert: %v", err)
			return
		}
		c.mu.Lock()
		s.Contact = true
		c.save()
		c.mu.Unlock()
	}
}

func (c *chatServer) telegram(method string, p map[string]any) (int64, error) {
	p["chat_id"] = c.telegramChatID
	p["parse_mode"] = "HTML"
	p["link_preview_options"] = map[string]bool{"is_disabled": true}
	b, err := json.Marshal(p)
	if err != nil {
		return 0, err
	}
	resp, err := c.client.Post(c.telegramURL+"/bot"+c.telegramToken+"/"+method, "application/json", bytes.NewReader(b))
	if err != nil {
		// net/http puts the URL, and so the bot token, into the error text
		return 0, errors.New(strings.ReplaceAll(err.Error(), c.telegramToken, "***"))
	}
	defer resp.Body.Close()
	var out struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
		Result      struct {
			MessageID int64 `json:"message_id"`
		} `json:"result"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	if !out.OK {
		return 0, errors.New(out.Description)
	}
	return out.Result.MessageID, nil
}
