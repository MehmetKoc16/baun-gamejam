// Üst katman orkestrasyonu: açılış, hero, ScrollTrigger yolculuk, tema, sahne köprüsü
// ve v2 oyunsallaştırma katmanı (tıklanabilir ada, bug avı, görev günlüğü, rozetler, dümen, ses, Konami).

const KOD_SATIRLARI = [
  'jam := oyun.YeniEtkinlik("BAÜN Game Jam 2027")',
  'jam.Kontenjan(programci: 16, tasarimci: 8)',
  'jam.Takimlar(8).Dengele()',
  'jam.Kamp("8-26 Mart").Egitimler(6)',
  "jam.Tema(gizli) // 2 Nisan 18:00'de açılır",
  'jam.Sure(48 * saat)',
  'dunya := jam.Derle()',
];

const BOLGE_IDLERI = ['basvuru', 'kamp', 'jam', 'odul'];
const BOLGE_ORANLARI = [0, 0.33, 0.66, 1];
const BOLGE_ADLARI = {
  basvuru: '01 · Liman: Başvuru',
  kamp: '02 · Kamp: Eğitim',
  jam: '03 · Volkan: Game Jam',
  odul: '04 · Kale: Ödül',
};

const OTURUM_ANAHTAR = 'derleniyor_acilis_goruldu';
const LS_ROZETLER = 'derleniyor_rozetler';
const LS_BUGLAR = 'derleniyor_buglar';
const LS_REKOR = 'derleniyor_yaris_rekor';
const LS_BOLGELER = 'derleniyor_bolgeler';
const LS_SES = 'derleniyor_ses';

const DONEM_BASLANGIC = new Date('2026-12-01T00:00:00+03:00').getTime();
const KAPANIS_TARIHI = new Date('2027-02-28T23:59:00+03:00').getTime();

const GOREVLER = [
  {
    no: '1',
    baslangic: new Date('2027-02-10T00:00:00+03:00').getTime(),
    bitis: new Date('2027-02-28T23:59:59+03:00').getTime(),
  },
  {
    no: '2',
    baslangic: new Date('2027-03-08T00:00:00+03:00').getTime(),
    bitis: new Date('2027-03-26T23:59:59+03:00').getTime(),
  },
  {
    no: '3',
    baslangic: new Date('2027-04-02T18:00:00+03:00').getTime(),
    bitis: new Date('2027-04-04T18:00:00+03:00').getTime(),
  },
  {
    no: '4',
    baslangic: new Date('2027-04-09T00:00:00+03:00').getTime(),
    bitis: new Date('2027-04-09T23:59:59+03:00').getTime(),
  },
];

const ROZET_TANIMLARI = [
  {
    id: 'kasif',
    ad: 'Ada Kaşifi',
    aciklama: 'Adadaki 4 bölgenin hepsini gördü.',
  },
  {
    id: 'hata-ayiklayici',
    ad: 'Hata Ayıklayıcı',
    aciklama: 'Adada saklanan tüm bug’ları yakaladı.',
  },
  {
    id: 'kaptan',
    ad: 'Kaptan',
    aciklama: 'Geminin dümenine geçti.',
  },
  {
    id: 'rekor',
    ad: 'Hızlı Rota',
    aciklama: 'Ada çevresindeki yarışı tamamladı.',
  },
  {
    id: 'erken-kus',
    ad: 'Erken Kuş',
    aciklama: 'Başvur düğmesine tıkladı.',
  },
  {
    id: 'gizli',
    ad: 'Gizli Kod',
    aciklama: 'Konami kodunu çözüp gökyüzünü aydınlattı.',
    kilitliAciklama: 'Gizli bir tuş kombinasyonuyla açılır.',
  },
];

const KONAMI_DIZISI = [
  'arrowup',
  'arrowup',
  'arrowdown',
  'arrowdown',
  'arrowleft',
  'arrowright',
  'arrowleft',
  'arrowright',
  'b',
  'a',
];

// DOM referansları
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
const basvurTetikleri = Array.from(document.querySelectorAll('.basvur-tetik'));

// v2 DOM referansları
const gorevIlerlemeMetin = document.getElementById('gorev-ilerleme-metin');
const gorevIlerlemeCubuk = document.getElementById('gorev-ilerleme-cubuk');
const gorevIlerlemeDolgu = document.getElementById('gorev-ilerleme-dolgu');
const gorevOgeleri = Array.from(document.querySelectorAll('.gorev-oge'));

const bolgeEtiket = document.getElementById('bolge-etiket');
const basarimBildirim = document.getElementById('basarim-bildirim');
const basarimAd = document.getElementById('basarim-ad');
const basarimAciklama = document.getElementById('basarim-aciklama');

