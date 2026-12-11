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

## Tur 4

### 1. Katmanlı sis sistemi (`THREE.ShaderChunk`)
- `sisChunklariniOzellestir()` bir bayrakla (`sisChunkYamalandi`) yalnızca ilk `sahneyiKur()` çağrısında `THREE.ShaderChunk.fog_pars_vertex`, `fog_vertex`, `fog_pars_fragment` ve `fog_fragment` parçalarını özelleştirir; orijinal `vFogDepth`, `fogColor`, `fogDensity`, `fogNear`, `fogFar` değişken adları ve hem `FOG_EXP2` hem doğrusal dallar korunur.
- `fog_vertex` içinde dünya konumu (`vSisDunyaPos`) `USE_INSTANCING` altında `instanceMatrix` ile çarpılarak (`worldpos_vertex` ile aynı mantık) hesaplanır; böylece instancing'li ağaçlar, kayalar ve çadırlar doğru yükseklik sisi alır.
- `fog_fragment` içinde yoğunluk = mesafe sisi × yükseklik çarpanı (`y = 0` su seviyesinde en yüksek, `y > ~3.2–5.5` üstünde hızla azalır) + su yüzeyi katman sisi + yalnızca `kalite === 'yuksek'` iken (`uSisGurultu > 0.5`) yavaş sürüklenen 2 oktavlı düşük frekanslı gürültü. `dusuk` kalitede gürültü kapalıdır.
- İleri saçılma: `sisRenk = mix(fogColor, uSisParilti, pow(max(dot(sisBakis, uSisAyYon), 0.0), 6.0) * 0.68)` ile aya bakan yönde parlar, ters yönde koyu ufuk renginde kalır.
- Tüm sis uniform'ları (`uSisAyYon`, `uSisParilti`, `uSisZaman`, `uSisGurultu`) tek `sisUniformlari` nesnesinde tutulur; `sisUniformBagla()` ada ve `kale.grup` malzemelerine `onBeforeCompile` ile bağlar, su `ShaderMaterial`'ı `fog: true` + `UniformsLib.fog` ile aynı sisi kullanır. Gökyüzü kubbesi, yıldızlar, parçacıklar, fener huzmesi, atmosfer noktaları ve düşük kalite hale sprite'ları `fog: false` ile sisten muaftır. `temaUygula()` `fog.color` ve `uSisParilti` değerlerini günceller.

### 2. Ters ışık (ay konumu ve rim kontrastı)
- **Yeni ay yönü**:
  - Görsel ay diski / gökyüzü saçılımı / sis ileri saçılımı / su parıltı yolu: `AY_YON = normalize(21.5, 3.6, -29.5)` (`(0.586, 0.098, -0.804)`, yükseklik `~5.6°`). Masaüstü hero (`1440×900`, `fov = 45°`) ekranında yaklaşık **`x ≈ %74,3`, `y ≈ %10,5`** (sağ üst gökyüzü, ufkun üstünde, sol üstteki başlık alanından tamamen uzak).
  - Ay `DirectionalLight` yönü: `AY_ISIK_YON = normalize(21.5, 13.5, -29.5)` (aynı yatay azimut, adanın sağ-arkasından `~20,3°` yükseklikle temiz gölge ve güçlü ters ışık).
- `ayIsigi` şiddeti `2.2`'ye yükseltildi, `ortamIsigi` şiddeti `0.88`'e çekilip alt tonu koyulaştırıldı (`#141d2e`); ada silüeti, kale ve fener kenarları ay ışığıyla parlar, sıcak bölge ışıkları öne çıkar.

### 3. Gerçekçi su shader'ı
- Tek `ShaderMaterial` (`fog: true`, ikinci render yok).
- Analitik gradyanlı (`suG`) çok oktavlı kayan gürültü normali: `yuksek`'te 4 oktav (büyük soluk + orta dalga + küçük dalgacık + ince kırışık; uzak mesafede yüksek frekans sönümlenir), `dusuk`'te 2 oktav.
- Gökyüzü kubbesi ile paylaşılan `GOK_GRADYAN_GLSL` (`gokRengi()`) fonksiyonundan `reflect(-V, N)` yansıması ve Schlick Fresnel (`F0 = 0.02`, yakın mesafe `yakin` sönümlemesi korunur).
- Beer-Lambert derinlik soğurması (`1 - exp(-der * 0.85)`): sığda yeşil-mavi (`#1e647a` harmanlı), derinde koyu lacivert (`#071428` harmanlı).
- İki terimli ay parıltı yolu: keskin kıvılcım (`pow(ndh, 320.0) * 1.35`, yalnız en parlak tepe kıvılcımları `1.02` bloom eşiğini geçer) + geniş yol (`pow(ndh, 28.0) * 0.22`), yakın mesafede beyazlamayı önlemek için `yakin` çarpanıyla kısıtlı.
- Tur 3 ince kıyı köpüğü ve fare dalga halkaları (`uHalkalar[8]`, yalnız `yuksek` + `mouse`) birebir korundu.

### 4. Kale modülü entegrasyonu (`./kale.js`)
- Eski dahili kutu kale kaldırıldı; `import { kaleOlustur } from './kale.js'` ile `kaleOlustur(THREE, { kalite, golge, tema })` çağrılır.
- `heightAt()` içindeki kale platosu 4.4×4.4 ayak izine uygun olarak genişletilip düzleştirildi (düz yarıçap ~2.2–2.4, dış etek 5.4); `kale.grup` `(-3.4, heightAt(-3.4, -3.4) - 0.08, -3.4)` konumuna oturtuldu.
- `kupaKonumu` ve `odakKonumu` `kale.grup.matrixWorld` ile dünya koordinatına dönüştürülerek `kupaIsik` (`PointLight`, şiddet `9.0`), düşük kalite hale sprite'ı, parçacık hedefleri (`hedefEkle`) ve 4. kamera odak noktası (`odakEgrisi`) türetildi.
- Her karede `kale.guncelle(zaman)`, tema değişiminde `kale.temaUygula(t)`, temizlikte `kale.yokEt()` çağrılır; `kale.grup` içindeki tüm malzemeler sis uniform'larına otomatik bağlanır.

