# Yetki matrisi ve tehdit analizi taslağı

**Varsayımlar:** Yetkiler sunucuda, her istekte kullanıcı rolü + etkinlik ataması + kaynağın sahibi/takımı üzerinden denetlenir. Birden fazla rolü olan kullanıcı, yalnızca ilgili etkinlikteki atamasına göre yetki alır. Bir kullanıcının sistem yöneticisi olması, etkinlik verisini kendiliğinden görme veya değiştirme yetkisi vermez.

Kısaltmalar: **T** = tüm sistem; **E** = atandığı etkinlik; **K** = yalnız kendi kaydı; **Tk** = yalnız kendi takımı; **Z** = kapsamı tabloda belirtilen zaman veya durum koşuluna bağlı yetki. Bir hücrede birden fazla kısaltma, bu kapsamların birlikte geçerli olduğunu belirtir. **—** = yetki yok. “Kendi kaydı” başvuru, kullanıcı, yoklama, hakediş veya puan gibi eyleme konu kaynağın sahibine aittir.

## Çıktı 1 — Yetki matrisi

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

- **Tema:** Tablodaki tema düzenleme ve tema görüntüleme yetkileri **Z**’ye tabidir. Öneri olarak tema içeriğini etkinlik temayı açıklayana kadar hiçbir role göstermeyin; organizatör hazırlık işlemlerini tema görüntüleme yetkisinden ayrı tutmalıdır. Erken erişim kabul testi 11.
- **Başvuru:** Başvuru oluşturma ve başvuru sahibinin düzenlemesi yalnız başvuru penceresi açıkken mümkündür. Pencere kapandıktan sonra düzenleme kapanır; organizatörün değişikliği gerekçe ve denetim kaydı gerektirir.
- **Teslim:** Oyun gönderme ve sürüm kesinleştirme yalnız son tarihe kadar; uzatma varsa tarih ve kapsamı denetim kaydına yazılır. Son tarih sonrası katılımcı değişikliği kabul edilmez. Kabul testi 13.
- **Jüri puanı:** Jüri yalnız kendi atandığı oyunları görür ve puanlayabilir. Onaylandıktan sonra puan değiştirilemez; düzeltme gerekiyorsa ayrı, gerekçeli ve denetlenen bir düzeltme akışı tanımlanmalıdır. Kabul testi 14.
- **Hakediş:** Onaylı süre ve hakediş tarife değişikliğinden etkilenmez. Onaylı kaydın düzeltilmesi gerekiyorsa yeni düzeltme kaydı, gerekçe ve denetim izi gerekir. Kabul testleri 16–17.
- **Sonuç:** Sonuç açıklama zamanı gelmeden katılımcı, jüri ve ziyaretçi sonuçları göremez. Organizatörün erken erişimi yalnız operasyon için gerekli alanlarla sınırlı tutulmalı; hangi organizatörlerin erişeceği açıkça atanmalıdır.
- **Yoklama:** QR kodu süreli ve oturumla bağlıdır; katılımcı yalnız kendi durumunu görür. Düzeltmeler eski/yeni değer, aktör ve gerekçeyle kaydedilir.
- **Arşiv ve ziyaretçi:** Ziyaretçi yalnız yayımlanmış, kamuya açık etkinlik bilgisi, tema, oyun sayfası, sonuç ve moderasyondan geçmiş medya içeriğini görür. Öğrenci numarası, iletişim bilgisi, transkript, özel notlar, ücret verisi, özel takım alanı ve kişisel başvuru bilgisi arşivde yayımlanmaz.
- **Sistem yöneticisi:** T yetkisi operasyonel yönetim içindir; başvuru/transkript, özel not ve ücret verisi gibi hassas içeriklere erişim ayrıca atanmalı, gerekçeli ve denetlenebilir olmalıdır.

## Çıktı 2 — Tehdit analizi

