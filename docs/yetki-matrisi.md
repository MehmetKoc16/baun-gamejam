# Yetki matrisi

Tehditlerin güncel hâli: [tehdit-analizi.md](tehdit-analizi.md).

**Varsayımlar:** Yetkiler sunucuda, her istekte kullanıcı rolü + etkinlik ataması + kaynağın sahibi/takımı üzerinden denetlenir. Birden fazla rolü olan kullanıcı, yalnızca ilgili etkinlikteki atamasına göre yetki alır. Bir kullanıcının sistem yöneticisi olması, etkinlik verisini kendiliğinden görme veya değiştirme yetkisi vermez.

Kısaltmalar: **T** = tüm sistem; **E** = atandığı etkinlik; **K** = yalnız kendi kaydı; **Tk** = yalnız kendi takımı; **Z** = kapsamı tabloda belirtilen zaman veya durum koşuluna bağlı yetki. Bir hücrede birden fazla kısaltma, bu kapsamların birlikte geçerli olduğunu belirtir. **—** = yetki yok. “Kendi kaydı” başvuru, kullanıcı, yoklama, hakediş veya puan gibi eyleme konu kaynağın sahibine aittir.

## Eylemler

### Etkinlik, tema ve başvuru

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Etkinlik oluştur | T | — | — | — | — | — | — | — |
| Etkinlik düzenle | T | E | — | — | — | — | — | — |
| Etkinlik yayınla | T | E | — | — | — | — | — | — |
| Etkinlik arşivle | T | E | — | — | — | — | — | — |
| Tema düzenle | T | E, Z | — | — | — | — | — | — |
| Başvuru formu ayarla | T | E, Z | — | — | — | — | — | — |
| Başvuru yap | — | — | — | — | — | — | K, Z | — |
| Başvuru düzenle | T | E | — | — | — | — | K, Z | — |
| Başvuru gör | T | E | — | — | — | — | K | — |
| Transkript indir | — | E | — | — | — | — | K | — |

### Değerlendirme, seçim ve kabul

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Aday puanla | — | E | — | — | — | — | — | — |
| Adaya özel not al | — | E | — | — | — | — | — | — |
| Başka organizatörün notunu gör | — | E, koşullu | — | — | — | — | — | — |
| Seçim kararı ver | — | E | — | — | — | — | — | — |
| Kabul daveti gönder | — | E | — | — | — | — | — | — |
| Kabul davetine yanıt ver | — | — | — | — | — | K | K | — |

### Eğitim, materyal, soru ve yoklama

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Eğitim planla/düzenle | T | E | E, atandığı eğitim | E, atandığı eğitim | — | — | — | — |
| Materyal yükle | T | E | E, atandığı eğitim | E, atandığı eğitim | — | — | — | — |
| Materyal indir | T | E | E, atandığı eğitim | E, atandığı eğitim | — | E, erişime açık materyal | — | — |
| Eğitimde soru sor | — | E | E, atandığı eğitim | E, atandığı eğitim | — | K, E | — | — |
| Soruya cevapla | — | E | E, atandığı eğitim | E, atandığı eğitim | — | — | — | — |
| Yoklama al | — | E | E, atandığı eğitim | E, atandığı eğitim | — | — | — | — |
| Yoklama düzelt | — | E, gerekçe ve denetim kaydıyla | E, atandığı eğitim, gerekçe ve denetim kaydıyla | E, atandığı eğitim, gerekçe ve denetim kaydıyla | — | — | — | — |
| Kendi devamını gör | — | E | K | K | — | K | — | — |

### Ücret, hakediş, yaratıcı girdi ve takım

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Ücret tarifesi tanımla | — | E, Z | — | — | — | — | — | — |
| Gerçekleşen süre onayla | — | E, Z | — | — | — | — | — | — |
| Hakediş gör (kendi) | — | E | K | K | — | — | — | — |
| Hakediş gör (başkası) | — | E, mali yetki | — | — | — | — | — | — |
| Ödeme işaretle | — | E, mali yetki, Z | — | — | — | — | — | — |
| Yaratıcı girdi gir | — | — | — | — | — | K, Z | — | — |
| Yaratıcı girdi gör | — | E | — | — | — | Tk, takım kurulana kadar — | — | — |
| Takım oluştur/değiştir | — | E, Z | — | — | — | — | — | — |
| Takım çalışma alanı | — | E | — | — | — | Tk | — | — |

### Game Jam, teslim ve jüri

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Game Jam temasını gör | T, Z | E, Z | E, Z | E, Z | E, Z | E, Z | — | — |
| Oyun teslim et | — | E, denetim amaçlı | — | — | — | Tk, Z | — | — |
| Sürüm kesinleştir | — | E, operasyon yetkisi | — | — | — | Tk, Z | — | — |
| Oyun yayınla | T | E, Z | — | — | — | — | — | — |
| Jüri puanı ver | — | E, yetkili atama varsa | — | — | E, kendi atandığı oyunlar | — | — | — |
| Kendi jüri puanını düzenle | — | E, onay öncesi | — | — | E, kendi puanı, onay öncesi | — | — | — |
| Başka jürinin puanını gör | — | E, yetkili atama varsa | — | — | — | — | — | — |
| Sonuçları gör (açıklanmadan önce) | T | E | — | — | — | — | — | — |
| Sonuçları gör (açıklandıktan sonra) | T | E | E, kamuya açıklananlar | E, kamuya açıklananlar | E, kamuya açıklananlar | E, kamuya açıklananlar | — | E, kamuya açıklananlar |
| Halk oyu ver | — | — | — | — | — | E, Z | — | E, Z |

