# PostgreSQL 18 tasarım kararları

Kullanıcı onayı 2026-12-08. Şema dosyalarını boş veritabanına `sql/01_kimlik.sql` ile başlayıp `sql/06_diger.sql` ile bitecek şekilde sıralı yükleyin. Her modül kendi transaction’ını açar. Altı modül tamamlanmadan uygulamayı başlatmayın. `tests/kisitlar.sql` sonraki adımdır.

## Normalizasyon ve kapsam

Her tabloda `bigint GENERATED ALWAYS AS IDENTITY` birincil anahtar vardır. `UNIQUE` kısıtları iş anahtarlarını ifade eder. Tek tabloda pek çok kez yer alan `event_id`, olay kapsamını FK üzerinden doğrulamak ve etkinlik filtresini indekslemek için tutulur. Bileşik FK’ler örneğin A etkinliğinin oyununun B etkinliğindeki oya bağlanmasını engeller. Üyelik, bir kullanıcıya aynı etkinlikte birden fazla rol ve bir etkinliğe birden fazla organizatör verir. Bileşik rol FK’si rol kaydının varlığını doğrular. Aktif hesap, iptal edilmemiş üyelik ve kaynak yetkisi her istekte ayrıca kontrol edilir.

Durumlar metin ve `CHECK` ile tanımlandı. Durumların eklenmesi ve mevcut satırların dönüştürülmesi Laravel Go migrasyonunda tek işlemle yönetilebilir. Tarihler `timestamptz` olarak saklanır. Kullanıcı arayüzü etkinliğin yapılandırılmış saat diliminde gösterir. Açılış anı dâhil, kapanış anı hariçtir. Etkinlik yılı ayrı raporlama alanıdır ve aynı yıl birden fazla etkinlik olabilir.

`students` kayıtları normalize edilmiş öğrenci numarası ve üniversite e-postasıyla yıllar arasında eşleştirilir. Başvuruya ait özel bilgiler `application_private_details`, iletişim adresleri ve hesap bilgileri `users`, finans verileri ise tarife, hakediş, düzeltme, ödeme ve bütçe tablolarındadır. Arşiv etkinlik bazlı kamusal adlar, yayınlanmış içerik ve önceden üretilmiş toplu istatistikler üzerinden hazırlanır. Arşiv sorgusunda `students`, `application_private_details`, e-posta kuyruğu ve ücret tablolarını kullanmayın. Arşiv yanıtında dahili kullanıcı kimliğini ve dosya depolama anahtarını dışarı vermeyin. Kamusal adlar ve serbest içerik için yayın onayı uygulama sorumluluğundadır.

Benzersiz kısıtlar ve PK’ler kendi indekslerini oluşturur. Açıkça eklenen indekslerin yanında kullanım amacı belirtilmiştir. Kısmi benzersiz indeksler etkin daveti, aktif takım üyeliğini, jüriye ayrılmış oyun sürümünü ve yinelenen geçerli belgeyi sınırlar.

## Yapılandırma ve geçmiş

