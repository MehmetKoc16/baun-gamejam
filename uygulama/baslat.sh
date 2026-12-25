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
#   tek          ücretsiz planda tek konteyner: migrasyon (ya da DEMO_SIFIRLA=true ise demo
#                verisiyle sıfırdan kurulum) + web, queue:work ve schedule:work (ölen işçi yeniden başlatılır)
#   diğer        ./app <komut> ... (ör. kullanici:yonetici, queue:failed)
set -eu

cd "${UYGULAMA_DIZINI:-/app}"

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

# gozcu <komut>: ./app <komut> sürecini ayakta tutar. Web ayakta kaldığı sürece Render konteyneri
# sağlıklı sayar; ölen kuyruk ya da zamanlayıcıyı başka kimse yeniden başlatmaz. TERM çocuğa iletilir
# ve yarım işini bitirmesi beklenir.
gozcu() {
    cocuk=
    trap 'kill -TERM $cocuk 2>/dev/null || true; wait $cocuk 2>/dev/null || true; exit 0' TERM INT
    while :; do
        ./app "$1" &
        cocuk=$!
        kod=0
        wait "$cocuk" || kod=$?
        echo "baslat: $1 durdu (kod $kod), yeniden başlatılıyor" >&2
        sleep "${YENIDEN_BASLATMA_SN:-5}" &
        cocuk=$!
        wait "$cocuk" || true
    done
}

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
tek)
    # Ücretsiz Render web örneğinde ayrı işçi/cron yok ve disk kalıcı değil. Sunucu her
    # açıldığında (uyku sonrası dahil) ya şema güncellenir ya da DEMO_SIFIRLA=true ise
    # veritabanı demo verisiyle sıfırdan kurulur; böylece demo görselleri diskle tutarlı kalır.
    if [ "${DEMO_SIFIRLA:-false}" = "true" ]; then
        if [ -z "${DEMO_PAROLA:-}" ]; then
            echo "DEMO_SIFIRLA=true ama DEMO_PAROLA tanımlı değil; parola loga yazılmasın diye durduruldu." >&2
            exit 1
        fi
        ./app migrate:fresh --force --seeder=ornek_veri
    else
        ./app migrate --force
    fi
    SERVER_PORT="${PORT:-${SERVER_PORT:-8000}}"
    export SERVER_PORT
    kuyruk_gozcu= zamanlayici_gozcu= web=
    trap 'kill -TERM $web $kuyruk_gozcu $zamanlayici_gozcu 2>/dev/null || true' TERM INT
    gozcu queue:work &
    kuyruk_gozcu=$!
    gozcu schedule:work &
    zamanlayici_gozcu=$!
    ./app "$@" &
    web=$!
    # Sinyal gelince wait erken döner; web gerçekten bitene kadar yeniden beklenir.
    while :; do
        kod=0
        wait "$web" || kod=$?
        kill -0 "$web" 2>/dev/null || break
    done
    # Web kendi kendine öldüyse de işçiler kapatılır; konteyner biter, Render yeniden başlatır.
    kill -TERM "$kuyruk_gozcu" "$zamanlayici_gozcu" 2>/dev/null || true
    wait "$kuyruk_gozcu" "$zamanlayici_gozcu" 2>/dev/null || true
    exit "$kod"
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
