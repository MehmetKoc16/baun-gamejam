'use strict';
// Her düşmanın harfi var; harfin mors kodunu çalınca kule ona ateş eder.
const MORS = { E: '.', T: '-', A: '.-', N: '-.', I: '..', M: '--', S: '...', O: '---', R: '.-.', K: '-.-', D: '-..', U: '..-', G: '--.', W: '.--' };
const DALGALAR = [
  { harfler: 'ETANIM', adet: 7, ara: 3.6, hiz: 36 },
  { harfler: 'ANIMSOR', adet: 9, ara: 3.2, hiz: 40 },
  { harfler: 'SORKDUGW', adet: 11, ara: 2.9, hiz: 44 },
];
const UZUN = 0.2, BOSLUK = 0.42, YOL = [180, 265, 350];
let dusmanlar, dalga, kalan, sayac, can, kod, basim, sessiz, atislar, puan, seri, enSeri, mesaj, flas, ara;

function kur() {
  dusmanlar = []; atislar = []; dalga = 0; can = 5; kod = ''; basim = -1; sessiz = 0; puan = 0; seri = 0; enSeri = 0; flas = 0;
  dalgaKur();
}
function dalgaKur() {
  kalan = DALGALAR[dalga].adet; sayac = 1.8; ara = 0;
  mesaj = { metin: `${dalga + 1}. dalga`, renk: '#fed7aa', kalan: 2 };
}
function ates() {
  const harf = Object.keys(MORS).find((h) => MORS[h] === kod);
  const d = dusmanlar.filter((q) => q.harf === harf && !q.vuruldu).sort((a, b) => a.x - b.x)[0];
  if (d) {
    d.vuruldu = true;
    atislar.push({ x: 128, y: 150, d });
    seri++; enSeri = Math.max(enSeri, seri);
    puan += 10 + Math.min(seri, 10) * 2;
    mesaj = { metin: harf, renk: '#fde68a', kalan: 0.7 };
    O.ses(220, 0.2, 'square', 0.08, 880);
  } else {
    seri = 0;
    mesaj = { metin: harf ? `${harf} yok` : 'Böyle harf yok', renk: '#fca5a5', kalan: 0.9 };
    O.ses(130, 0.2, 'sawtooth', 0.07, 90);
  }
  kod = '';
}

function guncelle(dt) {
  mesaj.kalan -= dt;
  flas = Math.max(0, flas - dt * 3);
  const basili = O.tus.has('eylem') || O.isaret.basili, yeni = O.yeni.has('eylem') || O.isaret.yeni;
  if (yeni && basim < 0) { basim = 0; }
  if (basim >= 0) {
    if (Math.floor(basim * 20) !== Math.floor((basim + dt) * 20) || !basim) O.ses(640, 0.07, 'sine', 0.1);
    basim += dt;
    flas = 1;
    if (!basili) { kod += basim >= UZUN ? '-' : '.'; basim = -1; sessiz = 0; if (kod.length > 3) ates(); }
  } else if (kod && (sessiz += dt) > BOSLUK) ates();

  const D = DALGALAR[dalga];
  sayac -= dt;
  if (kalan && sayac <= 0) {
    kalan--; sayac = D.ara;
    const ekranda = new Set(dusmanlar.map((d) => d.harf)), aday = [...D.harfler].filter((h) => !ekranda.has(h));
    const yol = Math.floor(Math.random() * 3);
    dusmanlar.push({ harf: aday[Math.floor(Math.random() * aday.length)] ?? D.harfler[0], x: 990, y: YOL[yol], hiz: D.hiz * (0.9 + Math.random() * 0.25), faz: Math.random() * 6 });
  }
  for (const a of atislar) {
    const u = Math.hypot(a.d.x - a.x, a.d.y - a.y), h = 900 * dt;
    if (u > h) { a.x += ((a.d.x - a.x) / u) * h; a.y += ((a.d.y - a.y) / u) * h; continue; }
    a.bitti = a.d.oldu = true;
    O.salla(4);
    O.parcacik(a.d.x, a.d.y, 34, '#fb923c', 260);
    O.ses(180, 0.25, 'sawtooth', 0.09, 50);
  }
  atislar = atislar.filter((a) => !a.bitti);
  for (const d of dusmanlar) {
    if (!d.vuruldu) d.x -= d.hiz * dt;
    if (d.x > 172) continue;
    d.oldu = true; can--; seri = 0;
    O.salla(12);
    O.parcacik(160, d.y, 30, '#ef4444', 220);
    O.ses(110, 0.5, 'sawtooth', 0.14, 40);
  }
  dusmanlar = dusmanlar.filter((d) => !d.oldu);
  if (can <= 0) return O.bitir(false, 'Kule düştü', [`Puan: ${puan}. En uzun serin: ${enSeri}.`, 'Kısa basış nokta, uzun basış çizgi. Harften sonra kısa bir an bekle.']);
  if (!kalan && !dusmanlar.length && (ara += dt) > 1) {
    if (dalga + 1 === DALGALAR.length) return O.bitir(true, 'Kule ayakta!', [`Üç dalgayı da durdurdun. Puan: ${puan}`, `En uzun seri: ${enSeri}, kalan can: ${can}/5`]);
    dalga++;
    dalgaKur();
  }
}