- Kontenjan, form alanı, kriter, eğitim, rol, tarife, jüri ataması ve belge şablonu satır olarak tutulur. Bunların kimliği, sorgulaması, sıralaması veya yabancı anahtar ilişkisi vardır. Kontenjan kategorisi etkinlikte yönetilir. Başvurular bu kategoriye bağlanır.
- `event_settings.value` tarih harici ayarlar için anahtar başına JSONB saklar. Örnekler saat dilimi, takım dağılımı, öncelik sırası, devam ve sertifika koşulları, yaratıcı girdi şeması, oy penceresi ve etkinleştirilmiş kriter sürüm numarasıdır. Ayar anahtarları ve JSON şemaları uygulamada doğrulanır. Kontenjan sayıları ve işlem son tarihleri ilişkisel sütunlardadır.
- Tema tasarımı, form alanı seçenekleri ve özel form yanıtları JSONB’dir. Bunlar değişken biçimli veridir. Her özel yanıt, başvurunun sabit form sürümündeki alan satırına bağlıdır. GitHub, portfolyo, önceki deneyim, teknolojiler ve motivasyon başlangıç formunda alan tanımı olarak eklenir. Takım çalıştırmalarının girdi kuralları ve çıktısı JSONB anlık görüntüleridir. Oyun jeneriği, teslim anındaki gösterim adları ve görevlerin JSONB kopyasıdır. Operasyonel takım üyeliği `team_members` tablosundadır.
- Tema, form tanımı, iki kriter grubu, e-posta ve sertifika şablonları yeni sürümle değiştirilir. Uygulama sürüm numarasını etkinlik satırı kilidi altında ayırır. Yayın sırasında ilgili satırları aynı transaction’da tamamlar, sürüm seçimini doğrular ve eski gruba yeni satır eklenmesini uygulama yazma yolunda engeller. Başvuru form sürümüne bağlı kalır. Jüri puanı hem atamanın kriter sürümüne hem seçilen oyun teslimine bağlıdır. Başvuru kriter sürümü, kriter kimliği üzerinden korunur. Raporlama ve puanlama her başvuru değerlendirme turu için seçilen sürümü kullanır.
- Kriterin ağırlığı `0 < weight ≤ 100`, puan da kriter aralığında bir satır kuralıdır. Her sürümde ağırlık toplamı tam 100 olmalıdır. Uygulama yayın işleminde etkinlik satırını `FOR UPDATE` ile kilitler, sürüm satırlarını ekler, toplamı `numeric` olarak doğrular ve ayar işaretçisini aynı transaction’da günceller. Kriter ekleme, yayın ve atama yolları bu kilit protokolünü izler. Böylece eksik bir sürüm hazırlanabilir ve kullanılabilir hâle gelmeden kontrol edilir. `CHECK` satırlar arası toplamı doğrulayamaz.
- Bir etkinlik kopyalanırken yeni etkinliğe yeni ayar satırları, tema sürümü, kriterler, form ve şablonlar oluşturulur. Görsel nesne içeriği kopyalanabilir. Yeni etkinlikte kendi `files` kaydı ve depolama anahtarı gerekir. Arşive geçişte `events` satırı ve yayınlanan temanın işaretçisi sabitlenir. Tema sürümü değişmez, dosyanın kimliğini belirleyen alanlar güncellenemez. Arşiv işlemi, herkese açık adları ve ilişkili program, takım, sponsor, sonuç ve galeri içeriklerini kesinleştirir ve kimliksiz istatistikleri `event_settings` içinde kaydeder. Uygulama arşivden sonra bu yayın verisinin yazma yollarını kapatır. Yetkili moderasyon, dosya geri çekme ve belge iptali ayrıca denetlenir.
- Başvuru kararları eklemeli geçmiş olarak saklanır. Güncel karar için başvurunun son satırı `decided_at DESC, id DESC` ile bulunur. Eski ret kontrolünde aynı `student_id` ve daha önce tamamlanmış etkinliğin son kararı sorgulanır. Ad, öğrenci kimliği ve akademik birim başvurudaki özel kopyada korunur. Seçim kararını ve davet üretimini uygulama başvuru satırını kilitleyerek sıralar.
- Teslimde veritabanı saati yazılır. Oyun sürümü ve varlık bağlantıları teslimden sonra korunur. Jüri sürümünü seçerken oyun satırı kilitlenir. Değişiklik gerekirse önce eski seçimin bayrağını kaldırın ve yeni seçimi aynı transaction’da işaretleyin. Puan kaydı sürümün seçimini FK ile sabitler. Kararlı oyun URL’si etkinlik ve oyun slug’larıyla sağlanır.
- Hakediş taslağında gerçekleşen süre ve tarife bağlantısı tutulur. Onayda tarife etkinlik, kişi, rol, eğitim ve gerçekleşme tarihine göre doğrulanır. Onaylı dakika, saatlik tutar ve para birimi kopyalanır. Onaylı satır değişmez. Düzeltme, özgün tarife üzerinden hesaplanan imzalı dakika ve parasal fark, onaylayan ve gerekçe ile ayrı satırdır. Tutarlar iki haneye yuvarlanır. İlk ödeme ve her düzeltmenin ödemesi ayrı kayıttır. `payout_statuses` ilk ödemenin durumunu verir. Düzeltmelerin ödeme durumu ilgili `payout_payments` satırının varlığından çıkarılır.
- Belge şablonu sürümü ve düzenlemede kullanılan ad, etkinlik adı, başlık ve PDF korunur. Seri numarası ve QR kodu ayrı rastgele UUID’dir. Aynı tür ve başlık için geçerli belgenin iptalinden sonra yeni belge düzenlenebilir. Doğrulama uç noktası tam kod eşleşmesini `valid_certificates` üzerinden arar.

