# Sahne Katmanı Notları (`sahne.js`)

## a) Açılış Zaman Çizelgesi (Toplam 2200 ms)

| Öğe | Rol | Başlangıç ms | Süre ms | Hareket | İlişki |
|---|---|---|---|---|---|
| Kod parçacıkları (tutunma) | sabit | 0 | 150 | Sabit konum (DOM metni üstü) | DOM metni gizlenirken kesintisiz geçiş |
| Kod parçacıkları (dağılma → girdap → adaya yerleşme) | lider | 150 | 1620–1840 | `1 - (1 - t)^4` ease-out + `sin(pi * e)` girdap dönüşü, sekmesiz | Parçacık başına 0–220 ms kademeli gecikme |
| Ada mesh'i ve yapılar | destek | 1200 | 750 | Ölçek `0.90 → 1.00`, `y: -0.55 → 0`, opaklık `0 → 1` (ease-out) | Lider anın son yarısında parçacıkların içinden belirir |
| Su düzlemi | destek | 1400 | 750 | `y: -3.2 → 0.0` yükseliş (ease-out) | Parçacıkların çoğu yerleştiği anda (son %20, 2150 ms) biter |
| Kod parçacıkları (sönüş) | lider | 1650 | 500 | Opaklık `1 → 0` (ease-out), 2200 ms'de gizlenir | Ada görünürlüğü tamamlanırken yumuşak devir |
| Bölge ışıkları (fener, ateş, volkan, kupa) | süs | 1850 | 350 | Işık şiddeti & emissive `0 → tam` (ease-out) | Ada tamamen belirmeye yakın yanar |

Boşta (idle) hareketler: fener ışık huzmesi döner, kamp ateşi titrer ve kıvılcımlar yükselir, su yüzeyi hafif dalgalanır, volkan kraterinden ara sıra küçük duman yükselir.

---

## b) Bölge Kamera Konumları (`CatmullRomCurve3`)

Kamera bakış hedefleri adanın hafif üstünde tutularak adanın ekranın alt-orta bölgesinde oturması sağlanır (üst kısım başlık metni için açık kalır).

| Sıra | ID | Oran | Bölge | Kamera Konumu `(x, y, z)` | Hedef Konumu `(x, y, z)` |
|---|---|---|---|---|---|
| 1 | `basvuru` | `0.00` | Liman (iskele + fener) | `(-10.5, 9.4, 17.2)` | `(-1.1, 2.5, 1.8)` |
| 2 | `kamp` | `0.33` | Kamp (çadırlar + ateş) | `(14.2, 7.8, 11.4)` | `(2.8, 2.2, 2.4)` |
| 3 | `jam` | `0.66` | Volkan (krater + kızıl ışık) | `(12.6, 9.2, -11.6)` | `(2.4, 3.5, -3.0)` |
| 4 | `odul` | `1.00` | Kale + parlayan kupa | `(-11.6, 10.2, -11.4)` | `(-2.3, 4.9, -2.4)` |

---

## c) Performans Sayıları

| Metrik | `kalite: 'yuksek'` | `kalite: 'dusuk'` |
|---|---|---|
| Kod parçacık üst sınırı (tek `THREE.Points`, 1 draw call) | ≤ 11.500 | ≤ 2.800 |
| Kamp kıvılcım parçacığı (tek `THREE.Points`) | 22 | 10 |
| Ada + 4 bölge + çevre üçgen tahmini | ~2.210 | ~2.150 |
| Su düzlemi üçgen sayısı (`96×96` / `44×44`) | 18.432 | 3.872 |
| Toplam üçgen tahmini | ~20.650 | ~6.020 |
| DPR sınırı | `min(devicePixelRatio, 1.5)` | `min(devicePixelRatio, 1.0)` |
| Toplam piksel bütçesi | ≤ 1.500.000 px (1,5 MP) | ≤ 1.500.000 px (1,5 MP) |
| Fare dalga halkası (shader uniform) | En fazla 10 eşzamanlı halka (yalnız `mouse`) | Kapalı |
| Antialias | Açık | Kapalı |
| Boşta / gizli sekme | `document.hidden` ve `duraklat()` ile rAF iptal | `document.hidden` ve `duraklat()` ile rAF iptal |

---

