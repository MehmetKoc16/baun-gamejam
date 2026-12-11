# Dümen modu

`gemiOlustur(THREE, secenekler)` otomatik seyirle başlar. `karaMi(x, z)` dünya XZ koordinatında kara veya sığ su için `true` döndürür. Varsayılanı her noktada `false` değeridir. `sinirYaricap` dünya XZ düzleminde `(0, 0)` merkezli elle seyir sınırıdır ve varsayılanı 34 birimdir. Otomatik rotayı ve rotaya katılma alanını sahnede açık suya yerleştirin. Rotaya dönüş, en yakın rota noktasına doğru düz bir geçiştir.

- `elleKontrol(true)` mevcut konumdan ve yönden dümeni devralır. `elleKontrol(false)` en yakın rota noktasına yaklaşık 2,5 saniyede geçer, yönü en kısa açı üzerinden hizalar ve otomatik seyri o noktadan sürdürür. Geçiş sırasında yeniden dümen devralınabilir.
- `girdi({ ileri, donus })` her ekseni `[-1, 1]` aralığına sınırlar. Pozitif `ileri` ileri gaz, negatif `ileri` geri gaz, pozitif `donus` ileri seyirde sağa dümendir. Klavye veya dokunmatik joystick aynı girdiyi kullanır. Bırakılan ekseni sıfırlayın.
- `konum` dünya konumunun yeni bir `THREE.Vector3` kopyasını verir. `yon` geminin Y ekseni etrafındaki radyan açısıdır ve sıfır `+Z` yönüdür. `hiz` birim/saniye cinsindendir ve geri seyirde negatiftir. Mevcut `iz`, kıç konumunu, XZ yön vektörünü ve hızın büyüklüğünü verir.
- `takipKamerasi(kamera, dt)` saniye cinsinden kare süresi alır. `guncelle(zamanSn)` çağrısından sonra kullanılabilir.

## Fizik sabitleri

| Ayar | Değer |
| --- | --- |
| Elle seyir ve dönüş geçişinde en büyük fizik adımı | 0,05 sn |
| İleri ve geri azami hız | 6 ve 1,5 birim/sn |
| İleri ve geri tam gaz ivmesi | 7 ve 3,4 birim/sn² |
| Üstel sürtünme ve gaz kesildiğinde durma eşiği | 1,1/sn ve 0,015 birim/sn |
| Tam dümen dönüş hızı | Durgunken 0,08 rad/sn, azami ileri hızda 1,5 rad/sn |
| Yalpa | Dört noktadan dalga örneği, mevcut −0,07 rad yatış ve açısal hızla artan en çok 0,24 rad dümen yalpası |
| Kara teması | Hareket yönünde gövde ucunda `1,6 × olcek` mesafede örnek, temas edince hız sıfır ve hareketin tersine 0,3 birim itme |
| Seyir sınırı | Son 2 birimde kademeli içeri itme, kenarda 3 birim/sn düzeltme ve yarıçapta kesin konum sınırı |
| Yelken | Azami ileri hızda ağırlıklı tepe noktasına 0,083 birim ek şişme |
| Takip kamerası | 9 birim arkada, 4,5 yukarıda, 5/sn üstel konum takibi ve geminin 2 birim önüne bakış |

Demoda **Dümene geç** düğmesi takip kamerasını açar. W/S veya yukarı/aşağı okları gazı, A/D veya sol/sağ okları dümeni kontrol eder. Ortadaki 4,5 birim yarıçaplı ada kara temasını gösterir. **Bırak** düğmesi otomatik rotaya dönüşü başlatır.
# Bug avı

`buglar.js`, sahnenin verdiği dünya koordinatlarına iki gövde segmenti, iki göz, altı eklemli bacak, iki anten ve sırtında altı turkuaz şerit bulunan böcekler yerleştirir. Grubu dünya köküne ekleyin ve her karede sahnenin saniye cinsinden zamanıyla `guncelle(zamanSn)` çağırın. `odakKonumu` bütün benzersiz noktaların merkezidir.

- `toplam` benzersiz nokta sayısıdır. `bulunanlar` başlangıçta görünmez. `kalanSayisi()` yakalama başlar başlamaz azalır.
- Raycast için `tiklanabilirler` dizisini kullanın. `idBul(kesisim)` gövde örneğinin kimliğini döndürür. İzler, uzuvlar ve yakalanmakta olan örnekler tıklama hedefi sayılmaz.
- `yakala(id)` son süzülme konumunu sabitler, gövdeyi küçültür ve 24 ışık noktası dağıtır. Promise, sahne zamanında 600 ms dolunca tamamlanır. Aynı kimlik için tekrar çağrıldığında aynı Promise döner. `yokEt()` sürmekte olan Promise'leri tamamlar, GPU kaynaklarını bırakır ve grubu ayırır.
- Sırt şeritlerinde `#4be3b0` ve taban emissive şiddeti 2 kullanılır. 1,6 saniyelik nabız her örnekte farklı zamanda başlar. Tema renkleri kabuğa ve uzuvlara hafif renk tonu verir. Modül ışık eklemez.