## Transaction ve eş zamanlılık

**Kontenjan.** Koltuk, davet `confirmed` olduğunda tüketilir. Bekleyen davetler için azami teklif sayısını ve yedek sırasını organizatör akışı yönetir. `invitations_status_guard` aşağıdaki koşullu artırmayı onay transaction’ında yapar.

```sql
UPDATE event_quotas
SET accepted_count = accepted_count + 1
WHERE event_id = NEW.event_id
  AND category = NEW.category
  AND accepted_count < capacity;
```

`READ COMMITTED` altında iki farklı davet aynı kota satırında karşılaşır. İkinci yazıcı ilkini bekler ve PostgreSQL koşulu güncel satırda yeniden değerlendirir. Sıfır satır güncellenirse tetikleyici `check_violation` üretir. Davet ve sayaç geri alınır. Onaylı katılımcının ayrılması koltuğu aynı transaction’da bırakır. `accepted_count` ilk kurulumda sıfırdır. Uygulamanın kabul yolu yalnız davet durumunu günceller. Tetikleyici çağıranın yetkileriyle yürüdüğü için bu yolu çalıştıran sunucu rolünün sayacı güncelleme yetkisi gerekir. Bu yetkiyi yalnızca kabul işlemini yürüten sunucu rolüne verin ve kota yönetiminde yazılabilir sütunları `capacity` ile sınırlandırın.

Alternatif olarak kota satırı `SELECT … FOR UPDATE` ile kilitlenebilir ve uygunluk denetiminden sonra artırılabilir. Bu yöntem kilit altında birden çok koşul veya başka karar gerektiren akışlar için uygundur. Tek sayaç koşulu için seçilen `UPDATE` uygunluk denetimini ve yazmayı tek ifadede toplar. Birden çok kota satırına dokunan işlemler aynı kilit sırasını izler. Uygulama `40001` ve `40P01` hatalarında tüm transaction’ı tekrarlar.

**Kabul ve e-posta.** Asil karar, hesap/rol kurulumu, davet ve e-posta kuyruğu kaydı ilgili iş adımında aynı transaction’da yazılır. SMTP çağrısı commit sonrasında yapılır. İşçi `FOR UPDATE SKIP LOCKED` ile vadesi gelen işi alır ve süreli sahiplenme kaydını commit eder. Sonucu yazarken sahiplenme değerini doğrular. Başarısız gönderimi temizlenmiş hata ve yeni deneme tarihiyle günceller. Sahipliği dolmuş işler yeniden alınabilir. İş anahtarı kuyrukta çifti engeller. Sağlayıcı tarafında idempotency desteği yoksa SMTP gönderimiyle veritabanı güncellemesi arasında çökme, aynı iletinin yeniden gönderilmesine yol açabilir.

**Tek kullanımlık kimlik bilgisi.** İstek yolu `digest + purpose + user_id`, `used_at IS NULL`, `revoked_at IS NULL` ve geçerli son tarihle tek koşullu `UPDATE … RETURNING` çalıştırır. Parola/aktivasyon işlemiyle aynı transaction’da bir satır dönmesi gerekir. Tetikleyici tüketim anını veritabanı saatinden yazar ve geçmiş tüketimi geri açmayı engeller. E-postanın yeniden üretilebilir olması gerekiyorsa worker, dışarıda tutulan anahtar ve kuyruk iş kimliğinden kriptografik olarak doğrulanabilir süreli değer türetebilir. Ham token, geçici parola ve oturum sırrı DB kuyruğuna, işlem günlüğüne ve hata metnine yazılmaz.

