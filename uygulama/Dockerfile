# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS frontend
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
# Vite yalnız VITE_ önekli değişkenleri pakete gömer. Render ortam değişkenlerini Docker
# derlemesine build argümanı olarak verir; Reverb anahtarı yoksa Echo kurulmaz ve duvar
# yoklamaya düşer (resources/js/canliYayin.ts).
ARG VITE_REVERB_APP_KEY=""
ARG VITE_REVERB_HOST=""
ARG VITE_REVERB_PORT=""
ARG VITE_REVERB_SCHEME=""
RUN npm run build

FROM golang:1.27-bookworm AS backend
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata gosu \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd --system app \
    && useradd --system --gid app --home /app --shell /usr/sbin/nologin app

WORKDIR /app

COPY --from=backend /out/app /app/app
COPY --from=frontend /app/public /app/public
COPY --chmod=0755 baslat.sh /app/baslat

RUN mkdir -p /app/storage/app/private /app/storage/framework/cache /app/storage/framework/sessions /app/storage/logs \
    && chown -R app:app /app

# USER app yok: baslat root olarak açılır, kalıcı diskin (Render, /app/storage/app) sahibini
# app kullanıcısına verir ve uygulamayı gosu ile app kullanıcısına düşerek çalıştırır.
# Render disk bağlama noktasının sahipliğini belgelemiyor; bu adım yazma iznini garanti eder.

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000

# Tek imaj, rol seçimi baslat.sh ile: web (varsayılan), kuyruk, zamanlayici, reverb, migrate.
# Render servisleri dockerCommand ile rolü verir (render.yaml). ENTRYPOINT kullanılmadı:
# dockerCommand CMD'yi değiştirse de tüm komutu değiştirse de "/app/baslat <rol>" aynı çalışır.
# Migrasyon artık her açılışta değil, web servisinin preDeployCommand'ında bir kez çalışır.
# exec zinciri sayesinde ./app PID 1 olur ve SIGTERM sinyalini doğrudan alır.
CMD ["/app/baslat", "web"]
