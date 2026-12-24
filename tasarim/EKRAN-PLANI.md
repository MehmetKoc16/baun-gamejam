# Ekran Planı — Game Jam platformu (2026-12-24)

## Özet
1. Dış yüz (ana sayfa, etkinlik listesi, arşiv) güçlü ve özgün. İçerisi ise aynı işi yapan düz form ve liste sayfaları.
2. En büyük eksik: "ben kimim, şimdi ne yapmalıyım" ekranı yok. Giriş yapan herkes Aktif oturumlar sayfasına düşüyor.
3. Katılımcının takım sayfasına menüden, etkinlik sayfasından ya da kamp sayfasından giden bağlantı yok; adresi bilmesi gerekiyor.
4. Takım sayfası 48 saat açık tutulacak ekran değil: sayaç, tema, profil formu, görevler ve teslim alt alta uzun bir sayfa.
5. Yeni bulgu: geri sayım arka plandaki sekmede geri kalır ve olduğundan FAZLA süre gösterir (`Takim.tsx`, `JamIzleme.tsx`). Önce bu düzelmeli.
6. Çözüm: `/panelim` (her rol için tek iş) + "Volkan vardiyası" jam ekranı + jüri, eğitmen ve organizatör için iş sırası.
7. Verinin çoğu servislerde hazır; asıl iş onu doğru sırada göstermek. Arka uç gereken yerler bölüm 4'te tek tek yazılı.
8. Şartname madde 25 rol paneli, açık/koyu tema ve kritik işlem onayını adıyla istiyor. Üçü de bugün yok.
9. Sıra: P1 Panelim ve gezinme → P2 jam ekranı → P3 onay penceresi → P4 form alanları → P5 koyu tema → diğerleri.
10. İki teslim kuralı boşluğu: dosyasız teslim kabul ediliyor; jüri sürümü seçmeyen takım jüriye gitmiyor (3.4). Yeni paket gerekmiyor.