const hudBugMetin = document.getElementById('hud-bug-metin');
const hudRozetBtn = document.getElementById('hud-rozet-btn');
const hudRozetMetin = document.getElementById('hud-rozet-metin');
const hudSesBtn = document.getElementById('hud-ses-btn');
const hudDumenBtn = document.getElementById('hud-dumen-btn');

const dumenKatmani = document.getElementById('dumen-katmani');
const dumenCikBtn = document.getElementById('dumen-cik-btn');
const yarisSureEl = document.getElementById('yaris-sure');
const yarisKapiEl = document.getElementById('yaris-kapi');
const yarisSonucEl = document.getElementById('yaris-sonuc');
const sanalJoystick = document.getElementById('sanal-joystick');
const joystickTopuz = document.getElementById('joystick-topuz');

const rozetDialog = document.getElementById('rozet-dialog');
const rozetDialogOzet = document.getElementById('rozet-dialog-ozet');
const rozetIzgara = document.getElementById('rozet-izgara');
const rozetKapatBtn = document.getElementById('rozet-kapat-btn');
const rozetBugOzet = document.getElementById('rozet-bug-ozet');
const rozetRekorOzet = document.getElementById('rozet-rekor-ozet');
const ilerlemeSifirlaBtn = document.getElementById('ilerleme-sifirla-btn');
const sifirlaDurum = document.getElementById('sifirla-durum');

// Uygulama durumu
let aktifSahne = null;
let yolculukTetik = null;
let aktifBolgeIndeks = 0;
let sonOran = 0;

let ses = null;
let toplamBug = 7;
let kazanilanRozetler = new Set(lsDiziOku(LS_ROZETLER));
let bulunanBuglar = new Set(lsDiziOku(LS_BUGLAR));
let gorulenBolgeler = new Set(lsDiziOku(LS_BOLGELER));
let yarisRekorMs = lsSayiOku(LS_REKOR);

const bildirimKuyrugu = [];
let bildirimAktif = false;

let dumenAcik = false;
let dumenRafId = 0;
let kayitliScrollY = 0;
const basiliTuslar = new Set();
const joystickGirdi = { ileri: 0, donus: 0 };
let yarisAktif = false;
let yarisBaslangic = 0;
let yarisToplamKapi = 6;

let sonFareX = -9999;
let sonFareY = -9999;
let ustundeBolgeId = null;

// --- Depolama Yardımcıları ---

function lsDiziOku(anahtar) {
  try {
    const ham = localStorage.getItem(anahtar);
    if (!ham) return [];
    const parsed = JSON.parse(ham);
    return Array.isArray(parsed) ? parsed.filter((x) => typeof x === 'string') : [];
  } catch {
    return [];
  }
}

function lsDiziYaz(anahtar, kume) {
  try {
    localStorage.setItem(anahtar, JSON.stringify(Array.from(kume)));
  } catch {
    // Özel gezinti modunda localStorage kapalı olabilir.
  }
}

function lsSayiOku(anahtar) {
  try {
    const ham = localStorage.getItem(anahtar);
    if (!ham) return null;
    const n = Number(ham);
    return Number.isFinite(n) && n > 0 ? n : null;
  } catch {
    return null;
  }
}

function lsSayiYaz(anahtar, deger) {
  try {
    localStorage.setItem(anahtar, String(deger));
  } catch {
    // Depolama kapalı olabilir.
  }
}

function lsSil(anahtar) {
  try {
    localStorage.removeItem(anahtar);
  } catch {
    // Depolama kapalı olabilir.
  }
}

// --- Genel Yardımcılar ---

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

function dokunmatikCihazMi() {
  return window.matchMedia('(pointer: coarse)').matches || navigator.maxTouchPoints > 0;
}

function kaliteSec() {
  const kucukEkran = window.innerWidth < 640;
  return kucukEkran || dokunmatikCihazMi() ? 'dusuk' : 'yuksek';
}

