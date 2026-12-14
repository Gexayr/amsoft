// AMSoft AI chat widget. The conversation is kept only in localStorage for 5 days after the first message.
(function () {
  var KEY = 'amsoft_chat', LIMIT = 10, TTL = 5 * 24 * 3600 * 1000, EMAIL = 'info@amsoft.am';
  var T = {
    en: {
      open: 'Open chat', close: 'Close chat', title: 'AMSoft AI', sub: 'AI assistant',
      hello: 'Hello! I am AMSoft AI, an AI assistant. Tell me about your project or ask about our services.',
      ph: 'Your message', send: 'Send', wait: 'Typing...',
      note: 'Replies by AMSoft AI.',
      limit: 'I have reached the message limit for this chat and can no longer reply. Please write to us at ' + EMAIL + ' and our team will help you.',
      err: 'I could not reply right now. Please try again or write to us at ' + EMAIL + '.'
    },
    ru: {
      open: 'Открыть чат', close: 'Закрыть чат', title: 'AMSoft AI', sub: 'AI-ассистент',
      hello: 'Здравствуйте! Я AMSoft AI, AI-ассистент компании. Расскажите о вашем проекте или спросите о наших услугах.',
      ph: 'Ваше сообщение', send: 'Отправить', wait: 'Печатает...',
      note: 'Отвечает AMSoft AI.',
      limit: 'Я достиг лимита сообщений в этом чате и больше не могу отвечать. Пожалуйста, напишите нам на ' + EMAIL + ', и наша команда вам поможет.',
      err: 'Сейчас не получилось ответить. Попробуйте ещё раз или напишите нам на ' + EMAIL + '.'
    },
    tr: {
      open: 'Sohbeti aç', close: 'Sohbeti kapat', title: 'AMSoft AI', sub: 'Yapay zekâ asistanı',
      hello: 'Merhaba! Ben AMSoft AI, yapay zekâ asistanıyım. Projenizi anlatın veya hizmetlerimizi sorun.',
      ph: 'Mesajınız', send: 'Gönder', wait: 'Yazıyor...',
      note: 'Yanıtları AMSoft AI yazar.',
      limit: 'Bu sohbette mesaj sınırına ulaştım ve artık yanıt veremiyorum. Lütfen ' + EMAIL + ' adresine yazın, ekibimiz size yardımcı olacaktır.',
      err: 'Şu anda yanıt veremedim. Lütfen tekrar deneyin veya ' + EMAIL + ' adresine yazın.'
    }
  };
  var t = T[(document.documentElement.lang || 'en').slice(0, 2)] || T.en;
  var HY = {
    limit: 'Ես հասել եմ այս զրույցի հաղորդագրությունների սահմանաչափին և այլևս չեմ կարող պատասխանել։ Խնդրում ենք գրել մեզ ' + EMAIL + ' հասցեին, և մեր թիմը կօգնի ձեզ։',
    err: 'Այս պահին չստացվեց պատասխանել։ Խնդրում ենք փորձել կրկին կամ գրել մեզ ' + EMAIL + ' հասցեին։'
  };
  var memory = null, busy = false;

  // Standard texts follow the language of the conversation, not of the page. The AI's own replies
  // are the best signal: they are in the right script even when the visitor writes in translit.
  function talk(s) {
    var text = s.msgs.filter(function (m) { return m.role === 'assistant'; }).slice(-3)
      .map(function (m) { return m.text; }).join(' ').replace(/https?:\/\/\S+|\S+@\S+/g, '');
    function n(re) { return (text.match(re) || []).length; }
    var cyr = n(/[\u0400-\u04ff]/g), arm = n(/[\u0530-\u058f]/g), lat = n(/[a-z\u00c0-\u024f]/gi);
    if (cyr + arm + lat < 10) return t;
    if (arm > cyr && arm * 3 > lat) return HY;
    if (cyr * 3 > lat) return T.ru;
    return n(/[ğışİ]/g) > 2 ? T.tr : T.en;
  }

  function fresh() {
    var b = crypto.getRandomValues(new Uint8Array(16)), id = '';
    for (var i = 0; i < b.length; i++) id += ('0' + b[i].toString(16)).slice(-2);
    return { id: id, since: 0, limited: false, msgs: [] };
  }
  function load() {
    var s = memory;
    try { s = JSON.parse(localStorage.getItem(KEY)) || memory; } catch (e) { /* storage blocked: memory only */ }
    if (!s || !Array.isArray(s.msgs) || (s.since && Date.now() - s.since > TTL)) {
      s = fresh();
      try { localStorage.removeItem(KEY); } catch (e) {}
    }
    memory = s;
    return s;
  }
  function save(s) {
    memory = s;
    try { localStorage.setItem(KEY, JSON.stringify(s)); } catch (e) {}
  }
  function sent(s) { return s.msgs.filter(function (m) { return m.role === 'user'; }).length; }

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text) n.textContent = text;
    return n;
  }
  // Text nodes only, plus links built by hand: model output never reaches innerHTML
  function fill(node, text) {
    var re = /(https?:\/\/[^\s<>"')]+[^\s<>"').,;:!?])|([\w.+-]+@[\w-]+(?:\.[\w-]+)+)/g, last = 0, m;
    while ((m = re.exec(text))) {
      node.appendChild(document.createTextNode(text.slice(last, m.index)));
      var a = el('a', '', m[0]);
      a.href = m[1] ? m[1] : 'mailto:' + m[2];
      if (m[1]) { a.target = '_blank'; a.rel = 'noopener nofollow'; }
      node.appendChild(a);
      last = m.index + m[0].length;
    }
    node.appendChild(document.createTextNode(text.slice(last)));
  }

  var btn = el('button', 'ac-btn');
  btn.type = 'button';
  btn.innerHTML = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M21 12a8 8 0 0 1-8 8H4l2-3.2A8 8 0 1 1 21 12z"/><path d="M9 12h.01M13 12h.01M17 12h.01"/></svg>';
  btn.setAttribute('aria-label', t.open);
  btn.setAttribute('aria-expanded', 'false');

  // ym-hide-content / ym-disable-keys keep the conversation out of Yandex.Metrika session recordings
  var box = el('div', 'ac-box ym-hide-content');
  box.hidden = true;
  box.setAttribute('role', 'dialog');
  box.setAttribute('aria-label', t.title);
  var head = el('div', 'ac-head'), name = el('div');
  name.appendChild(el('b', '', t.title));
  name.appendChild(el('span', '', t.sub));
  var x = el('button', 'ac-x', '×');
  x.type = 'button';
  x.setAttribute('aria-label', t.close);
  head.appendChild(name);
  head.appendChild(x);
  var list = el('div', 'ac-list');
  list.setAttribute('role', 'log');
  list.setAttribute('aria-live', 'polite');
  var bar = el('div', 'ac-bar'), input = el('textarea', 'ym-disable-keys'), send = el('button', 'ac-send', t.send);
  input.rows = 2;
  input.maxLength = 1000;
  input.placeholder = t.ph;
  input.setAttribute('aria-label', t.ph);
  send.type = 'button';
  bar.appendChild(input);
  bar.appendChild(send);
  box.appendChild(head);
  box.appendChild(list);
  box.appendChild(bar);
  box.appendChild(el('div', 'ac-note', t.note));

  function bubble(role, text) {
    var b = el('div', 'ac-m ac-' + role);
    fill(b, text);
    list.appendChild(b);
    list.scrollTop = list.scrollHeight;
    return b;
  }
  function render() {
    var s = load();
    list.textContent = '';
    bubble('assistant', t.hello);
    s.msgs.forEach(function (m) { bubble(m.role, m.text); });
    var done = s.limited || sent(s) >= LIMIT;
    if (done) bubble('assistant', talk(s).limit);
    bar.hidden = done;
  }
  function toggle(open) {
    box.hidden = !open;
    btn.setAttribute('aria-expanded', String(open));
    btn.setAttribute('aria-label', open ? t.close : t.open);
    if (open) {
      if (!busy) render();
      if (!bar.hidden) input.focus();
    } else btn.focus();
  }
  function submit() {
    var text = input.value.trim();
    if (!text || busy) return;
    var s = load();
    if (s.limited || sent(s) >= LIMIT) return render();
    busy = true;
    send.disabled = true;
    input.value = '';
    bubble('user', text);
    var typing = bubble('assistant', t.wait), status = 0;
    typing.classList.add('ac-typing');
    fetch('/api/chat', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ session: s.id, message: text, page: location.pathname, history: s.msgs })
    }).then(function (r) {
      status = r.status;
      return r.json();
    }).then(function (d) {
      busy = false;
      if (status === 200 && d.reply) {
        if (!s.since) s.since = Date.now();
        s.msgs.push({ role: 'user', text: text }, { role: 'assistant', text: d.reply });
        save(s);
        render();
        if (window.ym && sent(s) === 1) window.ym(103233553, 'reachGoal', 'chat_start');
      } else if (status === 429 && d.limit === 'session') {
        s.limited = true;
        if (!s.since) s.since = Date.now();
        save(s);
        render();
      } else if (status === 429) {
        render();
        bubble('assistant', talk(s).limit);
        input.value = text;
      } else throw new Error(d.error);
    }).catch(function () {
      busy = false;
      render();
      bubble('assistant', talk(s).err);
      input.value = text;
    }).then(function () {
      send.disabled = false;
      if (!bar.hidden && !box.hidden) input.focus();
    });
  }

  btn.addEventListener('click', function () { toggle(box.hidden); });
  x.addEventListener('click', function () { toggle(false); });
  send.addEventListener('click', submit);
  input.addEventListener('keydown', function (e) {
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); submit(); }
  });
  box.addEventListener('keydown', function (e) { if (e.key === 'Escape') toggle(false); });

  load(); // drops an expired chat on any page view, even if the widget is never opened
  document.body.appendChild(box);
  document.body.appendChild(btn);
})();
