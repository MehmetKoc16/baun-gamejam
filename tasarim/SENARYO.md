# Derleniyor Adası: oyun senaryosu (tıkla-keşfet)

Taslak, 2026-12-10. Karar: ana sayfa klasik site değil, tıkla-keşfet bir oyun. Başvuru ve etkinlik
bilgileri oyunun içinden açılır. Bu belge ekibin (ve görev alan ajanların) ortak kaynağıdır.

## 1. İlkeler (pazarlıksız)

1. **İki tık kuralı:** Ana sayfaya gelen biri en çok iki tıkla başvuru formuna ulaşır (üst menüde her
   zaman "Başvur"). Oyun bilgiye giden yolu uzatmaz, süsler.
2. **Klasik görünüm her zaman var:** Her ekranda "Klasik görünüm" bağlantısı. Hareket azaltma tercihi,
   WebGL yok ya da zayıf cihazda doğrudan klasik sayfa açılır. İki görünüm aynı veriyi gösterir.
3. **Formlar oyunun içinde çizilmez:** Başvuru, giriş, oylama gibi formlar normal HTML panelde açılır
   (erişilebilir, doğrulanabilir, güvenli). Oyun yalnız kapıyı açar.
4. **Bilgi koddan değil sunucudan gelir:** Tarih, kontenjan, kural, atölye, sonuç gibi her şey
   Laravel'den (Inertia prop) gelir; panelden değişince ada da değişir (PDF madde 20, dinamik yapılandırma).
5. **Her bilgi metin olarak da sayfada:** Arama motoru ve ekran okuyucu için içerik DOM'da durur;
   sahne yalnız görsel katman.
6. **Diyalog atlanabilir:** Her konuşmada "Bilgiyi göster" düğmesi doğrudan paneli açar.
   Bir konuşma balonu en çok iki cümle.
7. **Kişisel veri yalnız sahibine:** Giriş yapan kişi kendi durumunu görür; başkasının hiçbir
   kişisel bilgisi oyunda görünmez (arşivde de).

## 2. Dünya ve hikâye

Ada, birileri onu derlediği sürece var olan bir dünya: her yıl yeni bir ekip gelir ve adayı yeniden
derler. Son derlemede bug'lar adayı kemirmiş: fener sönük, kamp ateşi kül, volkan uykuda, kale
kapısı kilitli. Oyuncu teknesiyle limana yanaşan yeni bir geliştirici. Fener Bekçisi onu karşılar:
"Ada yarım kaldı. Birlikte yeniden derleyelim mi?"

Her bölge, etkinliğin bir aşaması. Oyuncu bir bölgenin bilgilerini öğrendikçe o bölge "derlenir":
ışığı geri gelir. Dört bölge derlenince kale kapısı açılır ve kalenin üstünde havai fişek patlar.

Bu yalnız bir anlatı katmanı. Bilgiye erişim hiçbir görevin tamamlanmasına bağlı değildir; kale
kapısı "kilitli" görünse de kapıya tıklayan ödül bilgilerini yine okur (kapı yalnız görsel ödül).

## 3. Karakterler

Adı olmayan, rolüyle anılan beş karakter (cinsiyetsiz, low-poly, yüzsüz; Codex modülü olarak):

| Karakter | Yeri | Görevi | Tonu |
|---|---|---|---|
| Fener Bekçisi | Fener | Rehber. Açılışta karşılar, takılınca ipucu verir, görev günlüğünü tutar | Sakin, biraz şakacı |
| Liman Defterdarı | İskele başındaki kulübe | Başvuru koşulları, kontenjan, tarihler; kayıt defteri | Titiz, kısa cümleler |
| Kamp Mentorları (6) | Kamp ateşi çevresindeki çadırlar | Her biri bir atölyeyi anlatır | Sıcak, hevesli |
| Volkan Gözcüsü | Krater kenarı | Jam kuralları, takım kurma, tema saati | Gizemli, geri sayım takıntılı |
| Kale Kâhyası | Kale kapısı | Jüri kriterleri, ödüller, geçmiş yılların oyunları, belgeler | Törensel |

