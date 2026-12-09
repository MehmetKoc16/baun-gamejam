// Üst katman orkestrasyonu: açılış, hero, ScrollTrigger yolculuk, tema ve sahne köprüsü.

const KOD_SATIRLARI = [
  'jam := oyun.YeniEtkinlik("BAÜN Game Jam 2027")',
  'jam.Kontenjan(programci: 16, tasarimci: 8)',
  'jam.Takimlar(8).Dengele()',
  'jam.Kamp("8-26 Mart").Egitimler(6)',
  "jam.Tema(gizli) // 2 Nisan 18:00'de açılır",
  'jam.Sure(48 * saat)',
  'dunya := jam.Derle()',
];

const BOLGE_ORANLARI = [0, 0.33, 0.66, 1];
const OTURUM_ANAHTAR = 'derleniyor_acilis_goruldu';
const KAPANIS_TARIHI = new Date('2027-02-28T23:59:00+03:00').getTime();

const kok = document.documentElement;
const tuval = document.getElementById('sahne-tuval');
const acilisKatmani = document.getElementById('acilis-katmani');
const kodBlogu = document.getElementById('kod-blogu');
const kodMetni = document.getElementById('kod-metni');
const kodImlec = document.getElementById('kod-imlec');
const derlemeDurumu = document.getElementById('derleme-durumu');
const derlemeDolgu = document.getElementById('derleme-dolgu');
const atlaBtn = document.getElementById('atla-btn');
const hero = document.getElementById('hero');
const geriSayimEl = document.getElementById('geri-sayim');
const temaBtn = document.getElementById('tema-btn');
const menuAcBtn = document.getElementById('menu-ac-btn');
const anaMenu = document.getElementById('ana-menu');
const duraklarSarici = document.querySelector('.duraklar');
const durakDugmeleri = Array.from(document.querySelectorAll('.durak'));
const bolgePanelleri = Array.from(document.querySelectorAll('.bolge-panel'));
const basvurBtn = document.getElementById('basvur-btn');
const basvurDurum = document.getElementById('basvur-durum');

let aktifSahne = null;
let yolculukTetik = null;
let aktifBolgeIndeks = 0;

function temaDegiskenleriniOku() {
  const stil = getComputedStyle(kok);
  return {
    zemin: stil.getPropertyValue('--renk-zemin').trim(),
    murekkep: stil.getPropertyValue('--renk-murekkep').trim(),
    vurgu1: stil.getPropertyValue('--renk-vurgu-1').trim(),
    vurgu2: stil.getPropertyValue('--renk-vurgu-2').trim(),
    su: stil.getPropertyValue('--renk-su').trim(),
    kara: stil.getPropertyValue('--renk-kara').trim(),
  };
}

function webgl2VarMi() {
  try {
    const testTuval = document.createElement('canvas');
    return Boolean(window.WebGL2RenderingContext && testTuval.getContext('webgl2'));
  } catch {
    return false;
  }
}

function kaliteSec() {
  const kucukEkran = window.innerWidth < 640;
  const dokunmatik = window.matchMedia('(pointer: coarse)').matches || navigator.maxTouchPoints > 0;
  return kucukEkran || dokunmatik ? 'dusuk' : 'yuksek';
}

function oturumGorulduMu() {
  try {
    return sessionStorage.getItem(OTURUM_ANAHTAR) === '1';
  } catch {
    return false;
  }
}

function oturumIsaretle() {
  try {
    sessionStorage.setItem(OTURUM_ANAHTAR, '1');
  } catch {
    // Özel gezinti modunda sessionStorage kapalı olabilir.
  }
}

function statikSurumeGec() {
  kok.classList.add('statik');
  kok.classList.remove('sahne-aktif', 'acilis-aktif');
  acilisKatmani.hidden = true;
  atlaBtn.hidden = true;
  hero.classList.add('hero-gorunur', 'hero-aninda');
}

function geriSayimiGuncelle() {
  if (!geriSayimEl) return;
  const fark = KAPANIS_TARIHI - Date.now();
  if (fark <= 0) {
    geriSayimEl.textContent = 'süre doldu';
    return;
  }
  const toplamDk = Math.floor(fark / 60000);
  const gun = Math.floor(toplamDk / (60 * 24));
  const saat = Math.floor((toplamDk % (60 * 24)) / 60);
  const dk = toplamDk % 60;
  geriSayimEl.textContent = `${gun} gün ${saat} saat ${dk} dk`;
}