**Yoklama, takım ve teslim.** QR doğrulamasını ve kayıt eklemeyi tek işlemde yapın. Tetikleyici önce oturumu sonra token satırını `FOR SHARE` ile kilitler. QR üretme ve iptal yolları bu sırayı izler. Takım üretimini uygularken önce etkinliği, sonra ilgili üyelikleri sıralı kilitleyin. Eski üyeliği kapatın, yeni üyeliği ekleyin ve gerekçeyi aynı transaction’da yazın. Oyun sürümü yazılırken önce etkinlik, sonra oyun ve sürüm satırları kilitlenir. Tetikleyici son tarihi etkinlik üzerinde `FOR SHARE` ile tekrar denetler. Teslimden önce dosyalar taranır, varlık bağlantıları hazırlanır, ardından sürüm teslim edilir.

**Ücret, envanter ve oy.** Tarife seçimi ve düzeltme için uygulama ilgili eğitmen atamasını veya hakedişi kilitler. Ödeme ile bütçe hareketi aynı transaction’da eklenir. Envanter tahsisinde stok satırını kilitleyip iade edilmemiş toplam miktarı doğrulayın. Halk favorisi için uygun hesap ve yayındaki oyunu doğrulayarak `INSERT … ON CONFLICT (event_id, voter_user_id) DO NOTHING` kullanın. Satır dönmezse zaten oy verilmiştir. Sonuç, kalıcı oy satırları üzerinden gruplanır.

## Kabul testleri

Numaralar şartnamedeki alt maddelerin sırasına göre açılmıştır. **DB** doğrudan şemada, **DB + uygulama** iki katmanın iş birliğiyle, **Uygulama** sunucu veya altyapı üzerinden karşılanır.

| Test | Katman | Kısıt, indeks, tetikleyici veya uygulama kuralı |
| --- | --- | --- |
| Test 01 | DB | `applications_event_student_key` aynı etkinlik ve öğrencinin ikinci başvurusunu reddeder. |
| Test 02 | DB | `event_quotas_capacity_check` ve `invitations_status_guard` koşullu sayaç yazımıyla son koltuğu korur. |
| Test 03 | DB + uygulama | `students` benzersiz kimlik alanları, `applications_student_idx` ve `selection_decisions_latest_idx` geçmişi buldurur. Uygulama aynı kişinin önceki etkinlikteki son ret kararını öncelik kuralına katar. |
| Test 04 | DB + uygulama | `email_messages` outbox, iş anahtarı ve yeniden deneme indeksleri kalıcıdır. Kabul transaction’ı işi yazar, worker gönderimi sonradan yeniden dener. |
| Test 05 | DB + uygulama | `auth_tokens_guard` tüketimi ve son tarihi korur. Uygulama hash kontrolü, tek koşullu tüketim ve parola değişimini birleştirir. |
| Test 06 | DB + uygulama | `application_private_details` transkripti özel ve aynı etkinlikteki dosyaya bağlar. Organizasyon kapsamı ve kaynak sahipliği denetlenerek imzalı dosya erişimi verilir. |
| Test 07 | DB + uygulama | Bileşik FK’ler çapraz etkinlik bağlantılarını reddeder. Sunucu her istekte hesap, etkinlik rolü ve kaynak sahipliğini doğrular. |
| Test 08 | DB | `attendance_records_guard` QR’nin ve oturumun zaman penceresini ve iptal durumunu doğrular. |
| Test 09 | DB | `attendance_records_session_person_key` oturum ve kişi başına tek kayıt bırakır. |
| Test 10 | DB + uygulama | `team_members_active_idx` çifte atamayı engeller. Uygulama kategori sayılarını önceden doğrular, yetersiz girdide değişiklikleri commit etmez. |
| Test 11 | DB + uygulama | `revealed_jam_themes` tarih öncesi satır döndürmez. Kamu ve yetkisiz istekler için sunucu bu görünümü kullanır ve önbelleği açıklama saatine göre yönetir. |
| Test 12 | DB + uygulama | `team_members_guard`, `left_at` ve kısmi indeks üyelik geçmişini korur. Takım çalışma alanı her istekte aktif üyeliği denetler. |
| Test 13 | DB + uygulama | `game_versions_guard` kapalı teslimi reddeder ve `game_versions_jury_idx` en çok tek jüri sürümü bırakır. Süre uzatma ve teslim yetkisi uygulamada kontrol edilir. |
| Test 14 | DB + uygulama | `evaluations_judge_game_criterion_key`, jüri ataması FK’si ve `evaluations_approved_guard` kullanılır. Uygulama taslak düzenlemesini oturumdaki jüriye bağlar. |
| Test 15 | DB + uygulama | Kriter ağırlığı ve puan aralığı `CHECK` ile kurulur. Yayın transaction’ı sürümün toplam ağırlığını tam 100 olarak doğrular. |
| Test 16 | DB | `payouts_guard` onayda tarife ve süreyi kopyalar, onaylanmış satırın değiştirilmesini ve silinmesini engeller. |
| Test 17 | DB + uygulama | `payout_adjustments` gerekçe, özgün tarife FK’si ve eklemeli geçmişi korur. Yetki ve düzeltmelerin kümülatif sınırı uygulamada doğrulanır. |
| Test 18 | Uygulama | Ücret tablolarına erişim yetkili finans/organizasyon yolları ve kişinin kendi kaydıyla sınırlanır. Arşiv sorguları ücret tablolarına erişmez. |
| Test 19 | DB + uygulama | `files` taranmamış veya reddedilen dosyanın herkese açılmasını engeller. Transkriptin MIME ve boyut FK/CHECK denetimi vardır. Zararlı içerik, dosya imzası ve erişim kararı depolama ve sunucu katmanında doğrulanır. |
| Test 20 | DB | Tema sürümleri değişmez, tema işaretçisi aynı etkinliğe FK ile bağlıdır. Arşivlenmiş etkinliğin işaretçisi güncellenemez. |
| Test 21 | Uygulama | GitHub değerlendirmesi zaman sınırlı ve hata toleranslı yapılır. Bağlantı ve elle değerlendirme, servis kesildiğinde çalışmaya devam eder. |
| Test 22 | DB + uygulama | Seri numarası ve doğrulama kodu benzersizdir. `certificates_guard` iptali geri döndürülemez yapar. Uç nokta `valid_certificates` üzerinden doğrular. |
| Test 23 | Uygulama | HTML5 çalıştırma, ayrı origin, kısıtlı iframe ve CSP ile sağlanır. Oyun dosyası ana uygulamanın oturumunu paylaşmaz. |
| Test 24 | DB + uygulama | `public_votes_event_voter_key` paralel mükerrer oyu reddeder. Oy süresi, yayındaki oyun, hesap uygunluğu ve kötüye kullanım kontrolü sunucudadır. |

