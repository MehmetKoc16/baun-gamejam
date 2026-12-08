# Oyun Geliştirme Kampı ve Game Jam Yönetim Platformu — gereksinimler (şartnameden kısaltılmış)

Bir üniversitenin (kısaltması BAÜN) her yıl düzenlediği oyun geliştirme kampı + Game Jam etkinliklerini
başvurudan arşive yöneten web uygulaması. Sonraki yıllarda da kullanılacak: her şey yapılandırılabilir.
Teknoloji: backend Laravel Go (Go dili), frontend Inertia + React + TypeScript, veritabanı PostgreSQL.

## 01 Kullanıcı ve yetki
Roller: sistem yöneticisi, organizatör, eğitmen, yardımcı eğitmen, jüri, katılımcı, başvuru sahibi, ziyaretçi.
Aynı kişide birden fazla rol; yetkiler ETKİNLİK BAZLI (bir kişi bir etkinlikte jüri, başka etkinlikte eğitmen).
Bir etkinliğe birden fazla organizatör. Profil, hesap aktif/pasif, şifre değiştirme/sıfırlama.

## 02 Etkinlik ve görsel tema
Taslak/yayın/arşiv durumları; aynı yılda birden fazla etkinlik; önceki etkinliğin ayarlarından kopyalama.
Ad, yıl, açıklama, konum, iletişim, kurallar, tarihler. Aşamalar: başvuru, eğitim, yarışma, sonuç.
Programcı/tasarımcı kontenjanları, takvim, görünürlük. Etkinliğe özel logo, kapak, arka plan, renk, yazı tipi,
ana sayfa düzeni; sponsorlar, eğitmenler, organizatörler, SSS, geri sayım, yayın ön izlemesi.
GEÇMİŞ TEMALAR KORUNUR (yeni tema eski etkinliği değiştirmez).

## 03 Başvuru
Zorunlu: ad-soyad, öğrenci no, telefon, e-posta, fakülte/yüksekokul, bölüm, sınıf, genel not ortalaması,
kategori (programcı/tasarımcı), transkript (≤10 MB). İsteğe bağlı: GitHub, portfolyo, önceki oyun deneyimi,
bilinen teknolojiler, motivasyon. Yalnız BAÜN öğrencileri: üniversite e-postası doğrulaması (OBS entegrasyonu YOK).
Fakülte/bölüm listeleri, dinamik alanlar ve zorunluluk ayarları; mükerrer başvuru engeli; süre içinde güncelleme;
sonuç takibi; başvuru e-postası.

## 04 Değerlendirme ve seçim
Filtreleme, transkript inceleme, GitHub API ve portfolyo değerlendirmesi; organizatörlerin bağımsız puanları
ve özel notları. Dinamik kriterler ve ağırlıklar; 2. ve 3. sınıflara öncelik; önceki yıllarda reddedilenlerin
tespiti ve önceliği; puan sıralaması; asil/yedek listeler; gerekçeli manuel seçim; dışa aktarma.

## 05 Kabul
Kabul edilene otomatik hesap + e-posta; tek kullanımlık geçici şifre (ilk girişte değiştirme) veya süreli
aktivasyon bağlantısı. Katılımı onaylama/reddetme; onay son tarihi; süresi dolan davetler; boş kontenjana
yedek davet. E-posta gönderim durumu ve başarısız gönderimin yeniden denenmesi.

## 06 Eğitim kampı
Eğitimler: gün/saat/konum, başlık, açıklama, süre; birden fazla eğitmen ve yardımcı eğitmen. Takvim, program
değişikliği bildirimi; materyal (not, sunum, PDF, kaynak kod, video, bağlantı). Katılımcı soruları, eğitmen
cevapları, eğitim değerlendirmeleri.

## 07 Eğitmen ücretleri
Kişi ve eğitim bazlı farklı tarifeler; eğitmen ve yardımcı eğitmen ücreti bağımsız. Planlanan ve gerçekleşen
süre; organizatör gerçekleşen süreyi onaylar; ücret onaylı süre üzerinden otomatik. Kişi bazında toplam süre
ve hakediş; etkinlik bazında toplam maliyet; durumlar: ödeme bekliyor / onaylandı / ödendi. Ödeme tarihi ve
açıklaması. TARİFE DEĞİŞİNCE ÖNCEKİ ONAYLI HAKEDİŞLER KORUNUR. Düzeltmeler kayıt altına alınır.
Eğitmen yalnız kendi hakedişini görür. Raporlar dışa aktarılır.

## 08 Yoklama
Oturum bazlı manuel ve süreli QR kodlu yoklama; mükerrer kayıt engeli. Geç katılım, mazeretli/mazeretsiz
devamsızlık; yapılandırılabilir devam koşulu; otomatik devam oranı; öğrenci kendi durumunu görür.
Devamsızlık uyarıları; koşulu karşılamayanlar; yoklama değişiklik geçmişi.

## 09 Yaratıcı girdiler
Katılımcıdan iki kavram, iki renk, bir cümle (sayı ve türler yapılandırılabilir). Son tarihe kadar düzenleme;
eksik girdi takibi; takım kurulana kadar diğerlerinden gizli, sonra yalnız ilgili takım içinde görünür.

## 10 Takım oluşturma
Takım sayısı, büyüklüğü, programcı/tasarımcı dağılımı yapılandırılabilir (ör. 16 programcı + 8 tasarımcı,
8 takım, her takımda 2+1). Dengeli ve rastgele atama, ön izleme, yeniden oluşturma, gerekçeli manuel değişiklik,
oluşturma geçmişi. Katılımcı ayrılınca yeniden düzenleme. Takım adı, logo, profil, üyeler, özel çalışma alanı.

