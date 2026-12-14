import http from 'k6/http';
import { check, sleep } from 'k6';

// (a) Kamusal okuma yükü: ana sayfa + etkinlik sayfası + oyun sayfası (0 -> 50 -> 0 VU)
const BASE_URL = (__ENV.BASE_URL || 'http://127.0.0.1:8000').replace(/\/+$/, '');
const EVENT_SLUG = __ENV.K6_ETKINLIK_SLUG || 'baun-game-jam-2026';
const GAME_SLUG = __ENV.K6_OYUN_SLUG || 'ornek-oyun';

export const options = {
  stages: [
    { duration: '20s', target: 50 },
    { duration: '40s', target: 50 },
    { duration: '20s', target: 0 },
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],
    http_req_failed: ['rate<0.01'],
  },
};

export default function () {
  const ana = http.get(`${BASE_URL}/`, { tags: { sayfa: 'ana_sayfa' } });
  check(ana, {
    'ana sayfa 200': (r) => r.status === 200,
  });

  const etkinlik = http.get(`${BASE_URL}/etkinlikler/${EVENT_SLUG}`, {
    tags: { sayfa: 'kamusal_etkinlik' },
  });
  check(etkinlik, {
    'etkinlik sayfası 200': (r) => r.status === 200,
  });

  const oyun = http.get(`${BASE_URL}/etkinlikler/${EVENT_SLUG}/oyunlar/${GAME_SLUG}`, {
    tags: { sayfa: 'kamusal_oyun' },
  });
  check(oyun, {
    'oyun sayfası 200': (r) => r.status === 200,
  });

  sleep(1);
}
