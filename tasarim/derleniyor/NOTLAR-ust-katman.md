# Uygulama Notları — Üst Katman ("Derleniyor")

## (a) Açılış ve Hero Zaman Çizelgesi

Hero zamanlamaları `derle()` sözü çözüldükten (`t = 0 ms`) sonra başlar; açılış fazı kendi içinde `≈ 2500 ms` yazım + `400 ms` derleme çubuğu + `≈ 2200 ms` sahne birleşmesi olarak akar.

| Öğe | Rol | Başlangıç ms | Süre ms | Hareket | İlişki |
|---|---|---|---|---|---|
| Atla ↵ düğmesi (`#atla-btn`) | Sabit | 0 (açılış başı) | — | Hareket yok; ilk kareden görünür | Her an kesintiye izin verir |
| Kod satırları (`#kod-metni`) | Lider (açılış) | 0 (açılış başı) | ≈ 2500 | Adım başına 12–28 ms, satır sonu 90–160 ms yazım | Sabit blok imleç eşlik eder |
| Derleme satırı (`#derleme-durumu`) | Destek (açılış) | ≈ 2500 | 400 | İlerleme çubuğu genişliği `0% -> 100%` (`ease-out`) | Yazım biter bitmez başlar |
| Kod bloğu gizleme (`#kod-blogu.gizli`) | Geçiş | ≈ 2900 | 120 | Opaklık `1 -> 0` | `sahne.derle({ kutu })` ile aynı karede |
| Hero başlık (`h1.hero-baslik`) | Lider (hero) | 0 (hero başı) | 600 | `translateY(16px -> 0)` + opaklık `0 -> 1` | `derle()` çözülünce ilk giren öğe |
| Hero açıklama ve sayaç (`.hero-destek`) | Destek | 110 | 500 | `translateY(10px -> 0)` + opaklık `0 -> 1` | Başlıktan 110 ms sonra |
| Hero düğmeleri (`.hero-eylemler`) | Destek | 190 | 500 | `translateY(6px -> 0)` + opaklık `0 -> 1` | Açıklamadan 80 ms sonra (kısalan aralık); göründüğü anda tıklanabilir |
| Hero etiketleri (`.hero-etiketler`) | Süs | 240 | 450 | Yalnız opaklık `0 -> 1` | Düğmelerden 50 ms sonra; konum oynamaz |
| Kaydırma ipucu (`.kaydir-ipucu`) | Süs / Sabit | 300 | 400 | Yalnız opaklık `0 -> 1` | Son odak noktası, alt kenarda |

## (b) Hareketi Bilerek Kaldırdığımız Öğeler ve Nedeni

- **Kod yazma imleci (`#kod-imlec`)**: Yanıp sönme animasyonu bilerek konmadı; sürekli yanıp sönen öğeler dikkati dağıtır ve erişilebilirlik/sakinlik ilkesine aykırıdır.
- **Hero etiketleri (`.hero-etiketler`) ve kaydırma ipucu (`.kaydir-ipucu`)**: Süs rolünde oldukları için yalnızca opaklık geçişi kullanıldı; yer değiştirme hareketi lider ve destek öğelerine ayrıldı.
- **Üst çubuk (`.ust-cubuk`) ve sağ durak noktaları (`.duraklar`)**: Sabit gezinme öğeleri olarak giriş koreografisine sokulmadı; kullanıcı her an öngörülebilir bir konumda bulur.
- **Atla, Esc veya kaydırma ile kesinti (`.hero-aninda`)**: Açılış kesildiğinde tüm geçişler kapatılır; yarım kalmış animasyonlar üst üste binmeden hero doğrudan son konumuna oturur.
- **Hareket azaltma (`prefers-reduced-motion: reduce`)**: Koreografi kısaltılmak yerine tamamen kapatılır; açılış ve sabitleme olmadan statik sürüm açılır.

## (c) Statik Sürümün Görünümü

JavaScript kapalıyken, `prefers-reduced-motion: reduce` etkinken, WebGL2 desteklenmediğinde veya `sahneyiKur()` reddedildiğinde sayfa `.statik` (veya `html:not(.js)`) düzenine geçer:
- Açılış katmanı ve `<canvas>` gizlenir; hero doğrudan son hâliyle görünür.
- Arka planda (`.statik-ada`) 4 bölgeyi (sol liman + fener, kamp çadırları + ateş, ortada kızıl ışıklı volkan, sağ tepede kale silüeti ve su yüzeyi) tema CSS değişkenleriyle çizen sade bir inline SVG ada silüeti yer alır.
- Yolculuk bölümü pinlenmeden, sol kenar çizgili 4 ardışık bölüm olarak normal akışta okunur; sağdaki 4 durak noktası ve kaydırma ipucu gizlenir.

## (d) Sahne API'sinin Çağrıldığı Yerler (`arayuz.js`)

- `sahneyiKur(tuval, ayarlar)`: `sahneyiBaslat()` içinde (`?taklit` varsa `sahne-taklit.js`, yoksa `sahne.js` ve hata hâlinde `sahne-taklit.js` yedeği ile).
- `sahne.derle({ kutu })`: `acilisiCalistir()` içinde kod yazımı ve 400 ms derleme çubuğu tamamlandığında `kodBlogu.getBoundingClientRect()` ile.
- `sahne.atla()`: `acilisiAtla()` içinde (Atla düğmesi, Esc veya açılış sırasında kaydırma) ve aynı oturumda ikinci ziyarette `oturumGorulduMu()` doğruysa.
- `sahne.ilerle(oran)`: `yolculuguKur()` içinde ScrollTrigger `onUpdate` geri çağırımında (`self.progress`).
- `sahne.temaUygula(tema)`: `temaVeMenuyuKur()` içinde gece/gündüz düğmesine tıklandığında.
- `sahne.duraklat()` ve `sahne.devamEt()`: `sahneyiBaslat()` içinde `document` `visibilitychange` olayında.

## (e) Bilinen Eksikler

- Gerçek `sahne.js` henüz bu klasörde bulunmadığı için çalışma anında yalnızca `sahne-taklit.js` yedek yolu ile test edilebilir; tam 3D parçacık hizalaması (`kodBlogu.getBoundingClientRect()`) gerçek `sahne.js` eklendiğinde tarayıcıda doğrulanmalıdır.
- "Başvur" düğmesi şu aşamada harici bir form bağlantısı yerine 10 Şubat 2027 bilgisini durum metni olarak gösterir.
- Altbilgideki "Belge doğrula" bağlantısı şimdilik `#bolge-odul` bölümüne yönlenir; doğrulama sayfası eklendiğinde URL güncellenmelidir.

## ÖNERİLEN DERS

- Gerçek `sahne.js` eklendikten sonra hem masaüstünde hem dar ekranda (`< 640 px`) `kodBlogu.getBoundingClientRect()` koordinatlarının parçacık başlangıç konumuyla piksel düzeyinde örtüştüğünü doğrulamak.
- Sayfa `?taklit` ve normal modda `prefers-reduced-motion: reduce` açıkken ve kapalıyken klavye ile (`Tab`, `Enter`, `Escape`) baştan sona gezilerek odak halkalarının görünürlüğünü test etmek.