## d) Bilinen Eksikler

- **Tarayıcıda canlı görsel doğrulama yapılmadı**: Kabuk aracı kısıtı nedeniyle yerel sunucu açılıp tarayıcıda canlı ekran görüntüsü / FPS ölçümü alınamadı; tüm geometri, shader ve API akışı statik inceleme ile doğrulandı.
- **Font yükleme zamanlaması**: `derle()` çağrıldığı anda `kodFontu` içindeki web fontu (`JetBrains Mono`) henüz yüklenmemişse 2D canvas yedek `monospace` fontuyla örnekler; üst katmanın `document.fonts.ready` sonrasında `derle()` çağırması piksel hizasını kusursuzlaştırır.
- **Ada belirme sırasındaki derinlik sıralaması**: Ada `1200–1950 ms` arasında `transparent: true` ile belirirken iç yapılar arasında çok hafif alfa örtüşmesi olabilir; `1950 ms` sonrası tüm katı malzemeler `transparent: false, depthWrite: true` durumuna geçer.

---

## e) Emin Olunmayan API Davranışı

- **`derle()` sürerken veya öncesinde `ilerle(oran)` çağrılıp ardından `atla()` gelmesi**: Sözleşmede `atla()` için "kamera oran 0'da", ancak kurallarda "`ilerle()` `derle()` bitmeden çağrılırsa yalnız değeri saklar; ada kurulunca o orandan başlar" deniyor. `sahne.js` içinde `atla()` çağrıldığında saklanan `hedefOran` değerine (hiç `ilerle()` çağrılmadıysa zaten `0`) yerleşecek şekilde uygulandı. Üst katman `atla()` sırasında sıfıra dönmek isterse `ilerle(0)` + `atla()` çağırabilir.
- **`derle()` sonrası tekrar `derle()` çağrısı**: Sözleşme "`derle()` iki kez çağrılırsa ikincisi ilkinin sözünü döndürür" diyor. Kurulum bittikten (`hazir`) sonra tekrar `derle()` gelirse anında çözülen `Promise.resolve()` döndürülüyor (sahneyi baştan derlemiyor).

---

## Düzeltme turu 1

1. **Kamera uzaklığı ve kadraj (masaüstü 1440×900)**:
   - `oran = 0` (hero) kamerası geriye ve hafif yukarıya çekildi (`(-18.0, 14.5, 32.0)` → bakış `(-5.7, 7.2, -3.2)`). Ada sınır kutusu ekranda yaklaşık `x: %43–%87`, `y: %48–%88` (alt-sağ-orta) bölgesine oturur; üst sol başlık alanı (`x: %0–%45, y: %15–%50`) temiz kalır, ufuk çizgisi ekranın üst çeyreğinde (`y ≈ %25`) ve su adanın çevresinde net görünür.
   - Bölge oranlarında (`0.33`, `0.66`, `1.00`) bakış hedefleri sola kaydırılarak ilgili yapılar (kamp, volkan, kale) ekranın sağ yarısında (`x ≈ %56–%80`) konumlandırıldı; sol alt metin panelinin (`x: %0–%40, y: alt %35`) arkasında kalmaz.
   - Uzak kamera mesafesinde adanın sis içinde kaybolmaması için su düzlemi `400×400`, `kamera.far = 550` yapıldı ve sis yoğunluğu mesafe çarpanına göre dinamik ölçeklendi (`0.01 / mesafeCarpan`).

   **Yeni Kamera Konumları (`CatmullRomCurve3`)**:

   | Sıra | ID | Oran | Bölge | Baz Kamera `(x, y, z)` | Yatay Hedef `(x, y, z)` | Gerçek Odak / Dikey Hedef `(x, y, z)` |
   |---|---|---|---|---|---|---|
   | 1 | `basvuru` | `0.00` | Liman / Hero | `(-18.0, 14.5, 32.0)` | `(-5.7, 7.2, -3.2)` | `(0.0, 1.5, 0.0)` |
   | 2 | `kamp` | `0.33` | Kamp | `(19.5, 9.8, 16.5)` | `(1.5, 2.6, 7.2)` | `(4.6, 1.8, 3.6)` |
   | 3 | `jam` | `0.66` | Volkan | `(18.5, 11.5, -17.5)` | `(6.8, 3.6, -0.8)` | `(3.6, 3.0, -4.4)` |
   | 4 | `odul` | `1.00` | Kale + Kupa | `(-18.0, 12.6, -16.8)` | `(-0.2, 5.6, -6.9)` | `(-3.4, 5.2, -3.4)` |

