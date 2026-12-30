'use strict';
const K = 40, UST = 10, GECMIS = 300; // 300 kare = 5 saniye
const BOLUMLER = [
  { ipucu: 'Anahtarı al, kapıya ulaş. Dikene düşersen R ile zamanı geri sar.', harita: [
    '########################', '#......................#', '#......................#', '#......................#',
    '#......................#', '#......................#', '#............K.........#', '#...........###........#',
    '#........##............#', '#.....#................#', '#S....#..............D.#', '#########^^^###^^^######',
    '########################'] },
  { ipucu: 'Anahtar zamandan etkilenmez: çukura atla, al, sonra geri sar.', harita: [
    '########################', '#......................#', '#......................#', '#......................#',
    '#............o.........#', '#......................#', '#S...................D.#', '########...####~~~~~####',
    '########...####.....####', '########...####.....####', '########...####.....####', '########.K.####^^^^^####',
    '########################'] },
  { ipucu: 'Köprü arkandan çöker. Geri dönüş yolunu artık biliyorsun.', harita: [
    '########################', '#......................#', '#......................#', '#......................#',
    '#......................#', '#......................#', '#D.....................#', '####...................#',
    '#........o...o.........#', '#...##.................#', '#S.................K...#', '######~~~~~~~~~~~~######',
    '######^^^^^^^^^^^^######'] },
];
const COKME = 0.4;
let bolum, harita, oyuncu, zaman, gecmis, bloklar, testereler, dikenler, anahtar, kapi, sure, sarma, sariyor, gecis, kosu;

function bolumKur(no) {
  bolum = no;
  harita = BOLUMLER[no].harita;
  bloklar = new Map();
  testereler = [];
  dikenler = [];
  zaman = 0;
  gecmis = [];
  gecis = 1;
  harita.forEach((satir, r) => [...satir].forEach((h, c) => {
    const x = c * K, y = r * K + UST;
    if (h === 'S') oyuncu = { x: x + 8, y: y + 8, vx: 0, vy: 0, yer: 0, zipla: 0, yon: 1, olu: false };
    if (h === 'K') anahtar = { x: x + 20, y: y + 20, alindi: false };
    if (h === 'D') kapi = { x, y };
    if (h === '~') bloklar.set(c + ',' + r, { x, y, temas: null });
    if (h === 'o') testereler.push({ x: x + 20, y: y + 20, faz: c });
    if (h === '^') dikenler.push({ x, y });
  }));
}

const E = { g: 24, y: 32 };
function dolu(c, r) {
  const h = harita[r]?.[c];
  if (h === undefined || h === '#') return true;
  if (h !== '~') return false;
  const b = bloklar.get(c + ',' + r);
  return b.temas === null || zaman - b.temas < COKME;
}
function carpar(x, y) {
  for (let r = Math.floor((y - UST) / K); r <= Math.floor((y + E.y - 0.01 - UST) / K); r++)
    for (let c = Math.floor(x / K); c <= Math.floor((x + E.g - 0.01) / K); c++) if (dolu(c, r)) return true;
  return false;
}
const testereY = (t) => t.y + Math.sin(zaman * 2.1 + t.faz) * 58;

function ol() {
  oyuncu.olu = true;
  O.salla(9);
  O.parcacik(oyuncu.x + 12, oyuncu.y + 16, 26, '#fbbf24', 220);
  O.ses(220, 0.35, 'sawtooth', 0.1, 60);
}

