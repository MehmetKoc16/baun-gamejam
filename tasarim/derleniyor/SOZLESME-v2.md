# Sözleşme v2 — oyunsallaştırma eki (2026-12-09)

v1 (sozlesme.md) AYNEN geçerli. v2 yalnız EKLER; eski çağrılar bozulmaz. Sahne taklidi de bu eki uygular.

## sahneyiKur ayarlarına ek
- `bulunanBuglar: string[]` — daha önce yakalanmış bug kimlikleri (localStorage'dan, üst katman verir). Sahne bunları göstermez.

## Sahne nesnesine ek
- `olayDinle(ad, fn)` → aboneliği kaldıran fonksiyon döner. Olaylar (fn tek nesne alır):
  - `'bolge-ustunde'` `{ id: 'basvuru'|'kamp'|'jam'|'odul'|null }` — fare bir bölgenin yapısının üstüne gelince/çıkınca (yalnız değişimde).
  - `'bolge-tikla'` `{ id }` — yapıya tıklanınca. (Üst katman sayfayı o bölgenin paneline yumuşak kaydırır; kamera ilerle() ile gelir.)
  - `'bug-yakalandi'` `{ id, kalan, toplam }` — bug'a tıklanıp yakalama animasyonu başlayınca.
  - `'tum-buglar'` `{}` — son bug yakalanınca (sahne kendisi kalenin üstünde havai fişek patlatır).
  - `'dumen'` `{ acik: boolean }` — dümen modu açılınca/kapanınca.
  - `'yaris'` `{ durum: 'basladi'|'kapi'|'bitti'|'iptal', kapi: number, toplam: number, sureMs: number }`.
- `dumenAc()` / `dumenKapat()` — dümen modu: kaydırma kamerası askıya alınır, kamera gemiyi arkadan takip eder, gemi rotadan çıkar ve girdiyle yönetilir; yarış kapıları (şamandıralar) görünür. Kapatınca gemi rotasına yumuşakça döner, kamera kaydırma konumuna döner.
- `dumenGirdisi({ ileri, donus })` — her ikisi -1..1; üst katman klavye (W/S/A/D, ok tuşları) ve dokunmatik kumandadan her karede ya da değişimde gönderir.
- `havaiFisek()` — kalenin üstünde havai fişek gösterisi (rozet/başarı anında üst katman da çağırabilir).
- Hareket azaltma açıkken üst katman sahneyi hiç kurmaz (v1); oyun öğeleri statik sürümde: bug avı yok, dümen yok, görev günlüğü ve rozetler var.

## Ses (ses.js, üst katmana ait; sahne ses çalmaz)
`sesOlustur()` → `{ ac(), kapat(), acikMi(), ortamAyarla({ oran, dumen }), efekt(ad) }`; ad: `'tik'|'ustunde'|'bug'|'rozet'|'fisek'|'kapi'|'bitis'`. Varsayılan KAPALI; yalnız kullanıcı düğmeyle açar (tarayıcı otomatik çalma kuralı). Tercih localStorage'da.

## Rozetler (üst katman, localStorage `derleniyor_rozetler`)
- `kasif` — 4 bölgenin hepsini gördü (kaydırma ya da tıklama).
- `hata-ayiklayici` — tüm bug'ları yakaladı.
- `kaptan` — dümen moduna geçti.
- `rekor` — yarışı bitirdi (en iyi süre localStorage `derleniyor_yaris_rekor`).
- `erken-kus` — "Başvur" düğmesine tıkladı.
- `gizli` — Konami kodu (↑↑↓↓←→←→BA) → sahne.havaiFisek() + rozet.