## 4. Oyun döngüsü

1. **Açılış (mevcut):** Kod yazılır, "derleniyor", kod parçacıklara dönüşüp adayı kurar. "Atla" her zaman var.
2. **Karşılama:** Kamera limana iner, tekne iskeleye yanaşır, Fener Bekçisi iki balonla karşılar,
   görev günlüğü açılır (4 görev). Oyuncu "Adayı gez"e ya da doğrudan "Başvur"a basabilir.
3. **Keşif:** Oyuncu bir bölgeye tıklar (ya da sayfayı kaydırır, ya da alttaki bölge düğmelerini
   kullanır): kamera o bölgeye uçar. Bölgede 2-4 **etkileşim noktası** hafifçe parlar.
4. **Etkileşim:** Noktaya tıklayınca karakter konuşur (diyalog kutusu, alt orta). Son balonda
   "Bilgiyi göster" sağ tarafta bir **bilgi paneli** açar (gerçek içerik, bağlantılar, form düğmesi).
5. **Derleme:** Bölgenin "gerekli" noktalarının hepsi açılınca bölge derlenir: ışık animasyonu,
   kısa ses, görev günlüğünde tik, rozet ilerlemesi.
6. **Yan görevler:** 7 bug, gemi yarışı, rozetler, gizli kod (mevcut).
7. **Final:** Dört bölge derlenince kale kapısı açılır, havai fişek, "Ada derlendi" kartı:
   "Şimdi sıra senin oyununda" + Başvur düğmesi (başvuru dönemindeyse).

Kayıt: anonim kullanıcının ilerlemesi localStorage'da; giriş yapanınki hesabına bağlanabilir (ileride).

## 5. Bölümler

Her satır: etkileşim noktası → karakter ne der (özet) → panelde ne açılır → veri kaynağı.
**(G)** = bölgenin derlenmesi için gerekli nokta.

### 5.1 Liman: Başvuru

| Nokta | Diyalog özeti | Panel | Veri |
|---|---|---|---|
| Defterdar kulübesi (G) | "Bu yıl 16 programcı, 8 tasarımcı alıyoruz. Kimler başvurabilir, anlatayım." | Kimler başvurabilir, öncelik kuralları (2. ve 3. sınıf), istenen belgeler (transkript, ≤10 MB) | etkinlik.basvuru.kosullar, kontenjanlar |
| Takvim panosu (G) | "Defter 10 Şubat'ta açılır, 28 Şubat'ta kapanır. Geç kalanı gemi beklemez." | Başvuru takvimi, geri sayım, kabul ve onay son tarihleri | etkinlik.asamalar |
| Kayıt defteri (G) | "Adını deftere yaz, gerisini biz hallederiz." | **Başvuru formu paneli** (HTML). Dönem dışıysa: "Defter henüz açılmadı" + hatırlatma | form şeması (dinamik), başvuru durumu |
| Fener | Bekçi: SSS | Sık sorulan sorular | etkinlik.sss |

Derlenince: fener yanar, ışık huzmesi denizi tarar.

### 5.2 Kamp: Eğitim kampı