| STRIDE | Tehdit | Etkilenen varlık | Örnek saldırı senaryosu | Karşı önlem | Kabul testi | OWASP ASVS bölümü |
|---|---|---|---|---|---|---|
| Kimlik sahteciliği | Başka kullanıcı hesabına geçiş | Hesap, başvuru, takım | Saldırgan parola sıfırlama bağlantısını tekrar kullanarak kabul edilmiş katılımcı hesabını ele geçirir. | Tek kullanımlık, süreli token; token tüketimini atomik yapma; oturumları iptal etme; ilk girişte geçici parolayı değiştirme. | 05–08 | Authentication |
| Kimlik sahteciliği | Başvuru e-posta doğrulamasını atlama | Başvuru, üniversite e-postası | Saldırgan doğrulama tamamlanmadan başvuruyu kabul edilmiş duruma getirir. | Sunucu tarafında doğrulama durumu kontrolü; doğrulamayı hesap ve başvuruya bağlama. | 01–04 | Authentication |
| Kimlik sahteciliği | Sahte halk oyu | Halk oylaması | Kullanıcı çoklu istek veya yeni hesaplarla aynı oyun için tekrarlı oy kullanır. | Oy başına benzersiz kısıt; hız sınırlama; oy kaydını etkinlik ve seçmen kimliğine bağlama; eşzamanlı işlem koruması. | 24 | Authentication |
| Kurcalama | IDOR ile başka başvuru/transkriptini okuma | Başvuru, transkript | Katılımcı URL’de başvuru ID’sini değiştirip başka öğrencinin transkriptini indirir. | Her istekte kaynak sahibi + rol + etkinlik kontrolü; özel depolama ve süreli indirme bağlantısı. | 06 | Authorization |
| Kurcalama | Başka jürinin puanını değiştirme | Jüri puanı | Jüri başka jürinin puan ID’sini değiştirerek `PUT` isteği atar. | Puan kaydında jüri sahipliğini doğrulama; yalnız taslak sahibi düzenleyebilir; onaylı puanı kilitleme. | 14 | Authorization |
| Kurcalama | Başvuru son tarihi sonrası değişiklik | Başvuru | Başvuru sahibi arayüz kapandıktan sonra doğrudan API çağrısıyla not ortalamasını değiştirir. | Tarih ve durum kontrolünü sunucuda her yazma işleminde uygulama; kapanmış kayda yazmayı reddetme. | 01–04 | Business Logic |
| Kurcalama | Son tarihten sonra oyun sürümünü değiştirme | Oyun teslimi | Katılımcı eski sürüm URL’sini kullanarak kesinleşmiş teslim dosyasını değiştirir. | Sürüm kesinleştirmeyi atomik ve değişmez yapma; son tarih kontrolü; dosya hash’i ve zaman damgası kaydı. | 13 | Business Logic |
| Kurcalama | Tema sırrını erken okuma | Tema | Katılımcı tema API uç noktasını tahmin ederek açıklanmamış temayı alır. | Tema yanıtını açıklama zamanına kadar sunucu tarafında engelleme; önbellek ve arama indekslerinden de gizleme. | 11 | Authorization |
| Kurcalama | Onaylı hakedişi geriye dönük değiştirme | Tarifeler, süre, hakediş | Organizatör tarife güncellemesi yapar ve eski onaylı hakedişlerin yeniden hesaplanmasına neden olur. | Onaylı tutarı ve tarife sürümünü snapshot olarak saklama; değişiklikleri yeni kayıtla temsil etme; denetim izi. | 16–17 | Business Logic |
| İnkâr | Seçim veya yoklama değişikliğini inkâr etme | Karar, yoklama | Organizatör yoklama kaydını değiştirir ve önceki değeri değiştirmediğini ileri sürer. | Değiştirilemez denetim kaydı; aktör, zaman, eski/yeni değer ve gerekçe; saat senkronizasyonu. | 17 | Logging and Error Handling |
| İnkâr | Jürinin puan verdiğini inkâr etmesi | Jüri puanları | Jüri puanını taslakta değiştirir; sonradan hangi değeri ne zaman onayladığı kanıtlanamaz. | Taslak ve onay olaylarını ayrı kaydetme; onay anında değişmez sürüm ve zaman damgası. | 14 | Logging and Error Handling |
| Bilgi sızması | Organizatörler arası özel notun gereksiz görünmesi | Aday değerlendirme notları | Bir organizatör başka organizatörün özel notlarını kapsam dışı etkinlik veya gereksiz rapor üzerinden görür. | Notları varsayılan olarak yazara özel tutma; paylaşım yetkisini açık ve etkinlik bazlı tanımlama; rapor dışa aktarmada alan filtresi. | — | Authorization |
| Bilgi sızması | Hakediş veya ücretlerin başka kişiye sızması | Ücret ve hakediş kayıtları | Eğitmen, rapor dışa aktarma uç noktasında başka eğitmenin kayıt ID’sini kullanır. | Eğitmen için yalnız kendi hakedişi; organizatör mali yetkisi ayrı; dışa aktarmada aynı satır bazlı yetki denetimi. | 18 | Authorization |
| Bilgi sızması | Arşivde kişisel veri yayımlanması | Arşiv sayfası, medya | Arşivleme işi başvuru e-postası veya öğrenci numarasını herkese açık sayfaya kopyalar. | Arşiv için alan izin listesi; kişisel veri temizleme; yayımlama öncesi inceleme; kamuya açık uç nokta için regresyon kabul testi. | — | Data Protection |
| Bilgi sızması | Dosya bağlantısıyla özel belgeye erişim | Transkript ve materyaller | Tahmin edilebilir dosya URL’siyle yetkisiz kullanıcı transkript indirir. | Özel dosyaları web kökünün dışında tutma; her indirmede yetkilendirme; tahmin edilemez süreli bağlantı. | 06, 19 | File Handling |
| Hizmet engelleme | Giriş ve sıfırlama uç noktalarını tüketme | Kimlik doğrulama hizmeti | Saldırgan çok sayıda parola denemesi veya sıfırlama isteği göndererek gerçek kullanıcıları kilitler. | IP ve hesap bazlı hız sınırı; gecikmeli artış; kötüye kullanım izlemesi; güvenli hesap kilidi tasarımı. | — | Authentication |
| Hizmet engelleme | Büyük/zararlı dosyayla depolama ve tarama yükü | Transkript, oyun, medya depolama | Kullanıcı boyut veya tür denetimini aşan dosyaları tekrar tekrar yükler. | Sunucu tarafı boyut/tür doğrulama; kota; zararlı yazılım taraması; yükleme hız sınırı ve geçici karantina. | 19 | File Handling |
| Hizmet engelleme | Eşzamanlı kabul veya oy yarışı | Kontenjan, halk oyu | Son kontenjan için iki eşzamanlı kabul işlemi kapasiteyi aşar veya aynı kullanıcıdan iki oy yazılır. | Veritabanı benzersiz kısıtları; transaction ve kilitleme; idempotency anahtarı; eşzamanlılık kabul testleri. | Kabul/ret kabul testleri; 24 | Business Logic |
| Yetki yükseltme | Etkinlik rollerini başka etkinliğe taşıma | Rol atamaları | Bir etkinlikte jüri olan kullanıcı, istek parametresindeki etkinlik ID’sini değiştirip başka etkinliğin oyunlarını puanlar. | Rol atamasını etkinlik ID’siyle bileşik değerlendirme; her istekte kaynak-etkinlik eşleşmesi kontrolü. | 07, 14 | Authorization |
| Yetki yükseltme | Organizatör yetkisini başka organizatörün etkinliğinde kullanma | Etkinlik, seçim ve finans kayıtları | Organizatör başka etkinliğin `event_id` değerini gönderip ödeme işaretler veya seçim kararı verir. | Atanmış organizatör ilişkisini ve işlem kapsamını sunucuda doğrulama; istemci rolüne güvenmeme. | 18 | Authorization |
| Yetki yükseltme | Ayrılan takım üyesinin çalışma alanı erişimini sürdürmesi | Takım alanı, yaratıcı girdiler | Takımdan çıkarılan kişi daha önce aldığı URL veya oturum üzerinden takım devlog’una erişmeye devam eder. | Üyelik değişikliğinde erişim kararını güncelleme; her istekte güncel takım üyeliği kontrolü; eski bağlantıları iptal etme. | 12 | Authorization |
| Yetki yükseltme | Sistem yöneticisi hesabının gereksiz veri erişimi | Hassas tüm kayıtlar | Yönetici hesabı yetki yönetimi dışında transkript ve ücret verilerini sorgular; erişim iz bırakmaz. | Yönetim ve hassas veri erişimini ayırma; gerekçeli kırılmalı erişim; alan maskeleme; denetim kaydı ve uyarı. | — | Authorization |

