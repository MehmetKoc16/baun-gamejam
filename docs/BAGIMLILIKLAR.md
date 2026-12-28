# Bağımlılıklar

Kaynak: `uygulama/go.mod`, `uygulama/package.json`, kilitli sürümler `package-lock.json`. Kullanım yerleri kodda arandı.

## Go (doğrudan)

| Paket | Sürüm | Ne için | Nerede |
|---|---|---|---|
| `go.laravel.com` | v0.3.0 | Web çatısı: rota, doğrulama, yetki, veritabanı, kuyruk, zamanlayıcı | `bootstrap/app.go` ve tüm uygulama |
| `github.com/signintech/gopdf` | v0.39.1 | PDF üretimi (sertifika, rapor) | `services/sertifika_pdf.go`, `services/disa_aktarim.go` |
| `github.com/skip2/go-qrcode` | v0.0.0-20200617195104 | Sertifikadaki doğrulama QR kodu | `services/sertifika_pdf.go` |
| `github.com/xuri/excelize/v2` | v2.11.1 | XLSX dışa aktarma | `services/disa_aktarim.go` |
| `github.com/jackc/pgx/v5` | v5.12.0 | Veritabanı hata kodlarını okumak (`pgconn`) | `services/dosya.go`, `services/lojistik.go` |

## npm (`dependencies`)

| Paket | İstenen | Kurulu | Ne için | Nerede |
|---|---|---|---|---|
| `@inertiajs/react` | ^3.8.0 | 3.11.0 | Sunucu rotaları ile React sayfaları arasındaki köprü | `resources/js/app.tsx`, sayfalar |
| `@inertiajs/vite` | ^3.8.0 | | Inertia Vite eklentisi | `vite.config.ts` |
| `react` | ^19.3.0 | 19.3.1 | Arayüz | `resources/js/` |
| `react-dom` | ^19.3.0 | 19.3.1 | React'in tarayıcıya çizimi | Doğrudan `import` yok; Inertia React gerektirir |
| `@laravel/echo-react` | ^2.6.3 | 2.6.3 | Canlı duvar aboneliği (Reverb) | `resources/js/app.tsx` |
| `laravel-echo` | ^2.6.3 | 2.6.3 | Echo çekirdeği | `@laravel/echo-react` gerektirir |
| `pusher-js` | ^8.6.0 | 8.6.0 | Reverb'in kullandığı WebSocket protokolü | Echo gerektirir |
| `qrcode.react` | 4.2.0 | 4.2.0 | Yoklama ekranındaki dönen QR | `resources/js/pages/Kamp/YoklamaOturumu.tsx` |
| `tailwindcss` | ^4.3.3 | 4.3.5 | CSS | `resources/css/app.css` |
| `@tailwindcss/vite` | ^4.3.3 | | Tailwind Vite eklentisi | `vite.config.ts` |
| `@vitejs/plugin-react` | ^6.1.1 | | React derleme eklentisi | `vite.config.ts` |
| `vite` (= `@voidzero-dev/vite-plus-core`) | 8.3.8001 | 8.3.8001 | Derleyici | `package.json` `overrides` |
| `typescript` | ^5.9.3 | 5.9.3 | Tip denetimi (`npm run types:check`) | `tsconfig.json` |
| `@types/react`, `@types/react-dom` | ^19.3.0 | | TypeScript tip tanımları | Derleme zamanı |

## npm (`devDependencies`)

| Paket | İstenen | Kurulu | Ne için | Nerede |
|---|---|---|---|---|
| `vite-plus` | 1.8.0 | 1.8.0 | `vp` komutu: geliştirme, derleme, lint, biçim | `vite.config.ts`, `package.json` betikleri |
| `laravel-vite-plugin` | ^3.2.0 | 3.2.1 | Varlıkların Laravel sayfasına bağlanması | `vite.config.ts` |
| `concurrently` | ^10.0.6 | 10.0.7 | Sunucu, kuyruk ve Vite'ı birlikte başlatma | `npm run dev` |
| `@types/node` | ^22.13.5 | | Node tip tanımları | `tsconfig.json` |

## Güvenlik taraması

27.12.2026 tarihinde bakıldı: `npm audit` bulgusu yalnız `ws` paketinde. `ws` yalnız geliştirme bağımlılığıdır (`vite-plus` zinciriyle gelir, kilit dosyasında `dev: true`); canlıdaki imaja girmez.
