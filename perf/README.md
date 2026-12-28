# Performans Testleri

Yük ölçümü `perf/go/main.go` ile yapılır (yalnız Go standart kütüphanesi). Sunucuyu, izole veritabanı şemasını ve demo verisini `uygulama/tests/e2e/sunucu_test.go` hazırlar; yerel geliştirme veritabanına ve 8000 portuna dokunulmaz.

## Çalıştırma (Windows PowerShell 5.1, `uygulama/` içinde)

```powershell
$env:E2E="1"; $env:E2E_ISTEMCI="yuk"; go test ./tests/e2e -run TestUctanUca -count=1 -v -timeout 20m; $env:E2E=""; $env:E2E_ISTEMCI=""
```

Yaklaşık 5 dakika sürer.

## Ortam

- Tarih: 28 Aralık 2026. Yerel, tek makine: istemci, uygulama ve PostgreSQL aynı bilgisayarda, işlemciyi paylaşır.
- Intel i7-13700H (14 çekirdek, 20 izlek), 16 GB, Windows 11 Pro, Go 1.27.3, PostgreSQL 18.7 (`max_connections` 100).
- Derlenmiş ikili, `APP_ENV=local`, `APP_DEBUG=false`, TLS yok, kuyruk `sync` (kimlik postaları ayrı işçide).
- Veri: demo verisi ve başvuru etkinliğine eklenen 100 başvuru (toplam 103).

## Okuma sonuçları

Her satır 10 saniyelik tek koşudur. Yalnız HTML yanıtı ölçülür (CSS, JS ve görseller hariç). Süreler milisaniyedir. Katılımcı satırlarında 24, organizatör satırında 1 oturum işçiler arasında paylaşılır. Hız sınırlı rota ölçülmedi.

| Senaryo | Eşzamanlı | İstek | RPS | Ort. ms | p50 | p95 | p99 | Hata | 429 |
|---|---|---|---|---|---|---|---|---|---|
| Ana sayfa `/` | 1 | 3378 | 338 | 3.0 | 2.7 | 4.7 | 6.4 | %0.00 | 0 |
| Ana sayfa `/` | 10 | 15508 | 1550 | 6.4 | 5.7 | 11.0 | 16.7 | %0.00 | 0 |
| Ana sayfa `/` | 25 | 23855 | 2383 | 10.5 | 9.5 | 18.0 | 25.0 | %0.00 | 0 |
| Ana sayfa `/` | 50 | 26379 | 2634 | 19.0 | 17.8 | 30.9 | 40.5 | %0.00 | 0 |
| Etkinlik sayfası | 1 | 4436 | 444 | 2.2 | 2.0 | 3.8 | 5.1 | %0.00 | 0 |
| Etkinlik sayfası | 10 | 23888 | 2388 | 4.2 | 3.9 | 6.5 | 8.6 | %0.00 | 0 |
| Etkinlik sayfası | 25 | 30376 | 3036 | 8.2 | 7.9 | 11.8 | 15.4 | %0.00 | 0 |
| Etkinlik sayfası | 50 | 28729 | 2869 | 17.4 | 16.6 | 27.1 | 34.4 | %0.00 | 0 |
| `/arsiv` | 1 | 4819 | 482 | 2.1 | 1.9 | 3.7 | 5.0 | %0.00 | 0 |
| `/arsiv` | 10 | 36066 | 3606 | 2.8 | 2.4 | 4.8 | 7.5 | %0.00 | 0 |
| `/arsiv` | 25 | 57457 | 5742 | 4.3 | 4.0 | 6.9 | 9.4 | %0.00 | 0 |
| `/arsiv` | 50 | 59418 | 5936 | 8.4 | 7.8 | 14.1 | 18.2 | %0.00 | 0 |
| Oyun sayfası | 1 | 3781 | 378 | 2.6 | 2.5 | 4.1 | 5.7 | %0.00 | 0 |
| Oyun sayfası | 10 | 29419 | 2940 | 3.4 | 3.0 | 5.5 | 7.9 | %0.00 | 0 |
| Oyun sayfası | 25 | 34518 | 3449 | 7.2 | 6.7 | 12.2 | 17.5 | %0.00 | 0 |
| Oyun sayfası | 50 | 28777 | 2875 | 17.4 | 15.3 | 33.2 | 54.1 | %0.00 | 0 |
| Katılımcı: `/oturumlar` | 1 | 2362 | 236 | 4.2 | 4.1 | 6.2 | 7.9 | %0.00 | 0 |
| Katılımcı: `/oturumlar` | 10 | 18587 | 1858 | 5.4 | 4.8 | 9.1 | 14.6 | %0.00 | 0 |
| Katılımcı: `/oturumlar` | 25 | 22817 | 2279 | 11.0 | 10.0 | 17.3 | 29.1 | %0.00 | 0 |
| Katılımcı: `/oturumlar` | 50 | 24217 | 2419 | 20.7 | 19.4 | 32.9 | 46.1 | %0.00 | 0 |
| Katılımcı: takım sayfası | 1 | 1884 | 188 | 5.3 | 4.6 | 9.8 | 14.2 | %0.00 | 0 |
| Katılımcı: takım sayfası | 10 | 11346 | 1134 | 8.8 | 8.1 | 13.4 | 18.9 | %0.00 | 0 |
| Katılımcı: takım sayfası | 25 | 13484 | 1347 | 18.5 | 17.2 | 26.4 | 44.5 | %0.00 | 0 |
| Katılımcı: takım sayfası | 50 | 11327 | 1130 | 44.2 | 41.5 | 68.1 | 88.5 | %0.00 | 0 |
| Organizatör: başvurular masası | 1 | 712 | 71 | 14.0 | 13.0 | 22.4 | 30.4 | %0.00 | 0 |
| Organizatör: başvurular masası | 10 | 5943 | 593 | 16.8 | 15.9 | 22.7 | 28.5 | %0.00 | 0 |
| Organizatör: başvurular masası | 25 | 5324 | 531 | 47.0 | 44.5 | 73.8 | 89.8 | %0.00 | 0 |
| Organizatör: başvurular masası | 50 | 6496 | 646 | 77.2 | 74.6 | 104.7 | 119.5 | %0.00 | 0 |

