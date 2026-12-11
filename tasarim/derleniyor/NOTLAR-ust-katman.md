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


---
# v3: Gemiyle keşif üst katmanı (Tur 9-10, 2026-12-10)

# v3 Üst Katman ve Taklit Sahne Notları (2026-12-10)

## Eklenenler

- **`icerik.json` (yeni):** `oyun-v3.md` şemasına uygun 4 bölge (`basvuru`, `kamp`, `jam`, `odul`; her biri karakter adı, en çok 3 kısa diyalog balonu, bilgi paneli bölümleri ve Liman için `"Başvuru formunu aç" -> #kapanis` eylemi), 6 şişe SSS maddesi (`sise-1`..`sise-6`) ve Fener Bekçisi telsiz metinleri (`baslangic`, `ipucu`, `final`). Tarih ve kontenjanlar ana sayfadaki verilerle tutarlıdır.
- **`index.html`:**
  - Üst menüye `#mod-gecis-btn` (`Sade görünüm` / `Oyuna dön`) eklendi; `#ust-basvur-bag` her iki modda da görünür kalır.
  - Açılış sonrası iki kartlı mod seçim diyaloğu (`#mod-secim-katmani`), oyun modu arayüz katmanı (`#oyun-katmani`: pusula şeridi, katlanabilir sol üst görev günlüğü, telsiz kutusu, `Karaya çık [E]` istemi, diyalog kutusu, sağ/mobil-alt bilgi paneli, şişe kartı, final kartı, oyun modu yarış sayacı, hareket azaltma bilgi satırı) eklendi.
  - `#sanal-joystick` hem v2 dümen hem v3 oyun modunda ortak kullanılmak üzere üst düzeye alındı.
- **`styles.css`:** Mevcut koyu lacivert/turuncu/sarı görsel dil, fontlar (`Bricolage Grotesque`, `Plus Jakarta Sans`, `JetBrains Mono`) ve `cubic-bezier(0.22, 1, 0.36, 1)` kolaylığı korunarak tüm v3 katmanları, mobil uyarlamalar (bilgi paneli alttan açılır, dokunmatik hedefler ≥ 44px) ve `html.hareket-azalt` anlık geçiş kuralları eklendi.
- **`arayuz.js`:**
  - `icerik.json` yükleme (hata durumunda güvenli yedek içerikle), iki modlu açılış ve `sahne.modDegistir(mod)` geçişi.
  - `sahneyiKur` ayarlarına `mod`, `derlenenler`, `toplananSiseler` eklendi.
  - v2 klavye ve dokunmatik joystick kumandası oyun modunda ortaklaştırıldı; kara/diyalog/panel açıkken gemiye girdi gönderilmez. `#hud-dumen-btn` yalnız sade modda görünür.
  - Rozetler v2 ile aynı 6 rozet olarak korundu.
  - `prefers-reduced-motion: reduce` açıkken mod seçim kartı yine gösterilir; "Oyna" kartında uyarı satırı yer alır ve seçilirse sahne anlık geçişle açılır. WebGL yoksa (`?taklit` hariç) yalnız sade sürüm açılır.
- **`sahne-taklit.js`:** v3 API'si (`modDegistir`, `karayaCik`, `denizeDon`, `bolgeDerle`, `hedefSec` ve `pusula`, `iskele-yakin`, `kara`, `sise`, `derlendi`, `ada-derlendi` olayları) üstten görünümlü 2D ada, üçgen gemi, 4 iskele, 6 şişe, 7 tıklanabilir bug ve şamandıra yarışı ile uygulandı.

## localStorage Anahtarları

| Anahtar | Biçim | Kullanım |
|---|---|---|
| `derleniyor_mod` | `'oyun' \| 'sade'` | Kullanıcının seçtiği görünüm modu; kayıtlıysa mod seçim kartı tekrar gösterilmez. |
| `derleniyor_derlenen` | `string[]` (JSON) | Oyun modunda ilk kez ziyaret edilip derlenen bölge kimlikleri. |
| `derleniyor_siseler` | `string[]` (JSON) | Denizde toplanan şişe kimlikleri (`sise-1`..`sise-6`). |
| `derleniyor_rozetler` | `string[]` (JSON) | v2 rozet kimlikleri (değişmedi). |
| `derleniyor_buglar` | `string[]` (JSON) | Yakalanan bug kimlikleri (değişmedi). |
| `derleniyor_yaris_rekor` | `number` (ms) | En iyi şamandıra yarışı süresi (değişmedi). |
| `derleniyor_bolgeler` | `string[]` (JSON) | Görülen bölgeler (`kasif` rozeti için). |
| `derleniyor_ses` | `'acik' \| 'kapali'` | Ses tercihi. |

## Olay Akışı (v3)