**OWASP ASVS bölüm adları**, yalnızca ilgili kontrol ailesini belirtmek için kullanılmıştır; bu tablo madde numarası iddiası içermez.

## Çıktı 3 — Açık sorular

| Belirsiz nokta | Öneri |
|---|---|
| Organizatör tema açılmadan temayı görebilir mi? | Tema sürprizini korumak için ham tema içeriğini hiçbir role göstermeyin. Tema hazırlama ve açıklama zamanını ayarlama yetkisini ayrı tutun. |
| Bir organizatör diğer organizatörlerin aday notlarını okuyabilir mi? | Varsayılan olarak hayır. Seçim sorumlusu rolü verilirse ilgili etkinlikteki notları görebilsin; erişim kaydedilsin. |
| Sistem yöneticisinin hassas içeriklere erişim kapsamı nedir? | Hesap/rol yönetimini varsayılan verin; transkript, başvuru ve ücret gibi alanlara gerekçeli, süreli ve denetlenebilir yükseltilmiş erişim verin. |
| Organizatörler jüri puanlarını sonuç açıklanmadan önce görebilir mi? | Yalnız atanmış sonuç sorumluları, yalnız kendi etkinliğinde ve sonuç iş akışının gerektirdiği alanlarla sınırlı erişsin. |
| Organizatör kendi hakedişini onaylayabilir veya ödemesini işaretleyebilir mi? | Çıkar çatışmasını önlemek için kendi kaydında ikinci organizatör onayı isteyin. |
| Eğitmen, kendi oturumu dışındaki devam ve soruları görebilir mi? | Hayır; yalnız atandığı eğitim/oturum kapsamı. Yardımcı eğitmen için aynı veya daha dar kapsam. |
| Başvuru sahibi, hesabı etkinleşmeden başvurusunu nasıl izler? | Tek kullanımlık, süreli takip bağlantısı veya doğrulanmış e-posta hesabı kullanın; bağlantı yalnız kendi başvurusunu açsın. |
| Halk oyu için kimlik ve tekrar oy engeli nasıl olacak? | Etkinlik başına doğrulanmış kullanıcı başına tek oy önerilir; anonim oy seçilecekse kötüye kullanım ve gizlilik kuralları ayrıca belirlenmeli. |
| Sonuçlar açıklanmadan organizatör hangi verileri görebilir? | Operasyonel hazırlık için gerekli özetlere izin verin; ham jüri notları ve puanları yalnız belirlenmiş sonuç sorumlularına açın. |
| Arşiv medyasında kişi etiketleri ve yorumlar kalacak mı? | Yalnız açıkça yayımlanmış içerik ve onaylı etiketler kalsın; başvuru verisiyle ilişki arşive taşınmasın. |

## ÖNERİLEN DERS:

- Matristeki tüm `T`, `E`, `K` ve `Tk` kapsamlarını API uç noktaları ve kaynak sorgularına bağlayıp yetkilendirme kontrol listesi olarak kullanın.
- Temanın açıklanma anı, son tarihler ve onaylı kayıtların değişmezliği için kabul testleri ekleyin.
- Arşiv ve dışa aktarma akışlarını kişisel veri sızıntısı açısından ayrıca gözden geçirin.
