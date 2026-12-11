# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS frontend
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci

COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS backend
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd --system app \
    && useradd --system --gid app --home /app --shell /usr/sbin/nologin app

WORKDIR /app

COPY --from=backend /out/app /app/app
COPY --from=frontend /app/public /app/public

RUN mkdir -p /app/storage/app/private /app/storage/framework/cache /app/storage/framework/sessions /app/storage/logs \
    && chown -R app:app /app

USER app

ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000

# Render PORT değişkenini verir; Laravel Go SERVER_PORT okur.
# exec ile ./app PID 1 olur ve SIGTERM sinyalini doğrudan alır.
# Migrasyon her açılışta çalışır (tek örnek; ileri yönlü migrasyonlar zaten uygulananları atlar).
CMD ["sh", "-c", "./app migrate --force && SERVER_PORT=${PORT:-${SERVER_PORT:-8000}} exec ./app"]