| Nokta | Diyalog özeti | Panel | Veri |
|---|---|---|---|
| Kamp ateşi (G) | "Üç hafta, altı atölye. Her akşam burada prototipler gösterilir." | Kamp takvimi (hafta hafta), yer, saatler | kamp.takvim |
| 6 çadır (her biri G değil, en az 3'ü G) | Her mentor kendi atölyesini anlatır | Atölye kartı: konu, eğitmen, tarih, materyal (giriş yapan kabul edilmiş katılımcıya) | atolyeler[] |
| Yoklama direği | "Buraya her gün uğra. Devam şartı %80." | Yoklama kuralı, QR ile yoklama nasıl yapılır; giriş yapan katılımcıya kendi devam oranı | yoklama.kural, (kisisel) devamOrani |

Derlenince: ateş büyür, kıvılcımlar yükselir, çadırlar aydınlanır.

### 5.3 Volkan: Game Jam

| Nokta | Diyalog özeti | Panel | Veri |
|---|---|---|---|
| Kural taşları (G) | "Kurallar taşa yazıldı. Okumadan krater yanına gelme." | Jam kuralları, teslim biçimi, HTML5 oyun şartları | jam.kurallar |
| Takım toteni (G) | "8 takım, her birinde 2 programcı, 1 tasarımcı. Takımları ada kurar." | Takım kurma kuralı; jam sırasında giriş yapan katılımcıya kendi takımı | jam.takimKurali, (kisisel) takim |
| Krater (G) | "Tema 2 Nisan 18:00'de kraterden yükselecek." | Tema açıklanma geri sayımı; açıklandıysa tema; jam sırasında teslime kalan süre | jam.temaZamani, tema (zamanı gelince) |

Derlenince: volkan uyanır (lav parıltısı artar, duman).

### 5.4 Kale: Sonuçlar ve ödül

| Nokta | Diyalog özeti | Panel | Veri |
|---|---|---|---|
| Kale kapısı (G) | "Jüri dört ölçüte bakar. Hepsini kapının üstüne kazıdık." | Jüri kriterleri ve ağırlıklar, ödül kategorileri, halkın favorisi oylaması (dönemindeyse) | juri.kriterler, oduller |
| Şeref salonu (G) | "Geçmiş yılların oyunları burada. Oynamak serbest." | Arşiv: geçmiş etkinliklerin oyunları (izole alan adında oynatılır), kazananlar | arsiv[] (kişisel veri yok) |
| Belge masası | "Sertifikanın numarasını buraya yaz, doğrusunu söyleyeyim." | Sertifika doğrulama formu (numara/QR) | sertifika doğrulama |

Derlenince: kapı açılır, kupa parlar, havai fişek.

## 6. Ada takvimle yaşar (etkinlik aşaması)

Sunucudan gelen `asama` alanına göre ada görünümü ve diyaloglar değişir:

| Aşama | Ada | Öne çıkan |
|---|---|---|
| duyuru (başvuru öncesi) | Fener sönük, defter kapalı | Başvuru açılış geri sayımı, hatırlatma |
| basvuru | Fener yanıp söner, defter açık | Başvur düğmesi her yerde |
| degerlendirme | Defter kapalı, kulübede ışık | "Başvurular inceleniyor", sonuç tarihi |
| kamp | Kamp ateşi sürekli yanar | Bugünün atölyesi |
| jam | Volkan kaynar, krater üstünde canlı sayaç | Tema (açıklandıysa), teslime kalan süre |
| juri | Kale penceresinde ışıklar | Sonuç açıklanma saati |
| sonuc | Kalede bayraklar, havai fişek | Kazananlar |
| arsiv | Ada sabah ışığında, sakin | Etkinliğin özeti ve oyunları |

Arşivde her etkinlik kendi adasıyla kalır (PLAN: "Arşiv: her etkinlik kendi temasıyla kalıcı").
Gelecek yıl başka bir ada ya da aynı adanın başka bir mevsimi olabilir.

## 7. Giriş yapan oyuncu

Oyunun üstüne kişisel bir katman eklenir; yalnız sahibine görünür:

| Rol | Ek görev / bilgi |
|---|---|
| Aday | "Başvurun incelemede" / "Kabul edildin, 5 gün içinde onayla" (görev günlüğünde) |
| Katılımcı | Bugünün atölyesi, devam oranı, takımı, teslim son tarihi |
| Eğitmen | Kendi atölyesi, yoklama başlatma kısayolu (panelde, oyunda değil) |
| Jüri | "Değerlendirmeyi bekleyen 8 oyun" kısayolu |
| Organizatör | Yönetim paneline kısayol |

Yönetim işleri (yoklama alma, puanlama, onay) oyunda yapılmaz; oyun ilgili panele götürür.

## 8. Arayüz katmanları

- **Üst çubuk (sabit):** logo, Başvur, Program, Kurallar, Giriş, Klasik görünüm, tema.
- **Görev günlüğü (sol üst, katlanabilir):** 4 bölge görevi + kişisel görevler.
- **Diyalog kutusu (alt orta):** karakter adı, en çok iki cümle, "Devam", "Bilgiyi göster", "Kapat" (Esc).
- **Bilgi paneli (sağ, telefonda alttan açılır):** gerçek içerik, odak tuzağı, Esc ile kapanır,
  bağlantı olarak paylaşılabilir (`/#liman/takvim` gibi derin bağlantı).
- **HUD (sağ alt, mevcut):** bug, rozet, ses, dümen.
- **Bölge düğmeleri (alt):** Liman, Kamp, Volkan, Kale: klavyeyle tam gezilebilir.

## 9. Veri sözleşmesi (taslak)

Laravel tarafı ana sayfaya tek bir Inertia prop verir; sahne ve klasik görünüm aynı nesneyi kullanır:

```json
{
  "etkinlik": { "ad": "BAÜN Game Jam 2027", "asama": "basvuru",
                "asamalar": [{ "kod": "basvuru", "bas": "2027-02-10", "bit": "2027-02-28" }] },
  "liman":  { "kontenjan": { "programci": 16, "tasarimci": 8 }, "kosullar": "...", "sss": [] },
  "kamp":   { "atolyeler": [{ "baslik": "Oyun döngüsü", "egitmen": "...", "tarih": "2027-03-08" }] },
  "volkan": { "kurallar": "...", "temaZamani": "2027-04-02T18:00:00+03:00", "tema": null },
  "kale":   { "kriterler": [{ "ad": "Eğlence", "agirlik": 30 }], "oduller": [], "arsiv": [] },
  "oyuncu": null
}
```

`tema` zamanı gelene kadar sunucudan hiç gönderilmez (PLAN Faz 4: sorgu seviyesinde korunur).
`oyuncu` giriş yoksa null; varsa yalnız o kişinin rolü ve kendi durumu.

## 10. Mevcut olan / yapılacak

Var (tasarim/derleniyor, commit 5a8435d): açılış animasyonu, ada ve 4 bölge yapısı, kamera
kaydırma yolculuğu, tıklanabilir yapılar, bug avı, rozetler, dümen + yarış, havai fişek, ses,
hareket azaltma sürümü.

Yapılacak (önerilen sıra):
1. Diyalog sistemi ve bilgi paneli (üst katman; diyalog metni JSON'dan).
2. Etkileşim noktaları: bölge başına noktalar, parlama, raycast, kamera yakın planı.
3. Bölge derlenme durumu ve görsel geçişler (fener, ateş, volkan, kale kapısı).
4. Karakterler (Codex modülü: 5 low-poly yüzsüz figür, basit boşta animasyonu).
5. Aşama durumları (sahte veriyle 8 aşama, `?asama=jam` ile deneme).
6. Laravel/Inertia entegrasyonu (Faz 1 sonrası; o zamana kadar sahte JSON).
7. Klasik görünüm aynı veriden.

## 11. Açık sorular

- Karakterler konuşurken ses (ses.js ile sentezlenmiş kısa, anlamsız mırıltı) olsun mu?
- Derin bağlantılar `#liman/takvim` biçiminde mi, ayrı sayfa yolu (`/ada/liman`) mı?
- Hocanın beklediği "kurumsal" görünüm: klasik görünüm varsayılan mı, oyun mu? (Önerim: oyun varsayılan,
  klasik bir tık uzakta.)