## Geometri bütçesi

| Geçiş | Yüksek, 7 örnek | Düşük, 7 örnek |
| --- | ---: | ---: |
| Gövde ve gözler | 1 çağrı · 1.428 üçgen | 1 çağrı · 868 üçgen |
| Bacaklar ve antenler | 1 çağrı · 896 üçgen | 1 çağrı · 672 üçgen |
| Sırt şeritleri | 1 çağrı · 252 üçgen | 1 çağrı · 252 üçgen |
| Yakalama noktaları | En çok 1 çağrı · 0 üçgen | En çok 1 çağrı · 0 üçgen |
| Toplam | **3–4 çağrı · 2.576 üçgen** | **3–4 çağrı · 1.792 üçgen** |

Sayılar modülün ana renk geçişine aittir. Three.js küre indeksi için `2 × en × (boy − 1)`, her uzuv için `2 eklem aralığı × kesit kenarları × 2`, her sırt şeridi için `3 dörtgen × 2` üçgen sayılır. Sonuç, ayırılan örnek sayısıyla çarpılır. Işık parçacıkları `Points` ile çizilir. Sıfır ölçeğe inen örneğin geometrisi grubun son yakalamasına kadar aynı toplu çağrıda kalır. Gölge etkinse ışık başına gövde ve uzuvlar için ek gölge çağrıları oluşabilir. Demo zemini ve bloom geçişleri tablonun dışındadır.

## Yüzey ve sınırlar

Mavi-gri kabuk tonu, köşe renkleri ve yüksek roughness değerleriyle üretilir. Şeritler kabuk eğrisini izleyen ayrı geometridir. Parçacıkların yuvarlak maskesi fragment shader'da hesaplanır. Doku dosyası, CanvasTexture ve normal map kullanılmadığı için kalite seçimi gövde ve uzuvların kesit sayısını değiştirir.

Geometri maliyeti görünür başlangıç nokta sayısıyla artar. 3.000 üçgen bütçesi yüksek kalitede en çok 8, düşük kalitede en çok 11 örnekle korunur. Gölge geometrisi uzuvların küçük shader hareketini izlemez. Yakalama süresi `guncelle` çağrılarıyla ilerler.

Demo bir HTTP sunucusu üzerinden açılır ve Three.js 0.187.0'ı görevde belirtilen CDN import map'inden yükler. **Sıfırla** noktaları koruyup sayacı temizler. **Yeniden oluştur** yedi noktayı yeniden dağıtır. Ağ erişimi kullanılmadığı için tarayıcı görüntüsü ve GPU shader derlemesi doğrulanmadı. Modül ve demo betiğinin sözdizimi yerel Node ile denetlendi.
# Havai fişek

- `havaifisek.js` tek bir `THREE.Points` ve bir `ShaderMaterial` kullanır. On gecikmeli nokta, yükselen başı ve ince kuyruğu çizer. Zirvede küre, eğimli halka veya palmiye biçimi açılır. Shader genişlemeyi, yerçekimiyle düşüşü, sönmeyi ve kısa uç ışıltılarını hesaplar.
- `patlat(merkez, adet = 6)` kalkışları 0,25 saniye arayla planlar. `merkez` ve `isiklar[0].konum` dünya koordinatındadır. Işık kaydı, üst üste gelen patlamalarda o anda en güçlü parlamayı izler. Sahne bu kaydı bir `PointLight`a aktarabilir.
- `temaUygula` patlamaların vurgu renklerini değiştirir. Beyaz ve soğuk turkuaz paleti tamamlar. `yokEt` grubu sahneden ayırır, geometriyi ve malzemeyi serbest bırakır.
- Demo, ay ışığı ve sis altında mazgallı mavi-gri bir kale silüeti, yörünge kamerası, eşik değeri 1,0 olan bloom ve bir kalite seçici içerir. Yeniden oluşturma sırasında demo aynı `PointLight`ı yeniden kullanır.

## Çizim bütçesi

| Kalite | Havuz kapasitesi | Fişek başına iz + patlama | Draw call | Üçgen |
| --- | ---: | ---: | ---: | ---: |
| `yuksek` | 1.200 | 10 + 80–140 | 1 | 0 |
| `dusuk` | 640 | 10 + 40–70 | 1 | 0 |