function temaVeMenuyuKur() {
  temaBtn.addEventListener('click', () => {
    const gunduzMu = kok.getAttribute('data-tema') === 'gunduz';
    if (gunduzMu) {
      kok.removeAttribute('data-tema');
      temaBtn.setAttribute('aria-pressed', 'false');
      temaBtn.setAttribute('aria-label', 'Gündüz temasına geç');
    } else {
      kok.setAttribute('data-tema', 'gunduz');
      temaBtn.setAttribute('aria-pressed', 'true');
      temaBtn.setAttribute('aria-label', 'Gece temasına geç');
    }
    if (aktifSahne) {
      aktifSahne.temaUygula(temaDegiskenleriniOku());
    }
  });

  menuAcBtn.addEventListener('click', () => {
    const acik = anaMenu.classList.toggle('acik');
    menuAcBtn.setAttribute('aria-expanded', String(acik));
  });

  anaMenu.querySelectorAll('a').forEach((bag) => {
    bag.addEventListener('click', () => {
      anaMenu.classList.remove('acik');
      menuAcBtn.setAttribute('aria-expanded', 'false');
    });
  });

  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && anaMenu.classList.contains('acik')) {
      anaMenu.classList.remove('acik');
      menuAcBtn.setAttribute('aria-expanded', 'false');
      menuAcBtn.focus();
    }
  });

  if (basvurBtn && basvurDurum) {
    basvurBtn.addEventListener('click', () => {
      basvurDurum.textContent = "Başvuru formu 10 Şubat 2027'de açılacak.";
    });
  }
}

function bolgeyiEtkinlestir(yeniIndeks) {
  if (yeniIndeks === aktifBolgeIndeks) return;
  aktifBolgeIndeks = yeniIndeks;

  bolgePanelleri.forEach((panel, i) => {
    panel.classList.toggle('aktif', i === yeniIndeks);
  });

  durakDugmeleri.forEach((dugme, i) => {
    const secili = i === yeniIndeks;
    dugme.classList.toggle('aktif', secili);
    if (secili) {
      dugme.setAttribute('aria-current', 'step');
    } else {
      dugme.removeAttribute('aria-current');
    }
  });
}

function orandanBolgeIndeksi(oran) {
  if (oran < 0.165) return 0;
  if (oran < 0.495) return 1;
  if (oran < 0.83) return 2;
  return 3;
}

function yolculuguKur(sahne) {
  if (!window.gsap || !window.ScrollTrigger) {
    statikSurumeGec();
    return;
  }

  window.gsap.registerPlugin(window.ScrollTrigger);

  yolculukTetik = window.ScrollTrigger.create({
    trigger: '#yolculuk',
    start: 'top top',
    end: '+=400%',
    pin: true,
    scrub: true,
    onEnter: () => duraklarSarici.classList.add('gorunur'),
    onEnterBack: () => duraklarSarici.classList.add('gorunur'),
    onLeave: () => duraklarSarici.classList.remove('gorunur'),
    onLeaveBack: () => duraklarSarici.classList.remove('gorunur'),
    onUpdate: (self) => {
      const oran = self.progress;
      sahne.ilerle(oran);
      bolgeyiEtkinlestir(orandanBolgeIndeksi(oran));
    },
  });

  durakDugmeleri.forEach((dugme, indeks) => {
    dugme.addEventListener('click', () => {
      if (!yolculukTetik) return;
      const hedefOran = BOLGE_ORANLARI[indeks] ?? 0;
      const hedefY = yolculukTetik.start + (yolculukTetik.end - yolculukTetik.start) * hedefOran;
      window.scrollTo({ top: hedefY, behavior: 'smooth' });
    });
  });
}

