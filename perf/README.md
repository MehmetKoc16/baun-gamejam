# Performans Testleri (k6)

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

---

## 5. Ölçüm Tablosu Şablonu

| Tarih | Ortam (Yerel / Render) | Senaryo | VU | Toplam İstek | RPS | Medyan (ms) | p(95) (ms) | Hata Oranı | Checks | Not |
|---|---|---|---|---|---|---|---|---|---|---|
| | | kamusal_okuma.js | 0→50→0 | | | | | | | |
| | | katilimci_akisi.js | 0→10→0 | | | | | | | |
| | | halk_oyu_tepe.js | 20 | | | | | | | |
