'use strict';
// Karanlık mağara: duvarlar yalnız ses dalgası çarpınca görünür, yaratık da o sesi duyar.
const K = 40, UST = 10;
const HARITA_ = [
  '########################', '#S....#.......#.......1#', '#.....#.......#........#', '#..#..#..##...#..##....#',
  '#..#.....##......##..###', '#..####.......#........#', '#.....#..######..###...#', '#.....#..#....#..#.....#',
  '####.....#.2..#..#..#..#', '#.....#.......#.....#..#', '#..#..#..#....####..#..#', '#3.#.....#.........Y#.C#',
  '########################'];
let oyuncu, taslar, cikis, yaratik, izler, dalgalar, bekle, can, sure, dokunulmaz, bilgi, adim;

const duvar = (x, y) => HARITA_[Math.floor((y - UST) / K)]?.[Math.floor(x / K)] === '#' || y < UST || y > UST + 13 * K;
const bos = (x, y, r) => !duvar(x - r, y - r) && !duvar(x + r, y - r) && !duvar(x - r, y + r) && !duvar(x + r, y + r);

function kur() {
  taslar = []; izler = []; dalgalar = []; bekle = 0; can = 3; sure = 0; dokunulmaz = 0; adim = 0;
  HARITA_.forEach((s, r) => [...s].forEach((h, c) => {
    const p = { x: c * K + 20, y: r * K + UST + 20 };
    if (h === 'S') oyuncu = { ...p, bx: p.x, by: p.y };
    if (h === 'C') cikis = { ...p, gor: 0 };
    if (h === 'Y') yaratik = { ...p, bx: p.x, by: p.y, yol: [], gor: 0, kizgin: 0 };
    if ('123'.includes(h)) taslar.push({ ...p, alindi: false, gor: 0 });
  }));
  bilgi = { metin: 'Boşluk ile ses gönder, mağarayı duy.', kalan: 6 };
}

// Kısa yol: yaratık sesi duyduğu kareye genişlik öncelikli aramayla gider.
function yolBul(a, b) {
  const no = (p) => Math.floor((p.y - UST) / K) * 24 + Math.floor(p.x / K);
  const bas = no(a), son = no(b), once = new Map([[bas, -1]]), sira = [bas];
  while (sira.length) {
    const n = sira.shift();
    if (n === son) break;
    for (const d of [1, -1, 24, -24]) {
      const m = n + d;
      if (once.has(m) || HARITA_[Math.floor(m / 24)]?.[m % 24] === '#') continue;
      once.set(m, n);
      sira.push(m);
    }
  }
  const yol = [];
  for (let n = son; n !== bas && once.has(n); n = once.get(n)) yol.unshift({ x: (n % 24) * K + 20, y: Math.floor(n / 24) * K + UST + 20 });
  return yol;
}

function yanki(x, y, guc, renk, isin) {
  for (let i = 0; i < isin; i++) {
    const a = (i / isin) * Math.PI * 2;
    dalgalar.push({ x, y, vx: Math.cos(a) * 330, vy: Math.sin(a) * 330, kalan: guc, omur: guc, renk });
  }
}