function acilisiCalistir(sahne) {
  if (oturumGorulduMu()) {
    sahne.atla();
    hero.classList.add('hero-gorunur', 'hero-aninda');
    return;
  }

  let atlandi = false;
  const zamanlayicilar = [];

  function beklet(ms) {
    return new Promise((resolve) => {
      const id = setTimeout(resolve, ms);
      zamanlayicilar.push(id);
    });
  }

  function dinleyicileriKaldir() {
    window.removeEventListener('keydown', tusDinle);
    window.removeEventListener('wheel', acilisiAtla);
    window.removeEventListener('touchmove', acilisiAtla);
    window.removeEventListener('scroll', kaydirmaOlayiIleAtla);
  }

  function acilisiBitir(aninda) {
    dinleyicileriKaldir();
    acilisKatmani.hidden = true;
    atlaBtn.hidden = true;
    kok.classList.remove('acilis-aktif');
    oturumIsaretle();

    if (aninda) {
      hero.classList.add('hero-gorunur', 'hero-aninda');
    } else {
      requestAnimationFrame(() => {
        hero.classList.add('hero-gorunur');
      });
    }
  }

  function acilisiAtla() {
    if (atlandi) return;
    atlandi = true;
    zamanlayicilar.forEach((id) => clearTimeout(id));
    sahne.atla();
    acilisiBitir(true);
  }

  function tusDinle(e) {
    if (e.key === 'Escape') {
      acilisiAtla();
    }
  }

  function kaydirmaOlayiIleAtla() {
    if (window.scrollY > 4) {
      acilisiAtla();
    }
  }

  kok.classList.add('acilis-aktif');
  acilisKatmani.hidden = false;
  atlaBtn.hidden = false;

  atlaBtn.addEventListener('click', acilisiAtla);
  window.addEventListener('keydown', tusDinle);
  window.addEventListener('wheel', acilisiAtla, { passive: true });
  window.addEventListener('touchmove', acilisiAtla, { passive: true });
  window.addEventListener('scroll', kaydirmaOlayiIleAtla, { passive: true });

  (async () => {
    let birikmis = '';
    for (let s = 0; s < KOD_SATIRLARI.length; s++) {
      const satir = KOD_SATIRLARI[s];
      let i = 0;
      while (i < satir.length) {
        if (atlandi) return;
        const adim = Math.random() < 0.55 ? 2 : 1;
        birikmis += satir.slice(i, i + adim);
        i += adim;
        kodMetni.textContent = birikmis;
        await beklet(12 + Math.random() * 16);
      }
      if (s < KOD_SATIRLARI.length - 1) {
        birikmis += '\n';
        kodMetni.textContent = birikmis;
        await beklet(90 + Math.random() * 70);
      }
    }

    if (atlandi) return;
    derlemeDurumu.hidden = false;
    requestAnimationFrame(() => {
      derlemeDolgu.style.width = '100%';
    });
    await beklet(400);

    if (atlandi) return;
    const kutu = kodBlogu.getBoundingClientRect();
    const derleSozu = sahne.derle({ kutu });
    // Aynı karede DOM kod bloğunu gizle; parçacıklar yerini alır.
    kodBlogu.classList.add('gizli');
    kodImlec.hidden = true;
    derlemeDurumu.hidden = true;

    await derleSozu;
    if (atlandi) return;
    acilisiBitir(false);
  })();
}

async function sahneyiBaslat() {
  const hareketAzalt = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const params = new URLSearchParams(window.location.search);
  const taklitIstendi = params.has('taklit');

  if (hareketAzalt || (!taklitIstendi && !webgl2VarMi())) {
    statikSurumeGec();
    return;
  }

  let modul;
  if (taklitIstendi) {
    modul = await import('./sahne-taklit.js');
  } else {
    try {
      modul = await import('./sahne.js');
    } catch (hata) {
      console.warn('sahne.js yüklenemedi, sahne-taklit.js kullanılıyor:', hata);
      modul = await import('./sahne-taklit.js');
    }
  }

  const kodFontBoyutu = window.innerWidth < 640 ? '13px' : '15px';
  try {
    aktifSahne = await modul.sahneyiKur(tuval, {
      tema: temaDegiskenleriniOku(),
      kalite: kaliteSec(),
      kodSatirlari: KOD_SATIRLARI,
      kodFontu: `500 ${kodFontBoyutu} "JetBrains Mono", monospace`,
    });
  } catch (hata) {
    console.warn('Sahne başlatılamadı, statik sürüme geçiliyor:', hata);
    statikSurumeGec();
    return;
  }

  kok.classList.add('sahne-aktif');

  document.addEventListener('visibilitychange', () => {
    if (!aktifSahne) return;
    if (document.hidden) {
      aktifSahne.duraklat();
    } else {
      aktifSahne.devamEt();
    }
  });

  yolculuguKur(aktifSahne);
  acilisiCalistir(aktifSahne);
}

geriSayimiGuncelle();
setInterval(geriSayimiGuncelle, 60000);
temaVeMenuyuKur();
sahneyiBaslat();
