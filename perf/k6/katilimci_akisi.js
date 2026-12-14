import http from 'k6/http';
import { check, fail, sleep } from 'k6';

// (b) Oturum açmış katılımcı akışı: giriş (CSRF jetonunu sayfadan/çerezden al) -> panel -> bildirimler -> çıkış
const BASE_URL = (__ENV.BASE_URL || 'http://127.0.0.1:8000').replace(/\/+$/, '');
const EMAIL = __ENV.K6_EPOSTA || 'katilimci-1@ornek.edu.tr';
const PASSWORD = __ENV.K6_PAROLA || '';

export const options = {
  stages: [
    { duration: '15s', target: 10 },
    { duration: '30s', target: 10 },
    { duration: '15s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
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

  const girisSayfasi = http.get(`${BASE_URL}/giris`, { tags: { adim: 'giris_sayfasi' } });
  check(girisSayfasi, {
    'giriş sayfası 200': (r) => r.status === 200,
  });

  const csrf = csrfBasliklari(girisSayfasi);
  const giris = http.post(
    `${BASE_URL}/giris`,
    JSON.stringify({ email: EMAIL, password: PASSWORD }),
    {
      headers: Object.assign(
        {
          'Content-Type': 'application/json',
          Accept: 'application/json',
        },
        csrf
      ),
      tags: { adim: 'giris_post' },
    }
  );
  check(giris, {
    'giriş başarılı (204)': (r) => r.status === 204,
  });

  const oturumlar = http.get(`${BASE_URL}/oturumlar`, { tags: { adim: 'panel_oturumlar' } });
  check(oturumlar, {
    'oturumlar paneli 200': (r) => r.status === 200,
  });

  const bildirimler = http.get(`${BASE_URL}/bildirimler`, { tags: { adim: 'bildirimler' } });
  check(bildirimler, {
    'bildirimler 200': (r) => r.status === 200,
  });

  const cikisCsrf = csrfBasliklari(bildirimler);
  const cikis = http.post(`${BASE_URL}/cikis`, null, {
    headers: Object.assign({ Accept: 'application/json' }, cikisCsrf),
    tags: { adim: 'cikis' },
  });
  check(cikis, {
    'çıkış 204': (r) => r.status === 204,
  });

  sleep(1);
}