2. **En-boy oranına göre mesafe (dikey ekran 375×812)**:
   - `kameraKonumla()` içinde `mesafeCarpan = Math.max(1, 1.25 / aspect)` uygulanarak kamera gerçek odak noktasından (`odakEgrisi`) uzağa ölçeklenir.
   - `aspect < 1` iken (`1.0 → 0.72` arası yumuşak geçiş) bakış hedefi yatay sol kaydırmadan gerçek odak merkezine (`odakEgrisi`) çekilir; böylece hem hero'da ada hem tüm bölgelerde ilgili yapı dikey ekranda ortalanır ve yatayda kesilmeden sığar.

3. **Fener ışık huzmesi**:
   - Eski geniş, opak `MeshBasicMaterial` konileri yerine ince ve kısa (`yarıçap: 0.46`, `uzunluk: 5.2` ≈ ada yarıçapının ~%55'i) koni geometrisi ve özel `ShaderMaterial` eklendi.
   - `THREE.AdditiveBlending`, `depthWrite: false`, `FrontSide`, tepe opaklığı `0.12`, uca doğru `pow(boy, 1.85)` sönüşü ve kenar yumuşatması ile ikincil bir süs haline getirildi.

4. **Volkan**:
   - Ada yüksekliğindeki sivri tepe yumuşak bir taban yükseltisine indirildi; üzerine `tema.kara` renginin koyu tonunda (`×0.52`, parlamayan `volkanKayaMat`) 9 yüzlü pürüzlü `LatheGeometry` volkan konisi ve çukur krater ağzı eklendi.
   - Yalnız krater çukurunun tabanında `tema.vurgu1` renginde hafif parlayan lav diski (`kraterLavMat`) ve dar yarıçaplı (`distance: 5.5`, `intensity: 2.8`) yerel ışık kullanıldı; koni gövdesi koyu silüetini korur.
   - Kraterden ara sıra yükselen 5 (düşük kalitede 3) adet düşük opaklıklı (`0.28`) duman küresi (`IcosahedronGeometry`) eklendi.

5. **Parçacık doğuşu**:
   - `derle()` başında `boyutGuncelle()` ve `kameraKonumla()` çalıştırılarak açılış kamerası ve `canvas.getBoundingClientRect()` ölçüsü senkronize edildi.
   - `parcacikSistemiKur.hazirla()` parçacıkları açılış kamerasının `5.0` birim önündeki ekranı tam kaplayan düzleme doğrudan kamera eksenleriyle (`sağ`, `yukarı`, `ileri` + `tan(fov/2)`) bire bir izdüşürür; ilk `150 ms` (`uGecen <= 0.15`) boyunca `e = 0` olduğundan tüm parçacıklar `kutu` içindeki DOM metninin tam üstünde sabit durur, ardından dünyaya bırakılır.
   - `metindenPikselOrnekle()` satır yüksekliğini `kutu.height / kodSatirlari.length` aralığına uyarlar; vertex shader metin aşamasında keskin nokta boyutu kullanır.

---

## Görsel tur 2

### 1. Işık, renk uzayı, gökyüzü ve sis
- `renderer.outputColorSpace = THREE.SRGBColorSpace`, `renderer.toneMapping = THREE.AgXToneMapping`, `renderer.toneMappingExposure = 1.18`.
- **Gradyan gökyüzü kubbesi**: `SphereGeometry(320, 24, 16)`, `BackSide`, `depthWrite: false`, `fog: false`. Açılış öncesinde (`durum === 'bekliyor'`) gizli tutulur (`tema.zemin` tek renk kuralı korunur); `derle()` sırasında `0.75–1.95 s` arasında `uAcilis: 0 → 1` ile yumuşak açılır. Ay doğrultusu `AY_YON = normalize(-24, 22, -32)` ile ay halesi çizilir.
- **Ufukla eşleşen sis**: `FogExp2` rengi gökyüzünün ufuk rengi (`palet.ufuk`) ile birebir aynıdır; `temaUygula()` çağrıldığında gökyüzü, sis, su ve ortam ışığı renkleri tema renklerinden yeniden türetilir.
- **Işık kurgusu**:
  - `HemisphereLight`: üst `#6088c4` (tema mürekkebiyle harmanlı), alt `#1f2b42` (tema zeminiyle harmanlı), şiddet `1.08`.
  - Ay `DirectionalLight`: `#c6deff`, şiddet `1.85`, konum `AY_YON * 44` (yan-arkadan rim/key). Gölge yalnızca `kalite === 'yuksek'` iken açık (`PCFShadowMap`, `1024×1024`, `radius: 3`, `bias: -0.0006`, `normalBias: 0.03`); `dusuk` kalitede kapalı.
  - 3 adet dar menzilli sıcak `PointLight` (`decay: 2`): kamp ateşi (`vurgu1`, şiddet `14`, mesafe `14`), volkan krateri (`vurgu1`, şiddet `10.5`, mesafe `11`), fener (`vurgu2`, şiddet `11.5`, mesafe `15`).
- **Renk paleti (varsayılan tema türetimleri)**:
  - Gökyüzü tepe: `lerp(zemin, #060c1c, 0.40)` (~`#090d17`), ufuk/sis: `lerp(su, #1d3457, 0.50)` (~`#182d49`), ay parıltısı: `#7eaee8`.
  - Su derin: `lerp(su, #0a1c34, 0.42)` (~`#0f2237`), sığ: `lerp(su, #1e5874, 0.58)` (~`#19435b`), köpük: `#cce2f5`.
  - Arazi vertex color: kum `#8b7a62`, gece yeşili `#2e5c4c`, dik kayalık `#46526a`, volkan bazalt `#2c2836`, krater koru `#8f2c1e` (tümü tema renkleriyle harmanlı ve `±0.03` HSL varyasyonlu).

### 2. Organik arazi, yapılar ve ağaçlar
- Eski koni/radyal ızgara kaldırıldı; `PlaneGeometry(34, 34, seg, seg)` (`yuksek: 68×68`, `dusuk: 44×44`) üzerinde 4 oktavlı fBM gürültülü `heightAt(x, z)` ile şekillendirildi: açıyla bozulmuş organik kıyı, limanda su altı koy oyuğu (`(-4.3, 7.3)`), fener burnu (`(-6.2, 3.9)`), kamp düzlüğü (`(4.6, 3.5)`), konik volkan + ~1.1 birim derinliğinde krater çukuru (`(3.6, -4.3)`), kale platosu (`(-3.4, -3.4)`) ve `-2.5`'e kadar eğimli su altı eteği.
- `MeshStandardMaterial({ vertexColors: true, flatShading: true })` ile yükseklik + eğim tabanlı renkler uygulandı; `temaUygula()` vertex color buffer'ını da günceller.
- Tüm bölge yapıları (fener, iskele, çadırlar, kamp ateşi, lav diski, kale) `heightAt()` yüksekliğine oturtuldu.
- **3 katmanlı çam ağaçları (`InstancedMesh`)**: 3 üst üste koni tek geometride birleştirildi (`yuksek: 28`, `dusuk: 14` ağaç), gövde + yaprak = 2 draw call; rastgele Y dönüşü, hafif X/Z eğimi, `0.74–1.28` ölçek ve `setColorAt` ton varyasyonu eklendi. Kayalar, kazıklar, çadırlar, odunlar, kale kule/çatıları ve volkan dumanları da `InstancedMesh` ile çiziliyor.

### 3. Stilize gece suyu shader'ı
- Tek `ShaderMaterial` + 128×128 `DataTexture` (`yukseklikDokusu`, depth pass yok). Su geometrisi merkezde sıkıştırılmış non-linear ızgara (`yuksek: 64×64`, `dusuk: 32×32`) ile ada çevresinde yüksek çözünürlük, ufukta `400×400` kaplama sağlar.
- Derinliğe göre sığ/derin renk geçişi, `dFdx/dFdy` dalga normali, Fresnel yansıması, animasyonlu kıyı köpüğü, `AY_YON` ile senkronize ay yansıması şeridi ve `FogExp2` ile birebir aynı ufuk sisi shader içinde uygulanır (`fog: false`).
- Fare dalgaları (`uHalkalar[8]`) bu shader'a taşındı (yalnız `kalite === 'yuksek'` ve `pointerType === 'mouse'`).

### 4. Atmosfer ve kamera hareketi
- Tek `THREE.Points` GPU shader'ı ile ateş böcekleri + kamp kıvılcımları + volkan kıvılcımları (`AdditiveBlending`, yumuşak daire; `yuksek: 160`, `dusuk: 64` nokta).
- Gökyüzünde hafif titreşen yıldızlar (`THREE.Points`, `fog: false`; `yuksek: 320`, `dusuk: 140`).
- Fener hüzmesi tek birleştirilmiş çift koni + Fresnel kenar erimesi (`DoubleSide`, `AdditiveBlending`) ile güncellendi.
- `durum === 'hazir'` iken kameraya çok hafif dikey nefes (`sin(t * 0.75) * 0.10`) ve yumuşatılmış fare paralaksı (`±0.30` yatay, `±0.16` dikey) eklendi; scroll kamera yolunu ve `derle()` parçacık hizasını bozmaz.

### 5. Bloom (yalnız `kalite === 'yuksek'`)
- `EffectComposer` + `RenderPass` + `UnrealBloomPass(strength: 0.50, radius: 0.45, threshold: 1.02)` + `OutputPass`.
- Yalnız yüksek `emissiveIntensity` verilen odaklar (kamp ateşi `2.8`, fener lambası ve kupa `2.5`, krater lavı `2.3`) parlar; geri kalan sahne eşik altında temiz kalır.
- `kalite === 'dusuk'` iken composer oluşturulmaz (`renderer.render` doğrudan çalışır); fener, kamp ateşi ve kupa üstüne kodla üretilmiş radyal `CanvasTexture` ile 3 hafif `Sprite` hale eklenir. `dusuk` kalitede özel `ShaderMaterial`'lar `#include <tonemapping_fragment>` ve `#include <colorspace_fragment>` içerir; böylece iki kalitede renk uzayı tutarlıdır.

### 6. Telefon kadrajı (`aspect < 1`)
- Masaüstü (`aspect >= 1`) kamera eğrileri ve kadrajı Tur 1 ile birebir korundu.
- Dikey ekranda (`aspect < 1`, ör. `375×812`, `aspect ≈ 0.462`):
  - Mesafe çarpanı hero'da `Math.max(1.15, 0.76 / aspect)` (~`1.64` → kamera uzaklığı ~`64` birim, ada ekran genişliğinin ~%85'ini kaplar), bölgelerde `Math.max(1.2, 0.86 / aspect)`.
  - Hero'da (`oran: 0`) bakış hedefi dikeyde `+9.8` birim yukarı alınır; böylece ada ekranın alt yarısında (`y ≈ %58–%86`) ortalı oturur, üst yarı başlık ve düğmelere açık kalır. Bölgelerde (`0.33–1.00`) hedef `+1.6` birim yukarı dengelenir.