Kısaltmalar: **[V]** veri bugün sayfada/serviste var · **[AU]** arka uç gerekir · **[?]** doğrulanmadı.
Görüntüler: `C:\Users\pc\AppData\Local\Temp\cxr\genel-2412\ekran\` (1440x900, yalnız ilk ekran).

---

## 1. Saha araştırması: alınan ilkeler
| Kaynak | Gördüğümüz | Bizdeki karşılığı |
|---|---|---|
| [GGJ el kitabı, etkinlik yapısı](https://global-game-jam.gitbook.io/ggj-manual/next-steps/structure-of-the-event) | Tema açılışı, ara yoklama, 2. gün boş proje sayfası açma, son gün erken yükleme | Oyun sayfası sonda değil başta açılmalı; ekran "sıradaki durak"ı göstermeli |
| [Devpost, teslim adımları](https://help.devpost.com/article/126-know-your-submission-steps) | Teslim sıralı adımlara bölünmüş; son adım gözden geçirme | Tek uzun form yerine hazırlık listesi + teslim |
| [Devpost, teslimi düzenleme](https://help.devpost.com/article/123-how-to-edit-a-submission) (arama özetinden) | Süre dolana kadar düzenlenir; taslak teslim sayılmaz | "Taslak, henüz teslim değil" açıkça yazılmalı |
| [Devfolio, jüri](https://guide.devfolio.co/docs/guide/online-judging) | Jüri atanan projeler arasında ok ile geçer, puan ve iç not girer | "Sonraki oyun" düğmesi; listeye dönme zorunluluğu yok |
| [Devfolio, organizatör](https://guide.devfolio.co/docs/guide/organizer-judging) | Genel ilerleme ve proje durumu canlı; giriş yapmamış jüri işaretli | Önce takılanlar, sonra tüm liste |
| [itch.io jam belgesi](https://itch.io/docs/creators/game-jams) (arama özetinden) | Başlangıç/bitiş penceresi, jüri ya da halk oylaması, isteğe bağlı topluluk | Pencere durumu her ekranda aynı yerde |
| [Ludum Dare, Wikipedia](https://en.wikipedia.org/wiki/Ludum_Dare) (arama özetinden) | Oylama, jam bittikten sonra ayrı bir aşama | "Süre doldu" son değil; ekran bir sonraki aşamaya dönüşmeli |

itch.io sayfası bağlantı hatasıyla açılmadı. ldjam.com ekranları ve Devpost jüri ekranı doğrulanamadı; bunlara dayanan karar yok.

---

## 2. Bugünkü ekranlar: rol rol

**Katılımcı** — "Takımıma gireyim, ne kadar kaldı, teslim ettik mi?"
- Giriş → `katilimci_oturumlar.png`: tarayıcı kimliği ve IP. Etkinlikle ilgili hiçbir şey yok.
- `katilimci_etkinlikler-...-bahar.png`: bağlantılar duvar, albüm, sonuçlar. Takım ve kamp yok (`Detay.tsx`; `jam_links` yalnız `results` ve `jury`).
- Üstteki tek büyük düğme "Başvuru yap", başvuru 24 Kasım'da kapanmış olsa da duruyor (`Detay.tsx` koşulsuz basıyor).
- Takıma götüren bağlantılar: teslim hatırlatma bildirimi (`services/bildirim.go`) ve yaratıcı girdi sayfası; o sayfaya da menüden yol yok. Yoksa adres elle yazılır.
- `...-takim.png`: ilk ekranın yarısı "Takım profilini düzenle" formu. Görevler aşağıda, teslim ise ayrı sayfada.
- Takımı henüz kurulmamış katılımcı `/takim` adresinde açıklama değil 404 görür (`resolveTeamAccess`).
- Ses kategorisinin etiketi yok; ekranda ham `ses` yazar (`Takim.tsx` `categoryLabels`).

**Jüri** — "Kaç oyunum kaldı, sıradakini aç, oyna, puanla."
- `juri_...-juri-oyunlar.png`: iki satır metin. Kapak, takım, son tarih ve ilerleme yok; sayfanın kalanı boş.
- `juri_...-oyunlar-1.png`: kapak görseli "kapak.png" adlı bir bağlantı. Puan serbest metin kutusu. Kriterler oyunun altında, oynarken görünmüyor.
- "Değerlendirme değişikliğe kapalı" yazıyor ama neden (süre mi doldu, onayladım mı) söylenmiyor.
- "Onayla" geri dönüşsüz, "Taslağı kaydet" ile aynı görünüyor ve onay sormuyor.

**Eğitmen / yardımcı eğitmen** — "Sıradaki dersim nerede, yoklamayı aç, kim yardım bekliyor?"
- `egitmen_...-kamp.png`: geçmiş ve gelecek dersler aynı ağırlıkta; "şimdi/sıradaki" yok.
- Yoklama açmak için ders → form → üç tarih kutusuna RFC3339 yazmak gerekiyor (`Kamp/Egitim.tsx`).
- `egitmen_...-destek.png`: ne kadar beklediği yazmıyor. "Üstlen" ile "Çözüldü" aynı ağırlıkta. Açıklar en yeni başta sıralı; en çok bekleyen dipte.
- `YoklamaOturumu.tsx`: QR 260 piksel; projeksiyon için küçük, tam ekran yok. Elle yoklamada her öğrenci ayrı form.

**Organizatör** — "Bugün ne takıldı, kime dokunmalıyım?"
- `mali_yonetim-etkinlikler-2.png`: 25 eş ağırlıkta bağlantı. Etkinliğin hangi aşamada olduğu, bekleyen iş sayısı yok.
- "Arşivle" vurgulu ana düğme ve onaysız; etkinliği salt okunur yapan bir eylem, günün en önemli işi gibi duruyor.
- `...-2-izleme.png`: altı takım eşit kart. Teslim etmemiş ya da saatlerdir sessiz takım öne çıkmıyor.
- `...-2-takimlar.png`: her üyenin altında iki açık form; 6 takımda 72 etiketsiz alan. Kurallar JSON.
- `...-2-basvurular.png`: süzgeç iyi, liste düz metin. Karar ve puan taranamıyor; kategori ham (`programci`).
- Ayarlar 22 satır, çoğu JSON (`Panel.tsx` `settingFields`).

**Mali yetkili organizatör** — Hakediş ve bütçe ayrı ekranlarda; "ödeme bekleyen kaç kişi" ana ekrana çıkmıyor.

**Sistem yöneticisi** — Menü en uzun hâline geliyor. Yetki bağlantıları şu an başka işte düzeltildiği için burada ele alınmadı.

**Başvuru sahibi** — Akış e-posta doğrulamasıyla ayrı yürüyor ve işliyor. Eksik: girişliyse durumunu ana ekranda görmek.

**Ziyaretçi** — En iyi durumda olan rol. Sorunlar:
- `Detay.tsx` altın renkli yıl rozeti ve "Açıklanan tema" yazısı açık etkinlik temasında okunmuyor: ölçülen kontrast 1,3–1,5 (gereken 4,5).
- `...-sonuclar.png`: sonuç açıklanmadan iki boş kutu; "sonuçlar şu tarihte" demiyor.
- Etkinliğe özel SSS yok; eğitmen ve organizatör tanıtımı yok (şartname 02).

**Ortak**
- Ortak bileşenler (`Kart`, `BosDurum`, `DurumRozeti`) 67 sayfadan yalnız 21'inde geçiyor; geri kalanı kendi kutusunu yazıyor.
- Hiçbir yerde onay penceresi yok (`confirm`, `<dialog>` araması boş).
- Tarih alanı üç biçimde: `datetime-local` (Görevler, Tarifeler, Hakedişler), RFC3339 metin (Eğitimler, Tema, Yoklama, etkinlik tarihleri), JSON içinde.
- Yerleşim telefonda taşmıyor (ölçülen tüm sayfalar 375 piksel). Sorun taşma değil, sayfa uzunluğu.

---

## 3. Olması gereken ekran haritası

### 3.1 Rol × aşama ("şimdi ne yapmalıyım" cümlesi)
| Rol | Başvuru (Liman) | Kamp (Kamp) | Game jam (Volkan) | Sonuç (Kale) | Arşiv |
|---|---|---|---|---|---|
| Başvuru sahibi | Başvurunu tamamla / bekleniyor | Daveti yanıtla | — | — | Yeni etkinlikler |
| Katılımcı | Daveti onayla | Sıradaki ders + yaratıcı girdi | **Jam ekranı** | Geri bildirim, oy, oyun sayfası | Sertifika |
| Eğitmen, yardımcı | — | Sıradaki ders, yoklama, sorular | Destek sırası | Hakedişim | Sertifika |
| Jüri | — | — | Bekle: teslim tarihi | **Puanlama sırası** | Sertifika |
| Organizatör | Puan ve karar bekleyenler | Davet, devam riski, eksik girdi | **Takılan takımlar** | Eksik jüri, sonuç | Salt okunur özet |
| Mali yetkili | Sponsor, bütçe | Onay bekleyen süre | aynı | Ödeme bekleyen | Rapor |
| Sistem yöneticisi | Etkinlik ve hesaplar | aynı | aynı | aynı | aynı |
| Ziyaretçi | Etkinlik sayfası, başvur | Takvim özeti | Tema, duvar | Oyunlar, halk oyu | Arşiv |

### 3.2 PANELİM (`/panelim`) — girişten sonra herkes
- **Amaç:** beş saniyede "hangi etkinlik, hangi aşama, benim tek işim". Oturumlar sayfası hesap menüsüne taşınır.
- **Üstte:** durum cümlesi + tek düğme + son tarih. Onayladığın "tek fiş" ilkesi (durum, tek iş, tarih); biçimi buraya özgü: ada rotası.
- **Sıra:** rota şeridi → tek iş → sıradaki 3 olay → okunmamış duyurular → diğer etkinlik ve roller.
- **Birincil eylem:** role ve aşamaya göre bir tane (tablo 3.1). İki rolü olan kişide son tarihi yakın olan öne geçer, diğeri altta satır olur.

```
┌ BAÜN Game Jam 2026 Bahar ─────────────── Katılımcı · Piksel Kıvılcım ┐
│  Liman ●━━━━━━ Kamp ●━━━━━━ Volkan ◉━ ─ ─ ─ ─ Kale ○                 │
│  bitti          bitti        20 sa kaldı       29 Aralık             │
│                                                                      │
│  Oyununuz taslakta, henüz teslim edilmedi.                           │
│  [ Jam ekranını aç ]              Son teslim: 26 Aralık Cmt 14:59    │
├──────────────────────────────────────────┬───────────────────────────┤
│ SIRADAKİ                                 │ DUYURULAR (2 yeni)        │
│ 18:00  Oyun testi saati                  │ Salon gece açık           │
│ Yarın  Teslim kapanışı                   │ Yemek 19:30               │
├──────────────────────────────────────────┴───────────────────────────┤
│ Diğer: 2025 Kış (arşiv) · sertifikan hazır →                         │
└──────────────────────────────────────────────────────────────────────┘
```
- **Boş:** rolü yoksa "Henüz bir etkinlikte değilsin" + başvurusu açık etkinlik. **Süre doldu:** cümle sonraki aşamaya döner.
- **Yükleniyor:** sunucudan dolu gelir, iskelet gerekmez. **Hata:** mevcut `Error.tsx`.
- **Telefon:** rota tek satır ("Volkan · 3/4"), tek iş ve düğme ilk ekranda, gerisi altta.
- "Sıradaki" satırları yalnız gerçek kayıtlardan gelir (ders, görev tarihi, etkinlik tarihi). Örnekteki "oyun testi" için veri yok; o satır ancak duyuru olarak girilirse görünür.

### 3.3 GAME JAM ANI (`/etkinlikler/{slug}/takim`) — "Volkan vardiyası"
- **Amaç:** 48 saat açık kalacak tek ekran. Üç soruya kaydırmadan cevap: ne kadar kaldı, kim ne yapıyor, teslim güvende mi.
- **Ayırt edici parça:** vardiya çizgisi. Jam başından teslime uzanan tek çizgi; üstünde devlog, destek ve teslim noktaları, "şimdi" işareti. Süre uzarsa çizgi uzar.
- **Sıra:** sayaç + çizgi → teslim durumu → görevler → devlog → destek → tema, kurallar, girdiler → takım profili (kapalı).
- **Birincil eylem duruma göre tektir:** oyun kaydı yok → "Oyun sayfasını aç"; taslak → "Eksikleri tamamla"; hazır → "Teslim et"; teslim edildi → "Yeni sürüm hazırla".

```
┌ PİKSEL KIVILCIM ·  tema: Zamanın Kıyısında ▾      Arda  Miray  +2     ┐
│                                                                      │
│   19:42:08            teslime kaldı · Cmt 14:59                      │
│   başladı ├──•──•────!───•───•──────◉ şimdi ─ ─ ─ ─ ─ ─ ─ ┤ teslim   │
│              devlog  destek  v1 teslim                               │
├───────────────────────────────────────────┬──────────────────────────┤
│ ŞU AN YAPILAN                             │ TESLİM                   │
│  ◐ Zaman geri sarma      Arda      [Bitti]│ v1 teslim edildi         │
│  ◐ Karakter animasyonu   Miray     [Bitti]│ v2 taslak: teslim DEĞİL  │
│ SIRADA                                    │ ✓ Başlık ve açıklama     │
│  ○ Ses efektleri         boşta      [Al]  │ ✓ Kapak                  │
│  + görev yaz, Enter                       │ ✗ Oynanış talimatı       │
│ BİTEN (7) ▸                               │ ✗ Oyun dosyası/bağlantı  │
├───────────────────────────────────────────┤ Jüri sürümü: v1          │
│ DEVLOG   [ Ne değişti?            Ekle ]  │ [ Eksikleri tamamla ]    │
│ 14:20 Miray  Zıplama düzeldi              ├──────────────────────────┤
│ 12:05 Arda   İlk bölüm oynanıyor          │ YARDIM  [ Eğitmen çağır ]│
│                                           │ Shader sorusu · 35 dk    │
│ Kurallar ▸  Yaratıcı girdiler ▸           │ Zeynep üstlendi          │
└───────────────────────────────────────────┴──────────────────────────┘
```
| Durum | Ne görünür |
|---|---|
| Jam başlamadı | Çizgi boş, sayaç "başlamaya"; tema yerinde "açılış: tarih"; görev ve girdiler çalışır |
| Tema açılışı geldi | Tema büyük gösterilir; sayfa kendini yeniler, F5 gerekmez |
| Son 3 saat | Sayaç altın renge döner; teslim sütunu öne geçer. Son 30 dakikada tek satır uyarı; yanıp sönme yok |
| Süre uzatıldı | Çizgi uzar, "Süre 2 saat uzatıldı" bandı |
| Süre doldu | Sayaç yerine "Teslim kapandı · jüriye giden: v1"; teslim ya da jüri seçimi yoksa bunu açıkça söyler. Sonraki tarih: sonuçlar |
| Takım yok | 404 yerine "Takımlar henüz kurulmadı" + yaratıcı girdi eksiği [AU] |
| Boş görev / devlog | "İlk görevi yaz: 5 dakikada bitecek kadar küçük olsun" |
| Bağlantı koptu | "Son güncelleme 14:32 · bağlantı yok"; sayaç işlemeye devam eder, yazılan metin silinmez |
| Arşiv | Salt okunur, giriş alanları gizli |
| Organizatör bakıyor | Aynı ekran, düğmesiz; üstte "Takımlara dön" |

- **Telefon:** sayaç ve teslim durumu üstte yapışkan ince bant; gövdede yalnız "şu an" ve "sırada". Altta dört eylem: Görev · Devlog · Yardım · Teslim.
- **Sayaç kuralı:** her saniye 1000 düşmek yerine `son tarih − (Date.now() + sunucu farkı)`. Chrome gizli sekmede zamanlayıcıyı dakikada bire kadar seyreltebiliyor ([kaynak](https://developer.chrome.com/blog/timer-throttling-in-chrome-88)); bugünkü kod bu yüzden geri kalır.
- **Yenileme:** `usePoll` ile 60 sn'de bir yalnız `workspace`. Yarım yazılmış forma dokunmamalı (kabul ölçütünde).
- "Etkinlikten ayrıl" bu ekrandan çıkar, takım ayarlarında onay penceresiyle durur.

### 3.4 OYUN TESLİMİ (`/takim/{id}/oyun`)
- **Amaç:** eksiksiz teslim. Uzun form yerine dört bölüm: Tanıtım → Oynanış → Dosyalar → Ekip; sağda aynı hazırlık listesi.
- **Birincil:** "v2 olarak teslim et"; onay penceresi jüriye hangi sürümün gideceğini söyler.
- Dosya türü seçip yüklemek yerine her tür için ayrı satır (kapak, görüntü, kaynak, derleme, HTML5): boyut sınırı, yükleme yüzdesi, değiştir/kaldır.

```
Tanıtım ✓   Oynanış !   Dosyalar !   Ekip ✓        19:42:08
┌ DOSYALAR ─────────────────────────────┐ ┌ v2 TASLAK ──────────┐
│ Kapak        kapak.png 340 KB [Değiştir]│ │ 2 eksik kaldı     │
│ HTML5 paketi ▓▓▓▓▓▓░░░ %64      [İptal]│ │ [ v2'yi teslim et ]│
│ Derleme      en çok 15 MB .zip  [Seç] │ │ Jüri sürümü: v1    │
└───────────────────────────────────────┘ └─────────────────────┘
```
- **Durumlar:** süre dolunca form alanları gizlenir, teslim edilen sürümler kalır. Yükleme düşerse dosya satırında hata + "Yeniden dene".
- **Kural boşluğu 1:** `SubmitGameVersion` yalnız taslağın varlığına bakıyor; oyun dosyası ya da bağlantısı olmadan teslim kabul ediliyor. Sunucuda "en az biri" kuralı eklenmeli [AU]; eklenene kadar liste "zorunlu" değil "önerilir" demeli.
- **Kural boşluğu 2:** teslim, jüri sürümünü seçmiyor; takım ayrıca seçmeli ve süre dolunca seçemiyor. Seçmeyi unutan takımın oyunu, organizatör seçene kadar jüriye gitmez. Ekran "Jüriye giden sürüm: YOK" uyarısını göstermeli; daha iyisi ilk teslimde kendiliğinden seçmek [AU].
- **Telefon:** bölümler alt alta kapanır; teslim düğmesi altta sabit.

### 3.5 JÜRİ — puanlama sırası (`/juri/oyunlar`) ve puanlama (`/juri/oyunlar/{id}`)
- **Amaç:** kalan işi bitirmek. Üstte "5 oyundan 2'si bitti · son gün 29 Aralık" ve tek düğme "Sıradaki: Kuzeyin Yankısı".
- **Sıra:** yarım kalan taslak → başlanmamış → onaylanan (soluk).

```
2 / 5 onaylandı ▓▓▓▓░░░░░░      Son gün 29 Aralık 14:59
SIRADAKİ
┌──────────────┐ Kum Saati Kaçışı          Taslak: 2/4 kriter
│    kapak     │ Zamanı geri sararak ilerlenen bulmaca
└──────────────┘ [ Kaldığım yerden devam et ]
Bekleyen    Kuzeyin Yankısı                 başlanmadı
Onaylanan   Yankı ✓    Pas ✓
```
```
← Sıra   Kum Saati Kaçışı · v1                    2/5   Sonraki →
┌ OYUN ─────────────────────────┐ ┌ PUAN ───────────────────────┐
│ [ oyun alanı / tam ekran ]    │ │ Tema uyumu %25              │
│                               │ │ 0 ──────────●── 10   [8,0]  │
│ Nasıl oynanır: yön tuşları, R │ │ Geri bildirim [ ... ]       │
│ Görüntüler ▸  Bağlantılar ▸   │ │ Mekanik %30  ...            │
└───────────────────────────────┘ │ Ağırlıklı ön puan: 7,85     │
                                  │ [Taslağı kaydet]  [Onayla…] │
                                  └─────────────────────────────┘
```
- **Puan alanı:** sürgü + sayı kutusu, sınırlar kriterden [V]. "Onayla…" özet penceresi açar: puanlar, "sonra değiştiremezsin".
- **Durumlar:** atama yok → "Atama yapılınca bildirim gelir"; kilitli → nedeni yazılır (onayladın / süre doldu); HTML5 yoksa indirme ve video öne geçer; kaydedilmemiş değişiklikle ayrılırken uyarı.
- **Telefon:** oyun üstte, puan altta; HTML5 oyunlar için "bilgisayarda oynaman önerilir". Jüriye kimlerin puanladığı gösterilmez.

### 3.6 EĞİTMEN — bugün (Panelim + `/kamp`, `/destek`)
- **Birincil:** ders saatine yakınsa "Yoklamayı başlat", değilse jam sırasında "Sıradaki talebi üstlen".

```
SIRADAKİ DERS  Oyun tasarımı · B-204 · 14:00 (35 dk sonra)
[ Yoklamayı başlat ]   Materyal ekle   Sorular (2 cevapsız)
YARDIM BEKLEYEN 3
 1 sa 10 dk  Kuzey Yıldızı   Shader performansı        [Üstlen]
    35 dk    Yankı Atölyesi  Ses gecikmesi             [Üstlen]
BENDE 1      Piksel Kıvılcım  Çarpışma     [Çözüldü]
Hakediş: 4 saat onaylı · ödeme bekliyor →
```
- **Yoklama:** süre seçimi "şimdi – 15 dk – geç eşiği 5 dk"; tarih yazmak yok. QR için "Projeksiyon" görünümü (siyah-beyaz büyük kod, sayaç, katılan/toplam).
- **Elle yoklama:** tek tablo, satırda dört seçenek; gerekçe yalnız var olan kayıt değişince açılır.
- **Boş:** "Bekleyen talep yok". **Süre doldu:** QR kapanınca "Yoklama kapandı, 21/24" ve eksikler. **Telefon:** talep satırı tek dokunuşla üstlenilir.

### 3.7 ORGANİZATÖR — şu an takılanlar (`/yonetim/etkinlikler/{id}`)
- **Amaç:** bağlantı dizini yerine müdahale listesi. Onayladığın "şu an takılanlar" ilkesi.
- **Sıra:** aşama şeridi → takılanlar (aşamaya göre) → bu aşamanın araçları → tüm araçlar (gruplu, kapalı). Etkinlik bilgileri, üyeler, ayarlar ve kontenjan ayrı "Kurulum" sayfasına gider.

```
Liman ● ━ Kamp ● ━ Volkan ◉ ━ Kale ○        19:42:08  [Süreyi uzat…]
TAKILANLAR
! 2 takım hiç teslim etmedi     Yankı, Pas          [Takımlara yaz]
! 1 destek talebi 1 sa bekliyor Kuzey Yıldızı       [Ata]
! 3 değerlendirme eksik         son gün 29 Aralık   [Hatırlat]
✓ Tema açıklandı · yoklamalar kapalı
TAKIMLAR           görev      son devlog    teslim
Yankı Atölyesi     ▓░░ 1/6    9 sa önce     taslak yok     ← en riskli üstte
Piksel Kıvılcım    ▓▓▓ 5/6    20 dk önce    v1 · jüri
BU AŞAMADA  Tema ve süre · Takımlar · Destek · Duyuru     Tüm araçlar ▸
```
- **"Riskli" tanımı ekranda yazılı olmalı:** teslim yok > açık destek > en eski devlog. Gizli puan üretme.
- "Takımlara yaz" bugün yapılamaz: duyuru rol bazlı, takım hedefi yok [AU]. İlk sürümde katılımcı duyurusuna gider.
- **Boş:** "Takılan iş yok" + sıradaki etkinlik tarihi. **Süre doldu:** liste jüri ve yayın işlerine döner. **Hata:** bir sayaç hesaplanamazsa yalnız o satır "alınamadı" der.
- **Telefon:** yalnız takılanlar ve sayaç; takım tablosu satır satır. "Arşivle" ve "Yayınla" Kurulum sayfasında, onaylı.
- **Mali yetkili** ek satır görür: "4 hakediş ödeme bekliyor". Yetkisiz organizatörde satır hiç çıkmaz.

### 3.8 Diğer ekranlar
| Ekran | Ne değişmeli |
|---|---|
| Takımlar | Kural için sayı alanları (takım sayısı, kategori başına kişi). Üye satırında tek "Değiştir" → pencere: taşı / çıkar + gerekçe |
| Başvurular | Düz metin yerine tarama tablosu: ad, kategori, sınıf, GNO, puan, karar rozeti; süzgeçler kalır |
| Etkinlik sayfası | Düğme aşamaya göre: başvur / başvurum / jam ekranım / oyunlar. SSS, ekip, program eklenir |
| Sonuçlar | Açıklanmadan önce tarih ve geri sayım; sonra podyum ve oyunlar |
| Profil | Yok. Ad görünümü, telefon, GitHub, bildirim tercihi; parola ve oturumlar aynı sayfada bölüm |
| Bildirimler | Etkinliğe göre grupla; satırın tamamı tıklanınca açılsın ve okundu olsun |
| QR yoklama (telefon) | Akış iyi (tek düğme). Başarı ekranı tam sayfa ve net: "Katıldın · 14:03" |
| Yemek ve çalışma alanı | Yok. Küçük iki tablo: öğün (tarih, tür, kişi sayısı), alan (ad, kapasite, takım) |

---

## 4. Veri var mı?
| İhtiyaç | Durum | Yer |
|---|---|---|
| Jam: sayaç, tema, üyeler, görev, devlog, destek, kurallar, girdiler | [V] | `services/jam_takim.go` `TeamWorkspace` |
| Jam: görev son tarihi | [V] kayıt ve görünümde var, formda alan yok | `jam_calisma.go` `TeamTaskView`, `handlers/jam/teslim.go` `TaskStore` |
| Jam: oyun özeti | [V] durum, sürüm sayısı, jüri seçimi | `loadTeamGameSummary` |
| Jam: teslim zamanı (çizgi), hazırlık listesi, duyuru, sonuç tarihi | [AU] küçük: özet genişletilir | aynı fonksiyon |
| Takımı olmayan katılımcı durumu | [AU] küçük: 404 yerine durum | `resolveTeamAccess` |
| Teslim ekranı: taslak, sürümler, dosyalar, izinler | [V] | `jam_oyun.go` `TeamGameWorkspace` |
| Panelim: kullanıcının etkinlikleri ve rolleri | [AU] yok; `Managed` yalnız organizatör | yeni servis |
| Panelim: bildirimler | [V] | `bildirim.go` `Mine` |
| Panelim: başvuru durumu | [AU]; başvuru ekranı ayrı e-posta oturumu kullanıyor, hesapla eşleme netleşmeli [?] | `services/basvuru.go` |
| Jüri: liste, durum, ilerleme sayısı | [V] sayılar listeden çıkar | `MyJuryGames` |
| Jüri: listede kapak, takım, son tarih, kaç kriter | [AU] küçük | `JuryGame` |
| Jüri: kriter sınırları, kapak, sürüm | [V] puanlama sayfasında | `JuryReview` |
| Jüri: kilit nedeni | [AU] küçük; tek `locked` alanı iki nedeni birleştiriyor | `JuryReview` |
| Eğitmen: dersler, benim derslerim | [V] | `kamp.go` `Schedule` |
| Eğitmen: destek sırası, bekleme süresi | [V] `created_at` var; sıralama değişimi [AU] küçük | `SupportQueue` |
| Eğitmen: tüm derslerde cevapsız soru sayısı | [AU]; bugün ders ders | `TrainingDetail` |
| Eğitmen: hakediş | [V] | `Kamp/Hakedisim.tsx` |
| Organizatör: takım, görev, devlog, destek, teslim | [V] | `JamMonitoringOverview` |
| Organizatör: jüri eksikleri | [V] | `JuryAssignmentOverview` |
| Organizatör: davet, boş kontenjan, süresi dolan | [V] | `kabul.go` `Overview` |
| Organizatör: görevler, gecikenler | [V] | `organizator_gorev.go` `Page` |
| Organizatör: hepsi tek ekranda | [AU] orta: mevcut servisleri toplayan salt okunur özet | yeni servis |
| Profil düzenleme, SSS, yemek, çalışma alanı | [AU]; `faqs` ve `meal_plans` yalnız `veritabani/sql` taslağında, migrasyonda yok | yeni |
| Envanteri takıma verme | [V] | `services/envanter.go` |

---

## 5. Ortak kurallar
**Gezinme.** Üst menü en çok dört öğe: Panelim · Etkinliğim (varsa) · Yönetim (yetkiliyse) · Bildirimler. Ad düğmesi hesap menüsünü açar: Profil, Sertifikalarım, Oturumlar, Parola, Tema, Çıkış. Etkinlik içinde ikinci satır o etkinliğin sekmeleridir (`Sekmeler` hazır). Sayfa başındaki altı çizili bağlantı yığınları kalkar. Telefonda aynı öğeler mevcut menüde.

**Form alanları.**
| Bugün | Yerine |
|---|---|
| RFC3339 metin | `TarihSaat` bileşeni: `datetime-local` + "Europe/Istanbul". **Dikkat:** hazır `localDateToISO` tarayıcı saatini kullanır; etkinlik saat dilimi farklıysa kayar. Dönüşüm etkinlik dilimiyle yapılmalı |
| JSON ayarlar | Tipine göre alan: sayı, aç/kapa, etiket listesi, sıralı liste. Gönderim aynı `ayarlar` adresine JSON üretir; sunucu doğrulaması değişmez |
| Kategori anahtarı (`programci`) | Tek etiket sözlüğü: programcı, tasarımcı, ses |
| "Kullanıcı numarası" listesi | Etkinlik organizatörlerinden işaretleme |
Etiket her zaman `Alan` ile bağlı; yer tutucu etiket değildir. Hata alanın altında, sayfa başında ilk hataya bağlantı.

**Onay penceresi.** Yerleşik `<dialog>` ile tek `OnayPenceresi`: ne olacak, kaç kişi etkilenir, geri alınır mı. Düğme eylemi söyler ("Etkinliği arşivle"), "Evet" demez. Odak "Vazgeç"te başlar, Esc kapatır.
Gereken yerler: yayınla, arşivle, rol geri al, seçimi onayla, davet gönder, eğitim iptal, yoklama iptal, takım uygula / birleştir / çıkar, süre uzat, oyunu teslim et, oyunu yayınla, jüri onayı, sonuç hesapla, sertifika üret / iptal, hakediş onayı ve ödeme, etkinlikten ayrıl. Görev durumu ya da taslak kaydı gibi geri alınabilir işlerde SORMA.

**Geri bildirim.** Başarı: `flash.notice` + yapılan işin yanında. Hata: ne oldu + ne yapmalı. Boş durum: `BosDurum` + bir sonraki adım. Yükleme yalnız dosyada yüzde gösterir.

**Erişilebilirlik.** Sayaç her saniye okunmaz; yalnız eşiklerde `aria-live` (3 saat, 30 dk, doldu). Durum renk + sözcükle. Vardiya çizgisinin metin karşılığı listesi olur. Dokunma alanı en az 44 piksel (bugünkü taban 40). `prefers-reduced-motion` uygulanır. Etkinlik temasında sabit altın yazı yerine temanın metin rengi.

**Koyu tema.** Panel zaten renk değişkenleri kullanıyor (`app.css` `@theme`). `html[data-tema="koyu"]` altında aynı değişkenler gece tonlarına çevrilir; sayfa sayfa sınıf yazılmaz. Seçenek: sistem / açık / koyu. Dikkat edilecekler: `text-white` ve doğrudan yazılmış renkler, `Grafik.tsx`, QR kodu (her zaman beyaz zemin). Yanıp sönmemesi için tema çerezden sunucuda basılmalı; satır içi betik yeni güvenlik başlıklarıyla çakışabilir [?].

**Görsel dil.** Dört bölge adı ve gece adası yalnız anlam taşıdığı yerde: rota şeridi, vardiya çizgisi, aşama rozeti. Bölümler ince çizgi ve boşlukla ayrılır; kart yalnız tek iş ve teslim durumu için. Sayaç ve sayılar `font-mono`.

---

## 6. Uygulama paketleri
Büyüklük: K küçük · O orta · B büyük. Her pakette 1440 ve 375 piksel ekran görüntüsü + ilgili özellik testleri şart.

| # | Paket | Dokunulan yerler | Arka uç | Şartname | Boy |
|---|---|---|---|---|---|
| P1 | Panelim + gezinme | yeni `Panelim.tsx`, `Kimlik.tsx` Shell, yeni servis/handler, `web.go`, `kimlik.go`, `anasayfa.html`, yönlendirme testleri | Evet | 25 rol paneli; UI/UX | O |
| P2 | Jam ekranı | `Jam/Takim.tsx` (parçalara böl), yeni `Sayac.tsx`, `VardiyaCizgisi.tsx`, `JamIzleme.tsx` sayacı, `jam_takim.go`, `jam_calisma.go` | Küçük | 11, 25 | B |
| P3 | Onay penceresi | `Arayuz.tsx`, onay listesindeki sayfalar | Hayır | 25 "kritik işlem onayları" | O |
| P4 | Tarih ve ayar alanları | yeni `Alanlar.tsx`, `Etkinlik.tsx`, `Panel.tsx`, `Tema.tsx`, `Egitimler.tsx`, `Kamp/Egitim.tsx`, `Takimlar.tsx` kuralı | Hayır | 20, 25 | O |
| P5 | Koyu tema | `app.css`, `app.html`, hesap menüsü, `Grafik.tsx` | Küçük | 25 "açık/koyu tema" | K–O |
| P6 | Jüri sırası ve puanlama | `Juri/Oyunlarim.tsx`, `Juri/Degerlendir.tsx`, `jam_juri_degerlendirme.go` | Küçük | 13 | O |
| P7 | Organizatör: takılanlar | `Panel.tsx` (Kurulum ayrılır), `JamIzleme.tsx`, yeni özet servisi | Evet | 11, 19 | B |
| P8 | Oyun teslimi | `Jam/Oyun.tsx`, `jam_oyun.go` | Küçük | 12, 25 yükleme ilerlemesi | O |
| P9 | Takımlar + başvuru tablosu | `Takimlar.tsx`, `Basvurular.tsx` | Hayır | 04, 10, 25 | O |
| P10 | Eğitmen + yoklama | `Takvim.tsx`, `Destek.tsx`, `YoklamaOturumu.tsx`, `Kamp/Egitim.tsx` | Küçük | 06, 08 | O |
| P11 | Etkinlik sayfası + SSS | `Etkinlik/Detay.tsx`, `Sonuclar/Sayfa.tsx`, SSS migrasyonu ve yönetimi | Evet | 02 | O |
| P12 | Profil | yeni sayfa, `kimlik.go` | Evet | 01 profil düzenleme | O |
| P13 | Yemek ve çalışma alanı | yeni migrasyon, servis, sayfa | Evet | 17, 10 | O |

**Kabul ölçütleri**
- **P1:** her demo rolü girişte kendi tek işini görür; katılımcı jam ekranına 1 tıkla gider; organizatörde menü 1440 ve 1024'te tek satır; başkasının etkinliği görünmez (test).
- **P2:** sekme 10 dk arka planda kaldıktan sonra sayaç gerçekle en çok 1 sn farklı; süre uzatma 60 sn içinde yansır; yenileme yarım yazılmış devlogu silmez; 375x812'de kalan süre ve teslim durumu ilk ekranda; takımsız katılımcı 404 görmez; tema erken sızmaz (mevcut test geçer).
- **P3:** listedeki her eylem pencere açar; klavyeyle açılır, kapanır, odak geri döner; "Vazgeç" istek göndermez.
- **P4:** arayüzde "RFC3339" ve "JSON" sözcüğü kalmaz; farklı saat dilimindeki tarayıcıda kaydedilen saat aynı kalır; bozuk değer yine sunucuda reddedilir.
- **P5:** seçim sayfa değişiminde ve yeniden girişte korunur; açılışta beyaz parlama yok; metin kontrastı en az 4,5; kamusal sayfalar değişmez.
- **P6:** jüri listeye dönmeden sıradaki oyuna geçer; onay özet gösterir; kilit nedeni yazar; başka jürinin puanı görünmez (mevcut test geçer).
- **P7:** teslimsiz takım en üstte; her takılan satırın çalışan bir eylemi var; mali yetkisi olmayan mali satırı görmez.
- **P8:** dosyasız ve bağlantısız teslim reddedilir; teslim eden takımın jüri sürümü boş kalmaz; eksikler teslimden önce görünür; yükleme yüzdesi çıkar; süre sonrası teslim sunucuda reddedilmeye devam eder.
- **P9:** Takımlar sayfasında etiketsiz alan 0 (bugün 72); üye başına açık form yok.
- **P10:** yoklama 2 tıkla açılır; QR projeksiyonda tam ekran; en çok bekleyen talep üstte.
- **P11:** başvuru kapalıyken "Başvuru yap" çıkmaz; SSS panelden yönetilir; etkinlik temasında kontrast en az 4,5.
- **P12:** kullanıcı yalnız kendi profilini değiştirir (test). **P13:** kapasiteyi aşan alan tahsisi reddedilir (test).

**Sıra notu:** P1 → P2 → P3 en görünür fark. P8'deki iki kural boşluğu puan değil doğruluk işidir; ekranı beklemeden kapatılabilir. P2 içindeki sayaç düzeltmesi tek başına küçük ve hemen yapılabilir. P7, P1'deki gezinmeye dayanır. `Panel.tsx`, `kimlik.go`, `web.go`, `anasayfa.html` şu an başka işte değişiyor; P1, P4 ve P7 o iş bitip birleşince başlamalı.

**Demo notu:** örnek veride Bahar etkinliğinin jam penceresi 4 gün (−2/+2 gün, `ornek_veri_etkinlikler.go`), oysa etkinlik 48 saat olarak anlatılıyor. Yerelde veri eskiyince sayaç "Süre doldu" ve jüri kilitli görünüyor. Canlıda bugün pencere açık (26 Aralık 14:59'a kadar). Savunmadan hemen önce veri yenilenmeli.

### Yapmayalım
- Yeni bileşen kütüphanesi, sürükle-bırak görev panosu, takım içi sohbet: süre yer, puan getirmez; takımlar zaten kendi sohbetini kullanıyor (varsayım).
- Panel içine 3B ada ya da oyun: 48 saat açık ekranda pil ve dikkat tüketir. Ada ana sayfada kalsın.
- Her rol için ayrı tasarım dili: tek iskelet kuralı, farklı içerik ve iş sırası.
- Ana ekrana süs grafikleri: istatistik sayfası var; panelde yalnız eylem gerektiren sayı.
- Reverb'e bağımlı canlı jam ekranı: canlı yayın sunucusu her ortamda yok; yoklamayla yenileme yeterli.
- Yapay "sağlık puanı", rozet, seviye: verisi yok.
- Tüm sayfaları bir seferde baştan yazmak: kalan sayfalar dokunuldukça ortak bileşene geçer.

### Doğrulanamayanlar
- Girişli sayfaların telefon görünümü görülmedi; yalnız genişlik ölçümü var. Canlıda telefon boyunda etkinlik listesi ve etkinlik sayfası görüldü.
- Görüntüler ilk ekranla sınırlı; alt bölümler koddan okundu. Kullanıcı testi yapılmadı.
- Sayaç kayması koddan ve Chrome belgesinden çıkarıldı, sekmede ölçülmedi.