const kodEni = (k, b) => [...k].reduce((en, h) => en + (h === '-' ? b * 4 : b * 2), -b);
function kodCiz(g, k, x, y, b, renk) {
  x -= kodEni(k, b) / 2;
  g.fillStyle = renk;
  for (const h of k) { const w = h === '-' ? b * 3 : b; g.beginPath(); g.roundRect(x, y - b / 2, w, b, b / 2); g.fill(); x += w + b; }
}

function ciz(g) {
  const z = performance.now() / 1000;
  const gk = g.createLinearGradient(0, 0, 0, 420);
  gk.addColorStop(0, '#2a0f1c'); gk.addColorStop(0.6, '#7c2d12'); gk.addColorStop(1, '#ea580c');
  g.fillStyle = gk; g.fillRect(-15, -15, 990, 570);
  g.fillStyle = '#fed7aa'; g.beginPath(); g.arc(700, 150, 56, 0, 7); g.fill();
  for (const [t, a, r, k] of [[190, 40, '#4a1626', 1], [235, 26, '#38101c', 4]]) {
    g.fillStyle = r; g.beginPath(); g.moveTo(-15, 420);
    for (let x = -15; x <= 975; x += 15) g.lineTo(x, t - Math.abs(Math.sin(x / 90 + k)) * a - Math.sin(x / 33) * 6);
    g.lineTo(975, 420); g.fill();
  }
  g.fillStyle = '#250a12'; g.fillRect(-15, 208, 990, 360);
  for (const y of YOL) { g.fillStyle = 'rgba(254,215,170,0.07)'; g.fillRect(150, y + 24, 825, 8); }

  g.fillStyle = '#57341f'; g.beginPath(); g.moveTo(70, 400); g.lineTo(88, 176); g.lineTo(168, 176); g.lineTo(186, 400); g.fill();
  g.fillStyle = '#7a4a2b'; for (let i = 0; i < 6; i++) g.fillRect(86 - i * 2.4 + (i % 2) * 18, 196 + i * 34, 44, 4);
  g.fillStyle = '#7a4a2b'; g.fillRect(78, 162, 100, 18);
  for (let i = 0; i < 4; i++) g.fillRect(78 + i * 27, 148, 18, 16);
  if (flas) { const p = g.createRadialGradient(128, 128, 2, 128, 128, 90); p.addColorStop(0, `rgba(253,230,138,${flas * 0.9})`); p.addColorStop(1, 'rgba(253,230,138,0)'); g.fillStyle = p; g.fillRect(38, 38, 180, 180); }
  g.fillStyle = basim >= 0 ? '#fffbeb' : '#f59e0b'; g.beginPath(); g.arc(128, 128, 15, 0, 7); g.fill();
  g.strokeStyle = '#250a12'; g.lineWidth = 4; g.stroke();

  for (const d of dusmanlar) {
    const y = d.y + Math.sin(z * 8 + d.faz) * 3;
    g.strokeStyle = '#0c0407'; g.lineWidth = 5; g.lineCap = 'round'; g.beginPath();
    for (const s of [-1, 1]) { g.moveTo(d.x + s * 8, y + 14); g.lineTo(d.x + s * 8 + Math.sin(z * 9 + d.faz) * s * 6, d.y + 28); } g.stroke();
    g.fillStyle = d.vuruldu ? '#fb923c' : '#0f172a'; g.beginPath(); g.roundRect(d.x - 21, y - 21, 42, 40, 13); g.fill();
    g.strokeStyle = d.x < 380 ? '#ef4444' : '#fdba74'; g.lineWidth = 2.5; g.stroke();
    O.yazi(d.harf, d.x, y, 25, '#fff7ed', 'center', 800);
    if (dalga < 2) kodCiz(g, MORS[d.harf], d.x, y - 34, 7, '#fde68a');
  }
  for (const a of atislar) { g.fillStyle = '#fffbeb'; g.shadowColor = '#fbbf24'; g.shadowBlur = 20; g.beginPath(); g.arc(a.x, a.y, 7, 0, 7); g.fill(); g.shadowBlur = 0; }

  g.fillStyle = 'rgba(15,5,9,0.78)'; g.fillRect(-15, 412, 990, 160);
  Object.entries(MORS).forEach(([h, k], i) => {
    const x = 52 + (i % 7) * 82, y = 442 + Math.floor(i / 7) * 48, var_ = dusmanlar.some((d) => d.harf === h && !d.vuruldu);
    O.yazi(h, x, y, 19, var_ ? '#fde68a' : '#a8877a', 'center', 800);
    kodCiz(g, k, x + 14 + kodEni(k, 5) / 2, y, 5, var_ ? '#fde68a' : '#a8877a');
  });
  g.fillStyle = '#3b1620'; g.beginPath(); g.roundRect(640, 424, 296, 92, 12); g.fill();
  if (kod || basim >= 0) kodCiz(g, kod + (basim >= UZUN ? '-' : basim >= 0 ? '.' : ''), 788, 460, 16, '#fffbeb');
  else O.yazi('Boşluk: kısa nokta, uzun çizgi', 788, 460, 15, '#fed7aa', 'center');
  g.fillStyle = '#1c070d'; g.fillRect(660, 494, 256, 8);
  g.fillStyle = basim >= UZUN ? '#fb923c' : '#fde68a';
  if (basim >= 0) g.fillRect(660, 494, 256 * Math.min(1, basim / (UZUN * 2)), 8);
  g.fillStyle = '#fff7ed'; g.fillRect(787, 490, 2, 16);

  g.fillStyle = 'rgba(15,5,9,0.7)'; g.beginPath(); g.roundRect(212, 12, 440, 34, 8); g.fill();
  O.yazi(`Dalga ${dalga + 1}/3`, 226, 29, 15, '#fed7aa'); O.yazi(`Puan ${puan}`, 322, 29, 15, '#fff7ed');
  O.yazi(`Seri ${seri}`, 422, 29, 15, seri > 3 ? '#fde68a' : '#fed7aa');
  for (let i = 0; i < 5; i++) { g.fillStyle = i < can ? '#f87171' : '#4a1626'; g.beginPath(); g.arc(520 + i * 24, 29, 8, 0, 7); g.fill(); }
  if (mesaj.kalan > 0) O.yazi(mesaj.metin, 480, 92, 38, mesaj.renk, 'center', 800);
}

O.baslat({
  ad: 'Mors Kulesi', renk: '#fb923c',
  anlatim: ['Kuleye gelen her düşmanın bir harfi var. Harfin mors kodunu çal, kule ona ateş etsin.', 'İlk iki dalgada kod düşmanın üstünde yazar, sonra alttaki tabloya bak.'],
  kontroller: [[['Boşluk'], 'kısa bas: nokta, uzun bas: çizgi (tıklama da olur)'], [['Bekle'], 'kısa bir duraklama harfi gönderir']],
  kur, guncelle, ciz,
});