### 7. Performans ve boyut özeti

| Metrik | `kalite: 'yuksek'` | `kalite: 'dusuk'` |
|---|---|---|
| Draw call tahmini (hazır durum) | **25** (hedef ≤ 45) | **28** (3 hale sprite dâhil, hedef ≤ 30) |
| Ada arazisi üçgen sayısı | 9.248 (`68×68`) | 3.872 (`44×44`) |
| Su düzlemi üçgen sayısı | 8.192 (`64×64`) | 2.048 (`32×32`) |
| Ağaç + kaya + kubbe + yapılar | ~3.650 | ~2.550 |
| **Toplam üçgen tahmini** | **~21.100** | **~8.470** |
| Gölge haritası | `PCFShadowMap` `1024×1024` (yalnız ay) | Kapalı |
| Bloom (`EffectComposer`) | Açık (`threshold: 1.02`, DPR ≤ 1.5) | Kapalı (`Sprite` hale, DPR ≤ 1.0) |
| `sahne.js` son boyutu | ~27,5 KB (üst sınır 62 KB) | — |

---

## Tur 3

### 1. Parçacık doğuşu (bulunan nedenler ve çözüm)
- **Bulunan nedenler**:
  1. **İlk karede shader derleme gecikmesi (`derleBaslangic` zamanlaması)**: `derle()` içinde `derleBaslangic = performance.now()` ilk `sahneyiCiz()` çağrısından *önce* alınıyordu. `durum` ilk kez `'derleniyor'` olduğunda `EffectComposer` (`UnrealBloomPass` + `OutputPass`) ve parçacık `ShaderMaterial`'ı GPU'da ilk kez derlendiği için 100–250 ms blokaj oluşuyor, bir sonraki rAF karesinde `uGecen` daha ilk görünür karede `0.15–0.30 s` değerine sıçrıyordu.
  2. **Başlangıçta patlayan hız eğrisi (`1 - (1 - t)^4`)**: Eski parçacık vertex shader'ı dağılma için `ease-out` (`t=0` eğimi `4.0`) ve `zarf = sin(e * pi)` (`t=0` eğimi `12.6`) kullanıyordu. `uGecen` eşiği (`0.15 s`) birkaç milisaniye geçildiği anda parçacıklar adaya doğru (kod bloğunun sağına ve altına) %15–20 fırlıyor ve 45–65° dönerek harf biçimini anında kaybedip dağınık bir buluta dönüşüyordu.
  3. **Dünya uzayında sabit başlangıç**: Başlangıç konumları dünya koordinatlarına yazılıyordu; açılış anındaki olası kamera/yeniden boyutlandırma güncellemesi parçacıkları ekranda kaydırabiliyordu.