Sayım modülün sahne çizim geçişi içindir. Her kalitede grup bir indekslenmemiş nokta geometrisi ve bir malzeme içerir. `position.count` havuz kapasitesini verir. WebGL öğeleri `POINTS` olarak gönderdiğinden üçgen sayısı sıfırdır. İlk `patlat` çağrısına kadar draw call sıfırdır. Sonrasında shader süresi dolan noktaları görüntü dışında bırakır. Demo zemini, kale, yıldızlar ve son işleme geçişleri tablo dışındadır.

## Doku yöntemi

Noktaların yumuşak dış halkası ve HDR çekirdeği fragment shader’da `gl_PointCoord` ile hesaplanır. Doku, harici görsel ya da normal map oluşturulmaz. Demo kalesinin mazgalları ve giriş kemeri de kodla üretilir.

## Bilinen sınırlar ve doğrulama

- Sekiz yuva doluyken yeni bir `patlat` çağrısı devam eden veya sırada bekleyen fişeklerin yerini alabilir. Tek bir uzun çağrıda sekiz başlangıç deseni iki saniyede bir yeniden kullanılır ve 0,25 saniyelik kalkış aralığı korunur.
- `node --check havaifisek.js` ve demonun modül betiğinin sözdizimi denetimi geçti. Yerel Node denetimi, Three.js sınıflarını taklit eden nesnelerle iki kaliteyi, kalkış aralıklarını, 19 fişeklik diziyi, ışık verisini, tema güncellemesini ve kaynakların serbest bırakılmasını kontrol etti.
- Demonun import map’i Three.js 0.187.0 ve eklentilerini belirtilen CDN’den yükler. Ağ erişimi kullanılmadığı için tarayıcıda WebGL, shader derlemesi ve bloom görünümü doğrulanmadı.
# Şamandıra yarışı

## Parçalar ve dokular

- Döndürülmüş profilden yapılan şamandıranın geniş gövdesinin yaklaşık yarısı su altında kalır. Kırmızı ve kırık beyaz boya, mavi-gri metal bilezikler, başlık, perçinler, su hattı lekesi ve ince aşınma izleri bir arada kullanılır. Yüzeyin pürüzlülüğü 0,87.
- Dar mercek ayrı bir profildir. Fenerin örneğe özel doğrusal emissive rengi ve gücü tek bir instance renk özniteliğinden gelir. Sıradaki kapı vurgu2 renginde daha parlak yanıp söner. Geçilmiş kapılar sönük yeşil, sonraki kapılar soluk mavi-gridir. `isiklar` boş döner.
- Gövde boyası belirlenimci piksel gürültüsü ve periyodik desenlerle CanvasTexture olarak üretilir. UV, gövdenin çevresinde bir tur döner ve yükseklik ekseninde dünya birimiyle orantılı ilerler. Renk dokusu sRGB ve RepeatWrapping kullanır. Yüksek kalite 512 × 512 renk dokusu ve aynı kabartı alanının farklarından üretilen 512 × 512 doğrusal normal dokusu kullanır. Düşük kalite 256 × 256 renk dokusu kullanır.
- Demo, altı kapıyı kodla üretilen kayalık bir adanın çevresinde gösterir. Su yüksekliği hem su shader'ında hem gemi ve şamandıraların animasyonunda aynı dalga denklemiyle hesaplanır.

## Çizim bütçesi

| Kalite | Ana sahne çizim çağrısı | Gövde üçgeni | Mercek üçgeni | Toplam üçgen |
| --- | ---: | ---: | ---: | ---: |
| Yüksek | 2 | 3.120 | 576 | 3.696 |
| Düşük | 2 | 2.184 | 432 | 2.616 |

Değerler altı kapı ve 12 şamandıra içindir. İki InstancedMesh için ayrı ayrı `geometry.index.count / 3 × mesh.count` toplandı. Gövde profili 13 aralık ve 10/7 açısal dilim, mercek profili 3 aralık ve 8/6 dilim içerir. Her profil hücresi, eksendeki dejenere üçgenler dahil, iki indeksli üçgen gönderir. `golge: true` iken gölge üreten ışığın her gölge geçişinde gövde ayrıca çizilir. Demo ortamı ve bloom geçişleri modül sayımının dışındadır.

## Entegrasyon ve sınırlar