function sureBicimle(ms) {
  const guvenli = Math.max(0, Math.floor(ms));
  const dk = Math.floor(guvenli / 60000);
  const sn = Math.floor((guvenli % 60000) / 1000);
  const salise = Math.floor((guvenli % 1000) / 10);
  return `${String(dk).padStart(2, '0')}:${String(sn).padStart(2, '0')}.${String(salise).padStart(2, '0')}`;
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

// --- Ses Köprüsü ---

function sesEfekt(ad) {
  if (!ses || !ses.acikMi()) return;
  try {
    ses.efekt(ad);
  } catch {
    // Ses hatası sayfayı durdurmamalı.
  }
}

function sesOrtamGuncelle() {
  if (!ses || !ses.acikMi()) return;
  try {
    ses.ortamAyarla({ oran: sonOran, dumen: dumenAcik });
  } catch {
    // Ses ortamı hatası yoksayılır.
  }
}

function sesDugmesiniGuncelle() {
  if (!hudSesBtn || !ses) return;
  const acik = Boolean(ses.acikMi());
  hudSesBtn.setAttribute('aria-pressed', String(acik));
  hudSesBtn.setAttribute('aria-label', acik ? 'Sesi kapat' : 'Sesi aç');
}

async function sesiBaslat() {
  if (!hudSesBtn) return;
  try {
    const modul = await import('./ses.js');
    if (!modul || typeof modul.sesOlustur !== 'function') {
      hudSesBtn.hidden = true;
      return;
    }
    ses = modul.sesOlustur();
  } catch {
    ses = null;
    hudSesBtn.hidden = true;
    return;
  }

  // Varsayılan kapalı (tarayıcı otomatik çalma kuralı)
  hudSesBtn.hidden = false;
  sesDugmesiniGuncelle();

  hudSesBtn.addEventListener('click', async () => {
    if (!ses) return;
    if (ses.acikMi()) {
      ses.kapat();
      try {
        localStorage.setItem(LS_SES, 'kapali');
      } catch {
        // yoksay
      }
    } else {
      // ac() async: AudioContext resume bitmeden acikMi() false döner
      try {
        await ses.ac();
      } catch {
        return;
      }
      try {
        localStorage.setItem(LS_SES, 'acik');
      } catch {
        // yoksay
      }
      sesOrtamGuncelle();
      sesEfekt('tik');
    }
    sesDugmesiniGuncelle();
  });
}

// --- Görev Günlüğü & Geri Sayım ---

function geriSayimiVeGorevleriGuncelle() {
  const simdi = Date.now();

  if (geriSayimEl) {
    const fark = KAPANIS_TARIHI - simdi;
    if (fark <= 0) {
      geriSayimEl.textContent = 'süre doldu';
    } else {
      const toplamDk = Math.floor(fark / 60000);
      const gun = Math.floor(toplamDk / (60 * 24));
      const saat = Math.floor((toplamDk % (60 * 24)) / 60);
      const dk = toplamDk % 60;
      geriSayimEl.textContent = `${gun} gün ${saat} saat ${dk} dk`;
    }
  }

  // Başvuru kapanışına kadar ilerleme çubuğu
  if (gorevIlerlemeCubuk && gorevIlerlemeDolgu && gorevIlerlemeMetin) {
    const toplamAralik = Math.max(1, KAPANIS_TARIHI - DONEM_BASLANGIC);
    const gecen = Math.min(toplamAralik, Math.max(0, simdi - DONEM_BASLANGIC));
    const yuzde = Math.round((gecen / toplamAralik) * 100);
    gorevIlerlemeCubuk.setAttribute('aria-valuenow', String(yuzde));
    gorevIlerlemeDolgu.style.width = `${yuzde}%`;
    gorevIlerlemeMetin.textContent = simdi >= KAPANIS_TARIHI ? 'Başvurular kapandı · %100' : `Kapanışa %${yuzde}`;
  }

  // Görev durumları
  gorevOgeleri.forEach((oge, idx) => {
    const gorev = GOREVLER[idx];
    if (!gorev) return;
    const durumEl = oge.querySelector('.gorev-durum');
    let durumKod = 'yakinda';
    let durumMetin = 'Yakında';
    if (simdi > gorev.bitis) {
      durumKod = 'tamamlandi';
      durumMetin = 'Tamamlandı';
    } else if (simdi >= gorev.baslangic) {
      durumKod = 'acik';
      durumMetin = 'Açık';
    }
    oge.setAttribute('data-durum', durumKod);
    if (durumEl) durumEl.textContent = durumMetin;
  });
}

// --- HUD & Rozetler ---

function hudGuncelle() {
  if (hudBugMetin) {
    const bulunan = Math.min(toplamBug, bulunanBuglar.size);
    hudBugMetin.textContent = `Bug ${bulunan}/${toplamBug}`;
  }
  const kazanilanSayisi = kazanilanRozetler.size;
  const toplamRozet = ROZET_TANIMLARI.length;
  if (hudRozetMetin) {
    hudRozetMetin.textContent = `${kazanilanSayisi}/${toplamRozet}`;
  }
  if (hudRozetBtn) {
    hudRozetBtn.setAttribute(
      'aria-label',
      `Rozetler panelini aç, ${kazanilanSayisi} / ${toplamRozet} rozet kazanıldı`
    );
  }
}

function rozetPaneliniCiz() {
  if (!rozetIzgara) return;
  const kazanilanSayisi = kazanilanRozetler.size;
  const toplamRozet = ROZET_TANIMLARI.length;

  if (rozetDialogOzet) {
    rozetDialogOzet.textContent = `${kazanilanSayisi} / ${toplamRozet} kazanıldı`;
  }
  if (rozetBugOzet) {
    rozetBugOzet.textContent = `Bug: ${Math.min(toplamBug, bulunanBuglar.size)}/${toplamBug}`;
  }
  if (rozetRekorOzet) {
    rozetRekorOzet.textContent = yarisRekorMs ? `Rekor: ${sureBicimle(yarisRekorMs)}` : 'Rekor: —';
  }

  rozetIzgara.innerHTML = '';
  ROZET_TANIMLARI.forEach((rozet) => {
    const acik = kazanilanRozetler.has(rozet.id);
    const li = document.createElement('li');
    li.className = `rozet-kart ${acik ? 'kazanildi' : 'kilitli'}`;

    const aciklamaMetni = !acik && rozet.kilitliAciklama ? rozet.kilitliAciklama : rozet.aciklama;
    const ikonSvg = acik
      ? '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><circle cx="12" cy="9" r="5" stroke="currentColor" stroke-width="1.8"/><path d="M9.2 13.5 8 20.5l4-2.1 4 2.1-1.2-7" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round"/></svg>'
      : '<svg width="18" height="18" viewBox="0 0 24 24" fill="none" aria-hidden="true"><rect x="6" y="10" width="12" height="10" rx="2" stroke="currentColor" stroke-width="1.8"/><path d="M8.5 10V7.5a3.5 3.5 0 0 1 7 0V10" stroke="currentColor" stroke-width="1.8"/></svg>';

    li.innerHTML = `
      <span class="rozet-kart-ikon">${ikonSvg}</span>
      <span class="rozet-kart-govde">
        <span class="rozet-kart-ad"></span>
        <span class="rozet-kart-aciklama"></span>
        <span class="rozet-kart-durum">${acik ? 'Kazanıldı' : 'Kilitli'}</span>
      </span>
    `;
    li.querySelector('.rozet-kart-ad').textContent = rozet.ad;
    li.querySelector('.rozet-kart-aciklama').textContent = aciklamaMetni;
    rozetIzgara.appendChild(li);
  });
}

function siradakiBildirimiGoster() {
  if (bildirimAktif || bildirimKuyrugu.length === 0 || !basarimBildirim) return;
  bildirimAktif = true;
  const rozet = bildirimKuyrugu.shift();

  basarimAd.textContent = rozet.ad;
  basarimAciklama.textContent = rozet.aciklama;
  basarimBildirim.hidden = false;

  requestAnimationFrame(() => {
    basarimBildirim.classList.add('gorunur');
  });

  setTimeout(() => {
    basarimBildirim.classList.remove('gorunur');
    setTimeout(() => {
      basarimBildirim.hidden = true;
      bildirimAktif = false;
      siradakiBildirimiGoster();
    }, 320);
  }, 3500);
}

function rozetKazan(id) {
  if (kazanilanRozetler.has(id)) return;
  const tanim = ROZET_TANIMLARI.find((r) => r.id === id);
  if (!tanim) return;

  kazanilanRozetler.add(id);
  lsDiziYaz(LS_ROZETLER, kazanilanRozetler);
  hudGuncelle();
  if (rozetDialog && rozetDialog.open) {
    rozetPaneliniCiz();
  }
  sesEfekt('rozet');
  bildirimKuyrugu.push(tanim);
  siradakiBildirimiGoster();
}

function bolgeGoruldu(id) {
  if (!BOLGE_IDLERI.includes(id)) return;
  if (!gorulenBolgeler.has(id)) {
    gorulenBolgeler.add(id);
    lsDiziYaz(LS_BOLGELER, gorulenBolgeler);
  }
  if (BOLGE_IDLERI.every((b) => gorulenBolgeler.has(b))) {
    rozetKazan('kasif');
  }
}

function rozetDialogunuKur() {
  if (!rozetDialog || !hudRozetBtn) return;

  function odaklanabilirler() {
    return Array.from(
      rozetDialog.querySelectorAll('button:not([disabled]), [href], [tabindex]:not([tabindex="-1"])')
    );
  }

  function ac() {
    rozetPaneliniCiz();
    if (sifirlaDurum) sifirlaDurum.textContent = '';
    sesEfekt('tik');
    if (typeof rozetDialog.showModal === 'function') {
      rozetDialog.showModal();
    } else {
      rozetDialog.setAttribute('open', '');
    }
    rozetKapatBtn?.focus();
  }

  function kapat() {
    if (typeof rozetDialog.close === 'function' && rozetDialog.open) {
      rozetDialog.close();
    } else {
      rozetDialog.removeAttribute('open');
    }
    hudRozetBtn.focus();
  }

  hudRozetBtn.addEventListener('click', ac);
  rozetKapatBtn?.addEventListener('click', kapat);

  rozetDialog.addEventListener('click', (e) => {
    if (e.target === rozetDialog) {
      kapat();
    }
  });

  rozetDialog.addEventListener('cancel', (e) => {
    e.preventDefault();
    kapat();
  });

  // Odak tuzağı (Tab / Shift+Tab)
  rozetDialog.addEventListener('keydown', (e) => {
    if (e.key !== 'Tab') return;
    const liste = odaklanabilirler();
    if (liste.length === 0) return;
    const ilk = liste[0];
    const son = liste[liste.length - 1];
    if (e.shiftKey && document.activeElement === ilk) {
      e.preventDefault();
      son.focus();
    } else if (!e.shiftKey && document.activeElement === son) {
      e.preventDefault();
      ilk.focus();
    }
  });

  ilerlemeSifirlaBtn?.addEventListener('click', () => {
    kazanilanRozetler = new Set();
    bulunanBuglar = new Set();
    gorulenBolgeler = new Set();
    yarisRekorMs = null;
    lsSil(LS_ROZETLER);
    lsSil(LS_BUGLAR);
    lsSil(LS_REKOR);
    lsSil(LS_BOLGELER);
    hudGuncelle();
    rozetPaneliniCiz();
    if (sifirlaDurum) {
      sifirlaDurum.textContent = 'İlerleme sıfırlandı.';
    }
    sesEfekt('tik');
  });
}

// --- Konami Kodu ---

function konamiyiKur() {
  let konum = 0;
  document.addEventListener('keydown', (e) => {
    const hedefTag = e.target && e.target.tagName;
    if (hedefTag === 'INPUT' || hedefTag === 'TEXTAREA') return;

    const tus = e.key.toLowerCase();
    if (tus === KONAMI_DIZISI[konum]) {
      konum += 1;
      if (konum === KONAMI_DIZISI.length) {
        konum = 0;
        if (aktifSahne && typeof aktifSahne.havaiFisek === 'function') {
          aktifSahne.havaiFisek();
        }
        sesEfekt('fisek');
        rozetKazan('gizli');
      }
    } else {
      konum = tus === KONAMI_DIZISI[0] ? 1 : 0;
    }
  });
}

// --- Tıklanabilir Ada Etiketi ---

function bolgeEtiketiniKonumla() {
  if (!bolgeEtiket || !ustundeBolgeId) return;
  const genislik = bolgeEtiket.offsetWidth || 160;
  const yukseklik = bolgeEtiket.offsetHeight || 28;
  const x = Math.min(window.innerWidth - genislik - 12, Math.max(12, sonFareX + 14));
  const y = Math.min(window.innerHeight - yukseklik - 12, Math.max(12, sonFareY + 14));
  bolgeEtiket.style.transform = `translate3d(${x}px, ${y}px, 0)`;
}

function bolgeEtiketiniGuncelle(id) {
  ustundeBolgeId = id && !dumenAcik ? id : null;
  if (ustundeBolgeId) {
    kok.classList.add('ada-ustunde');
    if (bolgeEtiket) {
      bolgeEtiket.textContent = BOLGE_ADLARI[ustundeBolgeId] || ustundeBolgeId;
      bolgeEtiket.hidden = false;
      bolgeEtiketiniKonumla();
    }
    sesEfekt('ustunde');
  } else {
    kok.classList.remove('ada-ustunde');
    if (bolgeEtiket) {
      bolgeEtiket.hidden = true;
    }
  }
}

window.addEventListener(
  'pointermove',
  (e) => {
    if (e.pointerType !== 'mouse') return;
    sonFareX = e.clientX;
    sonFareY = e.clientY;
    if (ustundeBolgeId) {
      bolgeEtiketiniKonumla();
    }
  },
  { passive: true }
);

function bolgeyeKaydir(id) {
  const indeks = BOLGE_IDLERI.indexOf(id);
  if (indeks === -1) return;
  bolgeGoruldu(id);

  if (yolculukTetik) {
    const hedefOran = BOLGE_ORANLARI[indeks] ?? 0;
    const hedefY = yolculukTetik.start + (yolculukTetik.end - yolculukTetik.start) * hedefOran;
    window.scrollTo({ top: hedefY, behavior: 'smooth' });
  } else {
    const panel = document.getElementById(`bolge-${id}`);
    panel?.scrollIntoView({ behavior: 'smooth' });
  }
}

// --- Dümen Modu & Yarış Zamanlayıcı ---

function yarisHudSifirla() {
  yarisAktif = false;
  if (yarisSureEl) yarisSureEl.textContent = '00:00.00';
  if (yarisKapiEl) yarisKapiEl.textContent = `Kapı 0/${yarisToplamKapi}`;
  if (yarisSonucEl) {
    yarisSonucEl.textContent = '';
    yarisSonucEl.hidden = true;
  }
}

function yarisOlayiniIsle(veri) {
  if (!veri) return;
  const { durum, kapi = 0, toplam = yarisToplamKapi, sureMs = 0 } = veri;
  if (toplam > 0) yarisToplamKapi = toplam;

  if (durum === 'basladi') {
    yarisAktif = true;
    yarisBaslangic = performance.now() - sureMs;
    if (yarisSureEl) yarisSureEl.textContent = sureBicimle(sureMs);
    if (yarisKapiEl) yarisKapiEl.textContent = `Kapı ${kapi}/${yarisToplamKapi}`;
    if (yarisSonucEl) yarisSonucEl.hidden = true;
    sesEfekt('tik');
  } else if (durum === 'kapi') {
    if (yarisSureEl) yarisSureEl.textContent = sureBicimle(sureMs);
    if (yarisKapiEl) yarisKapiEl.textContent = `Kapı ${kapi}/${yarisToplamKapi}`;
    sesEfekt('kapi');
  } else if (durum === 'bitti') {
    yarisAktif = false;
    const bitisMs = sureMs || performance.now() - yarisBaslangic;
    if (yarisSureEl) yarisSureEl.textContent = sureBicimle(bitisMs);
    if (yarisKapiEl) yarisKapiEl.textContent = `Kapı ${yarisToplamKapi}/${yarisToplamKapi}`;

    const yeniRekor = yarisRekorMs === null || bitisMs < yarisRekorMs;
    if (yeniRekor) {
      yarisRekorMs = Math.round(bitisMs);
      lsSayiYaz(LS_REKOR, yarisRekorMs);
    }

    if (yarisSonucEl) {
      const rekorMetni = sureBicimle(yarisRekorMs);
      yarisSonucEl.textContent = yeniRekor ? `Yeni rekor: ${rekorMetni}` : `Rekor: ${rekorMetni}`;
      yarisSonucEl.hidden = false;
    }

    sesEfekt('bitis');
    rozetKazan('rekor');
  } else if (durum === 'iptal') {
    yarisHudSifirla();
  }
}

function dumenKareDongusu() {
  if (!dumenAcik || !aktifSahne) return;

  let klavyeIleri = 0;
  let klavyeDonus = 0;

  if (basiliTuslar.has('KeyW') || basiliTuslar.has('ArrowUp')) klavyeIleri += 1;
  if (basiliTuslar.has('KeyS') || basiliTuslar.has('ArrowDown')) klavyeIleri -= 1;
  if (basiliTuslar.has('KeyD') || basiliTuslar.has('ArrowRight')) klavyeDonus += 1;
  if (basiliTuslar.has('KeyA') || basiliTuslar.has('ArrowLeft')) klavyeDonus -= 1;

  const ileri = Math.max(-1, Math.min(1, klavyeIleri + joystickGirdi.ileri));
  const donus = Math.max(-1, Math.min(1, klavyeDonus + joystickGirdi.donus));

  if (typeof aktifSahne.dumenGirdisi === 'function') {
    aktifSahne.dumenGirdisi({ ileri, donus });
  }

  if (yarisAktif && yarisSureEl) {
    yarisSureEl.textContent = sureBicimle(performance.now() - yarisBaslangic);
  }

  dumenRafId = requestAnimationFrame(dumenKareDongusu);
}

function dumenAc() {
  if (dumenAcik || !aktifSahne || typeof aktifSahne.dumenAc !== 'function') return;
  dumenAcik = true;
  kayitliScrollY = window.scrollY;
  bolgeEtiketiniGuncelle(null);

  kok.classList.add('dumen-aktif');
  if (dumenKatmani) dumenKatmani.hidden = false;
  if (sanalJoystick) sanalJoystick.hidden = !dokunmatikCihazMi();

  yarisHudSifirla();
  aktifSahne.dumenAc();
  sesEfekt('tik');
  sesOrtamGuncelle();
  rozetKazan('kaptan');

  dumenCikBtn?.focus();
  dumenRafId = requestAnimationFrame(dumenKareDongusu);
}

function dumenKapat(sahneyiCagir = true) {
  if (!dumenAcik) return;
  dumenAcik = false;
  yarisAktif = false;

  if (dumenRafId) {
    cancelAnimationFrame(dumenRafId);
    dumenRafId = 0;
  }

  basiliTuslar.clear();
  joystickGirdi.ileri = 0;
  joystickGirdi.donus = 0;
  if (joystickTopuz) joystickTopuz.style.transform = 'translate3d(0, 0, 0)';

  if (aktifSahne) {
    if (typeof aktifSahne.dumenGirdisi === 'function') {
      aktifSahne.dumenGirdisi({ ileri: 0, donus: 0 });
    }
    if (sahneyiCagir && typeof aktifSahne.dumenKapat === 'function') {
      aktifSahne.dumenKapat();
    }
  }

  kok.classList.remove('dumen-aktif');
  if (dumenKatmani) dumenKatmani.hidden = true;
  window.scrollTo(0, kayitliScrollY);
  sesOrtamGuncelle();
  hudDumenBtn?.focus();
}

function dumeniVeJoystickiKur() {
  hudDumenBtn?.addEventListener('click', dumenAc);
  dumenCikBtn?.addEventListener('click', () => dumenKapat(true));

  window.addEventListener('keydown', (e) => {
    if (!dumenAcik) return;
    if (e.key === 'Escape') {
      e.preventDefault();
      dumenKapat(true);
      return;
    }
    if (
      e.code === 'KeyW' ||
      e.code === 'KeyS' ||
      e.code === 'KeyA' ||
      e.code === 'KeyD' ||
      e.code === 'ArrowUp' ||
      e.code === 'ArrowDown' ||
      e.code === 'ArrowLeft' ||
      e.code === 'ArrowRight'
    ) {
      e.preventDefault();
      basiliTuslar.add(e.code);
    }
  });

  window.addEventListener('keyup', (e) => {
    basiliTuslar.delete(e.code);
  });

  window.addEventListener('blur', () => {
    basiliTuslar.clear();
  });

  // Dokunmatik sanal joystick (120px, pointer events)
  if (!sanalJoystick || !joystickTopuz) return;
  let aktifPointerId = null;
  const yaricap = 38;

  function joystickGuncelle(clientX, clientY) {
    const kutu = sanalJoystick.getBoundingClientRect();
    const merkezX = kutu.left + kutu.width / 2;
    const merkezY = kutu.top + kutu.height / 2;
    let dx = clientX - merkezX;
    let dy = clientY - merkezY;
    const mesafe = Math.hypot(dx, dy);
    if (mesafe > yaricap) {
      dx = (dx / mesafe) * yaricap;
      dy = (dy / mesafe) * yaricap;
    }
    joystickTopuz.style.transform = `translate3d(${dx}px, ${dy}px, 0)`;
    joystickGirdi.donus = Number((dx / yaricap).toFixed(3));
    joystickGirdi.ileri = Number((-dy / yaricap).toFixed(3));
  }

  function joystickSifirla() {
    aktifPointerId = null;
    joystickGirdi.ileri = 0;
    joystickGirdi.donus = 0;
    joystickTopuz.style.transform = 'translate3d(0, 0, 0)';
  }

  sanalJoystick.addEventListener('pointerdown', (e) => {
    if (!dumenAcik) return;
    aktifPointerId = e.pointerId;
    sanalJoystick.setPointerCapture(e.pointerId);
    joystickGuncelle(e.clientX, e.clientY);
  });

  sanalJoystick.addEventListener('pointermove', (e) => {
    if (e.pointerId !== aktifPointerId) return;
    joystickGuncelle(e.clientX, e.clientY);
  });

  sanalJoystick.addEventListener('pointerup', (e) => {
    if (e.pointerId !== aktifPointerId) return;
    joystickSifirla();
  });

  sanalJoystick.addEventListener('pointercancel', (e) => {
    if (e.pointerId !== aktifPointerId) return;
    joystickSifirla();
  });
}

// --- Statik Sürüm ---

function statikBolgeTakibiniKur() {
  if (!('IntersectionObserver' in window)) return;
  const gozlemci = new IntersectionObserver(
    (girdiler) => {
      girdiler.forEach((girdi) => {
        if (!girdi.isIntersecting) return;
        const id = girdi.target.getAttribute('data-bolge');
        if (id) bolgeGoruldu(id);
      });
    },
    { threshold: 0.45 }
  );
  bolgePanelleri.forEach((panel) => gozlemci.observe(panel));
}

function statikSurumeGec() {
  kok.classList.add('statik');
  kok.classList.remove('sahne-aktif', 'acilis-aktif');
  acilisKatmani.hidden = true;
  atlaBtn.hidden = true;
  hero.classList.add('hero-gorunur', 'hero-aninda');
  statikBolgeTakibiniKur();
}

// --- Tema ve Menü ---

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
    sesEfekt('tik');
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

  basvurTetikleri.forEach((eleman) => {
    eleman.addEventListener('click', () => {
      rozetKazan('erken-kus');
    });
  });

  if (basvurBtn && basvurDurum) {
    basvurBtn.addEventListener('click', () => {
      basvurDurum.textContent = "Başvuru formu 10 Şubat 2027'de açılacak.";
      sesEfekt('tik');
    });
  }
}