## 11 Game Jam süreci
Tema belirlenen tarihte otomatik açıklanır; öncesinde yetkisiz erişim engellenir. Kurallar, geri sayım,
süre uzatma. Takım görevleri, devlog, GitHub depo bağlantısı; eğitmenlere destek talepleri ve takibi.
Organizatör geliştirme ve teslim durumlarını izler.

## 12 Oyun teslimi
Oyun: ad, açıklama, tür, motor, teknolojiler, kapak, ekran görüntüleri, video, kaynak kod/GitHub, oyun dosyası
veya indirme bağlantısı, oynanış talimatları, üyeler ve görevleri. Sürümlü teslim, teslim zamanı, sürüm geçmişi,
son tarih kontrolü, jüriye sunulacak sürümün kesinleşmesi, son tarihten sonra yetkisiz değişiklik engeli.
Organizatör onayıyla yayın; kalıcı oyun sayfası; HTML5 oyunlar izole ortamda tarayıcıda oynanır.

## 13 Jüri
Etkinlik bazlı jüri; dinamik kriterler, puan aralıkları, ağırlıklar; bağımsız değerlendirme, taslak, yazılı geri
bildirim, eksik değerlendirme takibi. Onaylanan değerlendirmeler korunur; nihai puan, eşitlik kuralları, çoklu
ödül kategorileri, sonuçların planlanan zamanda açıklanması. Halkın favorisi oylaması (mükerrer/kötüye kullanım engeli).

## 14 Duyuru ve bildirim
Etkinlik ve rol bazlı duyurular, planlı yayın; uygulama içi + e-posta bildirim, okunma durumu, e-posta şablonları;
başvuru, kabul onayı, eğitim, teslim, jüri hatırlatmaları.

## 15 Medya
Fotoğraf/video paylaşımı; açıklama, beğeni, yorum, kişi/takım etiketi, uygunsuz içerik bildirimi, moderasyon.
Albümler, filtreler, herkese açık / etkinliğe özel görünürlük, canlı paylaşım duvarı, görsel optimizasyonu.

## 16 Sertifika
Katılımcı, eğitmen, yardımcı eğitmen, jüri ve ödül belgeleri; etkinlik bazlı şablon; PDF; devam koşuluna göre
otomatik tanımlama. Benzersiz belge no veya QR ile doğrulama; iptal; geçmiş belgeler.

## 17 Sponsor ve bütçe
Sponsor: ad, logo, bağlantı, kategori, nakdi/ayni destek. Bütçe, gelir/gider, harcama kategorileri; eğitmen
maliyetleri bütçeye yansır; ekipman envanteri, takım/çalışma alanı tahsisi, yemek planı; organizatör görevleri.

## 18 Arşiv
Tamamlanan etkinliğin kendi temasını koruyan kalıcı sayfası (katılımcı/takım, organizatör, eğitmen, jüri,
sponsor, program, tema, oyunlar, kazananlar, fotoğraflar, istatistikler); yıllara göre arama. Yeni etkinlikler
geçmişi değiştirmez; kişisel veri genel arşivde yayımlanmaz.

## 19 Yönetim paneli
Başvuru, kabul/ret, fakülte/bölüm/sınıf, kategori, tekrar başvuru, devam, eğitim saati, hakediş, teslim,
jüri ilerlemesi, bütçe, yıllar arası karşılaştırma raporları; grafik/tablo/filtre; Excel/CSV/PDF.

## 20 Yapılandırma ilkesi
Kontenjanlar, öncelikler, başvuru alanları, takım kuralları, devam eşiği, yaratıcı girdi türleri, ücretler,
jüri kriterleri, sertifika koşulları, tarihler, temalar KODDA SABİT OLMAZ; yönetim panelinden ayarlanır.

## 21-24 Teknik ve güvenlik
İlişkisel DB, normalizasyon, ER diyagramı, anahtarlar, indeksler, bütünlük kısıtları; MÜKERRER KAYITLAR
VERİTABANI SEVİYESİNDE engellenir. Kritik işlemlerde transaction ve eş zamanlılık kontrolü. Geçmiş
etkinliklerin veri bütünlüğü. Rol + etkinlik + kaynak sahipliği bazlı sunucu tarafı yetki; IDOR/BOLA koruması;
başarısız girişe hız sınırı; oturum iptali; süreli tek kullanımlık sıfırlama/aktivasyon. Denetim kayıtları.
Dosya türü/boyut kontrolü, özel/genel dosya ayrımı, transkripte yetkili erişim, HTML5 oyun izolasyonu.
Öğrenci no, iletişim, transkript, ücret verisi korunur; loglarda gizli bilgi yok.

## 26 Kritik kabul testleri (hepsi sağlanmalı)
01-04 Mükerrer başvuru engellenir. Son kontenjan için iki eş zamanlı kabul kotayı aşmaz. Önceki ret tanınır.
      E-posta hatasında kabul kaydı korunur ve tekrar gönderilir.
05-09 Geçici kimlik bilgisi yeniden kullanılamaz. Başkasının transkriptine/yetkisiz etkinliğe erişim engellenir.
      Süresi dolmuş QR ve mükerrer yoklama reddedilir.
10-13 Yetersiz tasarımcıda tutarsız takım üretilmez. Tema erken okunamaz. Ayrılan üyenin yetkileri güncellenir.
      Süre sonrası teslim engellenir.
14-18 Başka jürinin puanı değiştirilemez; hatalı ağırlıklar reddedilir. Onaylı hakediş korunur; süre düzeltmesi
      denetlenir; başka kişinin ücreti okunamaz.
19-24 Zararlı/izinsiz dosya reddedilir; yeni tema eskiyi etkilemez; GitHub kesintisinde sistem çalışır; iptal
      belge geçersizdir; HTML5 oyun izoledir; eş zamanlı oylar tutarlı kalır.