- **Yapılan değişiklikler**:
  - Parçacık başlangıç konumları kamera-yerel düzlem koordinatlarında `(ox, oy, -5.0)` tutulur ve vertex shader'da `uBaslangicMat` uniform'u ile dünya uzayına çevrilir. İlk `220 ms` (`TUTUNMA_SURESI = 0.22`) boyunca `uBaslangicMat` her karede `kamera.matrixWorld` ile senkronize tutulur; dağılma başladığında o anki `kamera.matrixWorld` dondurularak zıplama olmadan dünyaya bırakılır.
  - `derleBaslangic` ilk `sahneyiCiz()` sonrasında, ilk rAF karesinde (`derleBaslangic < 0`) başlatılır; böylece shader derleme süresi tutunma süresini yemez.
  - Dağılma eğrisi `easeInOutCubic` (`4t³` / `1 - (-2t+2)³/2`) yapıldı; `t=0` türevi sıfır olduğundan harfler önce yerinde çözülüp sonra adaya akar.
  - İlk aşamada nokta boyutu `1.9 * uDpr` (düşük kalitede `2.2 * uDpr`) CSS pikseline çekildi.
  - Hata ayıklama bayrağı eklendi: URL'de `?derle-dondur` varsa `uGecen = 0` sabit kalır, ada/su/gökyüzü açılmaz ve parçacıklar sonsuza dek `t = 0` harf konumunda durur.