- Grubu, dönüşümü özdeş olan dünya köküne ekleyin. Açı `0` iken geçiş yönü +Z, `π/2` iken +X’tir. Gemi konumu ve kapı merkezi dünya koordinatındadır. Geçiş yatay düzlemde merkezler arasındaki 3 birimlik doğru parçası üzerinden ölçülür. Dalga ve yalpa görsel gövdeleri etkiler.
- Grup gizli başlar. Dümen moduna girince `goster(true)` çağırın ve her konum örneğini `kontrol`e iletin. Görünürlük değişince önceki konum örneği temizlenir. `goster` görünürlüğü yönetir ve yarış durumunu korur. Yeni yarış için `sifirla()` kullanın.
- `kontrol` her çağrıda en fazla bir kapı işler. Yüksek hızda yakın kapılar için ara konum örnekleri gönderin. Süre geçişi yakalayan çağrının zaman damgasıyla hesaplanır. `kapi` 1 tabanlıdır ve tek kapılı rota sıfır süreyle `bitti` döner. Rota tamamlanınca `aktifKapiKonumu()` null döner.
- Dizi uzadıkça profil dilim sayısı azaltılır. Üçgen bütçesi her profilde üç dilim alt sınırıyla 20 kapıya kadar korunur. Daha uzun rotalar üçgen bütçesini aşabilir.
- Demo oyun alanında kıyı ve şamandıralar için fiziksel çarpışma simülasyonu bulunmaz. Three.js 0.187.0 ve eklentileri istenen CDN import map’i ile tanımlıdır. Çalıştırmak için dosyaları bir statik sunucu üzerinden açın.

## Doğrulama

`node --check yaris.js` ve HTML içindeki modül betiğinin Node sözdizimi denetimi geçti. Yerel testte örnek kapı geçişleri, ters yön ve açıklık dışı hareket, sıra, süre, sıfırlama, dalga yüksekliği, fener teması, kalite başına indeks sayımı ve kaynakların serbest bırakılması denetlendi. Test Three.js nesnelerinin yerel taklitlerini kullandı. CDN erişimi gerektiren tarayıcı ve WebGL görüntüsü ağ kısıtı nedeniyle doğrulanamadı.
# Denizde yüzen mesaj şişeleri

`siseler.js`, sahnenin verdiği Three.js nesnesiyle çalışır. `siseler-demo.html` altı şişe, dalgalı su, ok tuşlarıyla hareket eden gemi ve toplama sayacı içerir.

## Parçalar ve dokular

- Camın tabanı, omzu, dar boynu ve ağız dudağı torna geometrisinden gelir. Yarı saydam yeşil malzeme düşük pürüzlülük ve hafif emissive renk kullanır.
- Mantarın girintili profili ve ton farklılıkları köşe renkleriyle, krem rulo ise açık spiral geometri ve köşe renkleriyle üretilir. Görsel ayrıntılar için doku dosyası veya normal map kullanılmaz. Kalite seçimi geometrinin dilimlerini ve parçacık sayısını değiştirir.
- Su halkası ve toplama parçacıkları aynı additive shader ve instanced düzlemi paylaşır. Tema, bu iki efektin vurgu renklerini günceller. Demo suyu, şişe ve gemi yüksekliği için kullanılan dalga katsayılarını shader ile paylaşır.

## Çizim bütçesi

Sayılar demo yerleşimindeki altı şişenin ana render geçişi içindir. Geometrilerin indeks sayısı üçe bölündü ve çizilen örnek sayısıyla çarpıldı. Torna uçlarındaki sıfır alanlı yüzler de sayıma dahil. Cam, mantar, kâğıt ve ışık için birer `InstancedMesh` kullanılır. Işık malzemesi iki yönlü ve tek geçişlidir.

| Parça | Yüksek, şişe başına | Düşük, şişe başına |
| --- | ---: | ---: |
| Cam | 15 × 2 × 11 = 330 | 15 × 2 × 8 = 240 |
| Mantar | 6 × 2 × 8 = 96 | 6 × 2 × 6 = 72 |
| Kâğıt | 20 × 2 = 40 | 12 × 2 = 24 |
| Halka | 2 | 2 |
| Toplama parçacıkları | 10 × 2 = 20 | 6 × 2 = 12 |
| **Altı şişe, beklerken** | **2.808** | **2.028** |
| **Altı şişe, gövdeler ve parçacıklar aynı anda görünürken** | **2.928** | **2.100** |
| **En çok draw call** | **4** | **4** |

Gemi, demo suyu ve isteğe bağlı gölge geçişleri sayımın dışındadır. Daha fazla şişe kullanıldığında üçgen sayısı örnek sayısıyla artar.

## Entegrasyon ve sınırlar