## Uygulama katmanındaki diğer kurallar

- BAÜN alan adı izin listesi, e-posta adresini gerçekten kontrol ettiğinin kanıtı ve hesap/öğrenci eşleştirmesi uygulamada yürütülür. E-posta değişiklikleri yeniden doğrulanır. Başvurunun gönderilmesi ve düzenlenmesi zaman penceresi içinde yapılır. Sabit alanlar, dinamik alanların zorunluluğu ve tipi, PDF tarama sonucu ve özel başvuru satırı gönderim transaction’ında doğrulanır.
- Her akışta kimlik, rol, etkinlik ve kaynak sahipliği istekten gelen kimliğe güvenmeden denetlenir. Oturum iptali, giriş hız sınırı, ilk girişte zorunlu parola değişikliği ve güvenli parola hash’i uygulamadadır. Yetkisiz istemciye tablolar veya doğrulama görünümleri doğrudan verilmez. Kamusal veri yolları, yönetim, dosya erişimi, ücret ve worker için dağıtımda asgari tablo/sütun yetkileri tanımlanır.
- Öncelikler, organizatörlerin bağımsız puanlarının bileşimi, manuel seçim ve yedek sırası, değerlendirme grubunun tamamlığı, jüri eşitlikleri, ödül sıralaması ve açıklama saati iş kurallarıdır. Jüri her kriter için puanlar. Uygulama bir atamanın tüm kriterlerini aynı transaction’da onaylar. Açıklama öncesi sonuç verisi kamusal sorguya verilmez.
- Eğitim programı değişiklikleri, katılımcı devam yüzdesi, geç katılım ağırlığı, mazeret ve tamamlanan planlı oturum seçimi hesaplanır. Uyarı, duyuru, e-posta ve sertifika işleri idempotent kuyruk veya zamanlayıcıyla tetiklenir.
- Yaratıcı girdi sayısı ve türü, teslim penceresi, takım içi görünürlük, dengeli üretim, aynı kategori tarifelerinin geçerlilik önceliği ve GitHub kesintilerindeki davranış uygulamaya aittir. Ücret tarifesinde eğitime özel geçerli tarife önceliklidir. Aynı kapsamdaki çakışan geçerlilik aralıkları, aynı atama veya kişi kapsamı kilidi altında yönetilir.
- Dosyanın gerçek türü, zararlı içerik, dosya değiştirmezliği, boyut sınırı, kısa süreli özel bağlantılar, genel medya optimizasyonu ve moderasyon uygulama ile nesne deposunda sağlanır. İlk yükleme özel karantinaya alınır. Temiz bir nesne yayın için ayrı yetki denetiminden geçirilir. Fiziksel nesne anahtarları yeniden kullanılmaz.
- Ücret düzeltmesinin kümülatif dakikası negatif olamaz. Düzeltmeler, para birimi, öğe miktarı, ödemeler ve bütçe tutarları yetkili işlemde doğrulanır. Düzeltme farkları ve ödemeler raporda özgün değerle birlikte gösterilir. Sıfır ücret bütçede hareket üretmeyebilir. Farklı para birimleri kur dönüştürme kuralı tanımlanana kadar ayrı raporlanır.

