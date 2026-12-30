'use strict';
// Fırtına hatları koparır; tek teknisyen ve üç ısıtıcıyla sabaha kadar binaları sıcak tut.
const M = { x: 480, y: 280 }, SURE = 90;
const BINA = [
  { ad: 'Yatakhane', x: 190, y: 150, renk: '#f87171' }, { ad: 'Revir', x: 480, y: 96, renk: '#f9a8d4' },
  { ad: 'Radyo', x: 770, y: 150, renk: '#7dd3fc' }, { ad: 'Sera', x: 790, y: 410, renk: '#86efac' },
  { ad: 'Mutfak', x: 480, y: 466, renk: '#fcd34d' }, { ad: 'Atölye', x: 170, y: 410, renk: '#c4b5fd' },
];
let binalar, usta, zaman, kopma, isitici, secili, siddet, bilgi, kar;

function kur() {
  binalar = BINA.map((b) => ({ ...b, isi: 100, kopuk: false, dondu: false, tamir: 0, x2: (b.x + M.x) / 2, y2: (b.y + M.y) / 2 }));
  usta = { x: M.x, y: M.y + 34, sira: [] };
  zaman = 0; kopma = 1.5; isitici = 3; secili = 0; siddet = 0;
  bilgi = { metin: 'Kopan hatta tıkla, teknisyen gidip onarsın.', kalan: 6 };
  kar ??= Array.from({ length: 170 }, () => ({ x: Math.random() * 960, y: Math.random() * 540, h: 0.5 + Math.random() }));
}
function gonder(b) {
  if (!b.kopuk || b.dondu || usta.sira.includes(b) || usta.sira.length >= 3) return;
  usta.sira.push(b);
  O.ses(520, 0.08, 'triangle', 0.1);
}
function isit(b) {
  if (b.dondu || !isitici || b.isi > 85) return;
  isitici--;
  b.isi = Math.min(100, b.isi + 50);
  O.parcacik(b.x, b.y, 30, '#fb923c', 150);
  O.ses(300, 0.35, 'triangle', 0.13, 620);
}

function guncelle(dt) {
  zaman += dt;
  bilgi.kalan -= dt;
  siddet = Math.min(1, zaman / SURE);
  for (const k of kar) { k.x = (k.x + (160 + siddet * 420) * k.h * dt) % 970; k.y = (k.y + (70 + siddet * 90) * k.h * dt) % 550; }
  if (zaman >= SURE) {
    const n = binalar.filter((b) => !b.dondu).length;
    return O.bitir(true, 'Güneş doğdu!', [`İstasyon geceyi atlattı: 6 binadan ${n} tanesi ayakta.`, n === 6 ? 'Kusursuz nöbet.' : 'Altısını birden kurtarabilir misin?']);
  }
  kopma -= dt;
  if (kopma <= 0) {
    const aday = binalar.filter((b) => !b.kopuk && !b.dondu);
    if (aday.length) {
      const b = aday[Math.floor(Math.random() * aday.length)];
      b.kopuk = true; b.tamir = 0;
      O.salla(5);
      O.parcacik(b.x2, b.y2, 26, '#fde047', 230);
      O.ses(900, 0.22, 'sawtooth', 0.08, 90);
    }
    kopma = 2.7 - siddet * 1.3 + Math.random();
  }

  if (O.yeni.has('sag')) secili = (secili + 1) % 6;
  if (O.yeni.has('sol')) secili = (secili + 5) % 6;
  if (O.yeni.has('eylem')) gonder(binalar[secili]);
  if (O.yeni.has('yukari')) isit(binalar[secili]);
  if (O.isaret.yeni) {
    const { x, y } = O.isaret;
    const i = binalar.findIndex((b) => Math.hypot(b.x - x, b.y - y) < 50);
    const h = binalar.findIndex((b) => Math.hypot(b.x2 - x, b.y2 - y) < 48);
    if (i >= 0) { secili = i; if (binalar[i].kopuk && binalar[i].isi > 45) gonder(binalar[i]); else isit(binalar[i]); }
    else if (h >= 0) { secili = h; gonder(binalar[h]); }
  }

  while (usta.sira[0]?.dondu) usta.sira.shift();
  const is_ = usta.sira[0], hx = is_ ? is_.x2 : M.x, hy = is_ ? is_.y2 : M.y + 34;
  const u = Math.hypot(hx - usta.x, hy - usta.y), v = 170 * dt;
  if (u > v) { usta.x += ((hx - usta.x) / u) * v; usta.y += ((hy - usta.y) / u) * v; }
  else if (is_) {
    is_.tamir += dt / 1.1;
    if (Math.random() < dt * 14) { O.parcacik(is_.x2, is_.y2, 3, '#7dd3fc', 130, 0.3); O.ses(1200 + Math.random() * 500, 0.03, 'square', 0.025); }
    if (is_.tamir >= 1) { is_.kopuk = false; usta.sira.shift(); O.ses(440, 0.22, 'triangle', 0.13, 880); }
  }
  for (const b of binalar) {
    if (b.dondu) continue;
    b.isi = Math.min(100, Math.max(0, b.isi + (b.kopuk ? -(7.2 + siddet * 5) : 3.8) * dt));
    if (b.isi > 0) continue;
    b.dondu = true;
    O.salla(10);
    O.parcacik(b.x, b.y, 40, '#bae6fd', 200);
    O.ses(240, 0.7, 'sine', 0.16, 50);
    bilgi = { metin: `${b.ad} dondu.`, kalan: 3 };
    if (binalar.filter((q) => q.dondu).length === 3) return O.bitir(false, 'İstasyon karanlıkta kaldı', [`${Math.floor(zaman)} saniye dayandın. Üç bina donunca nöbet biter.`, 'Isıtıcıları en soğuk binaya sakla.']);
  }
}

