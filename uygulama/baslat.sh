#!/bin/sh
# Tek imaj, birden çok rol: Render servisleri rolü dockerCommand ile seçer
# (render.yaml). Rol verilmezse web sunucusu başlar.
#
#   web          HTTP sunucusu (PORT -> SERVER_PORT)
#   kuyruk       ./app queue:work (e-posta outbox, sertifika, GitHub, yayın işleri)
#   zamanlayici  ./app schedule:run: o dakikada vadesi gelen görevler (Render Cron, her dakika)
#   zamanlayici-dongu  ./app schedule:work: aynı görevler, cron yerine kalıcı süreçte
#   reverb       ./app reverb:start (PORT -> REVERB_SERVER_PORT)
#   migrate      ./app migrate --force (Render preDeployCommand; dağıtım başına bir kez)
#   diğer        ./app <komut> ... (ör. kullanici:yonetici, queue:failed)
set -eu

cd /app

# Root olarak açıldıysa (Dockerfile'da USER yok): kalıcı diskin bağlandığı klasörü hazırla,
# sahipliğini app kullanıcısına ver ve aynı betiği yetkisiz kullanıcıyla yeniden çalıştır.
if [ "$(id -u)" = "0" ]; then
    mkdir -p /app/storage/app/private /app/storage/framework/cache /app/storage/framework/sessions /app/storage/logs
    chown -R app:app /app/storage
    exec gosu app /app/baslat "$@"
fi

# Render generateValue çıktısı "base64:" öneksiz 32 baytlık base64 değeridir; Laravel Go
# önek olmadan değeri ham bayt sayar. Yalnız 32 bayta çözülen öneksiz değer düzeltilir;
# başka her biçim olduğu gibi kalır ve uygulama açılışta anlaşılır hata verir.
if [ -n "${APP_KEY:-}" ] && [ "${APP_KEY#base64:}" = "$APP_KEY" ]; then
    boy=$(printf '%s' "$APP_KEY" | base64 -d 2>/dev/null | wc -c || true)
    if [ "$boy" = "32" ]; then
        APP_KEY="base64:$APP_KEY"
        export APP_KEY
    fi
fi

rol="${1:-web}"
if [ "$#" -gt 0 ]; then
    shift
fi

case "$rol" in
web)
    # Ücretsiz planda preDeployCommand yoksa migrasyon yalnız web açılışında çalıştırılabilir.
    if [ "${BASLANGICTA_MIGRATE:-false}" = "true" ]; then
        ./app migrate --force
    fi
    SERVER_PORT="${PORT:-${SERVER_PORT:-8000}}"
    export SERVER_PORT
    exec ./app "$@"
    ;;
kuyruk)
    exec ./app queue:work "$@"
    ;;
zamanlayici)
    exec ./app schedule:run "$@"
    ;;
zamanlayici-dongu)
    exec ./app schedule:work "$@"
    ;;
reverb)
    REVERB_SERVER_PORT="${PORT:-${REVERB_SERVER_PORT:-8080}}"
    export REVERB_SERVER_PORT
    exec ./app reverb:start "$@"
    ;;
migrate)
    exec ./app migrate --force "$@"
    ;;
*)
    exec ./app "$rol" "$@"
    ;;
esac