1. Açılış biter (veya `Atla`) -> `derleniyor_mod` yoksa `#mod-secim-katmani` açılır -> seçim `moduUygula(mod)` ve `sahne.modDegistir(mod)` çağırır.
2. Oyun modunda `requestAnimationFrame` döngüsü `sahne.dumenGirdisi({ ileri, donus })` gönderir (kara/diyalog/panel/final/rozet açıkken gönderilmez).
3. Sahne ~10 Hz `'pusula'` `{ hedef, aci, mesafe }` yayınlar -> üst orta pusula şeridi ve ±90° kenar okları güncellenir; hedefe yaklaşma 45 sn telsiz ipucu sayacını sıfırlar.
4. Sol üst görev günlüğünden bölge seçilince `sahne.hedefSec(id)` çağrılır.
5. Gemi iskeleye yaklaşınca sahne `'iskele-yakin'` `{ id }` yayınlar -> `Karaya çık [E]` düğmesi görünür -> `E` veya tıklama `sahne.karayaCik(id)` çağırır.
6. Sahne `'kara'` `{ id, durum: 'iniyor' -> 'indi' }` yayınlar -> diyalog kutusu açılır, ilk ziyarette `sahne.bolgeDerle(id)` çağrılır ve `derleniyor_derlenen` güncellenir -> `Bilgiyi göster` sağdaki bilgi panelini açar -> `Denize dön` veya `Esc` `sahne.denizeDon()` çağırır.
7. Denizde şişeye yaklaşınca sahne `'sise'` yayınlar -> `derleniyor_siseler` kaydedilir, 6 sn süreli şişe kartı açılır.
8. 4 bölge derlenince sahne `'ada-derlendi'` yayınlar -> Fener Bekçisi final telsizi ve `Ada derlendi` final kartı (kara açıksa denize dönünce) gösterilir.

## Bilinen Sınırlar

- `icerik.json` `fetch('./icerik.json')` ile yüklenir; yerel dosya sisteminde doğrudan `file://` ile açıldığında tarayıcı CORS kısıtı nedeniyle yerleşik yedek içerik devreye girer (HTTP sunucusu üzerinden tam `icerik.json` okunur).
- Bu görevde kabuk komutu çalıştırılmadığı için tarayıcıda canlı görsel/E2E doğrulama yapılmamıştır; `?taklit` akışı kod ve sözleşme üzerinden statik olarak doğrulanmıştır.
- Gerçek 3D `sahne.js` henüz v3 yöntemlerini sağlamıyorsa `arayuz.js` tüm v3 çağrılarını özellik kontrolüyle (`typeof ... === 'function'`) korur; tam v3 3D deneyimi için sahne katmanının `oyun-v3.md` ekini uygulaması gerekir.

## ÖNERİLEN DERS

- Oyun modundan sade moda geçerken `#ana-icerik` yeniden görünür olduğunda `ScrollTrigger.refresh()` çağrılmazsa pin yükseklikleri sıfır kalabilir; mod geçişlerinde düzen ölçümlerini bir sonraki karede yenile.
- `prefers-reduced-motion: reduce` altında isteğe bağlı oyun modu destekleniyorsa, CSS gizleme kurallarını (`html.hareket-azalt:not(.mod-oyun)`) seçili moda duyarlı yazmak statik varsayılanı bozmadan geçişe izin verir.

## Tur 10 (2026-12-10)

- **`?mod=sade | ?mod=oyun` URL parametresi (`arayuz.js`):** `sahneyiBaslat()` içinde `params.get('mod')` okunur; geçerli (`'oyun'` veya `'sade'`) ise `localStorage` (`derleniyor_mod`) seçimini ezer ve yazar, mod seçim kartını açmaz. Geçersiz değerler yok sayılır.
- **Telefon üst çubuğu (`<= 767px`, sade + oyun modu):** Marka metni `<= 639px` altında tek satır `"BAÜN ’27"` (`.marka-ad-kisa`, tam `aria-label` korunur), mod geçiş düğmesi `"Sade"` / `"Oyna"` (`.mod-gecis-kisa`, tam `aria-label` korunur); tüm üst çubuk öğeleri tek satırda kalır ve `375px`'te yatay taşma oluşmaz.
- **Telefon oyun arayüzü (`< 768px`, `375×812`):**
  - Görevler paneli kapalı başlar (`oyunGorevDurumuAyarla(window.innerWidth >= 768)`), yalnız `"Görevler 0/4"` çipi görünür; dokununca açılır, telefonda hedef seçilince otomatik kapanır.
  - Pusula üst çubuğun hemen altında (`top: 3.75rem`).
  - Oyun modunda `.oyun-hud` (Bug, Rozet, Ses) yalnız `html.mod-oyun` altında sağ üst satıra (`top: 7.45rem; right: 0.75rem`) kompakt taşındı; sade moddaki alt çubuk bozulmadı.
  - Sanal joystick sol altta (`108×108px`, `left: 0.85rem; bottom: 0.85rem`), `Karaya çık` düğmesi sağ altta (`right: 0.75rem; bottom: 1.5rem`), kompakt telsiz kutusu üstte (`bottom: 8.1rem`, en fazla 3 satır); hiçbir öğe çakışmaz ve gemi orta-alt alanda görünür kalır.
  - Masaüstü (`>= 768px`) oyun arayüzü değiştirilmedi.
