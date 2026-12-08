# Tasarım B Notları — Masa Oyunu Tahtası

## (a) Sanat Yönü
Bu taslak, BAÜN Oyun Geliştirme Kampı & Game Jam 2027 ana sayfasını fiziksel bir **masa oyunu tahtası** olarak kurgular. Koyu orman yeşili keçe zemin üzerine kemik beyazı kart yüzeyleri, bakır/turuncu vurgular ve lacivert mürekkep tipografisi yerleştirilmiştir; gündüz (açık) temada ise aynı düzen açık ahşap masa yüzeyine geçer. Başlıklarda karakterli kalın `Fraunces`, gövde metinlerinde ise okunaklı `Manrope` kullanılmıştır. Sayfada kaydırdıkça tahta üzerindeki piyon etkinlik aşamaları arasında ilerler, rol kartları çevrilir ve kurallar bölümü numaralı bir kurallar kitapçığı diliyle sunulur.

## (b) Bölümler
1. **Üst Çubuk (`header.ust-cubuk`)**: Marka rozeti, bölüm bağlantıları ve Koyu (Keçe) / Açık (Gündüz Masası) tema düğmesi.
2. **Hero / Kutu Kapağı (`#kutu-kapagi`)**: Kutu baskı şeridi, kutu etiketleri (`1-24 oyuncu`, `48 saat jam`, `yaş: üniversite`, `8 takım`), ana başlık ve hover'da dönen zarlı `Başvur ve Zarı At` düğmesi.
3. **Skor Tabelası / Geri Sayım (`#geri-sayim`)**: 2 Nisan 2027 18:00 için canlı gün/saat/dakika/saniye sayacı.
4. **Oyun Tahtası (`#oyun-tahtasi`)**: 4 aşamalı yol (`Başvuru`, `Eğitim Kampı`, `Game Jam`, `Sonuçlar ve Ödül`) ve kaydırmaya bağlı hareket eden SVG piyon.
5. **Oyuncu Kartları (`#roller`)**: `Programcı` (16) ve `Tasarımcı` (8) için tıklanınca/Enter ile arka yüzünü çeviren rol kartları.
6. **Olay Kartları & Eğitmenler (`#egitim-programi`)**: 6 eğitim konusunu içeren olay destesi ve 4 kurgusal eğitmen panosu.
7. **Masa Jetonları (`#sponsorlar`)**: 4 kurgusal destekçi jetonu.
8. **Oyun Rafı (`#gecmis-oyunlar`)**: 2025 ve 2026 yıllarından 4 kurgusal oyun kutusu ve `#` yer tutucu `Oyna` bağlantıları.
9. **Kurallar Kitapçığı (`#sss`)**: Numaralı 5 kuraldan oluşan erişilebilir açılır/kapanır SSS.
10. **Alt Bilgi (`footer.alt-bilgi`)**: Konum, iletişim, kurallar ve `Belge doğrula` bağlantıları.

## (c) CSS Değişken Listesi (`styles.css :root`)
- **Renkler**: `--renk-zemin`, `--renk-zemin-desen`, `--renk-masa-kenari`, `--renk-kart`, `--renk-kart-arka`, `--renk-kart-kenar`, `--renk-metin-ana`, `--renk-metin-ikincil`, `--renk-kart-metin`, `--renk-kart-metin-ikincil`, `--renk-vurgu-1`, `--renk-vurgu-1-koyu`, `--renk-vurgu-2`, `--renk-altin`, `--renk-odak`, `--renk-golge`
- **Yazı Tipleri**: `--font-baslik`, `--font-govde`
- **Boyutlar ve Boşluklar**: `--bosluk-1` .. `--bosluk-8`, `--genislik-icerik`
- **Köşe Yuvarlaklıkları**: `--kose-kucuk`, `--kose-orta`, `--kose-buyuk`, `--kose-daire`
- **Hareket / Geçiş**: `--sure-hizli`, `--sure-orta`, `--sure-yavas`, `--egri-gecis`

## (d) Bilinen Eksikler
- Başvuru, `Oyna (Tarayıcı)` ve `Belge doğrula` bağlantıları statik taslak olduğu için `#` yer tutucu hedeflere gider; React + TypeScript dönüşümünde gerçek rotalara bağlanacaktır.
- Tarayıcıda görsel ekran genişliği testi (375px–1440px) kabuk komutu çalıştırılmadığı için statik CSS kuralları üzerinden kurgulanmıştır; onay sonrası canlı tarayıcıda kontrol edilmelidir.

## Önerilen Ders (Sonraki Tasarım Ajanı İçin)
- `oyun-karti` gibi 3D `rotateY(180deg)` kart çevirme yapılarında ön ve arka yüzü `grid-area: 1 / 1` ile üst üste bindirmek, `position: absolute` kaynaklı yükseklik çökmesini ve mobil taşmaları önler.
- Kaydırmaya bağlı piyon konumunu `offsetLeft`/`getBoundingClientRect` ile hesaplarken piyonun `prefers-reduced-motion: reduce` durumunda ilk aktif karede sabit kalmasını garanti etmek gerekir.