function guncelle(dt) {
  sure += dt;
  bekle = Math.max(0, bekle - dt);
  dokunulmaz = Math.max(0, dokunulmaz - dt);
  bilgi.kalan -= dt;
  let dx = (O.tus.has('sag') ? 1 : 0) - (O.tus.has('sol') ? 1 : 0), dy = (O.tus.has('asagi') ? 1 : 0) - (O.tus.has('yukari') ? 1 : 0);
  const n = Math.hypot(dx, dy) || 1;
  dx = (dx / n) * 135 * dt; dy = (dy / n) * 135 * dt;
  if (bos(oyuncu.x + dx, oyuncu.y, 9)) oyuncu.x += dx;
  if (bos(oyuncu.x, oyuncu.y + dy, 9)) oyuncu.y += dy;
  if (dx || dy) {
    adim += dt;
    if (adim > 0.42) { adim = 0; yanki(oyuncu.x, oyuncu.y, 0.2, '125,211,252', 14); O.ses(90, 0.05, 'sine', 0.05, 60); }
  }
  if ((O.yeni.has('eylem') || O.isaret.yeni) && !bekle) {
    bekle = 0.9;
    yanki(oyuncu.x, oyuncu.y, 1.25, '56,189,248', 150);
    O.ses(880, 0.5, 'sine', 0.13, 330);
    setTimeout(() => O.ses(660, 0.5, 'sine', 0.04, 250), 260);
    yaratik.yol = yolBul(yaratik, oyuncu);
    yaratik.kizgin = 5;
  }

  for (const d of dalgalar) {
    d.kalan -= dt;
    const nx = d.x + d.vx * dt, ny = d.y + d.vy * dt;
    if (duvar(nx, ny)) {
      izler.push({ x: nx, y: ny, kalan: 3.2, renk: d.renk });
      if (duvar(nx, d.y)) d.vx *= -1;
      if (duvar(d.x, ny)) d.vy *= -1;
      d.kalan *= 0.62;
    } else { d.x = nx; d.y = ny; }
    for (const h of [...taslar, cikis, yaratik]) if (Math.hypot(h.x - d.x, h.y - d.y) < 18) h.gor = 2.6;
  }
  dalgalar = dalgalar.filter((d) => d.kalan > 0);
  for (const i of izler) i.kalan -= dt;
  izler = izler.filter((i) => i.kalan > 0);
  for (const h of [...taslar, cikis, yaratik]) h.gor = Math.max(0, h.gor - dt);

  yaratik.kizgin = Math.max(0, yaratik.kizgin - dt);
  const hedef = yaratik.yol[0];
  if (hedef) {
    const u = Math.hypot(hedef.x - yaratik.x, hedef.y - yaratik.y), h = (yaratik.kizgin ? 104 : 56) * dt;
    if (u <= h) { yaratik.x = hedef.x; yaratik.y = hedef.y; yaratik.yol.shift(); }
    else { yaratik.x += ((hedef.x - yaratik.x) / u) * h; yaratik.y += ((hedef.y - yaratik.y) / u) * h; }
  } else if (Math.random() < dt * 0.6) {
    const c = 1 + Math.floor(Math.random() * 22), r = 1 + Math.floor(Math.random() * 11);
    if (HARITA_[r][c] !== '#') yaratik.yol = yolBul(yaratik, { x: c * K + 20, y: r * K + UST + 20 });
  }
  const yakin = Math.hypot(yaratik.x - oyuncu.x, yaratik.y - oyuncu.y);
  if (yakin < 150) yaratik.gor = Math.max(yaratik.gor, 1 - yakin / 150);
  if (yakin < 26 && !dokunulmaz) {
    can--;
    O.salla(12);
    O.parcacik(oyuncu.x, oyuncu.y, 30, '#f87171', 200);
    O.ses(160, 0.5, 'sawtooth', 0.14, 40);
    if (!can) return O.bitir(false, 'Mağara seni yuttu', ['Yaratık sesin geldiği yere gider. Ses gönder, sonra hemen yer değiştir.']);
    Object.assign(oyuncu, { x: oyuncu.bx, y: oyuncu.by });
    Object.assign(yaratik, { x: yaratik.bx, y: yaratik.by, yol: [], kizgin: 0 });
    dokunulmaz = 2;
    bilgi = { metin: 'Yakalandın, girişe döndün. Bulduğun taşlar sende.', kalan: 4 };
  }

  for (const t of taslar) {
    if (t.alindi || Math.hypot(t.x - oyuncu.x, t.y - oyuncu.y) > 24) continue;
    t.alindi = true;
    O.parcacik(t.x, t.y, 30, '#a7f3d0', 170);
    O.ses(587, 0.4, 'triangle', 0.14, 1174);
    const kalan = taslar.filter((q) => !q.alindi).length;
    bilgi = { metin: kalan ? `Yankı taşı bulundu. ${kalan} tane kaldı.` : 'Üç taş da sende. Çıkış sağ altta açıldı!', kalan: 5 };
  }
  if (taslar.every((t) => t.alindi) && Math.hypot(cikis.x - oyuncu.x, cikis.y - oyuncu.y) < 26)
    O.bitir(true, 'Kuzeye ulaştın!', [`Üç yankı taşıyla mağaradan ${Math.round(sure)} saniyede çıktın.`, `Kalan can: ${can}/3`]);
}

function parla(g, x, y, r, renk, a) {
  const p = g.createRadialGradient(x, y, 0, x, y, r);
  p.addColorStop(0, `rgba(${renk},${a})`); p.addColorStop(1, `rgba(${renk},0)`);
  g.fillStyle = p; g.fillRect(x - r, y - r, r * 2, r * 2);
}