### 5. Küçük düzeltmeler ve yeni kamera değerleri
- **Parçacık metni**: `metindenPikselOrnekle()` satırları `ctx.measureText()` ile kutu genişliğine göre (`white-space: pre-wrap` davranışıyla uyumlu) sarar, `satirYuk` değerini sarılmış satır sayısından hesaplar, üst diacritic kırpılmasını (`Ü`, `Ö`, `İ`) önlemek için dikey üst tampon (`padY`) ve `olcek >= 2` (2048 px sınırında 3'e kadar) kullanır, eşik üstü piksellerden deterministik Fisher-Yates ile rastgele ve eşit dağılımlı seçim yapar.
- **Telefon bölge kadrajı (`aspect < 1`)**: `kameraKonumla()` içinde bölge hedef Y ofseti `+3.2`'den **`-5.0`** değerine çekildi (hero `+9.5` korundu); böylece `0.33`, `0.66`, `1.00` bölgelerinde ilgili yapı alt ~%45 metin panelinin üstünde, ekranın üst-orta bandında (`y ≈ %26–%44`) konumlanır.
- **Hero ay parlaması**: `AY_YON` sağ üste (`x ≈ %74,3, y ≈ %10,5`) taşındığı için sol üstteki başlık arkası temiz ve yüksek kontrastlıdır.
- **Kamera değerleri (`fov = 45°`, `CatmullRomCurve3`)**:
  - Masaüstü baz kamera ve yatay hedefleri Tur 3 ile aynı; `odakEgrisi[3]` dinamik olarak `kale.odakKonumu` dünya konumundan (`~(-3.4, 5.9, -3.4)`) türetilir.
  - Telefon (`aspect < 1`): Hero hedef Y ofseti `+9.5`, bölge hedef Y ofseti `-5.0` (`yumusakAdim(0, 0.3, t)` geçişi).
- **`sahne.js` son boyutu**: **~60 KB** (1.610 satır; üst sınır 66 KB'ın altında).

---

## Tur 5

### 1. Kalite `'dusuk'` soluk/beyazlamış görüntü ve `#include` kalıbı
- **Bulunan nedenler**:
  1. **`#include` satırı arkasında aynı satırda `}`**: `gokyuzuKur` (eski satır 336), `suKur` (eski satır 1005) ve `parcacikSistemiKur` (eski satır 1160) fragment shader'larının `kalite === 'dusuk'` dalında `${dusukCikis}}` / `#include <colorspace_fragment>}` biçiminde satır sonu olmadan kapatma ayracı geliyordu.
  2. **`composer`/`OutputPass` yokluğu ve renk/sis sırası ayrışması**: `kalite === 'yuksek'` iken `EffectComposer` (`RenderPass` → `UnrealBloomPass` → `OutputPass`) tüm sahneyi linear `HalfFloatType` hedefe çizip `fog_fragment`'ı tüm malzemelerde linear uzayda uygular, ardından `OutputPass` tek seferde `AgXToneMapping` (`exposure: 1.18`) + `sRGBTransferOETF` uygular. `kalite === 'dusuk'` iken `composer` kapatılıp doğrudan `renderer.render()` ile `SRGBColorSpace` tuvale çiziliyor, `ShaderMaterial`'lara (`kubbeMat`, `su.mat`, `parcaciklar`) elle `#include <tonemapping_fragment>` + `#include <colorspace_fragment>` ekleniyordu; bu yol hem standart malzemelerin (`tonemapping` → `colorspace` → `fog`) hem su shader'ının (`fog` → `tonemapping` → `colorspace`) renk uzayı / sis sırasını ve `OutputPass` çıktısını bozarak su, gökyüzü ve ufukta soluk açık gri-mavi görüntüye yol açıyordu.
- **Yapılan değişiklikler**:
  - `gokyuzuKur`, `suKur` ve `parcacikSistemiKur` içindeki `dusukCikis` (`#include <tonemapping_fragment>` / `#include <colorspace_fragment>`) dalları tamamen kaldırıldı; kalan tüm `#include <fog_*>` satırlarının ardından satır sonu olduğu doğrulandı.
  - `EffectComposer` her iki kalitede de `RenderPass` + `OutputPass` ile kurulur; `UnrealBloomPass` yalnızca `kalite === 'yuksek'` iken oluşturulup eklenir (`boyutGuncelle()` ve `yokEt()` içinde `bloomPass` null kontrollü). `dusuk`'te bloom, gölge, sis gürültüsü, su 3.–4. oktav detayı, fare dalgaları ve antialias kapalı, DPR ≤ 1 kalır; renk/tonlama/sis boru hattı `yuksek` ile birebir özdeştir. `yuksek` moda dokunulmadı.

### 2. Telefon (`aspect < 1`) ay konumu
- **Bulunan neden**: Telefonda (`375×812`, `aspect ≈ 0.462`, yatay FOV `~21.7°`) masaüstü `AY_YON` (`normalize(21.5, 3.6, -29.5)`) ekranın `x ≈ %83.6, y ≈ %17.6` noktasına düşüyordu; geniş ay halesi (`pow(ay, 7.0)`) ve sis ileri saçılımı üst `%15–%40` başlık bandının arkasını parlatıyordu.
- **Yeni telefon ay konumu**: `TELEFON_AY_YON = normalize(33.0, 2.2, -16.5)` (`(0.893, 0.060, -0.446)`, yükseklik `~+3.4°`). `boyutGuncelle()` içinde `dikeyKarisim = 1 - aralik(aspect, 0.72, 1.0)` ile `aktifAyYon = normalize(lerp(AY_YON, TELEFON_AY_YON, dikeyKarisim))` hesaplanıp `gokyuzu.ayYonAyarla()`, `su.ayYonAyarla()` ve `sisUniformlari.uSisAyYon`'a aktarılır.
  - Telefonda (`375×812`) ay diski kadrajın sağ dışında (`ndcX ≈ +3.68`) ve ufkun hemen üstünde kalır; başlık bandı arkasında ay diski/hale parlaması oluşmaz, sağ kenardan yalnızca hafif ortam ışıması gelir.
  - Masaüstünde (`aspect >= 1`, `dikeyKarisim = 0`) `AY_YON` (`x ≈ %74.3, y ≈ %10.5`) ve `AY_ISIK_YON` birebir korunur.

### 3. Boyut
- **`sahne.js` son boyutu**: **~60,2 KB** (1.615 satır; önceki 1.611 satır, +4 satır; üst sınır 66 KB'ın altında).

---

## ÖNERİLEN DERS

- İki kalite modu arasında renk/sis/tonlama tutarlılığı için `dusuk` modda `ShaderMaterial`'lara elle `tonemapping_fragment`/`colorspace_fragment` yamamak yerine, `UnrealBloomPass` olmadan hafif `RenderPass` + `OutputPass` kullanmak tüm malzemeleri aynı linear→tone-map→sRGB hattında tutar.
- GLSL şablon dizgilerinde `#include <...>` satırından sonra asla aynı satırda `}` veya başka kod bırakılmamalıdır; chunk `#endif` ile bittiğinde GLSL derleme hatası verir.
- Dar dikey FOV'lu telefon kadrajında (`aspect < 1`) gökyüzü ay yönü ve hale/sis ileri saçılımı yatay ekrandaki açıyla aynı bırakılırsa başlık arkasında parlama yapar; `aspect` tabanlı ayrı ay yönü ile gökyüzü, su ve sis senkronize kaydırılmalıdır.

---

## Tur 6

### 1. Yeni ada ölçeği, bölge merkezleri ve kamera yolları
- **Arazi ölçeği**: `HARITA_BOYUT = 52.0` (`~1.53×`), taban kıyı yarıçapı `14.2` (`~1.5×`), su altı etek genişliği `6.2` (`-3.2` derinliğe), yükseklikler `~1.25×` (`yukseklikDokusu` aralığı `[-3.5, +8.5]`, `80×80` / `48×48` arazi ızgarası).
- **Bölge merkezleri ve ayak izleri**:
  - **Kale (`odul`)**: `(-5.4, -5.2)`, düz plato yarıçapı `2.8` (dış etek `7.6`), yükseklik `5.25`.
  - **Volkan (`jam`)**: `(5.6, -6.2)`, koni yarıçapı `7.2`, krater yarıçapı `1.65`; `volkanDudakY` ve gerçek yamaç eğimi (`volkanEgim`) `heightAt` üzerinden 12 noktadan ölçülüp `volkanOlustur`'a aktarılır (lav kanalları yamaca oturur).
  - **Kamp (`kamp`)**: `(7.0, 5.2)`, düz alan yarıçapı `2.8` (dış geçiş `5.0`), yükseklik `1.75`.
  - **Fener (`basvuru`)**: `(-9.6, 5.8)`, denize çıkıntılı kayalık burun (`kiyiR + 1.7`), üst plato `~2.15`.
  - **Liman (`basvuru`)**: Koy merkezi `(-6.4, 10.6)`, kıyı çizgisi `heightAt <= 0.05` ile radyal taranır; `liman.grup` `y = 0` su seviyesinde, `-z` karaya / `+z` denize bakacak şekilde `rotation.y = atan2(koyDx, koyDz)` ile yerleştirilir.
- **Kamera yolları (`fov = 45°`, `CatmullRomCurve3`)**:
  - Hero (`0.00`): poz `(-26.5, 18.2, 48.0)` → hedef `(-8.4, 6.5, -4.7)`, odak `(0, 2.0, 0)`.
  - Kamp (`0.33`): poz `(27.5, 10.2, 23.0)` → hedef `(2.8, 3.8, 10.2)`, odak `kampOdakDunya`.
  - Volkan (`0.66`): poz `(28.5, 12.6, -25.5)` → hedef `(9.8, 5.8, -1.5)`, odak `volkanOdakDunya`.
  - Kale (`1.00`): poz `(-26.5, 13.8, -24.0)` → hedef `(-0.8, 7.6, -9.8)`, odak `kaleOdakDunya`.
  - Telefon (`aspect < 1`): hedef Y ofseti hero `+13.5`, bölge `-6.5`; `TELEFON_AY_YON` ve `AY_YON` geçişi korundu. Sis taban yoğunluğu yeni kamera mesafesine göre `0.0085` olarak dengelendi.

### 2. Modül yerleşimleri ve doğa dağılımı
- Eski primitif fener, iskele, çadırlar, kamp ateşi, ağaçlar, kayalar, krater lavı ve duman kodu silindi; `kale.js`, `fener.js`, `liman.js`, `kamp.js`, `volkan.js`, `doga.js`, `gemi.js` ve `kuslar.js` bağlandı.
- **`dogaOlustur` (`dogaNoktalariUret`)**: Tohumlu LCG ile `yuksek`'te `105` ağaç (`%48 cam`, `%40 koknar`, `%12 yaprakli`), `50 cali`, `36 kaya`, `24 cakil` (`dusuk`'te yarısı: `52` ağaç, `25 cali`, `18 kaya`, `12 cakil`). Kumsalda (`y < 0.72`) ağaç yok (yalnız `cakil`/`kaya`), dik yamaçta `kaya`, yapı ayak izleri ve bölge kamera ön planları boş bırakıldı.
- **`gemiOlustur`**: 8 noktalı kapalı spline rota (`r ≈ 24–26`, ada kıyısından `≥ 8` birim açıkta, ~`1.7×` ada yarıçapı) ve `suYuksekligi(x, z, t)` fonksiyonu verildi.
- **`kuslarOlustur`**: Merkez `(12.0, 10.5, -9.0)` (adanın arka-sağ üstü, hero'da ayın önünden geçebilir), `yaricap: 14`, `y: 6–14`. `kuslar.js`'te yalnız kuş vertex renk sabiti koyu gece mavi-grisine (`[.022,.032,.052]` gövde, `[.032,.046,.072]` iç kanat, `[.045,.062,.092]` kanat ucu) çekildi.
- **Gölge**: Yalnız `ayIsigi` (`1024×1024`, `left/right/top/bottom: ±24`, `far: 120`, yalnız `yuksek`). `castShadow` yalnızca büyük yapılarda (arazi, `kale`, `fener`, `kamp`, `doga` ağaçları) açık; `liman`, `volkan`, `cali`/`kaya`/`cakil`, `gemi` ve `kuslar` için kapalı.
- **Sis uyumluluğu**: `THREE.ShaderChunk.fog_vertex` içinde `vSisDunyaPos`, `transformed` gerektirmeden doğrudan `mvPosition` ve `viewMatrix` ile hesaplanır; böylece `volkan.js` (`lav`, `duman`) ve `fener.js` (`huzme`) `ShaderMaterial`'ları ile tüm `InstancedMesh` modülleri hatasız derlenir.

### 3. Işık seçimi ve sınırı
- Öncelik sırasıyla en fazla **`yuksek: 6`**, **`dusuk: 3`** `PointLight` kurulur (tümünde `castShadow = false`, `decay: 2`):
  1. Kamp ateşi (`kamp.isiklar[0]`, her karede `isiklar[0].guc` okunur)
  2. Volkan lavı (`volkan.isiklar[0]`, her karede `isiklar[0].guc` okunur)
  3. Fener lambası (`fener.isiklar[0]`)
  4. Kale kupası (`kale.kupaKonumu`, yalnız `yuksek`; `dusuk`'te emissive + hale sprite)
  5. Gemi feneri (`gemi.isiklar[0]`, her karede dünya konumu takip edilir, yalnız `yuksek`)
  6. İskele feneri (`liman.isiklar[0]`, yalnız `yuksek`)

### 4. Su: Gerstner, tepe köpüğü, anizotropik ay parıltı yolu, gemi izi
- **Tek kaynak `GERSTNER_DALGALAR`** (`yuksek`: 6 dalga, `dusuk`: ilk 3 dalga; normalize yön, `k = 2π/λ`, `c = sqrt(9.8/k) * hiz`, kıyı sönümü `smoothstep(0, 2.2, der)`):
  - `(0.82, 0.57)`, `λ = 15.0`, `Q = 0.075`, `hiz = 0.85`
  - `(-0.45, 0.89)`, `λ = 10.2`, `Q = 0.068`, `hiz = 0.92`
  - `(0.34, -0.94)`, `λ = 6.8`, `Q = 0.058`, `hiz = 0.98`
  - `(-0.88, -0.47)`, `λ = 4.6`, `Q = 0.048`, `hiz = 1.05`
  - `(0.95, -0.31)`, `λ = 3.2`, `Q = 0.038`, `hiz = 1.10`
  - `(-0.22, 0.97)`, `λ = 2.3`, `Q = 0.030`, `hiz = 1.15`
- Aynı diziden hem `uDalgalar`/`uDalgaHiz` uniform'ları hem geminin kullandığı JS `suYuksekligi(x, z, t)` üretilir.
- **Radyal su geometrisi**: `r = 280 * (0.12*t + 0.88*t^3.2)`, `yuksek: 96×76` (~14.6k üçgen), `dusuk: 56×40` (~4.5k üçgen); kıyıda ~0.9 birim vertex aralığı, ufukta `280` yarıçap.
- **Analitik normal + mikro detay**: Gerstner `cross(binV, tanV)` üzerine çok oktavlı `suG` gradyanı eklenir; uzaklıkta `uzakSonum` (`70..220`) ve `detay` (`34..145`) ile ufuk pırıltısı sönümlenir.
- **Tepe köpüğü + anizotropik ay yolu + gemi izi**: `vTepeKopuk` + eğim gürültüyle kırılarak ince tepe köpüğü oluşturur; `ax = 0.045, ay = 0.24` anizotropik speküler (`≤ 1.85`, en parlak kıvılcımlar `1.02` bloom eşiğini geçer) + geniş yol; `uGemiKonum`/`uGemiYon` ile geminin arkasında `tan(19°) ≈ 0.344` açılı V biçimli Kelvin izi (`~6.8` birim boyunca sönerek).

### 5. Draw call tahmini ve boyut
- **Draw call tahmini (hazır sahne)**:
  - `yuksek`: ~`45` ana geçiş (`2` gökyüzü + `1` arazi + `1` su + `1` atmosfer + `7` kale + `6` fener + `5` liman + `7` kamp + `4` volkan + `9` doğa + `1` gemi + `1` kuşlar; gerçek gemiyle ~`52`) + ~`20` gölge geçişi ≈ **`~65–72`** (bütçe `≤ 110`).
  - `dusuk`: ~`48` (`3` hale sprite dâhil, gölge ve bloom kapalı; bütçe `≤ 70`).
- **`sahne.js` boyutu**: ~**61 KB** (~1.660 satır; üst sınır `66 KB` altında).

### ÖNERİLEN DERS (Tur 6)
- Özelleştirilmiş `THREE.ShaderChunk.fog_vertex` içinde `transformed` yerine `mvPosition` ve `viewMatrix` kullanmak, `transformed` tanımlamayan özel `ShaderMaterial`'larda (`volkan.js`, `fener.js`) GLSL derleme hatasını önler.
- Özel prosedürel radyal yüzey geometrisi yazarken üçgen sarım yönü (`(b-a)×(c-a) = +Y`) mutlaka kontrol edilmelidir; ters sarım su düzlemini backface culling ile tamamen görünmez yapar.
- `volkanOlustur` gibi araziye oturan modüller için krater dudağı yüksekliği ve yamaç eğimini sabit sayı yerine `heightAt`'ten örnekleme yaparak hesaplamak, arazi ölçeği değiştiğinde de lav kanallarının yamaca tam oturmasını sağlar.

---

## Tur 7

### 1. Yeni doğa sayıları ve ölçek aralığı
- `doga.js` geometrilerinin ham yüksekliği `cam ≈ 6.85`, `koknar ≈ 7.02`, `yaprakli ≈ 5.72` birim olduğundan Tur 6'daki `0.76–1.24` ölçeği ağaçları kale ana kulesinden (`2.70` donjon / `3.22` kupa) 2× uzun yapıyordu.
- **Sayılar** (tohumlu LCG `918273` korundu):
  - Ağaç: `yuksek: 60`, `dusuk: 30` (~%43 azaltma; `%48 cam`, `%40 koknar`, `%12 yaprakli`).
  - Çalı: `yuksek: 62`, `dusuk: 31` (zemini doldurmak için hafif artırıldı).
  - Kaya: `yuksek: 44`, `dusuk: 22` (hafif artırıldı).
  - Çakıl: `yuksek: 26`, `dusuk: 13`.
- **Ölçek aralığı** (ağaç yüksekliği kale ana kulesinin ~%42–55'i):
  - `cam`: `0.17–0.24` (gerçek boy ~`1.16–1.64` birim)
  - `koknar`: `0.165–0.235` (gerçek boy ~`1.16–1.65` birim)
  - `yaprakli`: `0.20–0.27` (gerçek boy ~`1.14–1.54` birim)
  - `cali`: `0.44–0.72` · `kaya`: `0.45–0.85` · `cakil`: `0.65–1.15`

### 2. Boşluk kuralları ve küme yerleşimi
- **Yapı ayak izi + 1.8 birim ağaçsız kuşak**: Kale `2.8 + 1.8 = 4.6`, Volkan `3.2 + 1.8 = 5.0`, Kamp `2.6 + 1.8 = 4.4`, Fener `1.8 + 1.8 = 3.6`, Liman `2.2 + 1.8 = 4.0`. Ayrıca `y > 4.15` sınırı kale platosunda (`y ≈ 5.25`) ağaç oluşmasını tamamen engeller.
- **Görüş koridorları (`koridorAcik`)**: Kamera pozisyonları `KAMERA_POZ` tek kaynağından alınır. Hero→Kale (`yarı genişlik 2.5`, uzunluk `11.0` — kalenin önündeki 8+ birimlik şerit), Hero→Fener (`2.5`), Hero→Liman (`2.5`), Kamp kamerası→Kamp (`2.5`), Volkan kamerası→Volkan (`2.5`) ve Kale kamerası→Kale (`2.6`) doğrularında odağın önünde kalan hiçbir noktaya ağaç yerleştirilmez.
- **Çalı/kaya ön cephe kuralı (`onCepheAcik`)**: Çalı ve kayalar yapı ayak izi dışında serbesttir, ancak her yapının kamera bakışındaki ön cephe şeridinde (`yarı genişlik 1.6–2.0`, uzunluk `4.2–5.5`) yer almaz.
- **Kümeleme**: Ağaçların `%78`'i iç ada ve bölgeler arası kuşaklardaki 5 doğal kümede (`(1.2, 0.8)`, `(0.2, -9.2)`, `(10.6, -0.8)`, `(1.4, 8.6)`, `(-10.4, 0.4)`, `minD = 0.75`), kalan `%22`'si seyrek tekil ağaç (`minD = 1.45`) olarak dağıtılır.

### 3. Yeni kamera değerleri (`KAMERA_POZ` / `KAMERA_HEDEF`, `fov = 45°`)
- **Hero / Liman (`0.00`, `basvuru`)**: poz `(-26.0, 21.2, 46.5)` → hedef `(-8.2, 8.6, -4.5)` (hafif yükseltildi; kale, fener ve iskele ilk bakışta net seçilir, ufuk üstten `~%22`, ay sağ üstte).
- **Kamp (`0.33`, `kamp`)**: poz `(27.5, 10.2, 23.0)` → hedef `(2.8, 3.8, 10.2)` (korundu).
- **Volkan (`0.66`, `jam`)**: poz `(28.5, 12.6, -25.5)` → hedef `(9.8, 5.8, -1.5)` (korundu).
- **Kale (`1.00`, `odul`)**: poz `(-31.5, 16.5, -28.5)` → hedef `(-0.2, 8.2, -10.8)` (3/4 açıdan geri çekildi; kale ekranın sağ yarısında `x ≈ %60–71, y ≈ %50–61`, kupa ve bayrak net görünür).
- **Telefon (`aspect < 1`)**: Kamera `poz - odak` doğrusu boyunca ölçeklendiği için aynı görüş koridorları telefonda da tam geçerlidir; hero ve kale kadrajlarında yapılar kesilmeden ve alt metin panelinin üstünde net görünür.

### 4. Boyut
- **`sahne.js` boyutu**: ~**63 KB** (`1.711` satır; `66 KB` üst sınırının altında).

### ÖNERİLEN DERS (Tur 7)
- Harici prosedürel doğa modüllerinde (`doga.js`) ham geometri birimi (ör. 7 m çam) ile yapı modüllerinin (`kale.js`, donjon ~2.7 m) ölçeği farklı olabilir; yerleşim ölçeği her zaman ana kahraman yapının gerçek yüksekliğine göre kalibre edilmelidir.
- Bölge kamera pozisyonlarını (`KAMERA_POZ`) hem kamera eğrisi hem de ağaç yerleştirme görüş koridoru filtresi için tek sabitten beslemek, kamera değiştiğinde görüş koridorunun kendiliğinden güncel kalmasını sağlar.

---

## Tur 8

### 1. v2 API ve Olay Akışı
- `sahneyiKur(canvas, ayarlar)` artık `ayarlar.bulunanBuglar` dizisini okur ve dönen nesneye `olayDinle(ad, fn)` (abonelik kaldıran fonksiyon döner), `dumenAc()`, `dumenKapat()`, `dumenGirdisi({ ileri, donus })` ve `havaiFisek()` yöntemlerini ekler.
- **Raycast ve arayüz koruması**:
  - `arayuzUstundeMi(e)`: açık `dialog[open]` varken veya `e.target` `canvas`/`body`/`html` dışındaki herhangi bir arayüz/metin/panel öğesiyse (`a, button, input, select, textarea, label, dialog, [role="dialog"], nav, header, aside, footer, .ust-cubuk, .menu-sarici, .ana-menu, .gorev-gunlugu, .bolge-panel, .duraklar, .oyun-hud, .dumen-katmani, .rozet-dialog, .basarim-bildirim, .panel, [data-arayuz]`) olay yok sayılır.
  - `pointermove` (yalnız `pointerType === 'mouse'`, dümen kapalıyken, ~15 Hz / `66 ms` sınırı): bölge yapı mesh'leri (`basvuru`: fener+liman, `kamp`: kamp, `jam`: volkan, `odul`: kale; additive/saydam huzme hariç) raycast edilir; değişimde `'bolge-ustunde'` `{ id | null }` yayılır ve ilgili bölge ışığı (ve düşük kalitede hale sprite'ı) yumuşak geçişle `%35` artırılır.
  - `click` (dokunmatik dahil, dümen kapalıyken, yalnız boş sahne alanında): önce bug raycast'i (`buglar.tiklanabilirler` `InstancedMesh` + `instanceId` ve ardından `r = 0.85` görünmez çarpışma küresi) denenir; yakalamada `'bug-yakalandi'` `{ id, kalan, toplam }`, son bug'da `havaiFisek()` + `'tum-buglar'` `{}` yayılır. Bug yoksa bölge raycast'i `'bolge-tikla'` `{ id }` yayar.

### 2. Bug Konumları (7 adet, `buglar.js`)
`buglar.js` içinde yalnız renk, emissive (`color: '#46f0bc'`, `emissive: '#58ffca'`, `emissiveIntensity: 3.4`) ve ölçek (`BUG_OLCEK = 3.0`) sabitleri gece sahnesinde hem bloom'lu (`yuksek`) hem bloom'suz (`dusuk`) modda seçilebilir olacak şekilde ayarlandı; grup katmanlı sise (`sisUniformBagla`) bağlandı.

| ID | Yer | Dünya Konumu `(x, y, z)` | Göründüğü Kamera |
|---|---|---|---|
| `fener` | Fener dibi | `(-10.5, heightAt, 6.8)` | Hero (`basvuru`) |
| `iskele` | İskele ucu | `liman.grup` yerel `(-0.2, 0.35, 1.85)` dünya dönüşümü | Hero (`basvuru`) |
| `kamp` | Kamp çadırı yanı | `(8.9, heightAt, 6.4)` | Kamp (`kamp`) |
| `krater` | Volkan krater kenarı | `(7.2, heightAt, -7.55)` | Volkan (`jam`) |
| `kale` | Kale surları yanı | `(-7.4, heightAt, -6.8)` | Kale (`odul`) |
| `sahil` | Güney sahili kaya dibi | `(1.8, max(0.22, heightAt), 12.2)` | Hero / Kamp geçişi |
| `orman` | Doğu orman kümesi kenarı | `(9.8, heightAt, 0.8)` | Kamp / Volkan geçişi |

### 3. Dümen Modu ve Şamandıra Yarışı (`yaris.js` + `gemi.js`)
- `gemiOlustur`: `karaMi: (x, z) => heightAt(x, z) > -0.15` (sığ su dahil) ve `sinirYaricap: 30` (~ada yarıçapı + 14) eklendi. Gemi izi (`su.gemiIziGuncelle(ada.gemi.iz)`) elle modda da kesintisiz çalışır.
- **6 yarış kapısı** (`YARIS_KAPI_R = 21.5`, kıyıdan ~5.5–7.3 birim açıkta, saat yönünde, geçiş yönü `yon = -aci` rotaya teğet):
  1. `aci = 2.05 rad` → `(-9.9, 0, 19.1)` (liman açıkları)
  2. `aci = 3.10 rad` → `(-21.5, 0, 0.9)` (batı)
  3. `aci = 4.15 rad` → `(-11.5, 0, -18.2)` (kale açıkları)
  4. `aci = 5.20 rad` → `(10.1, 0, -19.0)` (volkan açıkları)
  5. `aci = 0.00 rad` → `(21.5, 0, 0.0)` (doğu)
  6. `aci = 1.02 rad` → `(11.2, 0, 18.3)` (kamp açıkları)
- `dumenAc()`: kaydırma kamerasını askıya alır, `gemi.elleKontrol(true)`, `yaris.sifirla()` + `yaris.goster(true)`, fare su dalgaları ve bölge vurgusunu kapatır, `'dumen'` `{ acik: true }` yayar. Masaüstünde `gemi.takipKamerasi(kamera, dt)`, telefonda (`aspect < 1`) daha geri ve yüksek (`geri: 9..14`, `yukari: 4.5..6.9`) takip kamerası kullanılır. Yarış bitişinde `havaiFisek()` tetiklenir.
- `dumenKapat()`: `gemi.elleKontrol(false)`, `yaris.goster(false)`, yarım kalan yarışta `'yaris'` `{ durum: 'iptal', ... }`, kamera `1.2 sn` smoothstep ile kaydırma kamerasına döner, `'dumen'` `{ acik: false }`.

### 4. Havai Fişek ve Işık Bütçesi
- `havaiFisek()`: `fisek.patlat(kupaDunya + (0, 3, 0), 6)`.
- **Işık bütçesi**:
  - `yuksek` (üst sınır `6` `PointLight`): `5` sabit ışık (`kamp`, `volkan`, `fener`, `kupa`, `gemi`) + `1` `fisekIsik` = **6** (fişek yokken `intensity = 0`, shader yeniden derlemesi yok; en zayıf dekoratif `liman` ışığı fişek bütçesi için çıkarıldı).
  - `dusuk` (üst sınır `3` `PointLight`): `3` sabit ışık (`kamp`, `volkan`, `fener`); `fisekIsik` varsayılan `visible = false`, yalnız fişek parlaması aktifken (`guc > 0.01`) açılır ve aynı anda `fener` ışığı gizlenerek eşzamanlı aktif sayı `≤ 3` tutulur.

### 5. Boyut ve Bilinen Sınırlar
- **`sahne.js` boyutu**: ~**74 KB** (`2.037` satır; `80 KB` üst sınırının altında).
- **Bilinen sınırlar**: Kabuk aracı kısıtı nedeniyle canlı tarayıcı/WebGL testi yapılmadı; tüm sözleşme v2 akışları, shader uyumu, raycast filtreleri ve `yokEt()` temizliği statik inceleme ile doğrulandı.

### ÖNERİLEN DERS (Tur 8)
- `MeshBasicMaterial({ visible: false })` kullanılan görünmez çarpışma küreleri draw call eklemeden `Raycaster` ile isabet verir; uzak kameralardaki küçük `InstancedMesh` hedeflerinin tıklanabilirliğini geometriyi bozmadan güvenli biçimde artırır.
- Dinamik efekt ışığı (`PointLight`) eklerken `yuksek` kalitede en zayıf dekoratif ışığı bütçeden düşüp efekt ışığını `intensity: 0` ile sabit tutmak, `visible` değişiminden kaynaklanan olası shader yeniden derleme takılmalarını önler.
- Üst katmanın `#ana-icerik` kapsayıcısı `pointer-events: none` olsa bile içindeki aktif kartlar/düğmeler ve açık `dialog[open]` üstünden gelen tıklamalar `window` dinleyicisinde açıkça elenmelidir.

---

## Tur 9

### 1. v3 Oyun Modu, API ve Tek Kamera Durum Makinesi
- `sahneyiKur(canvas, ayarlar)` artık `ayarlar.mod` (`'oyun' | 'sade'`, varsayılan `'sade'`), `ayarlar.derlenenler` ve `ayarlar.toplananSiseler` alanlarını okur; dönen nesneye `modDegistir(mod)`, `karayaCik(id)`, `denizeDon()`, `bolgeDerle(id)` ve `hedefSec(id)` yöntemlerini ekler.
- **Tek kamera durum makinesi** (`kameraDurum`: `'sade-kaydirma' | 'dumen' | 'oyun-deniz' | 'oyun-kara' | 'gecis'`):
  - `sade-kaydirma`: v1/v2 kaydırma eğrisi (`CatmullRomCurve3`) + fare paralaksı + nefes.
  - `dumen`: v2 dümen takip kamerası (oyun modunda `dumenAc`/`dumenKapat` no-op).
  - `oyun-deniz`: v3 sürekli elle kontrollü gemi takip kamerası (`gemi.takipKamerasi`, telefonda daha geri/yüksek). İlk oyun girişinde gemi `GEMI_OYUN_ROTA` ile Liman açıklarında `(-15.2, 0, 25.4)` (~29.6 birim açıkta), adaya dönük başlatılır (`sinirYaricap: 36`).
  - `oyun-kara`: karaya çıkılmış bölgenin yakın plan kamerası (hafif nefes).
  - `gecis`: smoothstep pozisyon + `slerp` yönelim geçişi (sade ↔ oyun `1.2 sn`, karaya iniş `1.5 sn`, denize dönüş `1.2 sn`; `prefers-reduced-motion: reduce` açıkken `0 sn` anlık).
- **Pusula & olaylar**: Oyun modunda ~10 Hz `'pusula'` `{ hedef, aci, mesafe }` (`aci` radyan, + sağ), iskele `≤ 6` birimde `'iskele-yakin'` `{ id | null }`, `'kara'` `{ id, durum: 'iniyor'|'indi'|'donuyor'|'denizde' }`, şişede `'sise'` `{ id, kalan, toplam }`, derlemede `'derlendi'` `{ id, toplam }` ve 4'te `havaiFisek()` + `'ada-derlendi'` `{}`.
- **Oyun modu etkileşimleri**: Bug'lar ve bölge yapıları tıklanabilir kalır (oyun modunda yapıya tıklamak `'bolge-tikla'` yerine `hedefSec(id)` yapar); şamandıra yarışı her zaman görünür ve ilk kapıdan geçince başlar; fare su dalgaları kapalıdır.

### 2. İskeleler, Hedef Işık Sütunu ve Şişe Konumları
- **4 İskele** (`basvuru`: mevcut `liman.grup` iskelesi; `kamp`, `jam`, `odul`: 2 `InstancedMesh` [tahta/kiriş + kazık/baba = **2 draw call toplam**], liman ahşap tonları `#837562` / `#6e6657` / `#756650`, kıyıdan denize uzanır). Her yanaşma noktası `suIciNoktaBul(..., -0.3)` ile `heightAt < -0.3` garantili su içindedir.
- **Hedef ışık sütunu**: Tek additive `CylinderGeometry(0.18, 0.42, 6.2)` + nabızlı `ShaderMaterial` (oyun modunda seçili hedef iskelenin üstünde görünür).
- **6 Mesaj şişesi (`siseler.js`)**: `suIciNoktaBul(..., -0.6)` ile kıyıdan 4–12 birim açıkta, iskele rotalarının yakınında dağıtıldı (`sise-1..sise-6`):
  - `sise-1`: `(-1.5, 0, 20.5)` (Liman → Kamp güney)
  - `sise-2`: `(11.8, 0, 17.6)` (Liman → Kamp güneydoğu)
  - `sise-3`: `(20.8, 0, 2.4)` (Kamp → Volkan doğu)
  - `sise-4`: `(14.8, 0, -16.2)` (Volkan kuzeydoğu)
  - `sise-5`: `(-1.6, 0, -21.2)` (Volkan → Kale kuzey)
  - `sise-6`: `(-19.8, 0, -3.2)` (Kale → Liman batı)
  - Sade modda `siseler.grup.visible = false`.

### 3. Karakter Konumları ve Karaya Çıkma Kameraları (`karakterler.js`)
- 5 karakter `heightAt(x, z)` ile zemine oturtuldu; `dogaNoktalariUret()` içinde her karakter çevresinde ağaçsız/çalısız koruma alanı (`1.05 + pay * 0.55`) bırakıldı (tohumlu LCG `918273` korundu):
  - `bekci`: `(-8.65, heightAt, 7.15)` (fener dibi, `rotY: 0.55`)
  - `defterdar` (`basvuru`): `liman.grup` yerel `(-1.35, 0, -2.05)` → karada `heightAt >= 0.22` noktası (liman kulübesi/iskele başı)
  - `mentor` (`kamp`): `(6.05, heightAt, 6.75)` (kamp ateşi yanı, `rotY: 0.75`)
  - `gozcu` (`jam`): `(7.95, heightAt, -8.45)` (krater kenarı yolu, `rotY: 2.35`)
  - `kahya` (`odul`): `(-5.55, heightAt, -3.05)` (kale kapısı önü, `rotY: 0.05`)
- **Karaya çıkma yakın plan kameraları** (`karaKamerasiHesapla`, karakter + bölge yapısı kadrajda):
  - `basvuru`: karakterden liman dış ekseninde `(+dx*3.8 + dz*1.45, +1.85, +dz*3.8 - dx*1.45)` ofset, hedef `lerp(kp+(0,1.05,0), fenerOdak, 0.22)`.
  - `kamp`: `kp + (1.25, 1.85, 4.35)`, hedef `lerp(kp+(0,1.05,0), kampOdak, 0.28)`.
  - `jam`: `kp + (3.20, 2.05, -3.10)`, hedef `lerp(kp+(0,1.05,0), volkanOdak, 0.28)`.
  - `odul`: `kp + (-1.15, 1.85, 4.35)`, hedef `lerp(kp+(0,1.05,0), kaleOdak, 0.28)`.
  - **Masaüstü (`aspect >= 1`)**: Bakış hedefi kamera-sağına `+0.95` birim kaydırılır (karakter sol-orta üçte birde, yapı ortada, sağdaki bilgi paneli alanı temiz).
  - **Telefon (`aspect < 1`)**: Mesafe `max(1.12, 0.72 / aspect)` ile geri çekilir ve bakış hedefi `-0.95 * dikey` aşağı alınır (karakter + yapı üst yarıda, alt yarı panel için açık).
- Karaya çıkınca `karakterler.bak(tur, kameraPoz)` ve varışta `konus(tur, true)`; `denizeDon()` ile `konus(tur, false)` ve `bak(tur, null)`.

### 4. Derlenme Görünümü, Işık Bütçesi, Üst Katman Düzeltmesi ve Boyut
- **Derlenme görünümü (modülleri değiştirmeden)**: Oyun modunda `derlenenler` dışındaki bölgelerde `traverse` ile özgün değerler `userData`'da saklanarak uygulanır: Liman (`basvuru`) fener ışığı/emissive `0`, huzme gizli, kulübe penceresi koyu `#141922`; Kamp (`kamp`) ateş ışığı `%25`, alev ölçeği `0.35`, kıvılcımlar gizli; Volkan (`jam`) lav parıltısı `%20`, duman ve korlar gizli; Kale (`odul`) pencere/kupa ışıkları `0`. `bolgeDerle(id)` idempotenttir, `~2.0 sn`'de `1.0`'a çıkarır (fener ilk `0.68 sn`'de titreyip yanar). Sade modda tüm çarpanlar `1.0`.
- **Işık bütçesi**: `yuksek` ≤ **6** `PointLight` (`5` sabit + `1` `fisekIsik`), `dusuk` ≤ **3** `PointLight`. `yuksek` kalitede fişek aktif değilken ve kara modunda `basvuru`/`jam` bölgesindeyken boş `fisekIsik` yuvası `bekci` feneri / `gozcu` asa koru ışık önerisine aktarılır (ek ışık veya shader yeniden derlemesi yok).
- **Üst katman düzeltmesi (`styles.css`)**: `html.mod-oyun.kara-acik #telsiz-kutu { display: none !important; }` eklenerek oyun modunda diyalog/bilgi paneli açıkken telsiz kutusunun arkada görünmesi engellendi.
- **`sahne.js` boyutu**: ~**92 KB** (`2.826` satır; `100 KB` üst sınırının altında).
- **Bilinen sınırlar**: Kabuk aracı kısıtı nedeniyle canlı tarayıcı/WebGL testi yapılmadı; tüm v1/v2/v3 API akışları, kamera durum makinesi, derlenme çarpanları, GLSL uyumu ve `yokEt()` temizliği statik inceleme ile doğrulandı.

### ÖNERİLEN DERS (Tur 9)
- `gemiOlustur` gibi iç konum/yön tutan modülleri ilk kez oyun başlangıç konumuna alırken `elleKontrol(true)` çağrısı `guncelle(toplamSure)`'dan önce yapılmalıdır; aksi halde `elle = false` iken `rotaTuru(toplamSure)` gemiyi `u = 0` başlangıç noktasından ileri ışınlar.
- `kale.js` gibi `guncelle()` içinde her karede `emissiveIntensity` üzerine yazan modüllerde sahne tarafı derlenme çarpanı modül `guncelle()` çağrısından hemen sonra uygulanmalıdır.
- Birden fazla kamera modu (kaydırma, dümen, takip, yakın plan ve geçiş) olan sahnelerde tüm kamera yazmalarını tek bir durum makinesi (`kameraDurum`) altında toplamak, kare içi kamera ezilmelerini ve yeniden boyutlandırma çakışmalarını ortadan kaldırır.

---

## Tur 10

### 1. Pusula Deniz Rotası (16 Noktalı Halka + Histerezis)
- **`denizRotaHalkasiOlustur(16)`**: Ada çevresinde 16 eşit açıda kıyı çizgisi (`heightAt <= 0.0`) taranıp `+6.0` birim açığa yerleştirilir ve `heightAt < -0.6` olana dek dışa alınır (`r ≈ 20–24`, kıyıdan ~5.5–7 birim açık). Ardışık kenar uzunlukları önbelleğe alınır.
- **Doğrudan / halka geçişi (`pusulaRotasiHesapla`)**: Gemiden hedef iskeleye doğru parçası ~1 birim aralıkla örneklenir (`dogruKaradanGecerMi`). Doğrudan modda `heightAt > -0.3` görülürse halka rotasına geçilir; halka modundan doğrudan yola dönüşte salınımı önlemek için `-0.45` eşiği (veya `dist < 7.5` iken `-0.3`) uygulanır.
- **Yön ve ara-nokta histerezisi**: İki yön (`+1`/`-1`) toplam rota uzunluğuna göre seçilir; ara-noktaya `≤ 3.2` birim yaklaşınca sıradakine geçilir; ters yön ancak mevcut yönden en az `12.0` birim daha kısa olduğunda değiştirilir. `'pusula'.mesafe` rota boyunca kalan yuvarlak metre uzunluğunu verir.

### 2. Kıyıya Dayanınca Yumuşak Geri İtme (`gemi.js`'e dokunmadan)
- Oyun modunda `gemiOlustur` için `karaMi: (x, z) => heightAt(x, z) > -0.3` (sade/dümen modunda `-0.15` korundu).
- `kiyiItmeGuncelle(dt)`: Oyun modunda (`karaDurum === 'denizde'`) gemi burnunun `1.9` birim önünde `heightAt > -0.3` algılanırsa `0.28 sn` süreyle `ada.gemi.girdi({ ileri: -0.7, donus })` uygulanır (`heightAt` gradyanıyla deniz yönüne hafif dönüş; oyuncu dümen çeviriyorsa kendi dönüş girdisi korunur). Konum güncellemesi `gemi.guncelle()` üzerinden aktığı için Gerstner dalga senkronu, Kelvin izi ve gemi feneri bozulmaz.

### 3. Liman (`basvuru`) Karaya Çıkma Kadrajı
- **Defterdar konumu**: `liman.grup` yerel `(0.65, 0, -1.85)` (iskele başının doğusunda açık kıyı düzlüğü, `heightAt >= 0.25`, ağaçlardan uzak).
- **Kamera (`karaKamerasiHesapla`, yalnız `basvuru`)**: Defterdar'dan `(+3.5, +1.65, +2.55)` ofset (güneydoğu-doğudan batı-kuzeybatıya bakış, yer üstü güvencesi `heightAt + 1.2`), bakış hedefi `lerp(kp + (0, 1.05, 0), fenerOdakDunya, 0.24)` + masaüstünde kamera-sağına `+1.15` (Defterdar sol-orta üçte birde ve kameraya dönük, arkasında/yanında iskele + bekçi kulübesi + fener kulesi, sağda bilgi paneline yer); telefonda (`aspect < 1`) mesafe `max(1.12, 0.72 / aspect)` ve hedef `-0.95 * dikey` ile karakter + yapılar üst yarıda. `kamp`, `jam`, `odul` kadrajlarına dokunulmadı.
- **`sahne.js` boyutu**: ~**99 KB** (`≤ 115 KB` sınırının altında).

### ÖNERİLEN DERS (Tur 10)
- `gemi.js` gibi dahili `konum` tutan modüllerde sahne tarafından `grup.position`'ı doğrudan kaydırmak bir sonraki karede ezilir; geri itmeyi modülün `girdi()` arayüzünden kısa süreli negatif gazla uygulamak hem konumu hem Gerstner/iz senkronunu korur.
- Ada çevresi ara-nokta pusulasında doğrudan↔halka eşiği (`-0.3` / `-0.45`) ve yön değiştirme payı (`12` birim) için ayrı histerezis kullanmak kıyı kenarında ve karşı kıyıda pusula salınımını tamamen önler.

## Tur 10 sonrası Claude düzeltmesi (2026-12-10)
- Sorun: kıyı itmesi her 0.28 sn'de zorla geri vites (ileri -0.7) veriyordu; gemi.js dönüş hızı hıza bağlı (durunca 0.08 rad/s) olduğundan gemi iskelede/kıyıda ileri-geri salınıp dönemiyor, 40 sn takılı kalıyordu (tarayıcıda ölçüldü).
- Düzeltme: sahne.js itmede ileri = min(kullanıcı ileri, 0.25) (geri vites yok); gemi.js elleIlerle açısal hız `0.08 + 1.42*oran` → `0.6 + 0.9*oran` (duran gemi yerinde döner).
- Doğrulama: yalnız pusula izlenerek Kale→Kamp→Volkan→Liman→Kale 4-12 sn'de, takılma 0.

## Açılış kasması ve Devam düğmesi (Claude, 2026-12-10)
- Ölçüm (long-animation-frame): parçacık→ada geçişinde tek kare 2094 ms. Neden: ada/su/gemi/kuşlar gizli başlıyor; görünür olunca ışık sayısı değişip tüm malzemeler + gölge shader'ları + geometri/doku yüklemesi aynı karede.
- Çözüm: sahneyiKur sonunda shaderIsit(): gizlileri aç, frustumCulled kapat, 64x64 hedefe bir kez render, geri al. Sonuç: geçişte en uzun kare 143 ms; kurulum 946→1372 ms (statik ada görünürken).
- compileAsync tek başına yetmedi (2094→325+222 ms); initTexture eklemek de az kazandırdı.
- Diyalog sonunda Devam görünür kalıyordu: .dugme { display:inline-flex } hidden'ı eziyordu → .dugme[hidden] { display:none !important }.
