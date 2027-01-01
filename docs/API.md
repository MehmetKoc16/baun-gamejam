# Uç noktalar (rotalar)

Uygulama Inertia kullandığı için ayrı bir JSON API yoktur: aşağıdakiler **sayfa ve form uçlarıdır** (sayfa açar, form alır, yönlendirir). JSON dönen birkaç uç **JSON** diye işaretlidir. `routes/api.go` boştur (hiç rota yok).

Kaynak: `uygulama/routes/web.go` (255 rota) ve `uygulama/routes/oyun_alani.go` (2 rota).

## Erişim kısaltmaları

| Kısaltma | Anlamı |
|---|---|
| Herkes | Giriş gerekmez |
| Giriş | Oturum açmış kullanıcı (`auth.Authenticate`) |
| SY | Sistem yöneticisi |
| Org | O etkinliğin organizatörü |
| Mali yetkili Org | Organizatör ve etkinliğin mali yetkili listesinde (liste yoksa ilk organizatör) |
| Üye | Etkinlikte aktif rolü olan (organizatör, eğitmen, yardımcı, jüri, katılımcı) |

Yetki iki katmanda denetlenir: rota middleware'i ve servis. Tablo ikisinin birleşimini gösterir. Yetkisiz kaynak çoğunlukla 404 döner (varlığı gizlenir). `(N/dk)` dakikalık istek sınırıdır.

## 1. Herkese açık sayfalar

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/` | Ana sayfa | Herkes |
| GET | `/anasayfa/icerik.json` | **JSON.** Ana sayfadaki etkinlik içeriği | Herkes |
| GET | `/etkinlikler` | Yayındaki herkese açık etkinlikler | Herkes |
| GET | `/etkinlikler/{slug}` | Etkinlik tanıtım sayfası (yayında ve herkese açık) | Herkes |
| GET | `/etkinlikler/{slug}/oyunlar/{game}` | Yayınlanmış oyun sayfası | Herkes |
| GET | `/etkinlikler/{slug}/oyunlar/{game}/dosyalar/{asset}` | Yayınlanmış oyunun dosyası | Herkes |
| GET | `/etkinlikler/{slug}/sonuclar` | Jam sonuçları (yayın tarihinden sonra) | Herkes |
| GET | `/etkinlikler/{slug}/sponsorlar/{sponsor}/logo` | Sponsor logosu | Herkes |
| GET | `/etkinlikler/{slug}/gorunum/{kind}` | Etkinlik tema görseli | Herkes |
| GET | `/arsiv` | Geçmiş etkinlik arşivi (arama, yıl) | Herkes |
| GET | `/arsiv/{slug}` | Arşiv ayrıntısı | Herkes |
| GET | `/arsiv/{slug}/gorsel/{kind}` | Arşiv tema görseli | Herkes |
| GET | `/arsiv/{slug}/sponsorlar/{sponsor}/logo` | Arşiv sponsor logosu | Herkes |
| GET | `/sertifika-dogrula` | Belge doğrulama formu (30/dk) | Herkes |
| GET | `/sertifika-dogrula/{number}` | Belge numarasını doğrular (ad maskeli) (30/dk) | Herkes |

## 2. Sosyal alan (duvar, medya, albüm)

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/etkinlikler/{slug}/duvar` | Paylaşım duvarı | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/duvar/surum` | **JSON.** Duvar değişti mi (ETag ile yoklama) (30/dk) | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/duvar/{post}` | Tek paylaşım ve yorumlar | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/medya/{post}/gorsel` | Paylaşım görseli | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/medya/{post}/kucuk` | Küçük resim | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/albumler` | Albüm listesi | Herkes (etkinliğe özel içerik: Üye) |
| GET | `/etkinlikler/{slug}/albumler/{album}` | Albüm içeriği | Herkes (etkinliğe özel içerik: Üye) |
| POST | `/etkinlikler/{slug}/duvar` | Fotoğraf/bağlantı paylaşır (6/dk) | Üye |
| POST | `/etkinlikler/{slug}/duvar/{post}/begeni` | Beğenir (60/dk) | Üye |
| DELETE | `/etkinlikler/{slug}/duvar/{post}/begeni` | Beğeniyi geri alır (60/dk) | Üye |
| POST | `/etkinlikler/{slug}/duvar/{post}/yorumlar` | Yorum yazar (10/dk) | Üye |
| POST | `/etkinlikler/{slug}/duvar/{post}/bildir` | Uygunsuz içerik bildirir (10/dk) | Giriş (yayındaki etkinlik) |
| DELETE | `/etkinlikler/{slug}/duvar/{post}/etiketim` | Kendi etiketini kaldırır | Etiketlenen kişi |

## 3. Başvuru (parolasız, e-posta bağlantısı)

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/etkinlikler/{slug}/basvuru` | E-posta giriş formu | Herkes |
| POST | `/etkinlikler/{slug}/basvuru` | Erişim bağlantısı ister (5/dk); demo ortamında bağlantı ekranda görünür | Herkes |
| GET | `/etkinlikler/{slug}/basvuru/dogrula` | Bağlantıdan gelen onay sayfası | Herkes |
| POST | `/etkinlikler/{slug}/basvuru/dogrula` | Belirteci tüketir, başvuran oturumu açar (20/dk) | Bağlantıya sahip kişi |
| POST | `/etkinlikler/{slug}/basvuru/cikis` | Başvuran oturumunu kapatır | Başvuran oturumu |
| GET | `/etkinlikler/{slug}/basvurum` | Başvurusunu görür / formu açar | Başvuran oturumu; giriş yapmış aday kendi gönderilmiş başvurusunu salt okunur görür |
| POST | `/etkinlikler/{slug}/basvurum` | Başvuru gönderir | Başvuran oturumu |
| POST | `/etkinlikler/{slug}/basvurum/guncelle` | Başvuruyu günceller (dosyalı form) | Başvuran oturumu |
| PUT | `/etkinlikler/{slug}/basvurum` | Başvuruyu günceller | Başvuran oturumu |
| POST | `/etkinlikler/{slug}/basvurum/geri-cek` | Başvuruyu geri çeker | Başvuran oturumu |
| GET | `/basvurular/{application}/transkript` | Gizli transkripti indirir | Başvuranın kendisi veya Org |