function ciz(g) {
  const z = performance.now() / 1000;
  g.fillStyle = '#030712'; g.fillRect(-15, -15, 990, 570);
  parla(g, oyuncu.x, oyuncu.y, 110, '56,189,248', 0.13);
  for (const i of izler) {
    const a = Math.min(1, i.kalan / 2.4);
    g.fillStyle = `rgba(${i.renk},${a})`; g.fillRect(i.x - 1.8, i.y - 1.8, 3.6, 3.6);
    g.fillStyle = `rgba(${i.renk},${a * 0.12})`; g.fillRect(i.x - 7, i.y - 7, 14, 14);
  }
  for (const d of dalgalar) { g.fillStyle = `rgba(224,242,254,${(d.kalan / d.omur) * 0.6})`; g.fillRect(d.x - 1, d.y - 1, 2.4, 2.4); }
  for (const t of taslar) {
    if (t.alindi) continue;
    const a = Math.min(1, t.gor) * 0.9 + 0.1 + Math.sin(z * 2 + t.x) * 0.04;
    parla(g, t.x, t.y, 34, '110,231,183', a * 0.5);
    g.fillStyle = `rgba(167,243,208,${a})`;
    g.beginPath(); g.moveTo(t.x, t.y - 11); g.lineTo(t.x + 8, t.y); g.lineTo(t.x, t.y + 11); g.lineTo(t.x - 8, t.y); g.fill();
  }
  const acik = taslar.every((t) => t.alindi), ca = acik ? 0.8 + Math.sin(z * 4) * 0.2 : Math.min(1, cikis.gor);
  if (ca) {
    parla(g, cikis.x, cikis.y, acik ? 70 : 30, '251,191,36', ca * 0.5);
    g.strokeStyle = `rgba(251,191,36,${ca})`; g.lineWidth = 3;
    g.beginPath(); g.arc(cikis.x, cikis.y + 2, 13, Math.PI, 0); g.lineTo(cikis.x + 13, cikis.y + 15); g.lineTo(cikis.x - 13, cikis.y + 15); g.closePath(); g.stroke();
  }
  const ya = Math.min(1, yaratik.gor);
  if (ya) {
    parla(g, yaratik.x, yaratik.y, 48, '248,113,113', ya * 0.4);
    g.fillStyle = `rgba(127,29,29,${ya})`; g.beginPath();
    for (let i = 0; i < 18; i++) { const a = (i / 18) * 6.283, r = (i % 2 ? 11 : 17) + Math.sin(z * 9 + i) * 2; g.lineTo(yaratik.x + Math.cos(a) * r, yaratik.y + Math.sin(a) * r); }
    g.fill();
    g.fillStyle = `rgba(254,202,202,${ya})`;
    g.beginPath(); g.arc(yaratik.x - 5, yaratik.y - 2, 3, 0, 7); g.arc(yaratik.x + 5, yaratik.y - 2, 3, 0, 7); g.fill();
  }
  if (!dokunulmaz || Math.sin(z * 24) > 0) {
    g.fillStyle = '#e0f2fe'; g.beginPath(); g.arc(oyuncu.x, oyuncu.y, 8, 0, 7); g.fill();
    g.strokeStyle = '#38bdf8'; g.lineWidth = 2.5; g.beginPath(); g.arc(oyuncu.x, oyuncu.y, 12, -1.57, -1.57 + 6.283 * (1 - bekle / 0.9)); g.stroke();
  }
  g.fillStyle = 'rgba(3,7,18,0.85)'; g.beginPath(); g.roundRect(12, 14, 236, 32, 8); g.fill();
  O.yazi('Taş', 24, 30, 14, '#94a3b8');
  taslar.forEach((t, i) => { g.fillStyle = t.alindi ? '#6ee7b7' : '#334155'; g.beginPath(); g.arc(64 + i * 20, 30, 6, 0, 7); g.fill(); });
  O.yazi('Can', 138, 30, 14, '#94a3b8');
  for (let i = 0; i < 3; i++) { g.fillStyle = i < can ? '#f87171' : '#334155'; g.beginPath(); g.arc(182 + i * 20, 30, 6, 0, 7); g.fill(); }
  if (bilgi.kalan > 0) {
    g.globalAlpha = Math.min(1, bilgi.kalan);
    g.fillStyle = 'rgba(3,7,18,0.85)'; g.beginPath(); g.roundRect(260, 496, 440, 34, 8); g.fill();
    O.yazi(bilgi.metin, 480, 513, 16, '#e0f2fe', 'center');
    g.globalAlpha = 1;
  }
}

O.baslat({
  ad: 'Kuzeyin Yankısı', renk: '#38bdf8',
  anlatim: ['Mağara zifiri karanlık. Ses gönder, dalgalar çarptığı duvarları göstersin.', 'Üç yankı taşını topla ve çıkışa git. Dikkat: içerideki yaratık da sesini duyar.'],
  kontroller: [[['←', '↑', '↓', '→'], 'sessizce yürü'], [['Boşluk'], 'ses gönder (tıklama da olur)']],
  dokunma: [[['←', 'sol'], ['→', 'sag'], ['↑', 'yukari'], ['↓', 'asagi']], [['Ses', 'eylem']]],
  kur, guncelle, ciz,
});