// --- Yolculuk (ScrollTrigger) ---

function bolgeyiEtkinlestir(yeniIndeks) {
  const id = BOLGE_IDLERI[yeniIndeks];
  if (id) bolgeGoruldu(id);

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
    onEnter: () => {
      duraklarSarici.classList.add('gorunur');
      bolgeGoruldu(BOLGE_IDLERI[aktifBolgeIndeks]);
    },
    onEnterBack: () => duraklarSarici.classList.add('gorunur'),
    onLeave: () => duraklarSarici.classList.remove('gorunur'),
    onLeaveBack: () => duraklarSarici.classList.remove('gorunur'),
    onUpdate: (self) => {
      sonOran = self.progress;
      sahne.ilerle(sonOran);
      bolgeyiEtkinlestir(orandanBolgeIndeksi(sonOran));
      sesOrtamGuncelle();
    },
  });

  durakDugmeleri.forEach((dugme, indeks) => {
    dugme.addEventListener('click', () => {
      if (!yolculukTetik) return;
      sesEfekt('tik');
      const hedefOran = BOLGE_ORANLARI[indeks] ?? 0;
      const hedefY = yolculukTetik.start + (yolculukTetik.end - yolculukTetik.start) * hedefOran;
      window.scrollTo({ top: hedefY, behavior: 'smooth' });
    });
  });
}