## 4. Kimlik, hesap, bildirim, belge

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/giris` | Giriş formu | Misafir (girişli kullanıcı yönlendirilir) |
| POST | `/giris` | Giriş yapar | Misafir (girişli kullanıcı yönlendirilir) |
| POST | `/giris/ornek/{account}` | Giriş sayfasındaki örnek hesabı parolasız açar; `DEMO_SIFIRLA=true` değilse 404 (30/dk) | Misafir |
| GET | `/aktivasyon` | Hesap aktivasyon sayfası | Herkes |
| POST | `/aktivasyon` | Bağlantıyla parola belirler (20/dk) | Bağlantıya sahip kişi |
| GET | `/parolami-unuttum` | Sıfırlama isteği formu | Herkes |
| POST | `/parolami-unuttum` | Sıfırlama bağlantısı ister (10/dk) | Herkes |
| GET | `/parola-sifirla` | Yeni parola formu | Herkes |
| POST | `/parola-sifirla` | Parolayı sıfırlar (20/dk) | Bağlantıya sahip kişi |
| POST | `/cikis` | Oturumu kapatır | Giriş |
| GET | `/parola-degistir` | Parola değiştirme formu | Giriş |
| POST | `/parola-degistir` | Parolayı değiştirir | Giriş |
| GET | `/panelim` | Role göre ilk sayfa | Giriş |
| GET | `/profil` | Profil formu | Giriş |
| PUT | `/profil` | Profili günceller | Giriş |
| GET | `/oturumlar` | Açık oturumlar | Giriş |
| POST | `/oturumlar/digerlerini-kapat` | Diğer oturumları kapatır | Giriş |
| DELETE | `/oturumlar/{session}` | Seçilen oturumu kapatır | Giriş |
| GET | `/bildirimler` | Bildirimlerim | Giriş |
| POST | `/bildirimler/tumunu-okundu` | Hepsini okundu yapar | Giriş |
| POST | `/bildirimler/{notification}/okundu` | Birini okundu yapar | Giriş |
| GET | `/sertifikalarim` | Belgelerim | Giriş |
| GET | `/sertifikalarim/{certificate}/pdf` | PDF indirir (30/dk) | Belge sahibi |
| GET | `/etkinlikler/{slug}/davet` | Katılım davetim | Davetli |
| POST | `/etkinlikler/{slug}/davet/onayla` | Daveti onaylar | Davetli |
| POST | `/etkinlikler/{slug}/davet/reddet` | Daveti reddeder | Davetli |

## 5. Eğitim kampı ve yoklama

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/yoklama/{token}` | QR ile açılan yoklama sayfası | Giriş (katılımcı) |
| POST | `/yoklama/{token}` | QR yoklamasını kaydeder (20/dk) | Katılımcı |
| GET | `/etkinlikler/{slug}/kamp` | Eğitim takvimi | Katılımcı, Eğitmen, Org |
| GET | `/etkinlikler/{slug}/kamp/devam` | Kendi devam durumum | Katılımcı, Eğitmen, Org |
| GET | `/etkinlikler/{slug}/kamp/hakedisim` | Kendi hakedişlerim | Eğitmen, Org |
| GET | `/etkinlikler/{slug}/kamp/{training}` | Eğitim ayrıntısı | Katılımcı, Eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/yoklama` | Yoklama oturumu açar | Atanmış eğitmen, Org |
| GET | `/etkinlikler/{slug}/kamp/{training}/yoklama/{session}` | Yoklama oturumu ekranı | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/qr` | **JSON.** Yeni dönen QR belirteci üretir | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/kapat` | Oturumu kapatır | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/iptal` | Oturumu iptal eder | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/yoklama/{session}/kayit` | Elle yoklama kaydı/düzeltmesi | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/materyaller` | Materyal ekler | Atanmış eğitmen, Org |
| DELETE | `/etkinlikler/{slug}/kamp/{training}/materyaller/{material}` | Materyal siler | Atanmış eğitmen, Org |
| GET | `/etkinlikler/{slug}/kamp/{training}/materyaller/{material}/indir` | Materyal indirir (görünürlüğe göre) | Katılımcı, Eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/sorular` | Soru sorar | Katılımcı, Eğitmen, Org |
| DELETE | `/etkinlikler/{slug}/kamp/{training}/sorular/{question}` | Cevapsız sorusunu siler | Soruyu soran |
| POST | `/etkinlikler/{slug}/kamp/{training}/sorular/{question}/cevaplar` | Cevap yazar | Atanmış eğitmen, Org |
| POST | `/etkinlikler/{slug}/kamp/{training}/degerlendirme` | Eğitimi puanlar | Katılımcı |

## 6. Jam: takım, oyun, destek, jüri, oy

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/etkinlikler/{slug}/girdilerim` | Takım kurma girdilerim | Katılımcı |
| POST | `/etkinlikler/{slug}/girdilerim` | Girdileri kaydeder | Katılımcı |
| GET | `/etkinlikler/{slug}/takim` | Kendi takım sayfam | Takım üyesi, Org |
| GET | `/etkinlikler/{slug}/takim/{team}` | Takım sayfası | Takım üyesi, Org |
| POST | `/etkinlikler/{slug}/takim/{team}` | Takım profilini günceller (dosyalı form) | Takım üyesi, Org |
| PUT | `/etkinlikler/{slug}/takim/{team}` | Takım profilini günceller | Takım üyesi, Org |
| GET | `/etkinlikler/{slug}/takim/{team}/logo` | Takım logosu | Takım üyesi, Org |
| POST | `/etkinlikler/{slug}/takim/{team}/gorevler` | Takım görevi ekler | Aktif takım üyesi |
| POST | `/etkinlikler/{slug}/takim/{team}/gorevler/{task}/durum` | Görev durumunu değiştirir | Aktif takım üyesi |
| POST | `/etkinlikler/{slug}/takim/{team}/devlog` | Geliştirme günlüğü yazar | Aktif takım üyesi |
| POST | `/etkinlikler/{slug}/takim/{team}/destek` | Destek talebi açar | Aktif takım üyesi |
| GET | `/etkinlikler/{slug}/oyun` | Kendi oyun sayfam | Takım üyesi, Org |
| GET | `/etkinlikler/{slug}/juri/oyunlar` | Bana atanan oyunlar | Jüri |
| GET | `/etkinlikler/{slug}/juri/oyunlar/{game}` | Değerlendirme ekranı | Atanmış jüri |
| POST | `/etkinlikler/{slug}/juri/oyunlar/{game}` | Puan kaydeder/onaylar | Atanmış jüri |
| PUT | `/etkinlikler/{slug}/juri/oyunlar/{game}/puanlar/{score}` | Puanı günceller | Atanmış jüri |
| POST | `/etkinlikler/{slug}/juri/oyunlar/{game}/puanlar/{score}` | Puanı günceller | Atanmış jüri |
| GET | `/etkinlikler/{slug}/juri/oyunlar/{game}/dosyalar/{asset}` | Jüri sürümünün dosyası | Atanmış jüri |
| POST | `/etkinlikler/{slug}/oyunlar/{game}/oy` | Halk oyu verir (10/dk) | Katılımcı/ziyaretçi rolü (kendi oyunu hariç) |
| GET | `/etkinlikler/{slug}/takim/{team}/oyun` | Takımın oyun çalışma alanı | Takım üyesi, Org |
| POST | `/etkinlikler/{slug}/takim/{team}/oyun` | Oyun taslağını kaydeder | Aktif takım üyesi |
| POST | `/etkinlikler/{slug}/takim/{team}/oyun/dosyalar` | Oyun dosyası yükler | Aktif takım üyesi |
| DELETE | `/etkinlikler/{slug}/takim/{team}/oyun/dosyalar/{asset}` | Taslak dosyasını siler | Aktif takım üyesi |
| GET | `/etkinlikler/{slug}/takim/{team}/oyun/dosyalar/{asset}` | Oyun dosyasını indirir | Takım üyesi, Org |
| POST | `/etkinlikler/{slug}/takim/{team}/oyun/teslim` | Oyunu teslim eder | Aktif takım üyesi |
| POST | `/etkinlikler/{slug}/takim/{team}/oyun/surumler/{version}/juri` | Jüri sürümünü seçer | Aktif takım üyesi |
| GET | `/etkinlikler/{slug}/destek` | Destek kuyruğu | Eğitmen, Org |
| POST | `/etkinlikler/{slug}/destek/{support}/ustlen` | Talebi üstlenir | Eğitmen, Org |
| POST | `/etkinlikler/{slug}/destek/{support}/coz` | Talebi çözüldü yapar | Eğitmen, Org |
| POST | `/etkinlikler/{slug}/ayril` | Etkinlikten ayrılır | Katılımcı |

