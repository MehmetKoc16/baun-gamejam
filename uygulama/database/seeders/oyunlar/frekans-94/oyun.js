'use strict';
// Radyo istasyonu: önce kadranı yayına getir, sonra dalgayı eşle, mesajı çöz, son frekansı bul.
const YAYINLAR = [
  { f: 90.6, dalga: 3.2, kim: 'Üs günlüğü, 1. gün', metin: 'Fırtına anteni devirdi. Kurtarma ekibi bizi tek bir frekanstan dinliyor. Sayı 90 ile 100 arasında.', ipucu: '90 ile 100 arasında' },
  { f: 97.8, dalga: 6.4, kim: 'Telsizci Derya', metin: 'Rakamı yazamıyorum, dinleyen başkaları olabilir. Şunu bil: frekans bir çift sayı.', ipucu: 'çift sayı' },
  { f: 104.2, dalga: 4.7, kim: 'Son kayıt', metin: 'Pil bitiyor. İki rakamını topla, on üç eder. Bizi bul.', ipucu: 'rakamları toplamı 13' },
];
const CEVAP = 94, MIN = 88, MAX = 108;
let kadran, dalga, cozulen, ilerleme, okunan, harf, pil, hak, uyari, iz, sonCit;

function kur() {
  kadran = 88.4; dalga = 5; cozulen = []; ilerleme = 0; okunan = null; harf = 0; pil = 100; hak = 3; iz = 0; sonCit = 0;
  uyari = { metin: '', kalan: 0 };
}
const yakin = () => YAYINLAR.find((y) => !cozulen.includes(y) && Math.abs(y.f - kadran) < 1.1);
const guc = (y) => (y ? Math.max(0, 1 - Math.abs(y.f - kadran) / 1.1) : 0);

function guncelle(dt) {
  iz += dt;
  uyari.kalan -= dt;
  if (okunan) {
    const once = Math.floor(harf);
    harf += dt * 34;
    if (Math.floor(harf) > once && once < okunan.metin.length && once % 2) O.ses(420 + (once % 5) * 40, 0.03, 'square', 0.03);
    if ((O.yeni.has('eylem') || O.isaret.yeni)) {
      if (harf < okunan.metin.length) harf = okunan.metin.length; else okunan = null;
    }
    return;
  }
  pil -= dt * 0.7;
  if (pil <= 0) return O.bitir(false, 'Pil bitti', ['Telsiz sustu. Kadranı hızlı tara, cızırtı azalınca yavaşla.']);

  const son = cozulen.length === YAYINLAR.length;
  const yon = (O.tus.has('sag') ? 1 : 0) - (O.tus.has('sol') ? 1 : 0);
  const y = yakin();
  if (O.isaret.basili && O.isaret.y > 330 && O.isaret.y < 450) kadran += (MIN + ((O.isaret.x - 90) / 780) * 20 - kadran) * Math.min(1, dt * 10);
  kadran = Math.min(MAX, Math.max(MIN, kadran + yon * dt * (y && !son ? 1.5 : 4)));
  const dik = (O.tus.has('yukari') ? 1 : 0) - (O.tus.has('asagi') ? 1 : 0);
  dalga = Math.min(8, Math.max(2, dalga + dik * dt * 2));

  if (son) {
    if (O.yeni.has('eylem')) {
      const sayi = Math.round(kadran);
      if (sayi === CEVAP) {
        O.ses(700, 0.6, 'sine', 0.15, 1400);
        return O.bitir(true, 'Frekans 94: sesin duyuldu!', ['“Burası kurtarma ekibi. Yerinizi aldık, sabaha oradayız.”', `Kalan pil: %${Math.ceil(pil)}`]);
      }
      hak--;
      O.salla(8);
      O.ses(150, 0.4, 'sawtooth', 0.1, 70);
      if (!hak) return O.bitir(false, 'Yanıt gelmedi', ['Üç yayın da boşluğa gitti. İpuçlarını birlikte düşün: aralık, çift sayı, rakam toplamı.']);
      uyari = { metin: `${sayi} MHz sessiz. ${hak} hakkın kaldı.`, kalan: 3 };
    }
    return;
  }
  const g_ = guc(y), uyum = y ? Math.max(0, 1 - Math.abs(y.dalga - dalga) / 1.5) : 0;
  if (iz - sonCit > 0.09) { sonCit = iz; O.ses(y ? 200 + dalga * 70 : 90 + Math.random() * 1400, 0.07, y ? 'sine' : 'sawtooth', y ? 0.03 + g_ * uyum * 0.06 : 0.008); }
  if (g_ > 0.72 && uyum > 0.82) {
    ilerleme += dt / 1.3;
    if (ilerleme >= 1) {
      ilerleme = 0;
      cozulen.push(y);
      okunan = y;
      harf = 0;
      O.parcacik(480, 190, 40, '#fbbf24', 260);
      O.ses(523, 0.3, 'triangle', 0.13, 784);
    }
  } else ilerleme = Math.max(0, ilerleme - dt);
}