## Yazma yarışı: halk oyu

Organizatör oylama penceresini açıp bir oyunu yayınlar; o oyunun takımında olmayan 20 katılımcının her biri aynı oyu iki kez, 40 istek aynı anda olacak biçimde gönderir.

| İstek | Kabul (302) | Ret (422) | p50 ms | p95 ms | En yavaş ms | Veritabanında oy | Tekil seçmen |
|---|---|---|---|---|---|---|---|
| 40 | 20 | 20 | 34.6 | 102.9 | 105.8 | 20 | 20 |

Her seçmenin tam bir isteği kabul edildi; yinelenen kayıt oluşmadı.

## Yorum

- Ölçülen okumaların hiçbirinde hata ya da 429 yok.
- Kamusal sayfalarda 50 eşzamanlı istekte p95 en çok 33 ms.
- Saniyedeki istek sayısı çoğu sayfada 25 eşzamanlıdan sonra artmıyor, bazılarında düşüyor (takım sayfası 1347 → 1130, oyun sayfası 3449 → 2875). Bu makinenin doyum noktasıdır; istemci de aynı işlemciyi kullandığı için sunucunun tek başına sınırı sayılmamalı.
- En ağır sayfa başvurular masası: 50 eşzamanlıda p95 105 ms. Başvuru sayısıyla nasıl büyüdüğü ölçülmedi.
- Sonuçlar Render gibi paylaşımlı bir ortamı temsil etmez.

---

## İsteğe bağlı: k6 betikleri

Aşağıdaki betikler bu ölçümde çalıştırılmadı.

Bu klasör, Game Jam platformu için üç adet k6 yük senaryosu içerir:

1. `perf/k6/kamusal_okuma.js`: Ana sayfa + kamusal etkinlik sayfası + kamusal oyun sayfası okuma yükü (`0 → 50 → 0` VU; eşikler `p(95) < 500 ms`, hata `< %1`).
2. `perf/k6/katilimci_akisi.js`: Oturum açmış katılımcı akışı (`GET /giris` → CSRF jetonu → `POST /giris` → `GET /oturumlar` → `GET /bildirimler` → `POST /cikis`).
3. `perf/k6/halk_oyu_tepe.js`: Aynı anda çok kullanıcının (varsayılan 20 VU) kendi `@ornek.edu.tr` test hesabıyla giriş yapıp tekil halk oyu kullandığı ve mükerrer oy denemesinin `422` ile reddedildiğini doğruladığı tepe yük senaryosu.

---

## 1. k6 Kurulumu

> **Önemli:** k6 sisteminize kurulmadan önce kullanıcı onayı alınmalıdır. Resmi indirme ve kurulum yönergeleri Grafana k6 belgelerindedir:  
> https://grafana.com/docs/k6/latest/set-up/install-k6/