function ciz(g) {
  const z = performance.now() / 1000;
  const gk = g.createLinearGradient(0, 0, 0, 540);
  gk.addColorStop(0, '#0c2430'); gk.addColorStop(1, '#2f5560');
  g.fillStyle = gk; g.fillRect(-10, -10, 980, 560);
  g.fillStyle = 'rgba(226,246,250,0.07)';
  for (const [x, y, r] of [[200, 300, 210], [640, 200, 250], [760, 480, 190], [380, 470, 230]]) { g.beginPath(); g.ellipse(x, y, r, r * 0.4, 0.2, 0, 7); g.fill(); }

  binalar.forEach((b, i) => {
    g.lineWidth = 4;
    if (b.kopuk || b.dondu) {
      g.strokeStyle = b.dondu ? '#475569' : '#7f1d1d';
      for (const [bx, by] of [[M.x, M.y], [b.x, b.y]]) { g.beginPath(); g.moveTo(bx, by); g.quadraticCurveTo((bx + b.x2) / 2, (by + b.y2) / 2 + 16, b.x2 + (bx - b.x2) * 0.2, b.y2 + (by - b.y2) * 0.2 + 12); g.stroke(); }
    } else {
      g.strokeStyle = '#0f766e'; g.beginPath(); g.moveTo(M.x, M.y); g.lineTo(b.x, b.y); g.stroke();
      g.fillStyle = '#fde68a';
      for (let k = 0; k < 4; k++) { const t = (z * 0.55 + k / 4) % 1; g.beginPath(); g.arc(M.x + (b.x - M.x) * t, M.y + (b.y - M.y) * t, 3.5, 0, 7); g.fill(); }
    }
    if (b.kopuk && !b.dondu) {
      const p = 1 + Math.sin(z * 7) * 0.12, no = usta.sira.indexOf(b);
      g.fillStyle = no >= 0 ? '#0e7490' : '#dc2626';
      g.beginPath(); g.arc(b.x2, b.y2, 19 * p, 0, 7); g.fill();
      O.yazi(no >= 0 ? String(no + 1) : '!', b.x2, b.y2 + 1, 20, '#fff', 'center', 800);
      if (b.tamir) { g.strokeStyle = '#a5f3fc'; g.lineWidth = 5; g.beginPath(); g.arc(b.x2, b.y2, 26, -1.57, -1.57 + 6.283 * b.tamir); g.stroke(); }
    }
    if (!b.dondu) {
      const p = g.createRadialGradient(b.x, b.y, 4, b.x, b.y, 80);
      p.addColorStop(0, `rgba(251,191,36,${0.5 * (b.isi / 100)})`); p.addColorStop(1, 'rgba(251,191,36,0)');
      g.fillStyle = p; g.fillRect(b.x - 80, b.y - 80, 160, 160);
    }
    g.fillStyle = b.dondu ? '#64748b' : '#134e4a'; g.beginPath(); g.roundRect(b.x - 34, b.y - 14, 68, 36, 4); g.fill();
    g.fillStyle = b.dondu ? '#cbd5e1' : b.renk; g.beginPath(); g.moveTo(b.x - 42, b.y - 12); g.lineTo(b.x, b.y - 38); g.lineTo(b.x + 42, b.y - 12); g.fill();
    g.fillStyle = 'rgba(255,255,255,0.85)'; g.beginPath(); g.moveTo(b.x - 22, b.y - 25); g.lineTo(b.x, b.y - 39); g.lineTo(b.x + 22, b.y - 25); g.quadraticCurveTo(b.x, b.y - 28, b.x - 22, b.y - 25); g.fill();
    g.fillStyle = b.dondu ? '#334155' : b.isi > 30 || Math.sin(z * 12) > 0 ? '#fde68a' : '#451a03';
    g.fillRect(b.x - 24, b.y - 4, 13, 13); g.fillRect(b.x + 11, b.y - 4, 13, 13);
    g.fillStyle = '#062c30'; g.fillRect(b.x - 36, b.y + 27, 72, 9);
    g.fillStyle = b.isi > 50 ? '#4ade80' : b.isi > 25 ? '#fbbf24' : '#f87171'; g.fillRect(b.x - 35, b.y + 28, 0.7 * b.isi, 7);
    O.yazi(b.dondu ? 'dondu' : b.ad, b.x, b.y + 48, 14, '#e2f5f5', 'center');
    if (i === secili) { g.strokeStyle = '#fff'; g.lineWidth = 2; g.setLineDash([6, 5]); g.beginPath(); g.roundRect(b.x - 50, b.y - 46, 100, 106, 10); g.stroke(); g.setLineDash([]); }
  });

  g.fillStyle = '#0f3d3a'; g.beginPath(); g.arc(M.x, M.y, 36, 0, 7); g.fill();
  g.strokeStyle = '#5eead4'; g.lineWidth = 3; g.stroke();
  g.fillStyle = '#fde047'; g.beginPath(); g.moveTo(M.x + 5, M.y - 20); g.lineTo(M.x - 11, M.y + 4); g.lineTo(M.x - 1, M.y + 4); g.lineTo(M.x - 5, M.y + 20); g.lineTo(M.x + 11, M.y - 5); g.lineTo(M.x + 1, M.y - 5); g.fill();
  g.fillStyle = '#ea580c'; g.beginPath(); g.roundRect(usta.x - 7, usta.y - 6, 14, 17, 5); g.fill();
  g.fillStyle = '#fed7aa'; g.beginPath(); g.arc(usta.x, usta.y - 11, 6, 0, 7); g.fill();
  g.fillStyle = '#fde047'; g.beginPath(); g.arc(usta.x, usta.y - 13, 7, Math.PI, 0); g.fill();

  g.strokeStyle = 'rgba(255,255,255,0.6)'; g.lineWidth = 1.6; g.beginPath();
  for (const k of kar) { g.moveTo(k.x, k.y); g.lineTo(k.x - 3 - siddet * 12 * k.h, k.y - 3); }
  g.stroke();
  g.fillStyle = 'rgba(4,22,28,0.82)'; g.beginPath(); g.roundRect(12, 12, 300, 34, 8); g.fill();
  O.yazi('Sabaha', 24, 29, 14, '#99f6e4'); O.yazi(`${Math.ceil(Math.max(0, SURE - zaman))} sn`, 80, 29, 16, '#fff', 'left', 800);
  O.yazi('Isıtıcı', 158, 29, 14, '#99f6e4');
  for (let i = 0; i < 3; i++) { g.fillStyle = i < isitici ? '#fb923c' : '#1f4048'; g.beginPath(); g.roundRect(214 + i * 26, 20, 18, 18, 4); g.fill(); }
  if (bilgi.kalan > 0) { g.fillStyle = 'rgba(4,22,28,0.85)'; g.beginPath(); g.roundRect(300, 326, 360, 32, 8); g.fill(); O.yazi(bilgi.metin, 480, 342, 15, '#fff', 'center'); }
}

O.baslat({
  ad: 'Son İstasyon', renk: '#5eead4',
  anlatim: ['Kar fırtınası enerji hatlarını koparıyor. 90 saniye boyunca binaları sıcak tut; üç bina donarsa nöbet biter.', 'Tek teknisyenin ve üç ısıtıcın var, sırayı iyi seç.'],
  kontroller: [[['Tıkla'], 'kopan hattı onar, soğuyan binaya ısıtıcı ver'], [['←', '→'], 'bina seç'], [['Boşluk'], 'teknisyeni gönder'], [['↑'], 'ısıtıcı kullan']],
  kur, guncelle, ciz,
});