function cizgi(g, uzunluk, genlik, gurultu, renk, kalin) {
  g.strokeStyle = renk; g.lineWidth = kalin; g.beginPath();
  for (let x = 110; x <= 850; x += 4) {
    const zarf = Math.sin(((x - 110) / 740) * Math.PI);
    g.lineTo(x, 190 + Math.sin((x / 740) * uzunluk * 6.283 + iz * 4) * genlik * zarf + (Math.random() - 0.5) * gurultu * zarf);
  }
  g.stroke();
}
function satirla(g, metin, x, y, en, boy, renk) {
  g.font = `600 ${boy}px system-ui, sans-serif`;
  let satir = '';
  for (const k of metin.split(' ')) {
    if (g.measureText(satir + k).width > en) { O.yazi(satir, x, y, boy, renk); y += boy * 1.5; satir = ''; }
    satir += k + ' ';
  }
  O.yazi(satir, x, y, boy, renk);
}

function ciz(g) {
  const son = cozulen.length === YAYINLAR.length, y = yakin(), g_ = guc(y);
  const gk = g.createLinearGradient(0, 0, 0, 540);
  gk.addColorStop(0, '#0b1a3a'); gk.addColorStop(1, '#1e293b');
  g.fillStyle = gk; g.fillRect(-10, -10, 980, 560);
  g.fillStyle = 'rgba(226,232,240,0.55)';
  for (let i = 0; i < 46; i++) g.fillRect((i * 173 + iz * (20 + (i % 5) * 14)) % 960, (i * 97 + iz * (26 + (i % 4) * 12)) % 540, 2, 2);
  g.fillStyle = '#3a2a1e'; g.beginPath(); g.roundRect(50, 56, 860, 452, 22); g.fill();
  g.fillStyle = '#4d3828'; g.beginPath(); g.roundRect(58, 64, 844, 436, 18); g.fill();

  g.fillStyle = '#04140f'; g.beginPath(); g.roundRect(96, 92, 768, 196, 12); g.fill();
  g.strokeStyle = 'rgba(52,211,153,0.13)'; g.lineWidth = 1; g.beginPath();
  for (let x = 128; x < 860; x += 32) { g.moveTo(x, 96); g.lineTo(x, 284); }
  for (let q = 126; q < 284; q += 32) { g.moveTo(100, q); g.lineTo(860, q); }
  g.stroke();
  if (okunan) {
    O.yazi(okunan.kim, 124, 122, 15, '#fbbf24', 'left', 700);
    satirla(g, okunan.metin.slice(0, Math.floor(harf)), 124, 156, 700, 20, '#d1fae5');
    if (harf >= okunan.metin.length) O.yazi('Boşluk: radyoya dön', 836, 266, 14, '#6ee7b7', 'right');
  } else if (son) {
    O.yazi('Üç kayıt çözüldü. Kurtarma ekibinin frekansı hangisi?', 480, 128, 20, '#fbbf24', 'center', 700);
    O.yazi(cozulen.map((c) => c.ipucu).join('   ·   '), 480, 166, 17, '#d1fae5', 'center');
    O.yazi(`${Math.round(kadran)} MHz`, 480, 214, 40, '#f8fafc', 'center', 800);
    O.yazi(uyari.kalan > 0 ? uyari.metin : 'Kadranı getir, Boşluk ile yayın yap', 480, 260, 15, uyari.kalan > 0 ? '#fca5a5' : '#6ee7b7', 'center');
  } else {
    if (y) cizgi(g, y.dalga, 58 * g_, 26 * (1 - g_), `rgba(251,191,36,${0.25 + g_ * 0.6})`, 5);
    cizgi(g, dalga, y ? 58 * g_ + 6 : 8, y ? 12 * (1 - g_) : 90, '#34d399', 2);
    const m = !y ? 'Yalnız cızırtı var. ← → ile yayın ara.' : g_ < 0.72 ? 'Bir ses var, yaklaş...' : Math.abs(y.dalga - dalga) > 0.27 ? '↑ ↓ ile yeşil dalgayı sarı dalgaya eşle' : 'Çözülüyor, bekle...';
    O.yazi(m, 480, 268, 16, '#d1fae5', 'center');
    if (ilerleme) { g.fillStyle = '#fbbf24'; g.fillRect(100, 280, 760 * ilerleme, 5); }
  }

  g.fillStyle = '#f5e6c8'; g.beginPath(); g.roundRect(70, 318, 820, 92, 10); g.fill();
  for (let i = 0; i <= 100; i++) {
    const x = 90 + i * 7.8, buyuk = i % 10 === 0;
    g.fillStyle = '#3a2a1e'; g.fillRect(x - 0.7, 332, buyuk ? 2.4 : 1.2, buyuk ? 24 : 12);
    if (buyuk) O.yazi(String(MIN + i / 5), x, 372, 16, '#3a2a1e', 'center', 700);
  }
  for (const c of cozulen) { g.fillStyle = '#059669'; g.beginPath(); g.arc(90 + (c.f - MIN) * 39, 396, 5, 0, 7); g.fill(); }
  g.fillStyle = '#dc2626'; g.fillRect(90 + (kadran - MIN) * 39 - 1.5, 322, 3, 84);

  O.yazi('KAYIT', 90, 438, 13, '#d6bfa4');
  YAYINLAR.forEach((_, i) => { g.fillStyle = i < cozulen.length ? '#34d399' : '#241811'; g.beginPath(); g.arc(98 + i * 28, 466, 9, 0, 7); g.fill(); });
  O.yazi('PİL', 220, 438, 13, '#d6bfa4');
  g.fillStyle = '#241811'; g.fillRect(220, 457, 170, 18);
  g.fillStyle = pil > 30 ? '#34d399' : '#f87171'; g.fillRect(222, 459, 1.66 * Math.max(0, pil), 14);
  O.yazi('SİNYAL', 430, 438, 13, '#d6bfa4');
  for (let i = 0; i < 6; i++) { g.fillStyle = g_ * 6 > i ? '#fbbf24' : '#241811'; g.fillRect(430 + i * 16, 475 - (i + 1) * 4, 11, (i + 1) * 4); }
  g.save(); g.translate(690, 458);
  g.fillStyle = '#1c120b'; g.beginPath(); g.arc(0, 0, 30, 0, 7); g.fill();
  g.rotate((kadran - MIN) * 0.9); g.fillStyle = '#e7d3b1'; g.fillRect(-2, -27, 4, 15); g.restore();
  g.save(); g.translate(800, 458);
  g.fillStyle = '#1c120b'; g.beginPath(); g.arc(0, 0, 24, 0, 7); g.fill();
  g.rotate(dalga * 0.8 - 4); g.fillStyle = '#34d399'; g.fillRect(-2, -21, 4, 12); g.restore();
  O.yazi('KADRAN', 690, 420, 12, '#d6bfa4', 'center'); O.yazi('DALGA', 800, 420, 12, '#d6bfa4', 'center');
}

O.baslat({
  ad: 'Frekans 94', renk: '#fbbf24',
  anlatim: ['Buzul üssünden kesik kesik radyo yayını geliyor. Üç kaydı çöz, ipuçlarını birleştir ve kurtarma ekibinin frekansını bul.'],
  kontroller: [[['←', '→'], 'kadranı çevir'], [['↑', '↓'], 'dalgayı eşle'], [['Boşluk'], 'mesajı geç, sonunda yayın yap']],
  dokunma: [[['←', 'sol'], ['→', 'sag']], [['↑', 'yukari'], ['↓', 'asagi'], ['Tamam', 'eylem']]],
  kur, guncelle, ciz,
});