// --- Sahne v2 Olay Bağlantıları ---

function sahneOlaylariniBagla(sahne) {
  if (typeof sahne.olayDinle !== 'function') return;

  sahne.olayDinle('bolge-ustunde', (veri) => {
    bolgeEtiketiniGuncelle(veri ? veri.id : null);
  });

  sahne.olayDinle('bolge-tikla', (veri) => {
    if (dumenAcik || !veri || !veri.id) return;
    sesEfekt('tik');
    bolgeyeKaydir(veri.id);
  });

  sahne.olayDinle('bug-yakalandi', (veri) => {
    if (!veri) return;
    if (typeof veri.toplam === 'number' && veri.toplam > 0) {
      toplamBug = veri.toplam;
    }
    if (veri.id) {
      bulunanBuglar.add(veri.id);
      lsDiziYaz(LS_BUGLAR, bulunanBuglar);
    }
    hudGuncelle();
    if (rozetDialog && rozetDialog.open) {
      rozetPaneliniCiz();
    }
    sesEfekt('bug');
  });

  sahne.olayDinle('tum-buglar', () => {
    rozetKazan('hata-ayiklayici');
    sesEfekt('fisek');
  });

  sahne.olayDinle('dumen', (veri) => {
    if (veri && veri.acik === false && dumenAcik) {
      dumenKapat(false);
    }
  });

  sahne.olayDinle('yaris', yarisOlayiniIsle);
}

// --- Açılış ---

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

// --- Sahne Başlatma ---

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
      bulunanBuglar: Array.from(bulunanBuglar),
    });
  } catch (hata) {
    console.warn('Sahne başlatılamadı, statik sürüme geçiliyor:', hata);
    statikSurumeGec();
    return;
  }

  kok.classList.add('sahne-aktif');
  sahneOlaylariniBagla(aktifSahne);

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

// Başlatma sırası
geriSayimiVeGorevleriGuncelle();
setInterval(geriSayimiVeGorevleriGuncelle, 60000);
hudGuncelle();
temaVeMenuyuKur();
rozetDialogunuKur();
konamiyiKur();
dumeniVeJoystickiKur();
sesiBaslat();
sahneyiBaslat();