### 2. Gökyüzü, ufuk ve ay görünürlüğü
- **Bulunan nedenler**: `fov = 42°` ile bölge kameralarının (`kamp`, `jam`, `odul`) pitch açısı `-19°` ile `-21.2°` arasında olduğu için ekranın üst kenarı ufkun altına/tam üstüne düşüyordu (0–3% gökyüzü). Hero'da ise `AY_YON` (`+28.8°` yükseklik) ekranın üst kenarının (`+9.9°`) çok üstünde kalıyor, yıldızlar da `7°` üstünden başladığı için görünmüyordu.
- **Yapılan değişiklikler**:
  - `kamera.fov = 45°` yapıldı; tüm kamera noktaları hafif alçaltılıp bakış hedefleri dengelenerek masaüstünde hero'da ufuk üstten `~%23.8` hizasına, bölgelerde `~%23–%24` hizasına alındı (ada sağ-alt kadrajı korundu). Telefonda (`375×812`) hero'da ufuk üstten `~%30`, bölgelerde `~%18` bandında görünür.
  - Işıklandırmayı ve gölgeleri bozmamak için `DirectionalLight` yönü `AY_ISIK_YON = normalize(-24, 22, -32)` aynen korundu; gökyüzü kubbesindeki görsel ay diski/halesi ve su yansıması için ufuk üstünde (`+7.5°` yükseklik) görünür `GOK_AY_YON = normalize(1.5, 4.2, -32)` eklendi.
  - Gökyüzü gradyanı (`clamp(d.y * 2.6, 0, 1)`) dar bantta okunacak biçimde hızlandırıldı; yıldız dağılımı `cosPhi = 0.035..0.815` aralığına çekildi ve ufuk sisi (`0.0095`) ile suyun gökyüzüne pürüzsüz erimesi sağlandı.

  **Yeni Kamera Değerleri (`fov = 45°`, `CatmullRomCurve3`)**:

  | Sıra | ID | Oran | Baz Kamera `(x, y, z)` | Yatay Hedef `(x, y, z)` | Odak `(x, y, z)` | Masaüstü Ufuk (üstten) |
  |---|---|---|---|---|---|---|
  | 1 | `basvuru` | `0.00` | `(-18.0, 13.4, 32.5)` | `(-5.7, 5.2, -3.2)` | `(0.0, 1.5, 0.0)` | ~%23.8 |
  | 2 | `kamp` | `0.33` | `(21.0, 7.8, 17.5)` | `(1.5, 3.0, 7.2)` | `(4.6, 1.8, 3.5)` | ~%23.7 |
  | 3 | `jam` | `0.66` | `(20.5, 9.2, -18.5)` | `(6.8, 4.2, -0.8)` | `(3.6, 3.0, -4.3)` | ~%23.0 |
  | 4 | `odul` | `1.00` | `(-19.5, 10.6, -17.8)` | `(-0.2, 5.8, -6.9)` | `(-3.4, 5.1, -3.4)` | ~%23.8 |

  Telefon (`aspect < 1`): Hero hedef Y ofseti `+9.5` (ufuk ~%30), bölge hedef Y ofseti `+3.2`.

