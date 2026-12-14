package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
)

func main() {
	http.HandleFunc("/submit-contact", handleSubmit)
	http.HandleFunc("/api/chat", newChatServer().handle)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8088"
	}

	log.Printf("Server starting on port %s...", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST requests are allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}

	// Honeypot field: hidden from humans, bots fill it. Pretend success and drop it.
	if r.FormValue("website") != "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	userEmail := strings.TrimSpace(r.FormValue("email"))
	if userEmail == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	chatID := os.Getenv("TELEGRAM_CHAT_ID")

	if botToken == "" || chatID == "" {
		log.Println("TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID is not set.")
		http.Error(w, "Server configuration error: Telegram details missing.", http.StatusInternalServerError)
		return
	}

	text := fmt.Sprintf("New contact form submission from Amsoft website\n\nEmail: %s", userEmail)
	for _, f := range []struct{ label, key string }{
		{"Name", "name"}, {"Company", "company"}, {"Service", "service"}, {"Message", "message"},
	} {
		if v := strings.TrimSpace(r.FormValue(f.key)); v != "" {
			text += fmt.Sprintf("\n%s: %s", f.label, v)
		}
	}
	if ref := r.Referer(); ref != "" {
		text += "\nPage: " + ref
	}
	if len(text) > 4000 { // Telegram message limit is 4096 chars
		text = text[:4000] + "..."
	}

	payload, err := json.Marshal(map[string]string{
		"chat_id": chatID,
		"text":    text,
	})
	if err != nil {
		log.Printf("Error marshaling Telegram payload: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	apiURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", botToken)
	resp, err := http.Post(apiURL, "application/json", bytes.NewReader(payload))
	if err != nil {
		log.Printf("Error sending Telegram message: %v", err)
		http.Error(w, "Failed to send Telegram message", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Printf("Telegram API returned non-200 status: %d", resp.StatusCode)
		http.Error(w, "Failed to deliver Telegram message", http.StatusInternalServerError)
		return
	}

	log.Printf("Telegram message sent for contact from %s", userEmail)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Message sent successfully!")
}
