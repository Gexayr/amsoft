# Turkish landing pages (single pages, not a full site translation).
# Each key is the language-neutral path; the page is published at /tr + path
# and gets hreflang="tr" links from the matching EN and RU pages.

UI = {
    "skip": "İçeriğe geç",
    "home": "Ana sayfa",
    "cta": "Ücretsiz teklif alın",
    "deliver": "Anahtar teslim iGaming yazılımının özellikleri",
    "why": "Neden Amsoft",
    "tech": "Teknolojiler",
    "faq": "Sıkça sorulan sorular",
    "contact_k": "İletişim",
    "contact_h": "Projenizden bahsedin",
    "contact_p": "Fikrinizi veya ihtiyacınızı birkaç cümleyle anlatın. İş günlerinde 24 saat içinde sorularımızla veya ücretsiz teklifle dönüş yaparız. Talep halinde NDA imzalarız. Mesajınızı Türkçe, İngilizce veya Rusça yazabilirsiniz.",
    "contact_checks": ["Ücretsiz danışmanlık ve teklif", "24 saat içinde yanıt", "Sabit fiyat veya saatlik, 25 $/saatten başlayan", "Kaynak kodu ve haklar size aittir"],
    "prefer_email": "E-posta mı tercih edersiniz?",
    "f_name": "Adınız", "f_email": "E-posta *", "f_company": "Şirket",
    "f_msg": "Proje hakkında", "f_ph": "Ne geliştirmek istiyorsunuz? Süre, bütçe, bağlantılar...",
    "f_send": "Talep gönder",
    "msg_ok": "Teşekkürler! Talebiniz alındı, 24 saat içinde yanıt vereceğiz.",
    "msg_err": "Bir sorun oluştu. Lütfen bize yazın:",
    "footer_about": "Ermenistan merkezli yazılım geliştirme, yapay zeka ve otomasyon şirketi, dünya genelindeki müşterilerle çalışır.",
    "rights": "Tüm hakları saklıdır.",
}

PAGES = {
    "/services/igaming-development/": {
        "icon": "dice",
        "service": "iGaming (TR)",
        "title": "Anahtar Teslim iGaming Yazılımı ve Casino Platformu | Amsoft",
        "desc": "Anahtar teslim iGaming yazılımı: online casino platformu, HTML5 slot oyunları, oyun sağlayıcı ve ödeme entegrasyonları, cüzdan ve bonus sistemi.",
        "h1": "Anahtar Teslim iGaming Yazılım Geliştirme",
        "intro": "Uçtan uca eksiksiz bir online casino platformu geliştirdik: cüzdan, bonus, VIP ve KYC içeren oyuncu altyapısı, oyuncu arayüzü, altı oyun sağlayıcısıyla entegre oyun toplayıcı (aggregator) mikroservisi, ödeme ve referans modülleri, operatör analiz paneli ve affiliate açılış sayfaları. Ayrıca kendi oyun sunucusuyla çalışan HTML5 slot oyunları geliştiriyoruz. Platformunuzu sıfırdan kurabilir veya mevcut platformunuzu geliştirip ölçeklendirebiliriz.",
        "deliver": [
            "Casino ve spor bahis platformu: oyuncu hesapları, KYC, VIP seviyeleri, iki faktörlü doğrulama (2FA)",
            "Çoklu para birimli cüzdanlar ve denetim kaydı tutan, değiştirilemez finansal defter",
            "Oyun toplayıcı (aggregator): HMAC imzalı ve idempotent seamless-wallet entegrasyonları (bet / win / rollback)",
            "Oyun sağlayıcı entegrasyonları: Pragmatic Play, Evolution, Hacksaw Gaming, BGaming, Spribe, Scorpio Play ve diğerleri",
            "HTML5 slot oyunları: React oyun istemcisi, Node.js oyun sunucusu, ayarlanabilir semboller, ödeme tablosu, olasılıklar ve RTP",
            "Ödeme sağlayıcı entegrasyonları, para yatırma ve çekme işlemleri",
            "Bonus motoru, referans ve affiliate modülleri",
            "Operatör yönetim paneli (back-office) ve analiz panoları",
            "Affiliate ve pazarlama trafiği için hızlı, yerelleştirilmiş açılış sayfaları",
        ],
        "why": [
            "10+ yıllık ticari yazılım geliştirme deneyimi, 50+ tamamlanmış proje",
            "Saatlik ücretler 25 $'dan başlar, ABD ve Batı Avrupa ajanslarından belirgin şekilde daha uygundur",
            "Kaynak kodu ve fikri mülkiyet haklarının tamamı size aittir",
            "Ermenistan, GMT+4: Türkiye ile yalnızca 1 saat fark",
            "Her 1-2 haftada bir demo, ilk günden itibaren kod deposuna erişim",
        ],
        "stack": "NestJS, Next.js, React, Node.js, TypeScript, PostgreSQL, Redis, BullMQ, RabbitMQ, Socket.IO, Docker.",
        "faq": [
            ("Anahtar teslim iGaming yazılımı nedir?",
             "Operatörün kendi markasıyla hızla yayına alabileceği, eksiksiz bir casino yazılımıdır: oyuncu hesapları, cüzdan, bonuslar, ödeme yöntemleri, oyun sağlayıcı entegrasyonları, yönetim paneli ve oyuncu arayüzü tek pakette sunulur. Platformu ihtiyaçlarınıza göre geliştirir ve kaynak kodunu size teslim ederiz."),
            ("Hangi oyun sağlayıcılarını entegre ettiniz?",
             "Pragmatic Play, Evolution, Hacksaw Gaming, BGaming, Spribe ve Scorpio Play, tek bir oyun toplayıcı servis üzerinden. Yeni sağlayıcılar aynı adaptör yapısıyla eklenir."),
            ("Casino oyunu, örneğin slot da geliştiriyor musunuz?",
             "Evet. HTML5 slot oyunları geliştiriyoruz: React oyun istemcisi, ayarlanabilir semboller, ödeme tablosu, olasılıklar ve RTP içeren Node.js / TypeScript oyun sunucusu, tur geçmişi ve tekrar oynatma, ayrıca oyunun herhangi bir operatörün casinosunda çalışması için seamless-wallet entegrasyonu."),
            ("Bir casino platformu ne kadara mal olur?",
             "Yaklaşık olarak: oyun sunucusu ve operatör entegrasyonuyla birlikte bir HTML5 slot oyunu genellikle 150-400 saat, cüzdan, bonus, ödeme ve sağlayıcı entegrasyonları içeren tam bir casino platformu ise 2.000 saatten fazla sürer. 25 $/saatten başlayan ücretlerimizle bu yaklaşık 4.000-16.000 $ ve 50.000 $ üzeridir. Kapsamınıza göre ücretsiz, detaylı teklif hazırlıyoruz."),
            ("Lisans sağlıyor musunuz?",
             "Hayır, biz bir yazılım geliştirme şirketiyiz. Lisans ve yasal uyumluluk operatörün sorumluluğundadır. Yazılımı seçtiğiniz lisansın gerekliliklerine (KYC, sorumlu oyun, denetim kayıtları) uygun şekilde geliştiririz."),
        ],
    },
}