function guncelle(dt) {
  gecis = Math.max(0, gecis - dt * 2);
  if (O.yeni.has('bastan')) return bolumKur(bolum);
  sariyor = O.tus.has('geri') && gecmis.length > 0;
  if (sariyor) {
    let k;
    for (let i = 0; i < 2 && gecmis.length; i++) k = gecmis.pop();
    [oyuncu.x, oyuncu.y, oyuncu.vx, oyuncu.vy, oyuncu.yon, zaman] = k;
    oyuncu.olu = false;
    for (const b of bloklar.values()) if (b.temas !== null && b.temas > zaman) b.temas = null;
    sarma += dt;
    if (Math.floor(sarma * 14) !== Math.floor((sarma - dt) * 14)) O.ses(300 + gecmis.length * 1.6, 0.07, 'triangle', 0.06);
    return;
  }
  sure += dt;
  if (oyuncu.olu) return;
  gecmis.push([oyuncu.x, oyuncu.y, oyuncu.vx, oyuncu.vy, oyuncu.yon, zaman]);
  if (gecmis.length > GECMIS) gecmis.shift();
  zaman += dt;

  const yon = (O.tus.has('sag') ? 1 : 0) - (O.tus.has('sol') ? 1 : 0);
  oyuncu.vx += (yon * 220 - oyuncu.vx) * Math.min(1, dt * 14);
  if (yon) { oyuncu.yon = yon; kosu += dt * 11; }
  oyuncu.yer = Math.max(0, oyuncu.yer - dt);
  oyuncu.zipla = Math.max(0, oyuncu.zipla - dt);
  if (O.yeni.has('yukari') || O.yeni.has('eylem')) oyuncu.zipla = 0.12;
  if (oyuncu.zipla && oyuncu.yer) {
    oyuncu.vy = -570;
    oyuncu.yer = oyuncu.zipla = 0;
    O.ses(330, 0.14, 'square', 0.05, 560);
  }
  oyuncu.vy = Math.min(700, oyuncu.vy + 1500 * dt);
  const nx = oyuncu.x + oyuncu.vx * dt;
  if (carpar(nx, oyuncu.y)) oyuncu.vx = 0; else oyuncu.x = nx;
  const ny = oyuncu.y + oyuncu.vy * dt;
  if (carpar(oyuncu.x, ny)) {
    if (oyuncu.vy > 0) {
      const r = Math.floor((ny + E.y - UST) / K);
      oyuncu.y = r * K + UST - E.y;
      oyuncu.yer = 0.09;
      for (const c of [Math.floor(oyuncu.x / K), Math.floor((oyuncu.x + E.g - 0.01) / K)]) {
        const b = bloklar.get(c + ',' + r);
        if (b && b.temas === null) { b.temas = zaman; O.ses(140, 0.12, 'square', 0.05, 80); }
      }
    }
    oyuncu.vy = 0;
  } else oyuncu.y = ny;

  const mx = oyuncu.x + E.g / 2, my = oyuncu.y + E.y / 2;
  if (dikenler.some((d) => mx > d.x + 2 && mx < d.x + K - 2 && oyuncu.y + E.y > d.y + 16)) return ol();
  if (testereler.some((t) => Math.hypot(mx - t.x, my - testereY(t)) < 32)) return ol();
  if (!anahtar.alindi && Math.hypot(mx - anahtar.x, my - anahtar.y) < 30) {
    anahtar.alindi = true;
    O.parcacik(anahtar.x, anahtar.y, 24, '#34d399', 160);
    O.ses(660, 0.12, 'triangle', 0.14);
    setTimeout(() => O.ses(990, 0.2, 'triangle', 0.14), 90);
  }
  if (anahtar.alindi && Math.abs(mx - kapi.x - 20) < 20 && Math.abs(my - kapi.y - 20) < 30) {
    O.ses(523, 0.3, 'triangle', 0.14, 1046);
    if (bolum + 1 < BOLUMLER.length) return bolumKur(bolum + 1);
    const s = Math.round(sure);
    O.bitir(true, 'Kum saatinden kaçtın!', [`Üç bölümü ${Math.floor(s / 60)} dk ${s % 60} sn içinde bitirdin.`,
      s < 60 ? 'Zaman senden hızlı değil.' : 'Bir dakikanın altına inebilir misin?']);
  }
}

