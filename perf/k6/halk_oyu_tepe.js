import http from 'k6/http';
import { check, fail } from 'k6';

// (c) Halk oyu tepe yükü: aynı anda çok kullanıcı, her VU kendi @ornek.edu.tr test hesabıyla
// giriş yapıp tekil oy kullanır ve ikinci mükerrer oy denemesinin reddedildiğini doğrular.
const BASE_URL = (__ENV.BASE_URL || 'http://127.0.0.1:8000').replace(/\/+$/, '');
const EVENT_SLUG = __ENV.K6_ETKINLIK_SLUG || 'baun-game-jam-2026';
const GAME_SLUG = __ENV.K6_OYUN_SLUG || 'ornek-oyun';
const USER_PREFIX = __ENV.K6_OY_ONEK || 'katilimci-';
const PASSWORD = __ENV.K6_PAROLA || '';
const VUS = Number(__ENV.K6_VUS || 20);

export const options = {
  scenarios: {
    halk_oyu_tepe: {
      executor: 'per-vu-iterations',
      vus: VUS,
      iterations: 1,
      maxDuration: '2m',
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<500'],
    'http_req_failed{adim:giris_post}': ['rate<0.01'],
    'http_req_failed{adim:ilk_oy}': ['rate<0.01'],
  },
};

function csrfBasliklari(res) {
  const basliklar = {};
  const jar = http.cookieJar();
  const jarCookies = jar.cookiesForURL(BASE_URL);
  const xsrfList = (res && res.cookies && res.cookies['XSRF-TOKEN']) || null;
  if (xsrfList && xsrfList.length > 0 && xsrfList[0].value) {
    basliklar['X-XSRF-TOKEN'] = decodeURIComponent(xsrfList[0].value);
  } else if (jarCookies && jarCookies['XSRF-TOKEN'] && jarCookies['XSRF-TOKEN'].length > 0) {
    basliklar['X-XSRF-TOKEN'] = decodeURIComponent(jarCookies['XSRF-TOKEN'][0]);
  }
  if (res && res.body) {
    const m = res.body.match(/<meta\s+name="csrf-token"\s+content="([^"]+)"/i);
    if (m && m[1]) {
      basliklar['X-CSRF-TOKEN'] = m[1];
    }
  }
  return basliklar;
}

export default function () {
  if (!PASSWORD) {
    fail('K6_PAROLA ortam değişkeni zorunludur (parola betiğe gömülmez).');
  }

  const email = `${USER_PREFIX}${__VU}@ornek.edu.tr`;

  const girisSayfasi = http.get(`${BASE_URL}/giris`, { tags: { adim: 'giris_sayfasi' } });
  const giris = http.post(
    `${BASE_URL}/giris`,
    JSON.stringify({ email: email, password: PASSWORD }),
    {
      headers: Object.assign(
        {
          'Content-Type': 'application/json',
          Accept: 'application/json',
        },
        csrfBasliklari(girisSayfasi)
      ),
      tags: { adim: 'giris_post' },
    }
  );
  if (!check(giris, { 'giriş 204': (r) => r.status === 204 })) {
    fail(`VU ${__VU} (${email}) giriş yapamadı: HTTP ${giris.status}`);
  }

  const oyunYolu = `${BASE_URL}/etkinlikler/${EVENT_SLUG}/oyunlar/${GAME_SLUG}`;
  const oyunSayfasi = http.get(oyunYolu, { tags: { adim: 'oyun_sayfasi' } });
  check(oyunSayfasi, { 'oyun sayfası 200': (r) => r.status === 200 });

  // İlk oy: sunucu 302 (oyun sayfasına yönlendirme) veya 200 döner.
  const ilkOy = http.post(`${oyunYolu}/oy`, null, {
    headers: csrfBasliklari(oyunSayfasi),
    redirects: 0,
    tags: { adim: 'ilk_oy' },
  });
  check(ilkOy, {
    'ilk oy kabul edildi (302 veya 200)': (r) => r.status === 302 || r.status === 200,
    'ilk oyda sunucu hatası yok': (r) => r.status < 500,
  });

  // İkinci mükerrer oy denemesi: tekil oy kuralı gereği 422 (JSON) ile reddedilmelidir.
  const tekrarOy = http.post(`${oyunYolu}/oy`, JSON.stringify({}), {
    headers: Object.assign(
      {
        'Content-Type': 'application/json',
        Accept: 'application/json',
      },
      csrfBasliklari(ilkOy)
    ),
    tags: { adim: 'mukerrer_oy' },
  });
  check(tekrarOy, {
    'mükerrer oy 422 ile reddedildi': (r) => r.status === 422,
    'mükerrer oyda sunucu hatası yok': (r) => r.status < 500,
  });
}
