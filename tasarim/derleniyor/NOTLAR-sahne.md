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

## ÖNERİLEN DERS

- Kamerayı uzaklaştırırken (`mesafeCarpan` ile mobil uzaklaşma dâhil) `FogExp2` yoğunluğunu mesafe çarpanına ters orantılı ölçeklemek şarttır; sabit sis yoğunluğu dikey ekranda sahneyi sisle siler.
- Ekran koordinatından 3D parçacık doğururken `Raycaster` yerine kameranın `d` birim önündeki frustum düzlemine doğrudan kamera baz vektörleriyle izdüşüm almak, `kutu` hizasını her en-boy oranında kaymasız korur.
