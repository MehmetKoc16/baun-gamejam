# Tasarım Notları — BAÜN Oyun Geliştirme Kampı & Game Jam 2027

## (a) Sanat Yönü
Bu taslak **"Oyun Başlangıç Ekranı + Dünya Haritası"** konseptiyle, kurumsal bir üniversite duyurusu yerine sıcak bir retro arcade dolabı hissi verir. Çok koyu kahve-siyah zemin üzerinde krem metin, domates kırmızısı ve hardal sarısı vurgular ile ölçülü nane yeşili kullanılır; gündüz modu aynı paletin sıcak parşömen karşılığıdır. Başlıklarda piksel karakterli `Silkscreen`, gövde metninde ise yüksek okunurluklu `Space Grotesk` tercih edilmiştir. Tüm görseller ve ikonlar dış kütüphane ya da emoji olmadan saf inline SVG ve CSS piksel gölgeleriyle çizilmiştir.

## (b) Sayfadaki Bölümler
1. **Üst HUD Gezinme (`<header>`)**: `1UP · BAÜN` logosu, bölüm kısayolları ve Koyu/Açık tema değiştirme düğmesi (`GÜNDÜZ` / `GECE`).
2. **Oyun Başlangıç Ekranı (`#baslangic`)**: Konum/mod/parti HUD şeridi, tek `<h1>`, yanıp sönen `BAŞVUR / PRESS START` düğmesi, canlı geri sayım HUD'u ve inline SVG CRT sahnesi.
3. **Dünya Haritası (`#dunya-haritasi`)**: 4 aşamalı (Başvuru → Eğitim Kampı → Game Jam → Sonuçlar ve Ödül) etkileşimli bölüm haritası; tamamlandı/aktif/kilitli görsel durumları, düğümleri bağlayan patika (mobilde dikey) ve tıklama/odakla güncellenen aşama bilgi paneli.
4. **Kontenjan HUD & Eğitim Konuları (`#kontenjan-egitim`)**: 16 Programcı (HP) ve 8 Tasarımcı (MP) segmentli enerji çubukları, 8 takım formülü ve 6 uygulamalı eğitim modülü listesi.
5. **Karakter Seçim Ekranı (`#ekip`)**: Piksel portreli 4 kurgusal eğitmen kartı ile aynı dilde Jüri (Boss Kurulu) ve Organizatörler (Lonca) şeridi.
6. **Kayıtlı Oyunlar (`#gecmis-oyunlar`)**: 2025 ve 2026 sezonlarından 4 kurgusal oyun için Save Slot satırları ve yer tutucu `OYNA` bağlantıları.
7. **Sponsorlar (`#sponsorlar`)**: Gerçek marka içermeyen 4 kurgusal yer tutucu destekçi rozeti.
8. **RPG Diyalog Kutusu — SSS (`#sss`)**: Oyuncu (soru) ve NPC Rehber (cevap) formatında açılır-kapanır 6 soru.
9. **Altbilgi (`<footer>`)**: İletişim, kurallar bağlantısı, "Belge doğrula" yer tutucu bağlantısı ve başa dön kısayolu.

## (c) CSS Değişken Listesi (`styles.css` — `:root` ve `[data-tema="acik"]`)
- **Renkler**: `--renk-zemin`, `--renk-zemin-desen`, `--renk-yuzey`, `--renk-yuzey-2`, `--renk-yuzey-3`, `--renk-kenar`, `--renk-kenar-parlak`, `--renk-metin`, `--renk-metin-ikincil`, `--renk-metin-ters`, `--renk-vurgu-1`, `--renk-vurgu-1-dolgu`, `--renk-vurgu-1-metin`, `--renk-vurgu-2`, `--renk-vurgu-2-dolgu`, `--renk-vurgu-2-metin`, `--renk-vurgu-3`, `--renk-vurgu-3-dolgu`, `--renk-vurgu-3-metin`, `--renk-kilitli`, `--renk-odak`, `--renk-golge`
- **Tipografi**: `--font-baslik`, `--font-govde`, `--yazi-xs`, `--yazi-sm`, `--yazi-md`, `--yazi-lg`, `--yazi-xl`, `--yazi-2xl`
- **Boşluklar**: `--bosluk-1` .. `--bosluk-8`
- **Köşe ve Çerçeve**: `--kose-yok`, `--kose-sm`, `--kose-md`, `--kenar-kalinlik`, `--kenar-kalin`, `--piksel-golge`, `--piksel-golge-sm`
- **Düzen**: `--kap-genislik`
- **Hareket**: `--sure-hizli`, `--sure-orta`, `--sure-yanip-sonme`, `--sure-nabiz`, `--egri-hareket`

## (d) Bilinen Eksikler
- Başvuru formu, geçmiş oyunların "OYNA" sayfaları, kurallar sayfası ve "Belge doğrula" akışı statik taslak kapsamında yer tutucu bağlantılardır (`#`); React + TypeScript geçişinde gerçek rotalara bağlanacaktır.
- Dünya haritasındaki aşama durumları (`tamamlandi`, `aktif`, `kilitli`) taslakta üç durumu birden sergilemek için sabit örnek olarak işaretlenmiştir; gerçek uygulamada sunucu tarihine göre dinamik hesaplanmalıdır.
- Kabuk aracı kullanılmadığı için gerçek tarayıcıda görsel/piksel ekran görüntüsü doğrulaması yapılmamıştır; stil kuralları kod incelemesiyle kontrol edilmiştir.

## ÖNERİLEN DERS
1. **Domates kırmızısı kontrast tuzağı**: Canlı domates kırmızısı (`#e84c35` civarı) üzerinde beyaz metin WCAG 4.5:1 kontrast sınırının altında kalır; dolgu için daha koyu ton (`--renk-vurgu-1-dolgu: #c9331e`) ve metin/ikon için ayrı açık ton (`--renk-vurgu-1: #ff6e57`) tanımlamak gerekir.
2. **Dünya haritasında mobil taşma**: Masaüstündeki yatay patika ve düğüm ofsetleri (`translateY`) küçük ekranlarda kolayca yatay taşma veya üst üste binme yaratır; `768px` altında `grid-template-columns: 1fr` + dikey patika çizgisi ve `transform: none` ile temiz geçiş yapılmalıdır.
3. **Piksel fontlarda Türkçe karakter ve boyut**: Piksel fontlar küçük boyutlarda okunurluğunu çabuk kaybeder; bunları yalnız başlık, etiket ve HUD rozetlerinde tutup gövde metninde Latin-Ext destekli bir grotesk font (`Space Grotesk`) kullanmak gerekir.