## 7. Yönetim: etkinlik, üyeler, ayarlar

`…` = `/yonetim/etkinlikler/{event}`. Bu gruptaki `…` yollarında önce `RequireOrganizer` (Org veya SY) çalışır.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/yonetim/etkinlikler` | Yönettiğim etkinlikler | Herhangi bir etkinlikte Org, SY |
| GET | `/yonetim/etkinlikler/yeni` | Yeni etkinlik formu | SY |
| POST | `/yonetim/etkinlikler` | Etkinlik oluşturur | SY |
| GET | `…` | Etkinlik özeti | Org, SY |
| GET | `…/ayarlar` | Ayar sayfası | Org, SY |
| PUT | `…` | Etkinlik bilgilerini günceller | Org, SY |
| POST | `…/durum` | Taslak / yayında / arşiv geçişi | Org, SY |
| POST | `…/arsivden-kaldirmalar` | Arşivden medya/sponsor kaldırır | Org, SY |
| GET | `…/kopyala` | Kopyalama formu | Org, SY |
| POST | `…/kopyala` | Etkinliği yeni yıl için kopyalar | Org, SY |
| POST | `…/uyeler` | Etkinlik rolü verir | Org, SY |
| DELETE | `…/uyeler/{membership}` | Rolü geri alır | Org, SY |
| POST | `…/ayarlar` | Ayar kaydeder (jüri/ödül/oy anahtarları yalnız Org, mali yetkili listesi yalnız SY) | Org, SY |
| POST | `…/kontenjanlar` | Kontenjan kaydeder | Org, SY |
| GET | `…/sss` | SSS düzenleme | Org, SY |
| PUT | `…/sss` | SSS listesini değiştirir (istek gövdesi JSON) | Org, SY |
| GET | `…/onizleme` | Yayın öncesi ön izleme | Org, SY |
| GET | `…/onizleme/sponsorlar/{sponsor}/logo` | Ön izlemede sponsor logosu | Org, SY |
| GET | `…/gorunum` | Görsel tema | Org, SY |
| POST | `…/gorunum` | Yeni tema sürümü kaydeder | Org, SY |
| GET | `…/gorunum/{theme}/{kind}` | Tema sürümü görseli | Org, SY |
| GET | `…/istatistik` | Etkinlik istatistikleri | Org, SY |
| GET | `…/istatistik/disa-aktar` | CSV/XLSX/PDF dışa aktarır (20/dk) | Org, SY |
| GET | `/yonetim/istatistik` | Yıllara göre istatistik | Herhangi bir etkinlikte Org, SY |
| GET | `/yonetim/istatistik/disa-aktar` | Yıllık raporu dışa aktarır (20/dk) | Herhangi bir etkinlikte Org, SY |

## 8. Yönetim: başvuru, seçim, kabul, kamp

`…` = `/yonetim/etkinlikler/{event}`. Bu gruptaki `…` yollarında önce `RequireOrganizer` (Org veya SY) çalışır.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `…/form` | Başvuru formu sürümleri | Org, SY |
| POST | `…/form` | Yeni form sürümü yayınlar | Org, SY |
| GET | `…/kriterler` | Değerlendirme kriterleri | Org |
| POST | `…/kriterler` | Yeni kriter sürümü | Org |
| GET | `…/secim` | Asil/yedek önerisi | Org |
| POST | `…/secim/onayla` | Öneriyi onaylar | Org |
| GET | `…/kabul` | Davet ve e-posta durumu | Org |
| POST | `…/kabul/davet-gonder` | Davetleri gönderir | Org |
| POST | `…/kabul/suresi-dolanlari-isle` | Süresi dolan davetleri kapatır | Org |
| POST | `…/kabul/yedek-davet` | Yedekleri davet eder | Org |
| POST | `…/kabul/postalar/{delivery}/yeniden-gonder` | Davet e-postasını yeniden kuyruğa alır | Org |
| GET | `…/egitimler` | Eğitim planı | Org |
| POST | `…/egitimler` | Eğitim ekler | Org |
| PUT | `…/egitimler/{training}` | Eğitimi günceller | Org |
| POST | `…/egitimler/{training}/iptal` | Eğitimi iptal eder | Org |
| POST | `…/egitimler/{training}/egitmenler` | Eğitmen atar | Org |
| DELETE | `…/egitimler/{training}/egitmenler/{assignment}` | Atamayı kaldırır | Org |
| GET | `…/devam` | Devam raporu | Org |
| GET | `…/basvurular` | Başvuru masası | Org |
| GET | `…/basvurular/disa-aktar` | Başvuruları CSV indirir | Org |
| GET | `…/basvurular/{application}` | Aday dosyası | Org |
| GET | `…/basvurular/{application}/transkript` | Transkript indirir | Org |
| POST | `…/basvurular/{application}/puanlar` | Puan verir | Org |
| PUT | `…/basvurular/{application}/puanlar/{score}` | Kendi puanını günceller | Org |
| POST | `…/basvurular/{application}/notlar` | Not ekler | Org |
| POST | `…/basvurular/{application}/github-yenile` | GitHub bilgisini yeniler | Org |
| POST | `…/basvurular/{application}/karar` | Elle seçim kararı | Org |
| POST | `…/basvurular/{application}/degerlendir` | Puan ve kararı birlikte kaydeder | Org |

## 9. Yönetim: medya, belge, duyuru

`…` = `/yonetim/etkinlikler/{event}`. Bu gruptaki `…` yollarında önce `RequireOrganizer` (Org veya SY) çalışır.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `…/medya` | Moderasyon paneli | Org, SY |
| POST | `…/medya/paylasimlar/{post}/karar` | Onaylar / reddeder / kaldırır | Org, SY |
| POST | `…/medya/bildirimler/{report}` | Şikâyeti sonuçlandırır | Org, SY |
| POST | `…/medya/yorumlar/{comment}/gizle` | Yorumu gerekçeyle gizler | Org, SY |
| POST | `…/medya/albumler` | Albüm oluşturur | Org, SY |
| POST | `…/medya/albumler/{album}/ogeler` | Albüme ekler | Org, SY |
| DELETE | `…/medya/albumler/{album}/ogeler/{post}` | Albümden çıkarır | Org, SY |
| GET | `…/sertifikalar` | Belge paneli | Org, SY |
| POST | `…/sertifikalar/sablonlar` | Şablon sürümü kaydeder | Org |
| POST | `…/sertifikalar/uret` | Toplu üretim ister | Org |
| POST | `…/sertifikalar/{certificate}/iptal` | Belgeyi gerekçeyle iptal eder | Org, SY |
| GET | `…/duyurular` | Duyuru listesi | Org |
| POST | `…/duyurular` | Duyuru yayınlar/planlar | Org |
| GET | `…/eposta-sablonlari` | E-posta şablonları | Org |
| POST | `…/eposta-sablonlari` | Şablon kaydeder | Org |

## 10. Yönetim: jam ve jüri

`…` = `/yonetim/etkinlikler/{event}`. Bu gruptaki `…` yollarında önce `RequireOrganizer` (Org veya SY) çalışır.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| POST | `…/oyunlar/{game}/yayinla` | Oyunu herkese yayınlar | Org, SY |
| GET | `…/sonuclar` | Sonuç ekranı | Org, SY |
| GET | `…/juri-kriterleri` | Jüri kriterleri | Org |
| POST | `…/juri-kriterleri` | Kriter sürümü yayınlar | Org |
| GET | `…/juri-atamalari` | Jüri atamaları | Org |
| POST | `…/juri-atamalari` | Jüri atar | Org |
| DELETE | `…/juri-atamalari/{assignment}` | Atamayı kaldırır | Org |
| POST | `…/juri-atamalari/hatirlatmalar` | Jüriye hatırlatma kuyruğa alır | Org |
| POST | `…/sonuclar` | Sonuçları hesaplar | Org |
| GET | `…/takimlar` | Takım yönetimi | Org |
| POST | `…/takimlar/onizleme` | Otomatik takım önizlemesi | Org |
| POST | `…/takim-uretimleri/{run}/uygula` | Önizlemeyi uygular | Org |
| POST | `…/takimlar/tasi` | Üye taşır | Org |
| POST | `…/takimlar/cikar` | Üyeyi takımdan çıkarır | Org |
| POST | `…/takimlar/{team}/uye-ekle` | Takımsız katılımcıyı ekler | Org |
| POST | `…/takimlar/birlestir` | Takımları birleştirir | Org |
| POST | `…/takimlar/katilimci-ayir` | Katılımcıyı etkinlikten ayırır | Org |
| GET | `…/tema` | Jam teması | Org |
| POST | `…/tema` | Temayı ve açıklanma zamanını kaydeder | Org |
| POST | `…/tema/sure-uzat` | Teslim süresini uzatır | Org |
| GET | `…/izleme` | Takım ilerleme izleme | Org |
| POST | `…/oyunlar/{game}/surumler/{version}/juri` | Jüri sürümünü gerekçeyle seçer | Org |

## 11. Yönetim: hakediş, bütçe, envanter, lojistik, görev

`…` = `/yonetim/etkinlikler/{event}`. Bu gruptaki `…` yollarında önce `RequireOrganizer` (Org veya SY) çalışır.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `…/tarifeler` | Eğitmen ücret tarifeleri | Org |
| POST | `…/tarifeler` | Tarife ekler | Org |
| GET | `…/tarifeler/{rate}` | **JSON.** Tek tarife | Org |
| POST | `…/egitimler/{training}/hakedisler` | Eğitim için hakediş açar | Org |
| PUT | `…/hakedisler/{payout}/sure` | Süreyi düzeltir (onaydan önce) | Org |
| POST | `…/hakedisler/{payout}/onayla` | Hakedişi onaylar | Org |
| POST | `…/hakedisler/{payout}/duzeltmeler` | Onaylıya gerekçeli süre düzeltmesi | Org |
| GET | `…/hakedisler` | Hakediş raporu | Mali yetkili Org |
| GET | `…/hakedisler/disa-aktar` | CSV indirir | Mali yetkili Org |
| GET | `…/hakedisler/{payout}` | **JSON.** Tek hakediş | Mali yetkili Org |
| POST | `…/hakedisler/{payout}/odemeler` | Ödeme kaydeder | Mali yetkili Org |
| GET | `…/butce` | Bütçe sayfası | Mali yetkili Org |
| GET | `…/butce/disa-aktar` | CSV/XLSX/PDF (20/dk) | Mali yetkili Org |
| POST | `…/sponsorlar` | Sponsor ekler | Mali yetkili Org |
| PUT | `…/sponsorlar/{sponsor}` | Sponsor günceller | Mali yetkili Org |
| POST | `…/sponsorlar/{sponsor}` | Sponsor günceller (dosyalı form) | Mali yetkili Org |
| POST | `…/butce/kalemler` | Bütçe kalemi ekler | Mali yetkili Org |
| PUT | `…/butce/kalemler/{line}` | Kalemi günceller | Mali yetkili Org |
| POST | `…/butce/kalemler/{line}` | Kalemi günceller | Mali yetkili Org |
| POST | `…/butce/kayitlar` | Gelir/gider kaydı | Mali yetkili Org |
| POST | `…/butce/kayitlar/{entry}/duzeltmeler` | Gerekçeli düzeltme | Mali yetkili Org |
| POST | `…/butce/kayitlar/{entry}/belgeler` | Makbuz yükler | Mali yetkili Org |
| GET | `…/butce/belgeler/{receipt}` | Makbuz indirir | Mali yetkili Org |
| GET | `…/envanter` | Envanter | Org |
| POST | `…/envanter` | Kalem ekler | Org |
| POST | `…/envanter/{item}/hareketler` | Stok giriş/çıkış | Org |
| POST | `…/envanter/{item}/zimmetler` | Zimmet verir | Org |
| POST | `…/envanter/zimmetler/{assignment}/iade` | Zimmeti iade alır | Org |
| GET | `…/lojistik` | Yemek planı ve çalışma alanları | Org |
| POST | `…/lojistik/yemekler` | Yemek ekler | Org |
| PUT | `…/lojistik/yemekler/{record}` | Yemeği günceller | Org |
| DELETE | `…/lojistik/yemekler/{record}` | Yemeği siler | Org |
| POST | `…/lojistik/alanlar` | Çalışma alanı ekler | Org |
| PUT | `…/lojistik/alanlar/{record}` | Alanı günceller | Org |
| DELETE | `…/lojistik/alanlar/{record}` | Alanı siler | Org |
| POST | `…/lojistik/tahsisler` | Takıma alan tahsis eder | Org |
| PUT | `…/lojistik/tahsisler/{record}` | Tahsisi günceller | Org |
| DELETE | `…/lojistik/tahsisler/{record}` | Tahsisi siler | Org |
| GET | `…/gorevler` | Organizatör görev panosu | Org |
| POST | `…/gorevler` | Görev ekler | Org |
| PUT | `…/gorevler/{task}` | Görevi günceller | Org |
| POST | `…/gorevler/{task}` | Görevi günceller | Org |

## 12. Sistem yönetimi

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/yonetim/kullanicilar` | Hesap listesi | SY |
| POST | `/yonetim/kullanicilar` | Hesap oluşturur | SY |
| POST | `/yonetim/kullanicilar/{user}/pasiflestir` | Hesabı pasifleştirir | SY |
| POST | `/yonetim/kullanicilar/{user}/etkinlestir` | Hesabı etkinleştirir | SY |
| GET | `/yonetim/denetim` | Denetim kayıtları | SY |
| GET | `/yonetim/fakulteler` | Fakülte/bölüm listesi | SY |
| POST | `/yonetim/fakulteler` | Fakülte ekler | SY |
| POST | `/yonetim/fakulteler/{faculty}/durum` | Fakülteyi açar/kapatır | SY |
| POST | `/yonetim/fakulteler/{faculty}/bolumler` | Bölüm ekler | SY |
| POST | `/yonetim/bolumler/{department}/durum` | Bölümü açar/kapatır | SY |

## Oyun alanı (`routes/oyun_alani.go`)

Oturum ve CSRF middleware'i olmadan, çerez göndermeden sunulur. `GAME_SANDBOX_HOST` tanımlıysa yalnız o alan adında yanıt verir.

| Yöntem | Yol | Ne yapar | Kim erişir |
|---|---|---|---|
| GET | `/oyun-alani/{bundle}/{path...}` | Yayınlanmış HTML5 oyun dosyaları | Herkes |
| GET | `/oyun-alani-imzali/{bundle}/{token}/{path...}` | Yayınlanmamış sürüm | Süreli imzalı bağlantıya sahip olan (10 dk) |

## Çerçevenin eklediği uçlar ve kanal

- `GET /up`: sağlık kontrolü (`bootstrap/app.go`).
- Özel yayın kanalı `etkinlik.{event}.duvar` (`routes/channels.go`): yalnız etkinlik üyesi/yöneticisi abone olabilir.
