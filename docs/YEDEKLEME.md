# Yedekleme ve geri yükleme

Yedeklenecek iki şey var: **PostgreSQL veritabanı** ve **`uygulama\storage\app\private`** klasörü (transkript, medya, oyun dosyaları, makbuzlar). Biri olmadan öteki eksik kalır.

Komutlar PowerShell 5.1 içindir ve aynı pencerede sırayla çalıştırılır. Veritabanı adı, `.env` içindeki `DATABASE_URL`'in son parçasıdır (örnek dosyada `laravel`); farklıysa `$db` satırını değiştirin. `pg_*` araçları parolayı sorar; parolayı betiğe yazmayın.

## 1. Yedek alma

Tutarlı bir çift için önce uygulamayı (sunucu, kuyruk, zamanlayıcı) durdurun.

```powershell
$pg = "C:\Program Files\PostgreSQL\18\bin"
$db = "laravel"
$proje = "C:\Users\pc\Desktop\Ders\İleri İnternet Programlama\Ders-proje"
$yedek = "C:\Users\pc\yedek\gamejam-$(Get-Date -Format yyyyMMdd-HHmm)"
New-Item -ItemType Directory -Force $yedek
& "$pg\pg_dump.exe" -h 127.0.0.1 -U postgres -Fc -f "$yedek\veritabani.dump" $db
Copy-Item -Recurse "$proje\uygulama\storage\app\private" "$yedek\private"
& "$pg\pg_restore.exe" --list "$yedek\veritabani.dump" | Select-Object -First 15
```

Yedek kişisel veri içerir: depoya koymayın, paylaşmayın. `APP_KEY`'i ayrıca güvenli yerde saklayın; anahtar değişirse oturumlar, kuyruktaki şifreli işler ve oynatma bağlantıları geçersiz olur.

## 2. Ayrı veritabanına geri yükleme (deneme)

Asıl veritabanının üzerine yazmayın.

```powershell
& "$pg\createdb.exe" -h 127.0.0.1 -U postgres gamejam_geri
& "$pg\pg_restore.exe" -h 127.0.0.1 -U postgres --no-owner --exit-on-error -d gamejam_geri "$yedek\veritabani.dump"
Copy-Item -Recurse "$yedek\private" "C:\Users\pc\yedek\geri-private"
```

## 3. Doğrulama

**Satır sayıları** iki veritabanında aynı olmalı:

```powershell
$sql = "SELECT (SELECT count(*) FROM users) AS kullanici, (SELECT count(*) FROM events) AS etkinlik, (SELECT count(*) FROM applications) AS basvuru, (SELECT count(*) FROM files) AS dosya, (SELECT count(*) FROM audit_logs) AS denetim"
& "$pg\psql.exe" -h 127.0.0.1 -U postgres -d $db -c $sql
& "$pg\psql.exe" -h 127.0.0.1 -U postgres -d gamejam_geri -c $sql
```

**Dosyalar** kayıtlardaki özetle (SHA-256) uyuşmalı. `EKSIK` ya da `BOZUK` satırı çıkmamalı, son satırdaki sayı da yukarıdaki `dosya` sütunuyla aynı olmalı. Sayı 0 ise bağlantı kurulamamış, hiçbir dosya denetlenmemiştir:

```powershell
$satirlar = & "$pg\psql.exe" -h 127.0.0.1 -U postgres -d gamejam_geri -At -F "|" -c "SELECT storage_key, encode(sha256, 'hex') FROM files"
foreach ($s in $satirlar) {
  $anahtar, $ozet = $s -split "\|"
  $yol = Join-Path "C:\Users\pc\yedek\geri-private" $anahtar
  if (-not (Test-Path -LiteralPath $yol)) { "EKSIK  $anahtar" }
  elseif ((Get-FileHash -LiteralPath $yol -Algorithm SHA256).Hash -ne $ozet) { "BOZUK  $anahtar" }
}
"Denetlenen kayıt: $(@($satirlar).Count)"
```

Uygulamayı geri yüklenen kopyayla denemek isterseniz `$env:DATABASE_URL`'i `gamejam_geri`'ye çevirip yalnız web sunucusunu başlatın. Kuyruk ve zamanlayıcıyı çalıştırmayın: bekleyen e-postalar gider, saklama görevi veri siler.

Deneme bitince:

```powershell
& "$pg\dropdb.exe" -h 127.0.0.1 -U postgres gamejam_geri
Remove-Item -Recurse -Force "C:\Users\pc\yedek\geri-private"
```

### Deneme kaydı (30.12.2026)

1–3. bölümdeki komutlar demo verisiyle, geçici ve ayrı bir PostgreSQL 18.7 sunucusunda çalıştırıldı (yalnız klasör yolları ve port değiştirildi).

| Kontrol | Sonuç |
|---|---|
| Tablolar | 98 tablonun satırları ve içerik özetleri aynı |
| Dosyalar | 90 dosya birebir aynı, 53 kayıtlı özet uyuştu |
| Bilerek silinen ve bozulan iki dosya | `EKSIK` ve `BOZUK` olarak yakalandı |
| Uygulama geri yüklenen kopyayla | Açıldı, denenen herkese açık sayfalar 200 döndü |

Render veritabanından yedek alma (4. bölümdeki komut) denenmedi.

## 4. Render ücretsiz planda kısıtlar

| Konu | Durum (`render.yaml`, `YAYIN.md`) |
|---|---|
| Disk | Kalıcı değil: uyku sonrası yüklenen dosyalar silinir |
| Veri | `DEMO_SIFIRLA=true`: her açılışta veritabanı demo verisiyle sıfırdan kurulur |
| Veritabanı süresi | Ücretsiz PostgreSQL yaklaşık 30 gün sonra sona erer |
| Dosya yedeği | Depoda bunun için bir araç yok; canlıdaki yüklemeler yedeklenmiyor |

Veritabanının yedeği, Render panelindeki **External Database URL** ile kendi bilgisayarınızdan alınabilir (bu adres sırdır; dosyaya yazmayın):

```powershell
$url = Read-Host "External Database URL"
& "$pg\pg_dump.exe" -Fc -f "$yedek\render.dump" $url
Remove-Variable url
```

Kalıcı yayın için: kalıcı diskli ücretli plan (`render.ucretli.yaml`), `DEMO_SIFIRLA=false` ve düzenli yedek.