### Medya, sertifika, bütçe ve yönetim

| Eylem | Sistem yöneticisi | Organizatör | Eğitmen | Yardımcı eğitmen | Jüri | Katılımcı | Başvuru sahibi | Ziyaretçi |
|---|---|---|---|---|---|---|---|---|
| Medya yükle | — | E | E, E kapsamında | E, E kapsamında | E, E kapsamında | E, kendi/takım medyası | — | — |
| Medya moderasyonu | T | E | — | — | — | — | — | — |
| Sertifika üret | — | E | — | — | — | — | — | — |
| Sertifika iptal | T, gerekçe ve denetim kaydıyla | E, gerekçe ve denetim kaydıyla | — | — | — | — | — | — |
| Sertifika doğrula | T | E | E, yalnız doğrulama sonucu | E, yalnız doğrulama sonucu | E, yalnız doğrulama sonucu | E, yalnız doğrulama sonucu | — | E, yalnız doğrulama sonucu |
| Bütçe ve sponsor gör/düzenle | — | E, mali yetki | — | — | — | — | — | — |
| Duyuru yayınla | — | E | E, atandığı eğitimle sınırlı | E, atandığı eğitimle sınırlı | — | — | — | — |
| Yönetim paneli raporları | T, asgari kişisel veri | E, yetkisine göre | E, eğitim ve kendi hakedişiyle sınırlı | E, eğitim ve kendi hakedişiyle sınırlı | E, jüri ilerlemesiyle sınırlı | K | K | — |
| Kullanıcı hesabını pasifleştir | T, kırılmalı erişim ve denetim kaydı | — | — | — | — | — | — | — |
| Denetim kaydını gör | T, hassas alanlar maskeli | E, yetkili işlemlerle sınırlı | — | — | — | — | — | — |
| Arşiv sayfasını gör | T | E | E | E | E | E | — | E, yalnız yayımlanmış ve kişisel verisiz içerik |

### Zaman ve durum kuralları

- **Tema:** Katılımcı, jüri, eğitmen ve ziyaretçi temayı açıklanma saatinden önce göremez; denetim sorgunun içindedir. Organizatör hazırlık için önceden görür (kabul testi 11).
- **Başvuru:** Başvuru oluşturma ve başvuru sahibinin düzenlemesi yalnız başvuru penceresi açıkken mümkündür. Pencere kapandıktan sonra düzenleme kapanır; organizatörün değişikliği gerekçe ve denetim kaydı gerektirir.
- **Teslim:** Oyun gönderme ve sürüm kesinleştirme yalnız son tarihe kadar; uzatma varsa tarih ve kapsamı denetim kaydına yazılır. Son tarih sonrası katılımcı değişikliği kabul edilmez. Kabul testi 13.
- **Jüri puanı:** Jüri yalnız kendi atandığı oyunları görür ve puanlayabilir. Onaylandıktan sonra puan değiştirilemez; düzeltme gerekiyorsa ayrı, gerekçeli ve denetlenen bir düzeltme akışı tanımlanmalıdır. Kabul testi 14.
- **Hakediş:** Onaylı süre ve hakediş tarife değişikliğinden etkilenmez. Onaylı kaydın düzeltilmesi gerekiyorsa yeni düzeltme kaydı, gerekçe ve denetim izi gerekir. Kabul testleri 16–17.
- **Sonuç:** Sonuç açıklama zamanı gelmeden katılımcı, jüri ve ziyaretçi sonuçları göremez. Organizatörün erken erişimi yalnız operasyon için gerekli alanlarla sınırlı tutulmalı; hangi organizatörlerin erişeceği açıkça atanmalıdır.
- **Yoklama:** QR kodu süreli ve oturumla bağlıdır; katılımcı yalnız kendi durumunu görür. Düzeltmeler eski/yeni değer, aktör ve gerekçeyle kaydedilir.
- **Arşiv ve ziyaretçi:** Ziyaretçi yalnız yayımlanmış, kamuya açık etkinlik bilgisi, tema, oyun sayfası, sonuç ve moderasyondan geçmiş medya içeriğini görür. Öğrenci numarası, iletişim bilgisi, transkript, özel notlar, ücret verisi, özel takım alanı ve kişisel başvuru bilgisi arşivde yayımlanmaz.
- **Sistem yöneticisi:** T yetkisi operasyonel yönetim içindir; başvuru/transkript, özel not ve ücret verisi gibi hassas içeriklere erişim ayrıca atanmalı, gerekçeli ve denetlenebilir olmalıdır.