### 3. Kıyı köpüğü ve yakın sudaki beyaz lekeler
- **Bulunan nedenler**: (a) Kıyı köpüğü `derinlik = 0.75` (~1.5–2 birim genişlik) ve `0.88` opaklıkla çok geniş/parlaktı; (b) su shader'ındaki ay yansıması (`specKeskin * 0.92 + specYumusak * 0.16`) kamera yakınında kısılmadığı için `1.02` bloom eşiğini aşıp ön planda ve bölge karelerinin alt-sol köşesinde beyaz bulut/lekelere dönüşüyordu.
- **Yapılan değişiklikler**:
  - Köpük yalnızca gerçek kıyı çizgisinde ince bir banda (`kiyi: 0.14..0.01`, `bant: 0.28..0.04` derinlik, ~0.3–0.5 birim genişlik) daraltıldı; en yüksek opaklık `0.52`, renk soluk ay mavisi (`lerp('#6d93b8', murekkep, 0.18)`) yapıldı.
  - Kamera yakın mesafesi (`vSisMesafe: 9..28`) için `yakin` sönümleme çarpanı eklendi; yakın suda Fresnel ve ay yansıması kısıldı (`spec` tavanı `0.44 + 0.08`, bloom eşiğinin altında).

### 4. Boyut
- Ölü kod (`renkTon`), tekrarlayan `InstancedMesh` matris blokları (`instKoy` yardımcısı), geçici geometri `dispose` tekrarları (`geometriBirlestir` içinde temizlik) ve uzun yorumlar/shader boşlukları sadeleştirildi.
- `sahne.js` son boyutu: **~54 KB** (1.454 satır; önceki 67,8 KB / 2.077 satır, üst sınır 62 KB'ın altında).

---

## ÖNERİLEN DERS

- İlk `composer.render()` çağrısı GPU'da shader derlediği için animasyon başlangıç zaman damgasını (`derleBaslangic`) ilk çizimden önce değil, ilk `requestAnimationFrame` karesinde yakalamak açılış tutunma fazının atlanmasını önler.
- Parçacık dağılma animasyonunda `ease-out` yerine `ease-in-out` (`t=0` türevi sıfır) kullanmak, harf biçiminden buluta geçişte ilk karelerdeki ani sıçramayı ve şekil bozulmasını ortadan kaldırır.
- Su shader'ında `UnrealBloomPass` eşiğine yakın specular terimleri yakın mesafede (`smoothstep`) kısılmazsa ön planda istenmeyen beyaz bloom lekeleri üretir.
