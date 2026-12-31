# Test Raporu

28 Aralık 2026 (dosya ölçümü 30 Aralık, özellik ve tarayıcı testlerinin yeniden koşusu 31 Aralık), yerel makine (Windows 11, Go 1.27.3, PostgreSQL 18.7). Sonuçlar o anki çalışma ağacına aittir.

## Test türleri

| Tür | Yer | Sayı | Sonuç |
|---|---|---|---|
| Özellik (HTTP ve veritabanı) | `uygulama/tests/feature` | 238 | Hepsi geçti |
| Birim | `uygulama/services` | 6 | Hepsi geçti |
| Uçtan uca tarayıcı | `uygulama/tests/e2e/akislar.py` | 12 akış | 12 geçti |
| Yük ve yazma yarışı | `perf/go/main.go` | 7 sayfa × 4 basamak, 1 yarış | Hata yok |

Sayılar `go test ./... -list .` çıktısındandır. Tarayıcı ve yük testleri tek bir Go testinden (`TestUctanUca`) başlar; `E2E=1` verilmezse atlanır.

## Tarayıcı akışları

Microsoft Edge (başsız), Python Playwright.

| No | Akış | Sonuç |
|---|---|---|
| 1 | Yanlış parola, doğru giriş, çıkış | Geçti |
| 2 | Profil düzenleme, yenilemede kalıcılık | Geçti |
| 3 | Etkinlik sayfası ve SSS; taslak etkinlik misafire kapalı, yöneticiye ön izlemede açık; SSS okunurluğu | Geçti (ilk koşuda hata 1) |
| 4 | E-posta bağlantısıyla yeni başvuru, PDF yükleme ve yüzde göstergesi, zararlı PDF reddi | Geçti |
| 5 | Başvurular masası: arama, sıralama, sayfalama, aday dosyası | Geçti (ilk koşuda hata 2) |
| 6 | Yemek ve çalışma alanı ekleme, çakışan tahsis reddi | Geçti |
| 7 | Kontenjan, saklama süresi ve depolama kotası; geçersiz değer reddi | Geçti |
| 8 | Yoklama QR ekranı, takım ve oyun sayfaları | Geçti |
| 9 | Jüri atanmış oyunları görür, puan formu açılır | Geçti |
| 10 | Katılımcı yönetim adreslerinde 403 ya da 404 alır | Geçti |
| 11 | 8 sayfa, 1440, 1024 ve 375 px: yatay taşma, konsol, CSP ve 5xx hatası yok | Geçti |
| 12 | Yayındaki 3 örnek oyun, 1280 ve 375 px: yalıtılmış çerçevede açılır, başlar, konsol hatası yok | Geçti |

## Bulunan ve düzeltilen hatalar

Tarayıcı testlerinin ilk koşusunda çıktı, düzeltildi ve bütün akışlar yeniden koşuldu.

1. **SSS soruları koyu temada okunmuyordu.** Kendi görsel teması olan etkinlikte soru metni açık zemin üzerinde açık renkteydi (karşıtlık 1,12:1). Artık etkinlik temasının rengini alıyor.
2. **Aday dosyasında puan kesiliyordu.** 1440 px genişlikte "88.00" değerinin son hanesi yarım görünüyordu; alan genişletildi.

## Yük özeti

- Kamusal sayfalar, 50 eşzamanlı: p95 14–33 ms, 2.600–5.900 istek/sn.
- Oturumlu sayfalar, 50 eşzamanlı: `/oturumlar` p95 33 ms, takım sayfası 68 ms, başvurular masası (103 başvuru) 105 ms.
- Hata ve 429 yok.
- Halk oyu yarışı: 20 seçmen, 40 eşzamanlı istek; 20 kabul, 20 ret, veritabanında 20 kayıt.

Ayrıntı ve ölçüm koşulları: [perf/README.md](../perf/README.md).

## Büyük dosya ölçümü (30 Aralık)

Canlı sunucuda toplam 512 MB bellek var. Geçici bir sunucuda, web sürecinin bellek tepesi ölçüldü:

| Durum | Aynı anda | Önce | Sonra |
|---|---|---|---|
| 12 MP telefon fotoğrafı | 6 | 153 MB | 88 MB |
| 24 MP, 16 bit PNG (dosya 0,2 MB) | 6 | 1.172 MB | 33 MB (reddedilir) |
| 24 MP aşamalı JPEG | 6 | ölçülmedi | 51 MB (reddedilir) |
| 8 MP aşamalı JPEG (kabul edilen en ağır örnek) | 6 | ölçülmedi | 285 MB |
| Açılınca 55 MB olan HTML5 paketi | 6 | 623 MB | 34 MB |
| 7 MB'lık oyun dosyasını açan ziyaretçi | 30 | 481 MB | 34 MB |
| 40 MB'lık oyun dosyasını açan ziyaretçi | 30 | 404 (8 MB okuma sınırı) | 34 MB, dosya tam indi |

Ağır dosyalar tek sırada işlenir; 20 saniyede sıra gelmezse kullanıcı "biraz sonra yeniden deneyin" yanıtını alır. Süreler yerel makinenindir; Render'ın ücretsiz işlemcisi belirgin biçimde yavaştır.

## Nasıl çalıştırılır

Komutlar `uygulama/` klasöründe, Windows PowerShell 5.1 içindir. Yerel PostgreSQL, Edge, Python Playwright ve derlenmiş ön yüz (`npm run build`) gerekir.

Özellik ve birim testleri:

```powershell
go test ./...
```

Tarayıcı akışları (ekran görüntüleri `%TEMP%\gamejam-e2e` altına):

```powershell
$env:E2E="1"; go test ./tests/e2e -run TestUctanUca -count=1 -v -timeout 20m; $env:E2E=""
```

Seçili akışlar için aynı komuttan önce `$env:E2E_AKIS="3,5"` verilir.

Yük ölçümü:

```powershell
$env:E2E="1"; $env:E2E_ISTEMCI="yuk"; go test ./tests/e2e -run TestUctanUca -count=1 -v -timeout 20m; $env:E2E=""; $env:E2E_ISTEMCI=""
```

Her koşu test veritabanında rastgele adlı bir şema açar, geçici klasörde derlenen uygulamayı boş bir portta başlatır ve sonunda şemayı kaldırır. Demo verisinde olmayan iki durum SQL ile kurulur: süren bir eğitim (QR ekranı için) ve ek başvurular (sayfalama için 30, yük için 100).

## Kapsanmayanlar

- Edge dışındaki tarayıcılar ve gerçek telefon.
- Gerçek e-posta teslimi (yerel dosyaya yazılır), canlı yayın (Reverb), zamanlayıcı görevleri.
- Tarayıcıda: hesap aktivasyonu ve parola sıfırlama, takım kurma, jüri puanının kaydı, katılımcının QR okutması, medya yükleme, sertifika, bütçe ve hakediş ekranları.
- Yetki denetiminde yalnız okuma adresleri denendi.
- Erişilebilirlik taraması (yalnız tek bir karşıtlık denetimi var).
- Yükte: PDF ve sunum yükleme (düzeltmeden sonra yeniden ölçülmedi), statik dosyalar, uzun süreli koşu, yayın ortamı (Render).