## Varsayımlar, sınırlar ve doğrulama

- Transkript PDF ve en fazla 10.000.000 bayt, akademik ortalama 0–4 olarak yorumlandı. Etkinlikte başvuru, eğitim, Game Jam ve sonuç pencereleri sıralıdır. Geç tarihli teslim için yetkili akış etkinlik son tarihini değiştirir. İlk hakediş ve ödeme durumu, düzeltme borçlarının ayrı durumunu korur.
- Şema satır düzeyi güvenlik politikaları veya DB rolleri kurmaz. Tablo sahibi/DBA, tetikleyici ve şema üzerinde yetkilidir. Veri saklama ve imha politikası tanımlandığında eklemeli kayıtların yasal saklama süresi ve imha yöntemi ayrıca kararlaştırılmalıdır. Denetim satırları ayrıntılı değişiklik kopyaları veya sırlar içermez.
- `tests/kisitlar.sql` tek transaction içinde 32 hata örneği ve olumlu kontroller içerir. İstemci bir SQL hatasından sonra sonraki komutu göndermeye devam etmelidir. Örneğin psql ile `psql -X -v ON_ERROR_STOP=0 -v VERBOSITY=verbose -f tests/kisitlar.sql` çalıştırın. Beklenen hatalarda `23505` benzersizlik, `23514` kontrol/tetikleyici ve `23503` yabancı anahtar ihlalidir. Beklenen hata eksikse, farklıysa veya kurulum ya da olumlu kontrol hata verirse test başarısızdır. Son `ROLLBACK` satırları geri alır. Identity sequence ilerlemesi PostgreSQL’de transaction ile geri alınmaz.
- Kota ve oy yarışını ayrıca iki veritabanı oturumunda doğrulayın. Önce kalıcı test verisinde tek boş yer, iki bekleyen davet ve uygun iki oyun hazırlayın. Bir oturum ilk daveti onaylayıp transaction’ı açık tutarken diğeri ikinci daveti onaylamaya çalışsın. İlki commit edince bekleyen ikinci onay `23514` almalı ve sayaç bir olmalıdır. Oy için aynı etkinlik ve kullanıcıyla farklı iki oy önerin. İlk commit sonrasında diğeri `23505` almalı veya `ON CONFLICT DO NOTHING` ile sıfır satır yazmalıdır. Yetki, erken açıklama önbelleği, e-posta, dosya ve tarayıcı izolasyonu için ayrıca uygulama entegrasyon testleri gerekir.
- Bu teslimde veritabanına bağlanılmadı. Yükleme, PostgreSQL’in tetikleyici yürütümü ve iki oturumlu senaryolar çalıştırılarak doğrulanmayı bekliyor.
