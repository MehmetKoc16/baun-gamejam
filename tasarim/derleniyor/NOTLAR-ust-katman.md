# Üst Katman v2 — Oyunsallaştırma Notları

## Eklenen Öğeler
- **Tıklanabilir ada** (`index.html`, `styles.css`, `arayuz.js`): Fare bir bölgenin üzerine gelince imleç `pointer` olur ve imlecin yanında 12px `JetBrains Mono` bölge etiketi görünür; tıklanınca mevcut `ScrollTrigger` yapısıyla uyumlu olarak ilgili bölge paneline yumuşak kaydırılır.
- **Oyun HUD** (`#oyun-hud`): Masaüstünde sağ alt köşede, 640px altında alt kenarda tek satır. İçerik: Bug sayacı (`Bug X/7`), Rozet sayısı düğmesi (`X/6`), Ses düğmesi (SVG hoparlör, `aria-pressed`), "Dümene geç" düğmesi (SVG dümen). Tüm düğmeler en az `44×44px` dokunmatik hedefe sahiptir.
- **Görev Günlüğü** (`.gorev-gunlugu`): Hero içinde istatistik satırının altında 4 aşamalı kompakt görev listesi (Başvur, Kampa katıl, 48 saat hayatta kal, Ödül töreni), bugünün tarihine göre dinamik durum (`Yakında` / `Açık` / `Tamamlandı`) ve başvuru kapanışına kadar ilerleme çubuğu (`role="progressbar"`). Hareket azaltma ve statik sürümde de çalışır.
- **Rozetler, Başarım Bildirimleri ve Konami Kodu**: 6 rozet (`kasif`, `hata-ayiklayici`, `kaptan`, `rekor`, `erken-kus`, `gizli`), sağ üstte 3,5 sn görünen kuyruklu başarım bildirimi (`aria-live="polite"`), odak tuzağı ve `Esc` destekli `<dialog>` rozet paneli (içinde "İlerlemeyi sıfırla" düğmesi) ve Konami kodu (`↑↑↓↓←→←→BA` → `havaiFisek()` + `gizli` rozeti).
- **Dümen Modu ve Yarış Zamanlayıcı** (`#dumen-katmani`): Kaydırmayı kilitleyip (`overflow: hidden`, konum korunur) metin panellerini gizler; üst ortada `mm:ss.cc` zamanlayıcı + kapı sayacı + rekor, sağ üstte "Çık" düğmesi, masaüstünde alt kumanda şeridi (`W/S hız · A/D dümen · Esc çık`), dokunmatik cihazlarda sol altta `120px` pointer-event sanal joystick.
- **Ses Köprüsü**: `import('./ses.js')` ile dinamik yüklenir; dosya yoksa veya hata verirse ses düğmesi gizlenir ve sayfa sorunsuz çalışır.
- **Taklit Sahne v2** (`sahne-taklit.js`): `bulunanBuglar`, `olayDinle`, `dumenAc/Kapat/Girdisi`, `havaiFisek` eklendi; 2D kanvasta 4 tıklanabilir bölge dairesi, 7 bug noktası, 3 kapılı üçgen gemi yarışı ve havai fişek parçacıkları ile `?taklit` üzerinden uçtan uca test edilebilir.

## localStorage Anahtarları
- `derleniyor_rozetler`: Kazanılan rozet ID dizisi (JSON `string[]`).
- `derleniyor_buglar`: Yakalanan bug ID dizisi (JSON `string[]`).
- `derleniyor_yaris_rekor`: En iyi yarış süresi (milisaniye, sayı).
- `derleniyor_bolgeler`: Görülen bölge ID dizisi (JSON `string[]`, `kasif` rozeti takibi için).
- `derleniyor_ses`: Kullanıcının son ses tercihi (`'acik'` | `'kapali'`; tarayıcı otomatik çalma kuralı nedeniyle oturum varsayılan olarak kapalı başlar).
- *(Mevcut v1)* `sessionStorage` `derleniyor_acilis_goruldu`: Açılış animasyonunun oturumda görülüp görülmediği.

## Olay Akışı (`sahne` ↔ `arayuz.js`)
1. `sahneyiKur(tuval, { tema, kalite, kodSatirlari, kodFontu, bulunanBuglar })` ile sahne kurulur ve `olayDinle` abonelikleri bağlanır.
2. `bolge-ustunde` `{ id }` → imleç + bölge etiketi güncellenir (`efekt('ustunde')`).
3. `bolge-tikla` `{ id }` → `efekt('tik')`, bölge görüldü kaydedilir, `ScrollTrigger` konumuyla ilgili panele yumuşak kaydırılır.
4. `bug-yakalandi` `{ id, kalan, toplam }` → `derleniyor_buglar` güncellenir, HUD sayacı yenilenir (`efekt('bug')`).
5. `tum-buglar` `{}` → `hata-ayiklayici` rozeti verilir (`efekt('fisek')`).
6. `dumenAc()` → kaydırma kilitlenir, `kaptan` rozeti verilir, her `requestAnimationFrame` karesinde klavye + joystick girdisi `dumenGirdisi({ ileri, donus })` ile gönderilir.
7. `yaris` `{ durum, kapi, toplam, sureMs }` → zamanlayıcı/kapı HUD güncellenir; `kapi`'da `efekt('kapi')`, `bitti`'de rekor kaydedilir, `rekor` rozeti verilir (`efekt('bitis')`).
8. `dumenKapat()` veya `dumen` `{ acik: false }` → `rAF` durur, kaydırma kilidi kalkar ve eski konuma dönülür.
9. Kaydırma (`onUpdate`) ve dümen değişimlerinde `ses.ortamAyarla({ oran, dumen })` çağrılır.

## Bilinen Sınırlar
- Rozet panelindeki "İlerlemeyi sıfırla" düğmesi `localStorage` verilerini ve HUD/panel sayaçlarını anında sıfırlar; ancak `sozlesme-v2.md` sahne API'sinde `buglariSifirla()` metodu bulunmadığı için aktif oturumda daha önce gizlenmiş bug'ların sahnede yeniden belirmesi sayfa yenilendiğinde gerçekleşir.
- `ses.js` henüz çalışma klasöründe olmadığı için ses düğmesi varsayılan olarak gizli kalır; `ses.js` eklendiğinde otomatik olarak görünür.
- Hareket azaltma (`prefers-reduced-motion: reduce`) veya WebGL2 olmayan ortamlarda (statik sürüm) bug avı ve dümen gizlidir; görev günlüğü, rozet paneli (bölge görünürlüğü `IntersectionObserver` ile), Konami kodu ve ses efektleri çalışmaya devam eder.
- Kabuk/tarayıcı çalıştırma kısıtı nedeniyle değişiklikler statik kod incelemesiyle doğrulanmıştır; `?taklit` ile canlı tarayıcı testi önerilir.

## Önerilen Dersler
- Mobil `@media` kurallarının, eklenen yeni bileşen stillerinden sonra gelmesi (CSS cascade sırası) her zaman kontrol edilmeli.
- Tarayıcıda `localStorage` temizleme özelliği varken sahne katmanına da opsiyonel bir sıfırlama kancası eklemek, sayfa yenilemeden tam sıfırlama deneyimi sağlar.