function ciz(g) {
  const z = performance.now() / 1000;
  const gk = g.createLinearGradient(0, 0, 0, O.YUK);
  gk.addColorStop(0, '#111a30'); gk.addColorStop(0.6, '#2a2f4a'); gk.addColorStop(1, '#5b4636');
  g.fillStyle = gk;
  g.fillRect(-10, -10, O.GEN + 20, O.YUK + 20);
  g.fillStyle = 'rgba(255,241,205,0.9)';
  g.beginPath(); g.arc(760, 120, 44, 0, 7); g.fill();
  g.fillStyle = '#1a2340';
  g.beginPath(); g.arc(778, 110, 40, 0, 7); g.fill();
  for (const [taban, genlik, renk, kay] of [[400, 34, '#2b2c42', 0], [450, 26, '#3a3140', 2]]) {
    g.fillStyle = renk;
    g.beginPath(); g.moveTo(-10, O.YUK);
    for (let x = -10; x <= 970; x += 20) g.lineTo(x, taban + Math.sin(x / 130 + kay) * genlik + Math.sin(x / 47 + kay) * 8);
    g.lineTo(970, O.YUK); g.fill();
  }

  harita.forEach((satir, r) => [...satir].forEach((h, c) => {
    if (h !== '#') return;
    const x = c * K, y = r * K + UST;
    g.fillStyle = (c * 7 + r * 13) % 5 < 2 ? '#8a6a45' : '#7d5f3f';
    g.fillRect(x, y, K + 0.5, K + 0.5);
    g.fillStyle = 'rgba(40,24,14,0.35)';
    g.fillRect(x, y + K - 3, K, 3); g.fillRect(x + ((c + r) % 2 ? 26 : 12), y, 2, K - 3);
    if (r > 0 && harita[r - 1][c] !== '#') { g.fillStyle = '#e6bd76'; g.fillRect(x, y, K + 0.5, 6); }
  }));
  for (const b of bloklar.values()) {
    const gecen = b.temas === null ? 0 : zaman - b.temas;
    if (gecen > COKME + 0.5) continue;
    const d = gecen > COKME ? (gecen - COKME) ** 2 * 900 : 0;
    g.globalAlpha = gecen > COKME ? 1 - (gecen - COKME) * 2 : 1;
    g.fillStyle = gecen ? '#d97706' : '#b98a4e';
    g.fillRect(b.x + 1 + (gecen ? Math.sin(z * 60) : 0), b.y + d, K - 2, 16);
    g.fillStyle = '#f3cf8c';
    g.fillRect(b.x + 1, b.y + d, K - 2, 4);
    g.globalAlpha = 1;
  }
  for (const d of dikenler) {
    g.fillStyle = '#cbd5e1';
    g.beginPath();
    for (let i = 0; i < 4; i++) { g.moveTo(d.x + i * 10, d.y + K); g.lineTo(d.x + i * 10 + 5, d.y + 14); g.lineTo(d.x + i * 10 + 10, d.y + K); }
    g.fill();
  }
  for (const t of testereler) {
    g.strokeStyle = 'rgba(203,213,225,0.25)'; g.lineWidth = 2;
    g.beginPath(); g.moveTo(t.x, t.y - 58); g.lineTo(t.x, t.y + 58); g.stroke();
    g.save(); g.translate(t.x, testereY(t)); g.rotate(zaman * 9);
    g.fillStyle = '#e2e8f0'; g.beginPath();
    for (let i = 0; i < 20; i++) { const a = (i / 20) * Math.PI * 2, y = i % 2 ? 22 : 16; g.lineTo(Math.cos(a) * y, Math.sin(a) * y); }
    g.fill(); g.fillStyle = '#ef4444'; g.beginPath(); g.arc(0, 0, 6, 0, 7); g.fill(); g.restore();
  }

  g.fillStyle = anahtar.alindi ? '#065f46' : '#3b2a1c';
  g.beginPath(); g.roundRect(kapi.x + 3, kapi.y - 14, 34, 54, [17, 17, 0, 0]); g.fill();
  g.strokeStyle = anahtar.alindi ? '#34d399' : '#8a6a45'; g.lineWidth = 3; g.stroke();
  g.fillStyle = anahtar.alindi ? '#a7f3d0' : '#fbbf24';
  g.beginPath(); g.arc(kapi.x + 20, kapi.y + 14, 4, 0, 7); g.fill();
  const ax = anahtar.alindi ? oyuncu.x - oyuncu.yon * 14 + 12 : anahtar.x, ay = (anahtar.alindi ? oyuncu.y - 10 : anahtar.y) + Math.sin(z * 4) * 3;
  g.strokeStyle = '#34d399'; g.lineWidth = 3.5; g.shadowColor = '#34d399'; g.shadowBlur = 14;
  g.beginPath(); g.arc(ax - 6, ay, 5.5, 0, 7); g.moveTo(ax, ay); g.lineTo(ax + 12, ay); g.moveTo(ax + 8, ay); g.lineTo(ax + 8, ay + 6); g.stroke();
  g.shadowBlur = 0;

  if (gecmis.length > 2 && (sariyor || oyuncu.olu)) {
    g.strokeStyle = 'rgba(125,211,252,0.7)'; g.lineWidth = 2; g.setLineDash([4, 6]); g.beginPath();
    for (let i = 0; i < gecmis.length; i += 4) g.lineTo(gecmis[i][0] + 12, gecmis[i][1] + 16);
    g.stroke(); g.setLineDash([]);
  }
  if (!oyuncu.olu) {
    const hava = !oyuncu.yer, adim = hava ? 0.8 : Math.abs(oyuncu.vx) > 20 ? Math.sin(kosu) : 0;
    g.save(); g.translate(oyuncu.x + 12, oyuncu.y + 32); g.scale(oyuncu.yon, 1);
    g.strokeStyle = '#1e293b'; g.lineWidth = 5; g.lineCap = 'round';
    g.beginPath(); g.moveTo(-2, -11); g.lineTo(-3 - adim * 7, -1); g.moveTo(3, -11); g.lineTo(3 + adim * 7, -1); g.stroke();
    g.fillStyle = '#38bdf8'; g.beginPath(); g.roundRect(-8, -24, 16, 15, 5); g.fill();
    g.strokeStyle = '#f87171'; g.lineWidth = 4;
    g.beginPath(); g.moveTo(-4, -22); g.quadraticCurveTo(-16, -21 + Math.sin(z * 9) * 3, -20 - Math.abs(oyuncu.vx) / 22, -17 + Math.sin(z * 8) * 4); g.stroke();
    g.fillStyle = '#fde0b8'; g.beginPath(); g.arc(1, -29, 7.5, 0, 7); g.fill();
    g.fillStyle = '#0f172a'; g.fillRect(3, -31, 2.5, 4);
    g.fillStyle = '#0369a1'; g.beginPath(); g.arc(0, -31, 8, Math.PI, 0); g.fill();
    g.restore();
  }

  if (sariyor) {
    g.fillStyle = 'rgba(56,130,246,0.2)'; g.fillRect(-10, -10, 980, 560);
    g.fillStyle = 'rgba(224,242,254,0.12)';
    for (let i = 0; i < 9; i++) g.fillRect(0, (i * 67 - z * 420) % 540 + 540 * ((i * 67 - z * 420) % 540 < 0), 960, 3);
  }
  // Kum saati: kalan kum, geri sarılabilecek süreyi gösterir.
  const kum = gecmis.length / GECMIS;
  g.fillStyle = 'rgba(9,14,28,0.72)'; g.beginPath(); g.roundRect(12, 16, 640, 30, 8); g.fill();
  g.fillStyle = 'rgba(251,191,36,0.2)'; g.fillRect(58, 26, 90, 10);
  g.fillStyle = '#fbbf24'; g.fillRect(58, 26, 90 * kum, 10);
  g.strokeStyle = '#fbbf24'; g.lineWidth = 2;
  g.beginPath(); g.moveTo(26, 22); g.lineTo(44, 22); g.lineTo(26, 40); g.lineTo(44, 40); g.closePath(); g.stroke();
  O.yazi(`${bolum + 1}/3  ${BOLUMLER[bolum].ipucu}`, 162, 32, 14, '#f8fafc');
  if (oyuncu.olu && !sariyor) {
    g.fillStyle = 'rgba(9,14,28,0.86)'; g.beginPath(); g.roundRect(290, 220, 380, 76, 12); g.fill();
    O.yazi('Zaman durdu', 480, 244, 20, '#fbbf24', 'center', 700);
    O.yazi('R tuşuna basılı tut ve geri sar', 480, 272, 16, '#f8fafc', 'center');
  }
  if (gecis) { g.fillStyle = `rgba(5,8,18,${gecis})`; g.fillRect(-10, -10, 980, 560); }
}

O.baslat({
  ad: 'Kum Saati Kaçışı', renk: '#fbbf24',
  anlatim: ['Her bölümde anahtarı bul ve kapıdan çık. Elindeki kum saati zamanı 5 saniye geri alır, düşsen bile.'],
  kontroller: [[['←', '→'], 'yürü'], [['↑', 'Boşluk'], 'zıpla'], [['R'], 'basılı tut: zamanı geri sar'], [['T'], 'bölümü baştan al']],
  dokunma: [[['←', 'sol'], ['→', 'sag']], [['↺', 'geri'], ['Zıpla', 'yukari']]],
  kur() { sure = 0; sarma = 0; kosu = 0; sariyor = false; bolumKur(0); },
  guncelle, ciz,
});