Windows üzerinde (onay sonrası) örnek kurulum yöntemleri:
- Resmi `.msi` yükleyicisi (yukarıdaki adresten)
- veya `winget install Grafana.k6 --source winget`

Kurulumu doğrulamak için: `k6 version`

---

## 2. Örnek Test Verisi ve Ortam Değişkenleri

Betikler hiçbir parolayı kaynak kodda tutmaz. Tüm hedef adresler ve kimlik bilgileri ortam değişkenleriyle verilir:

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `BASE_URL` | `http://127.0.0.1:8000` | Çalışan uygulamanın kök adresi |
| `K6_ETKINLIK_SLUG` | `baun-game-jam-2026` | Yayında ve kamuya açık etkinlik slug'ı |
| `K6_OYUN_SLUG` | `ornek-oyun` | Yayında kamusal oyun slug'ı |
| `K6_EPOSTA` | `katilimci-1@ornek.edu.tr` | `katilimci_akisi.js` için örnek hesap e-postası |
| `K6_OY_ONEK` | `katilimci-` | `halk_oyu_tepe.js` için hesap öneki (`<önek><VU>@ornek.edu.tr`) |
| `K6_PAROLA` | *(zorunlu)* | Örnek hesap parolası (betiğe gömülmez) |
| `K6_VUS` | `20` | `halk_oyu_tepe.js` eş zamanlı sanal kullanıcı sayısı |

**Örnek veri ön koşulları:**
- Demo/seeder verisindeki test hesapları `@ornek.edu.tr` alan adını kullanır (`katilimci-1@ornek.edu.tr` ... `katilimci-20@ornek.edu.tr`).
- `halk_oyu_tepe.js` çalıştırılmadan önce ilgili etkinlikte `halk_oyu_penceresi` açık, hedef oyun yayınlanmış ve her test hesabı etkinlikte aktif `participant` veya `visitor` (hedef oyunun kendi takımı dışında) rolünde olmalıdır.
- `katilimci_akisi.js` aynı hesapla yüksek hızda giriş yaptığından giriş hız sınırı (IP başına 20 başarısız/dk) yalnız başarısız denemeleri sayar; doğru parola ile sorunsuz çalışır.

---

## 3. Çalıştırma Komutları (Windows PowerShell 5.1, Tek Satır)

**(a) Kamusal okuma yükü:**
```powershell
$env:BASE_URL="http://127.0.0.1:8000"; $env:K6_ETKINLIK_SLUG="baun-game-jam-2026"; $env:K6_OYUN_SLUG="ornek-oyun"; k6 run perf/k6/kamusal_okuma.js
```

**(b) Oturum açmış katılımcı akışı:**
```powershell
$env:BASE_URL="http://127.0.0.1:8000"; $env:K6_EPOSTA="katilimci-1@ornek.edu.tr"; $env:K6_PAROLA="ORNEK_PAROLA"; k6 run perf/k6/katilimci_akisi.js
```

**(c) Halk oyu tepe yükü:**
```powershell
$env:BASE_URL="http://127.0.0.1:8000"; $env:K6_ETKINLIK_SLUG="baun-game-jam-2026"; $env:K6_OYUN_SLUG="ornek-oyun"; $env:K6_OY_ONEK="katilimci-"; $env:K6_VUS="20"; $env:K6_PAROLA="ORNEK_PAROLA"; k6 run perf/k6/halk_oyu_tepe.js
```

---

## 4. Sonuçların Okunması

k6 özet çıktısında öncelikle şu metrikler incelenir:
- **`http_req_duration`**: `avg`, `med`, `p(90)`, `p(95)` değerleri. Hedef `p(95) < 500 ms`.
- **`http_req_failed`**: HTTP 4xx/5xx hata oranı. Hedef `< %1` (`rate<0.01`). Not: `halk_oyu_tepe.js` içindeki kasıtlı mükerrer oy adımı (`adim:mukerrer_oy`) beklenen şekilde `422` döndüğü için hata eşiği `adim:giris_post` ve `adim:ilk_oy` etiketlerine bağlanmıştır.
- **`checks`**: Her `check(...)` satırının `%100` geçmesi beklenir.
- **`http_reqs`**: Saniyedeki toplam istek sayısı (RPS).
- **Veritabanı doğrulaması (`halk_oyu_tepe.js` sonrası):** `SELECT count(*) FROM public_votes WHERE event_id = ...` değerinin tam olarak `K6_VUS` (her seçmen için en fazla 1 oy) olduğu doğrulanır.