- Grubu dünya dönüşümü özdeş olan bir ebeveyne ekleyin. Noktaların `x` ve `z` bileşenleri sabittir. Şişe merkezinin yüksekliğini su fonksiyonu ve salınım belirler. Işık halkası yataydır ve dik dalgalarda su tarafından kısmen örtülebilir.
- `kontrol` çağrısını karede `guncelle` sonrasında yapın. `topla` hedefi hemen sayaç ve pusuladan düşürür. Promise, `guncelle` ile yaklaşık 0,7 saniye sahne zamanı ilerleyince veya `yokEt` çağrılınca çözülür. `toplam`, önceden toplananlar dahil verilen nokta sayısıdır.
- Demo, Three.js ve OrbitControls için istenen CDN import map’ini kullanır. Sözdizimi çevrimdışı denetlendi. WebGL görünümü, 30 birimde görünürlük ve sahnedeki bloom tepkisi tarayıcıda ölçülmedi.
# Gece Adası rehberleri

## Parçalar

- **Fener Bekçisi** (`bekci`) · Lacivert yağmurluk, önü düğmeli kapama, sarı siperlikli şapka ve çerçeveli fener.
- **Liman Defterdarı** (`defterdar`) · Kahve yelek, kol altında kapaklı ve sırtlı defter, başın yanında kalem.
- **Kamp Mentoru** (`mentor`) · Yeşil ceket, turuncu omuz paneli, askılı sırt çantası ve kulplu kupa.
- **Volkan Gözcüsü** (`gozcu`) · Kül grisi, kapüşonlu ve tokalı pelerin. Asanın ucunda kızıl kor.
- **Kale Kâhyası** (`kahya`) · Bordo cüppe, altın etek ve ön şeritler, halkalı kolye ve iki anahtarlı halka.

## Çizim bütçesi

| Tür | Çizim çağrısı (iki kalite) | Üçgen (yüksek) | Üçgen (düşük) |
| --- | ---: | ---: | ---: |
| Bekçi | 2 | 1.212 | 808 |
| Defterdar | 1 | 830 | 542 |
| Mentor | 1 | 1.192 | 740 |
| Gözcü | 2 | 944 | 580 |
| Kâhya | 1 | 1.368 | 988 |
| **Toplam** | **7** | **5.546** | **3.658** |

Ana renk geçişinde, beş rehber de görünürken her karakterin birleşik `SkinnedMesh` ağı bir çağrı kullanır. Fener ve asa koru birer çağrı ekler. Gölgeler etkinleştirildiğinde, demo ay ışığının gölge geçişi beş ağ daha çizer. Zemin ve ekran efektleri sahne bütçesine dahildir. Üçgen hesabı, üretilen ağlarda indeks sayısını üçe bölerek yapılır. İndekssiz asa korunda konum sayısı kullanılır. Çevrimdışı Node kontrolünde Three.js primitiflerinin topolojisini modelleyen bir test nesnesi kullanıldı.

## Doku ve entegrasyon

- Karaktere özel çözünürlük isteği uygulandı. Kumaş atlası yüksek kalitede 256×256, düşükte 128×128 pikseldir. Tuvalde tohumlu gürültü ve atkı-çözgü deseni üretilir. Yüksek kalite aynı yükseklik alanından normal haritası çıkarır. sRGB renk atlası ve doğrusal normal atlası tekrar sarmalıdır. Kumaş UV'leri parça ölçüsüne göre ölçeklenir. Diğer yüzeyler atlasın düz köşesini ve köşe renklerini kullanır.
- Demo, beş karakterin kökünü yan yana yerleştirir. Entegrasyonda `karakterler[tur]` gruplarının konumunu ve dönüşünü sahne belirler. `bak(tur, hedefKonum)` dünya koordinatı alır ve iç gövdeyi döndürür. `bak(tur, null)` hedef takibini sona erdirir.
- `guncelle(zamanSn)` çağrısından sonra ışık tariflerinin `konum` vektörleri, hareket eden feneri ve asa ucunu grubun yerel koordinatlarında izler. Sahne bu konumları kendi PointLight nesnelerine aktarabilir. `temaUygula` turuncu ve sarı-altın kumaş vurgularını günceller.

## Bilinen sınırlar

Baş ve aksesuar taşıyan kol, düşük poligonlu biçimlerini koruyan rijit kemiklerle hareket eder. Geometri, sözdizimi ve modül yaşam döngüsü çevrimdışı kontrol edildi. WebGL görüntüsü ve tarayıcı etkileşimleri canlı olarak doğrulanmadı. Demo yerel bir HTTP sunucusundan açılır ve belirtilen jsDelivr adreslerinden Three.js 0.187.0 ile eklentilerini yükler.
