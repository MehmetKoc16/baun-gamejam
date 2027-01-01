# Sürüm notları

Sürüm numaraları fazlara verilen etiketlerdir (depoda git etiketi yok). Tarihler 2026 commit tarihleridir.

## v1.0.0 (28.12) — teslim sürümü
- Profil sayfası; arşivde adın görünmesi için izin
- Etkinliğe SSS ve yayın öncesi ön izleme
- Başvurusunu göndermemiş doğrulanmış adaylara hatırlatma
- Yemek planı ve çalışma alanı tahsisi
- Ayarlar için türüne uygun formlar (sayı, evet/hayır, tarih)
- Başvurularda sayfalama (25'er) ve dosya yüklerken yüzde göstergesi
- Depolama kotası (etkinlik / takım / kişi) ve dosya içerik denetimi
- Arşivden sonra kişisel veri saklama süresi ve otomatik silme
- Canlıda ziyaretçi IP'sinin doğru okunması (Cloudflare ve Render vekil listesi)
- 8 MB'tan büyük oyun dosyalarının açılması ve indirilmesi; büyük dosyalarda bellek sınırı
- Örnek verideki 5 oyun tarayıcıda oynanıyor
- Aday seçim sonucunu etkinliğin sonunu beklemeden, ayarlanan tarihte görüyor
- Paylaşım duvarında tarih filtresi ve salon için büyük ekran
- Arşivde yardımcı eğitmenler, istatistikte hakediş özeti, etkinlik sayfasında iletişim bilgisi
- Vitrin düzeninde kapak bütün ekranı kaplıyor
- Demo ortamında giriş sayfasından 8 role parolasız giriş; bu hesaplar kapatılamaz, ziyaretçi IP'leri maskelenir

## v0.8 (24–27.12) — kullanım düzeltmeleri
- Tek menü ve tema, role göre ilk sayfa, etkinlik yönetiminde sol menü
- Kritik işlemlere onay penceresi, takım sayfası sadeleştirme
- Teslim kuralları: dosyasız teslim yok, ilk teslim jüri sürümü
- Hesap kilidi, CSP ve HSTS
- Ret sonrası davet, geç gelen oylar, ölen arka plan işleri, kaybolan posta ve belge işleri düzeltmeleri
- Başvurularda aday dosyası görünümü

## v0.7 (14.12) — Faz 6: yayın ve sertleştirme
- Render: kuyruk, zamanlayıcı, Reverb düzeni; ücretsiz tek servisli gösterim düzeni
- Güvenlik testleri, ASVS listesi, tehdit analizi, k6 betikleri, örnek veri
- Ana sayfa (ada sahnesi) ve iç sayfa tasarımı

## v0.6 (12–14.12) — Faz 5
- Paylaşım duvarı, albüm, moderasyon
- Sertifika (PDF, QR doğrulama, iptal), duyuru, bildirim, e-posta şablonları
- Sponsor, bütçe, envanter, görev panosu, istatistik, arşiv

## v0.5 (11–12.12) — Faz 4: Game Jam
- Yaratıcı girdiler, takım oluşturma, tema açıklama
- Takım çalışması, oyun teslimi, HTML5 izolasyonu
- Jüri değerlendirmesi, sonuçlar, ödüller, halk oyu

## v0.4 (11.12) — Faz 3: eğitim kampı
- Takvim, eğitmen atama, materyal, soru-cevap, değerlendirme
- Dönen QR ile ve elle yoklama
- Eğitmen ücretleri ve hakediş

## v0.3 (11.12) — Faz 2: başvuru
- E-posta doğrulamalı parolasız başvuru, dinamik form, gizli transkript
- Kriterli puanlama, asil/yedek seçim
- Davet, otomatik hesap, onay süresi, yedek daveti

## v0.2 (11.12) — Faz 1: çekirdek ve güvenlik
- Kimlik, oturum, denetim kaydı, CI
- Etkinlik, etkinlik bazlı roller, ayar ve kontenjan
- Yayın hazırlığı (Docker, güvenilir proxy)

## v0.1 (08–11.12) — Faz 0: deneme ve tasarım
- Plan, gereksinim özeti, veritabanı taslağı
- Laravel Go denemeleri (PostgreSQL, kilit, oturum, dosya, kuyruk, sahte saat)
- Ana sayfa tasarım taslakları
