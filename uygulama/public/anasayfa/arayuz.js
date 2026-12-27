// Üst katman orkestrasyonu: açılış, hero, ScrollTrigger yolculuk, tema, sahne köprüsü,
// v2 oyunsallaştırma (tıklanabilir ada, bug avı, görev günlüğü, rozetler, dümen, ses, Konami)
// ve v3 iki modlu giriş + gemiyle keşif arayüzü.

import { haritayiKur } from './harita.js';

function etkinlikVerisiniOku() {
  try {
    return JSON.parse(document.getElementById('etkinlik-verisi')?.textContent ?? '');
  } catch {
    return undefined;
  }
}

const etkinlik = etkinlikVerisiniOku();
const KOD_SATIRLARI = etkinlik ? [
  `jam := oyun.YeniEtkinlik(${JSON.stringify(etkinlik.ad)})`,
  etkinlik.kontenjan ? `jam.Kontenjan(${etkinlik.kontenjan})` : 'jam.Kontenjan()',
  etkinlik.takim ? `jam.Takimlar(${etkinlik.takim}).Dengele()` : 'jam.Takimlar().Dengele()',
  `jam.Kamp("${etkinlik.kamp}").Egitimler(6)`,
  `jam.Tema(gizli) // ${etkinlik.tema}`,
  `jam.Sure(${etkinlik.jamSuresi})`,
  'dunya := jam.Derle()',
] : etkinlik === null ? [
  'jam := oyun.YeniEtkinlik("Game Jam")',
  'jam.Kontenjan()',
  'jam.Takimlar().Dengele()',
  'jam.Kamp()',
  'jam.Tema(gizli)',
  'jam.Sure()',
  'dunya := jam.Derle()',
] : [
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

const BOLGE_KISA_ADLARI = {
  basvuru: 'Liman',
  kamp: 'Kamp',
  jam: 'Volkan',
  odul: 'Kale',
};

const OTURUM_ANAHTAR = 'derleniyor_acilis_goruldu';
const LS_ROZETLER = 'derleniyor_rozetler';
const LS_BUGLAR = 'derleniyor_buglar';
const LS_REKOR = 'derleniyor_yaris_rekor';
const LS_BOLGELER = 'derleniyor_bolgeler';
const LS_SES = 'derleniyor_ses';
const LS_MOD = 'derleniyor_mod';
const LS_DERLENEN = 'derleniyor_derlenen';
const LS_SISELER = 'derleniyor_siseler';

const DONEM_BASLANGIC = Date.parse(etkinlik?.asamalar[0].baslangic ?? '2026-12-01T00:00:00+03:00');
const KAPANIS_TARIHI = Date.parse(etkinlik?.kapanis ?? '2027-02-28T23:59:00+03:00');

const GOREVLER = etkinlik ? etkinlik.asamalar.map((asama) => ({
  baslangic: Date.parse(asama.baslangic),
  bitis: Date.parse(asama.bitis),
})) : etkinlik === null ? [] : [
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

// v3 DOM referansları
const modGecisBtn = document.getElementById('mod-gecis-btn');
const adayiKesfetBtn = document.getElementById('adayi-kesfet-btn');

const oyunKatmani = document.getElementById('oyun-katmani');
const pusulaHedefEl = document.getElementById('pusula-hedef');
const pusulaMesafeEl = document.getElementById('pusula-mesafe');
const pusulaIsaretEl = document.getElementById('pusula-isaret');
const pusulaSolOk = document.getElementById('pusula-sol-ok');
const pusulaSagOk = document.getElementById('pusula-sag-ok');

const oyunYarisHud = document.getElementById('oyun-yaris-hud');
const oyunYarisSureEl = document.getElementById('oyun-yaris-sure');
const oyunYarisKapiEl = document.getElementById('oyun-yaris-kapi');
const oyunYarisSonucEl = document.getElementById('oyun-yaris-sonuc');
const oyunHareketUyari = document.getElementById('oyun-hareket-uyari');

const oyunGorev = document.getElementById('oyun-gorev');
const oyunGorevAcBtn = document.getElementById('oyun-gorev-ac-btn');
const oyunGorevGovde = document.getElementById('oyun-gorev-govde');
const oyunGorevOzet = document.getElementById('oyun-gorev-ozet');
const oyunBolgeDugmeleri = Array.from(document.querySelectorAll('.oyun-bolge-btn'));
const oyunSiseSayac = document.getElementById('oyun-sise-sayac');
const oyunBugSayac = document.getElementById('oyun-bug-sayac');

const telsizKutu = document.getElementById('telsiz-kutu');
const telsizMetin = document.getElementById('telsiz-metin');
const telsizEylem = document.getElementById('telsiz-eylem');
const telsizDevamBtn = document.getElementById('telsiz-devam-btn');
const telsizKapatBtn = document.getElementById('telsiz-kapat-btn');
const haritaTuvali = document.getElementById('kucuk-harita');
const haritaCiz = haritayiKur(haritaTuvali);

const karayaCikBtn = document.getElementById('karaya-cik-btn');
const karayaCikBolge = document.getElementById('karaya-cik-bolge');

const diyalogKutu = document.getElementById('diyalog-kutu');
const diyalogKarakter = document.getElementById('diyalog-karakter');
const diyalogBolge = document.getElementById('diyalog-bolge');
const diyalogSayac = document.getElementById('diyalog-sayac');
const diyalogMetin = document.getElementById('diyalog-metin');
const diyalogDevamBtn = document.getElementById('diyalog-devam-btn');
const diyalogBilgiBtn = document.getElementById('diyalog-bilgi-btn');
const diyalogDonBtn = document.getElementById('diyalog-don-btn');

const bilgiPanel = document.getElementById('bilgi-panel');
const bilgiPanelBaslik = document.getElementById('bilgi-panel-baslik');
const bilgiPanelIcerik = document.getElementById('bilgi-panel-icerik');
const bilgiPanelKapatBtn = document.getElementById('bilgi-panel-kapat-btn');
const bilgiPanelEylemBtn = document.getElementById('bilgi-panel-eylem-btn');
const bilgiPanelDonBtn = document.getElementById('bilgi-panel-don-btn');

const siseKart = document.getElementById('sise-kart');
const siseEtiket = document.getElementById('sise-etiket');
const siseSoru = document.getElementById('sise-soru');
const siseCevap = document.getElementById('sise-cevap');
const siseKapatBtn = document.getElementById('sise-kapat-btn');

const finalKart = document.getElementById('final-kart');
const finalBasvurBtn = document.getElementById('final-basvur-btn');
const finalKalBtn = document.getElementById('final-kal-btn');

// Uygulama durumu
let aktifSahne = null;
let sonOran = 0;
let heroTurRafId = 0;
let heroTurBaslangic = 0;
let heroGorunurMu = true;

let ses = null;
let toplamBug = 7;
let toplamSise = 6;
let kazanilanRozetler = new Set(lsDiziOku(LS_ROZETLER));
let bulunanBuglar = new Set(lsDiziOku(LS_BUGLAR));
let gorulenBolgeler = new Set(lsDiziOku(LS_BOLGELER));
let yarisRekorMs = lsSayiOku(LS_REKOR);

// v3 durumu
let icerik = null;
let aktifMod = 'sade'; // 'sade' | 'oyun'
let oyunDestekli = false;
let hareketAzaltAcik = false;
let taklitIstendi = false;
let derlenenBolgeler = new Set(lsDiziOku(LS_DERLENEN).filter((id) => BOLGE_IDLERI.includes(id)));
let toplananSiseler = new Set(lsDiziOku(LS_SISELER));
let seciliHedefId = BOLGE_IDLERI.find((id) => !derlenenBolgeler.has(id)) || 'basvuru';
let yakinIskeleId = null;
let karaDurum = 'denizde'; // 'denizde' | 'iniyor' | 'indi' | 'donuyor'
let aktifKaraBolgeId = null;
let aktifDiyalogIndeks = 0;
const telsizKuyruk = [];
const telsizGelenler = new Set();
let telsizAktif = null;
let telsizBaslangicGosterildi = false;
let ipucuIndeks = 0;
let ipucuZamanlayici = 0;
let sonHedefMesafe = null;
let siseKapatZamanlayici = 0;
let finalKartBekliyor = false;
let finalKartGosterildi = derlenenBolgeler.size >= BOLGE_IDLERI.length;
let yarisSonucZamanlayici = 0;
let gorevKullaniciTercihi = null;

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

function lsMetinOku(anahtar) {
  try {
    return localStorage.getItem(anahtar);
  } catch {
    return null;
  }
}

function lsMetinYaz(anahtar, deger) {
  try {
    localStorage.setItem(anahtar, deger);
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
  return window.matchMedia('(pointer: coarse)').matches ||
    (!window.matchMedia('(pointer: fine)').matches && navigator.maxTouchPoints > 0);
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
    return localStorage.getItem(OTURUM_ANAHTAR) === '1' || sessionStorage.getItem(OTURUM_ANAHTAR) === '1';
  } catch {
    return false;
  }
}

function oturumIsaretle() {
  try {
    localStorage.setItem(OTURUM_ANAHTAR, '1');
    sessionStorage.setItem(OTURUM_ANAHTAR, '1');
  } catch {
    // Özel gezinti modunda depolama kapalı olabilir.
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
    ses.ortamAyarla({
      oran: sonOran,
      dumen: dumenAcik || (aktifMod === 'oyun' && karaDurum === 'denizde'),
    });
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
    if (simdi >= gorev.bitis) {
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
  const bulunan = Math.min(toplamBug, bulunanBuglar.size);
  if (hudBugMetin) {
    hudBugMetin.textContent = `Bug ${bulunan}/${toplamBug}`;
  }
  if (oyunBugSayac) {
    oyunBugSayac.textContent = `Bug ${bulunan}/${toplamBug}`;
  }
  const kazanilanSayisi = kazanilanRozetler.size;
  const toplamRozet = ROZET_TANIMLARI.length;
  if (hudRozetMetin) {
    hudRozetMetin.textContent = `${kazanilanSayisi}/${toplamRozet}`;
  }
  if (hudRozetBtn) {
    hudRozetBtn.title = `Rozet ${kazanilanSayisi}/${toplamRozet}`;
    hudRozetBtn.setAttribute(
      'aria-label',
      `Rozet ${kazanilanSayisi}/${toplamRozet}. Rozetler panelini aç`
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
    derlenenBolgeler = new Set();
    toplananSiseler = new Set();
    yarisRekorMs = null;
    finalKartGosterildi = false;
    lsSil(LS_ROZETLER);
    lsSil(LS_BUGLAR);
    lsSil(LS_REKOR);
    lsSil(LS_BOLGELER);
    lsSil(LS_DERLENEN);
    lsSil(LS_SISELER);
    hudGuncelle();
    oyunGorevGuncelle();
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
  if (!BOLGE_IDLERI.includes(id)) return;
  bolgeGoruldu(id);
  document.getElementById('takvim')?.scrollIntoView({ behavior: hareketAzaltAcik ? 'auto' : 'smooth' });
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

  const oyunModunda = aktifMod === 'oyun';
  const sureEl = oyunModunda ? oyunYarisSureEl : yarisSureEl;
  const kapiEl = oyunModunda ? oyunYarisKapiEl : yarisKapiEl;
  const sonucEl = oyunModunda ? oyunYarisSonucEl : yarisSonucEl;

  if (yarisSonucZamanlayici) {
    clearTimeout(yarisSonucZamanlayici);
    yarisSonucZamanlayici = 0;
  }

  if (durum === 'basladi') {
    yarisAktif = true;
    yarisBaslangic = performance.now() - sureMs;
    if (oyunModunda && oyunYarisHud) oyunYarisHud.hidden = false;
    if (sureEl) sureEl.textContent = sureBicimle(sureMs);
    if (kapiEl) kapiEl.textContent = `Kapı ${kapi}/${yarisToplamKapi}`;
    if (sonucEl) sonucEl.hidden = true;
    sesEfekt('tik');
  } else if (durum === 'kapi') {
    if (sureEl) sureEl.textContent = sureBicimle(sureMs);
    if (kapiEl) kapiEl.textContent = `Kapı ${kapi}/${yarisToplamKapi}`;
    sesEfekt('kapi');
  } else if (durum === 'bitti') {
    yarisAktif = false;
    const bitisMs = sureMs || performance.now() - yarisBaslangic;
    if (sureEl) sureEl.textContent = sureBicimle(bitisMs);
    if (kapiEl) kapiEl.textContent = `Kapı ${yarisToplamKapi}/${yarisToplamKapi}`;

    const yeniRekor = yarisRekorMs === null || bitisMs < yarisRekorMs;
    if (yeniRekor) {
      yarisRekorMs = Math.round(bitisMs);
      lsSayiYaz(LS_REKOR, yarisRekorMs);
    }

    if (sonucEl) {
      const rekorMetni = sureBicimle(yarisRekorMs);
      sonucEl.textContent = yeniRekor ? `Yeni rekor: ${rekorMetni}` : `Rekor: ${rekorMetni}`;
      sonucEl.hidden = false;
    }

    if (oyunModunda && oyunYarisHud) {
      yarisSonucZamanlayici = setTimeout(() => {
        yarisSonucZamanlayici = 0;
        if (!yarisAktif && oyunYarisHud) oyunYarisHud.hidden = true;
      }, 5000);
    }

    sesEfekt('bitis');
    rozetKazan('rekor');
  } else if (durum === 'iptal') {
    yarisHudSifirla();
    if (oyunYarisHud) oyunYarisHud.hidden = true;
  }
}

function modalAcikMi() {
  return Boolean(
    (diyalogKutu && !diyalogKutu.hidden) ||
      (bilgiPanel && !bilgiPanel.hidden) ||
      (finalKart && !finalKart.hidden) ||
      (rozetDialog && rozetDialog.open)
  );
}

function gemiKontrolAktifMi() {
  if (!aktifSahne) return false;
  if (aktifMod === 'oyun') {
    return karaDurum === 'denizde' && !modalAcikMi();
  }
  return dumenAcik;
}

function dumenKareDongusu() {
  const donguGerekli = aktifSahne && (dumenAcik || aktifMod === 'oyun');
  if (!donguGerekli) {
    dumenRafId = 0;
    return;
  }

  if (gemiKontrolAktifMi()) {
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
  }

  if (yarisAktif) {
    const sureMetni = sureBicimle(performance.now() - yarisBaslangic);
    if (aktifMod === 'oyun' && oyunYarisSureEl) {
      oyunYarisSureEl.textContent = sureMetni;
    } else if (yarisSureEl) {
      yarisSureEl.textContent = sureMetni;
    }
  }

  dumenRafId = requestAnimationFrame(dumenKareDongusu);
}

function gemiDongusunuBaslat() {
  if (!dumenRafId) {
    dumenRafId = requestAnimationFrame(dumenKareDongusu);
  }
}

function gemiGirdisiniSifirla() {
  basiliTuslar.clear();
  joystickGirdi.ileri = 0;
  joystickGirdi.donus = 0;
  if (joystickTopuz) joystickTopuz.style.transform = 'translate3d(0, 0, 0)';
  if (aktifSahne && typeof aktifSahne.dumenGirdisi === 'function') {
    aktifSahne.dumenGirdisi({ ileri: 0, donus: 0 });
  }
}

function dumenAc() {
  if (aktifMod === 'oyun' || dumenAcik || !aktifSahne || typeof aktifSahne.dumenAc !== 'function') return;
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
  gemiDongusunuBaslat();
}

function dumenKapat(sahneyiCagir = true) {
  if (!dumenAcik) return;
  dumenAcik = false;
  yarisAktif = false;

  if (dumenRafId && aktifMod !== 'oyun') {
    cancelAnimationFrame(dumenRafId);
    dumenRafId = 0;
  }

  gemiGirdisiniSifirla();

  if (aktifSahne && sahneyiCagir && typeof aktifSahne.dumenKapat === 'function') {
    aktifSahne.dumenKapat();
  }

  kok.classList.remove('dumen-aktif');
  if (dumenKatmani) dumenKatmani.hidden = true;
  if (sanalJoystick && aktifMod !== 'oyun') sanalJoystick.hidden = true;
  if (aktifMod === 'sade') {
    window.scrollTo(0, kayitliScrollY);
    hudDumenBtn?.focus();
  }
  sesOrtamGuncelle();
}

function dumeniVeJoystickiKur() {
  hudDumenBtn?.addEventListener('click', dumenAc);
  dumenCikBtn?.addEventListener('click', () => dumenKapat(true));

  window.addEventListener('keydown', (e) => {
    const hedefTag = e.target && e.target.tagName;
    if (hedefTag === 'INPUT' || hedefTag === 'TEXTAREA') return;

    if (e.key === 'Escape') {
      if (aktifMod === 'oyun' && ((bilgiPanel && !bilgiPanel.hidden) || (diyalogKutu && !diyalogKutu.hidden))) {
        e.preventDefault();
        denizeDonIstek();
        return;
      }
      if (finalKart && !finalKart.hidden) {
        e.preventDefault();
        finalKartKapat();
        return;
      }
      if (dumenAcik) {
        e.preventDefault();
        dumenKapat(true);
        return;
      }
    }

    if (
      aktifMod === 'oyun' &&
      karaDurum === 'denizde' &&
      !modalAcikMi() &&
      e.code === 'KeyE' &&
      yakinIskeleId
    ) {
      e.preventDefault();
      karayaCikIstek(yakinIskeleId);
      return;
    }

    if (!gemiKontrolAktifMi()) return;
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

  // Dokunmatik sanal joystick (120px, pointer events; v2 dümen + v3 oyun ortak)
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
    if (!gemiKontrolAktifMi()) return;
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

function statikSurumeGec() {
  kok.classList.add('statik');
  kok.classList.remove('sahne-aktif', 'acilis-aktif');
  if (acilisKatmani) acilisKatmani.hidden = true;
  if (atlaBtn) atlaBtn.hidden = true;
  if (hero) hero.classList.add('hero-gorunur', 'hero-aninda');
}

function heroKameraTurunuDurdur() {
  if (heroTurRafId) {
    cancelAnimationFrame(heroTurRafId);
    heroTurRafId = 0;
  }
}

function heroKameraTurunuBaslat() {
  if (heroTurRafId || !aktifSahne || aktifMod !== 'sade' || dumenAcik || hareketAzaltAcik || !heroGorunurMu) {
    return;
  }
  heroTurBaslangic = performance.now();
  const donguMs = 80000;
  function kare(simdi) {
    if (!aktifSahne || aktifMod !== 'sade' || dumenAcik || hareketAzaltAcik || !heroGorunurMu) {
      heroTurRafId = 0;
      return;
    }
    const faz = ((simdi - heroTurBaslangic) % donguMs) / donguMs;
    const oran = 0.5 - 0.5 * Math.cos(faz * Math.PI * 2);
    sonOran = oran;
    if (typeof aktifSahne.ilerle === 'function') {
      aktifSahne.ilerle(oran);
    }
    heroTurRafId = requestAnimationFrame(kare);
  }
  heroTurRafId = requestAnimationFrame(kare);
}

// İçerik bölümleri okunurken ada arka planda kalır ve kamera ilgili bölgeye döner
// (oran: kamera yolundaki konum; 0 Liman, ~0.38 Kamp, ~0.7 Volkan, 1 Kale).
const BOLUM_ORANLARI = { takvim: 0, basvuru: 0.12, sss: 0.38, oyunlar: 0.7, destekciler: 1 };
let gorunumGuncelle = () => {};

function heroGorunurlukGozlemcisiniKur() {
  if (!hero) return;
  const bolumler = Object.keys(BOLUM_ORANLARI)
    .map((id) => document.getElementById(id))
    .filter(Boolean);
  let bekleyen = false;

  gorunumGuncelle = function () {
    bekleyen = false;
    const orta = window.innerHeight / 2;
    heroGorunurMu = hero.getBoundingClientRect().bottom > orta;
    if (!aktifSahne || aktifMod === 'oyun' || dumenAcik || kok.classList.contains('statik')) return;
    if (heroGorunurMu) {
      aktifSahne.devamEt();
      heroKameraTurunuBaslat();
      return;
    }
    heroKameraTurunuDurdur();
    const etkin = bolumler.find((b) => {
      const kutu = b.getBoundingClientRect();
      return kutu.top <= orta && kutu.bottom > orta;
    });
    if (etkin) {
      aktifSahne.devamEt();
      if (typeof aktifSahne.ilerle === 'function') aktifSahne.ilerle(BOLUM_ORANLARI[etkin.id]);
    } else {
      aktifSahne.duraklat();
    }
  };

  window.addEventListener('scroll', () => {
    if (bekleyen) return;
    bekleyen = true;
    requestAnimationFrame(gorunumGuncelle);
  }, { passive: true });
  window.addEventListener('resize', () => gorunumGuncelle());
  gorunumGuncelle();
}

// --- Tema ve Menü ---

function temaVeMenuyuKur() {
  if (kok.getAttribute('data-tema') === 'gunduz') {
    temaBtn.setAttribute('aria-pressed', 'true');
    temaBtn.setAttribute('aria-label', 'Gece temasına geç');
  }
  temaBtn.addEventListener('click', () => {
    const gunduzMu = kok.getAttribute('data-tema') === 'gunduz';
    // Tercih sitenin diğer sayfalarıyla ortaktır (TemaSecici.tsx aynı anahtarı kullanır).
    try { localStorage.setItem('panel-tema', gunduzMu ? 'koyu' : 'acik'); } catch { /* depolama kapalı */ }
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

}

// --- v3 İçerik, Odak Tuzağı ve Oyun Arayüzü ---

const YEDEK_ICERIK = {
  bolgeler: {
    basvuru: {
      ad: 'Liman',
      karakter: 'Liman Defterdarı',
      diyalog: [etkinlik === undefined ? 'Bu yıl 16 programcı, 8 tasarımcı alıyoruz. Başvurular 10–28 Şubat arasında alınır.' : 'Başvuru koşullarını ve takvimi etkinlik sayfasında inceleyebilirsin.'],
      panel: {
        baslik: '01 · Liman: Başvuru',
        bolumler: [{ baslik: 'Özet', metin: etkinlik === undefined ? '16 programcı ve 8 tasarımcı kontenjanı; başvurular 10–28 Şubat 2027.' : (etkinlik?.kontenjan || 'Kontenjanlar henüz duyurulmadı.') }],
        eylem: { metin: 'Başvuru formunu aç', hedef: '#kapanis' },
      },
    },
    kamp: {
      ad: 'Kamp',
      karakter: 'Kamp Mentorları',
      diyalog: ['Üç hafta, altı atölye. Devam şartı %80.'],
      panel: {
        baslik: '02 · Kamp Ateşi: Eğitim Kampı',
        bolumler: [{ baslik: 'Özet', metin: etkinlik === undefined ? '8–26 Mart 2027, altı uygulamalı atölye ve %80 devam şartı.' : (etkinlik?.kamp || 'Kamp takvimi henüz duyurulmadı.') }],
      },
    },
    jam: {
      ad: 'Volkan',
      karakter: 'Volkan Gözcüsü',
      diyalog: [etkinlik === undefined ? 'Sekiz takım, 48 saat. Tema 2 Nisan 18:00’de açıklanır.' : 'Tema açılışta açıklanır.'],
      panel: {
        baslik: '03 · Volkan: Game Jam',
        bolumler: [{ baslik: 'Özet', metin: etkinlik === undefined ? '2–4 Nisan 2027, 48 saatlik HTML5 oyun maratonu.' : (etkinlik?.tema || 'Jam takvimi henüz duyurulmadı.') }],
      },
    },
    odul: {
      ad: 'Kale',
      karakter: 'Kale Kâhyası',
      diyalog: [etkinlik === undefined ? 'Jüri dört ölçüte bakar. Tören 9 Nisan’da kalede yapılır.' : 'Jüri dört ölçüte bakar.'],
      panel: {
        baslik: '04 · Kale: Sonuçlar ve Ödül',
        bolumler: [{ baslik: 'Özet', metin: etkinlik === undefined ? '9 Nisan 2027 ödül töreni, arşiv oyunları ve sertifika doğrulama.' : 'Sonuçlar, arşiv oyunları ve sertifika doğrulama.' }],
      },
    },
  },
  siseler: {},
  telsiz: {
    baslangic: [
      'Ada yarım kaldı; birlikte yeniden derleyelim mi?',
      'Pusula seni dört iskeleye götürür. Yaklaşınca Karaya çık düğmesini kullan.',
    ],
    ipucu: ['Fener Bekçisi: Görev günlüğünden başka bir iskeleyi hedef seçebilirsin.'],
    final: ['Ada yeniden derlendi; şimdi sıra senin oyununda.'],
  },
};

async function icerigiYukle() {
  try {
    const yanit = await fetch(new URL('./icerik.json', import.meta.url));
    if (!yanit.ok) throw new Error(`HTTP ${yanit.status}`);
    icerik = await yanit.json();
  } catch (hata) {
    console.warn('icerik.json yüklenemedi, yedek içerik kullanılıyor:', hata);
    icerik = YEDEK_ICERIK;
  }
  return icerik;
}

function odakTuzagiEkle(kapsayici) {
  if (!kapsayici) return;
  kapsayici.addEventListener('keydown', (e) => {
    if (e.key !== 'Tab' || kapsayici.hidden) return;
    const liste = Array.from(
      kapsayici.querySelectorAll('button:not([disabled]):not([hidden]), [href]:not([hidden]), [tabindex]:not([tabindex="-1"])')
    ).filter((el) => el.offsetParent !== null);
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
}

function oyunGorevGuncelle() {
  const derlenenSayisi = derlenenBolgeler.size;
  if (oyunGorevOzet) {
    oyunGorevOzet.textContent = `${derlenenSayisi}/${BOLGE_IDLERI.length}`;
  }
  if (oyunSiseSayac) {
    oyunSiseSayac.textContent = `Şişe ${Math.min(toplamSise, toplananSiseler.size)}/${toplamSise}`;
  }
  if (oyunBugSayac) {
    oyunBugSayac.textContent = `Bug ${Math.min(toplamBug, bulunanBuglar.size)}/${toplamBug}`;
  }

  const tikSvg =
    '<svg width="11" height="11" viewBox="0 0 16 16" fill="none" aria-hidden="true"><path d="M3 8.5 6.5 12 13 4.5" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"/></svg>';

  oyunBolgeDugmeleri.forEach((btn) => {
    const id = btn.getAttribute('data-oyun-bolge');
    const derlendi = derlenenBolgeler.has(id);
    const hedefMi = id === seciliHedefId;
    btn.classList.toggle('derlendi', derlendi);
    btn.classList.toggle('hedef', hedefMi);
    if (hedefMi) {
      btn.setAttribute('aria-current', 'true');
    } else {
      btn.removeAttribute('aria-current');
    }
    const durumEl = btn.querySelector('.oyun-bolge-durum');
    if (durumEl) {
      durumEl.innerHTML = derlendi ? tikSvg : '';
    }
    const kisaAd = BOLGE_KISA_ADLARI[id] || id;
    btn.setAttribute(
      'aria-label',
      `${kisaAd}${derlendi ? ', derlendi' : ', henüz derlenmedi'}${hedefMi ? ', seçili hedef' : ''}`
    );
  });
}

function hedefiAyarla(id) {
  if (!BOLGE_IDLERI.includes(id)) return;
  seciliHedefId = id;
  sonHedefMesafe = null;
  if (pusulaHedefEl) {
    pusulaHedefEl.textContent = BOLGE_KISA_ADLARI[id] || id;
  }
  oyunGorevGuncelle();
  if (aktifSahne && typeof aktifSahne.hedefSec === 'function') {
    aktifSahne.hedefSec(id);
  }
}

function siradakiHedefiSec() {
  const kalan = BOLGE_IDLERI.find((id) => !derlenenBolgeler.has(id));
  if (kalan) {
    hedefiAyarla(kalan);
  }
}

function pusulayiGuncelle(veri) {
  if (!veri || aktifMod !== 'oyun') return;
  const { hedef, aci = 0, mesafe = 0 } = veri;
  if (hedef && pusulaHedefEl) {
    pusulaHedefEl.textContent = BOLGE_KISA_ADLARI[hedef] || hedef;
  }
  if (pusulaMesafeEl) {
    pusulaMesafeEl.textContent = `${Math.max(0, Math.round(mesafe))} m`;
  }

  // İlerleme algılama: hedefe 3+ birim yaklaşıldıysa 45 sn ipucu sayacını sıfırla
  if (sonHedefMesafe === null) {
    sonHedefMesafe = mesafe;
  } else if (mesafe <= sonHedefMesafe - 3) {
    sonHedefMesafe = mesafe;
    ipucuZamanlayiciSifirla();
  }

  const sinir = Math.PI / 2;
  const solDisi = aci < -sinir;
  const sagDisi = aci > sinir;
  if (pusulaSolOk) pusulaSolOk.hidden = !solDisi;
  if (pusulaSagOk) pusulaSagOk.hidden = !sagDisi;

  if (pusulaIsaretEl) {
    const kirpilmis = Math.max(-sinir, Math.min(sinir, aci));
    const yuzde = 50 + (kirpilmis / sinir) * 44;
    pusulaIsaretEl.style.left = `${yuzde.toFixed(1)}%`;
  }
}

function telsizGoster(mesajlar, kimlik) {
  const sayfalar = (Array.isArray(mesajlar) ? mesajlar : [mesajlar]).filter(Boolean);
  if (!sayfalar.length || telsizGelenler.has(kimlik) || telsizKuyruk.length >= 2) return;
  telsizGelenler.add(kimlik);
  if (kimlik === 'bug-yakin') {
    if (telsizAktif) telsizKuyruk.unshift(telsizAktif);
    telsizAktif = { sayfalar, kimlik };
  } else {
    telsizKuyruk.push({ sayfalar, kimlik });
  }
  telsizGuncelle();
}

function denizArayuzuGuncelle() {
  if (haritaTuvali) {
    haritaTuvali.hidden = aktifMod !== 'oyun' || karaDurum !== 'denizde' || modalAcikMi();
  }
  telsizGuncelle();
}

function telsizGuncelle() {
  if (!telsizKutu || !telsizMetin) return;
  const gecerli = ({ kimlik }) =>
    (!kimlik.startsWith('ipucu-') || derlenenBolgeler.size < BOLGE_IDLERI.length) &&
    (kimlik !== 'bug-yakin' || bulunanBuglar.size < toplamBug);
  if (telsizAktif && !gecerli(telsizAktif)) telsizAktif = null;
  while (!telsizAktif && telsizKuyruk.length) {
    const siradaki = telsizKuyruk.shift();
    if (gecerli(siradaki)) telsizAktif = siradaki;
  }
  const goster = Boolean(telsizAktif && aktifMod === 'oyun' && karaDurum === 'denizde' &&
    !modalAcikMi() && siseKart?.hidden !== false);
  telsizKutu.hidden = !goster;
  if (!goster) return;
  const metin = telsizAktif.sayfalar[0];
  if (telsizMetin.textContent !== metin) telsizMetin.textContent = metin;
  if (telsizEylem) telsizEylem.hidden = telsizAktif.sayfalar.length <= 1;
}

function telsizKapat() {
  telsizAktif = null;
  telsizGuncelle();
}

function ipucuZamanlayiciDurdur() {
  if (ipucuZamanlayici) {
    clearTimeout(ipucuZamanlayici);
    ipucuZamanlayici = 0;
  }
}

function ipucuZamanlayiciSifirla() {
  ipucuZamanlayiciDurdur();
  const ipuclari = (icerik || YEDEK_ICERIK).telsiz?.ipucu || [];
  if (aktifMod !== 'oyun' || derlenenBolgeler.size >= BOLGE_IDLERI.length || ipucuIndeks >= ipuclari.length) return;
  ipucuZamanlayici = setTimeout(() => {
    ipucuZamanlayici = 0;
    if (!telsizAktif && !telsizKuyruk.length && karaDurum === 'denizde' && !modalAcikMi()) {
      telsizGoster(ipuclari[ipucuIndeks], `ipucu-${ipucuIndeks}`);
      ipucuIndeks += 1;
    }
    ipucuZamanlayiciSifirla();
  }, 45000);
}

function iskeleIsteminiGuncelle(id) {
  yakinIskeleId = id || null;
  if (!karayaCikBtn) return;
  const ad = BOLGE_KISA_ADLARI[yakinIskeleId] || yakinIskeleId;
  if (karayaCikBolge && ad) karayaCikBolge.textContent = ad;
  const etiket = `${ad ? `${ad} iskelesinde karaya çık` : 'Karaya çık'}${dokunmatikCihazMi() ? '' : ' (E)'}`;
  karayaCikBtn.setAttribute('aria-label', etiket);
  karayaCikBtn.title = etiket;
  karayaCikBtn.hidden = !ad || aktifMod !== 'oyun' || karaDurum !== 'denizde' || modalAcikMi();
}

function karayaCikIstek(id) {
  if (!id || aktifMod !== 'oyun' || karaDurum !== 'denizde' || !aktifSahne) return;
  if (typeof aktifSahne.karayaCik !== 'function') return;
  gemiGirdisiniSifirla();
  if (karayaCikBtn) karayaCikBtn.hidden = true;
  sesEfekt('tik');
  aktifSahne.karayaCik(id);
}

function diyaloguCiz() {
  if (!aktifKaraBolgeId || !diyalogKutu) return;
  const kaynak = icerik || YEDEK_ICERIK;
  const bolge = kaynak.bolgeler?.[aktifKaraBolgeId];
  if (!bolge) return;

  const balonlar = Array.isArray(bolge.diyalog) && bolge.diyalog.length > 0 ? bolge.diyalog : [''];
  const indeks = Math.max(0, Math.min(balonlar.length - 1, aktifDiyalogIndeks));
  aktifDiyalogIndeks = indeks;

  if (diyalogKarakter) diyalogKarakter.textContent = bolge.karakter || '';
  if (diyalogBolge) diyalogBolge.textContent = bolge.ad || BOLGE_KISA_ADLARI[aktifKaraBolgeId] || '';
  if (diyalogSayac) diyalogSayac.textContent = `${indeks + 1}/${balonlar.length}`;
  if (diyalogMetin) diyalogMetin.textContent = balonlar[indeks];

  if (diyalogDevamBtn) {
    const sonBalon = indeks >= balonlar.length - 1;
    const odakDevamda = document.activeElement === diyalogDevamBtn;
    diyalogDevamBtn.hidden = sonBalon;
    diyalogDevamBtn.disabled = sonBalon;
    if (sonBalon && odakDevamda) diyalogBilgiBtn?.focus();
  }
}

function bilgiPaneliniAc(bolgeId) {
  const kaynak = icerik || YEDEK_ICERIK;
  const bolge = kaynak.bolgeler?.[bolgeId];
  if (!bolge || !bolge.panel || !bilgiPanel) return;

  if (diyalogKutu) diyalogKutu.hidden = true;
  if (bilgiPanelBaslik) bilgiPanelBaslik.textContent = bolge.panel.baslik || bolge.ad || '';

  if (bilgiPanelIcerik) {
    bilgiPanelIcerik.innerHTML = '';
    const bolumler = Array.isArray(bolge.panel.bolumler) ? bolge.panel.bolumler : [];
    bolumler.forEach((b) => {
      const kapsul = document.createElement('section');
      kapsul.className = 'bilgi-bolum';

      if (b.baslik) {
        const h3 = document.createElement('h3');
        h3.textContent = b.baslik;
        kapsul.appendChild(h3);
      }
      if (b.metin) {
        const p = document.createElement('p');
        p.textContent = b.metin;
        kapsul.appendChild(p);
      }
      if (Array.isArray(b.liste) && b.liste.length > 0) {
        const ul = document.createElement('ul');
        b.liste.forEach((satir) => {
          const li = document.createElement('li');
          li.textContent = satir;
          ul.appendChild(li);
        });
        kapsul.appendChild(ul);
      }
      bilgiPanelIcerik.appendChild(kapsul);
    });
  }

  if (bilgiPanelEylemBtn) {
    const eylem = bolge.panel.eylem;
    if (eylem && eylem.metin && eylem.hedef) {
      bilgiPanelEylemBtn.textContent = eylem.metin;
      bilgiPanelEylemBtn.href = eylem.hedef;
      bilgiPanelEylemBtn.hidden = false;
    } else {
      bilgiPanelEylemBtn.hidden = true;
    }
  }

  bilgiPanel.hidden = false;
  bilgiPanelKapatBtn?.focus();
}

function karaPanelleriniKapat() {
  if (diyalogKutu) diyalogKutu.hidden = true;
  if (bilgiPanel) bilgiPanel.hidden = true;
  kok.classList.remove('kara-acik');
}

function denizeDonIstek() {
  karaPanelleriniKapat();
  aktifKaraBolgeId = null;
  if (aktifSahne && typeof aktifSahne.denizeDon === 'function' && karaDurum !== 'denizde') {
    sesEfekt('tik');
    aktifSahne.denizeDon();
  } else {
    karaDurum = 'denizde';
    oyunJoystickGuncelle();
  }
}

function siseKartiKapat() {
  if (siseKapatZamanlayici) {
    clearTimeout(siseKapatZamanlayici);
    siseKapatZamanlayici = 0;
  }
  if (siseKart) siseKart.hidden = true;
}

function siseKartiGoster(id) {
  if (!siseKart) return;
  const kaynak = icerik || YEDEK_ICERIK;
  const veri = kaynak.siseler?.[id];
  const soru = veri?.soru || 'Denizden gelen not';
  const cevap = veri?.cevap || 'Etkinlik detayları için dört iskeleyi keşfedebilirsin.';

  if (siseEtiket) {
    siseEtiket.textContent = `Şişe ${Math.min(toplamSise, toplananSiseler.size)}/${toplamSise}`;
  }
  if (siseSoru) siseSoru.textContent = soru;
  if (siseCevap) siseCevap.textContent = cevap;
  siseKart.hidden = false;

  if (siseKapatZamanlayici) clearTimeout(siseKapatZamanlayici);
  siseKapatZamanlayici = setTimeout(() => {
    siseKapatZamanlayici = 0;
    siseKartiKapat();
  }, 6000);
}

function finalKartAc() {
  if (!finalKart) return;
  finalKartBekliyor = false;
  finalKartGosterildi = true;
  gemiGirdisiniSifirla();
  finalKart.hidden = false;
  finalBasvurBtn?.focus();
}

function finalKartKapat() {
  if (!finalKart) return;
  finalKart.hidden = true;
  sesEfekt('tik');
}

function oyunJoystickGuncelle() {
  if (!sanalJoystick) return;
  const goster =
    dokunmatikCihazMi() &&
    ((aktifMod === 'oyun' && karaDurum === 'denizde' && !modalAcikMi()) || (aktifMod === 'sade' && dumenAcik));
  sanalJoystick.hidden = !goster;
  kok.classList.toggle('joystick-gorunur', goster);
}

function oyunGorevDurumuAyarla(acik) {
  if (!oyunGorevAcBtn || !oyunGorevGovde) return;
  oyunGorevAcBtn.setAttribute('aria-expanded', String(acik));
  oyunGorevGovde.hidden = !acik;
  oyunGorev?.classList.toggle('kapali', !acik);
}

function modGecisDugmesiniGuncelle() {
  if (!modGecisBtn) return;
  if (!oyunDestekli || aktifMod !== 'oyun') {
    modGecisBtn.hidden = true;
    return;
  }
  modGecisBtn.hidden = false;
  modGecisBtn.innerHTML = '<span class="mod-gecis-uzun">Bilgilere dön</span><span class="mod-gecis-kisa" aria-hidden="true">Bilgiler</span>';
  modGecisBtn.setAttribute('aria-label', 'Etkinlik bilgilerine dön');
}

async function moduUygula(yeniMod, kaydet = false) {
  const hedefMod = yeniMod === 'oyun' && oyunDestekli ? 'oyun' : 'sade';
  if (kaydet) {
    lsMetinYaz(LS_MOD, hedefMod);
  }

  if (hedefMod === 'oyun') {
    kayitliScrollY = window.scrollY;
    heroKameraTurunuDurdur();

    if (!aktifSahne) {
      const kuruldu = await sahneModulunuKur('oyun');
      if (!kuruldu) {
        aktifMod = 'sade';
        modGecisDugmesiniGuncelle();
        return;
      }
      aktifSahne.atla();
    } else {
      aktifSahne.devamEt();
    }

    if (dumenAcik) {
      dumenKapat(false);
    }

    aktifMod = 'oyun';
    karaDurum = 'denizde';
    aktifKaraBolgeId = null;
    yakinIskeleId = null;

    kok.classList.remove('statik');
    kok.classList.add('sahne-aktif', 'mod-oyun');
    if (oyunKatmani) oyunKatmani.hidden = false;
    if (oyunHareketUyari) oyunHareketUyari.hidden = !hareketAzaltAcik;

    if (typeof aktifSahne.modDegistir === 'function') {
      aktifSahne.modDegistir('oyun');
    }
    hedefiAyarla(seciliHedefId);
    if (gorevKullaniciTercihi === null) {
      oyunGorevDurumuAyarla(window.innerWidth >= 768);
    }
    oyunGorevGuncelle();
    oyunJoystickGuncelle();
    modGecisDugmesiniGuncelle();
    gemiDongusunuBaslat();
    sesOrtamGuncelle();

    if (!telsizBaslangicGosterildi) {
      telsizBaslangicGosterildi = true;
      const kaynak = icerik || YEDEK_ICERIK;
      if (kaynak.telsiz?.baslangic) {
        telsizGoster(kaynak.telsiz.baslangic, 'baslangic');
      }
    }
    denizArayuzuGuncelle();
    ipucuZamanlayiciSifirla();
  } else {
    aktifMod = 'sade';
    ipucuZamanlayiciDurdur();
    siseKartiKapat();
    denizArayuzuGuncelle();
    karaPanelleriniKapat();
    if (finalKart) finalKart.hidden = true;
    if (karayaCikBtn) karayaCikBtn.hidden = true;
    if (oyunYarisHud) oyunYarisHud.hidden = true;
    gemiGirdisiniSifirla();

    if (dumenRafId && !dumenAcik) {
      cancelAnimationFrame(dumenRafId);
      dumenRafId = 0;
    }

    kok.classList.remove('mod-oyun', 'kara-acik', 'joystick-gorunur');
    if (oyunKatmani) oyunKatmani.hidden = true;
    if (sanalJoystick) sanalJoystick.hidden = true;

    if (aktifSahne && typeof aktifSahne.modDegistir === 'function') {
      aktifSahne.modDegistir('sade');
    }

    if (hero) hero.classList.add('hero-gorunur', 'hero-aninda');
    const telefonMu = window.innerWidth < 768;
    if (hareketAzaltAcik || telefonMu) {
      statikSurumeGec();
      if (aktifSahne) aktifSahne.duraklat();
    } else if (aktifSahne) {
      gorunumGuncelle();
    }

    modGecisDugmesiniGuncelle();
    sesOrtamGuncelle();
    if (kayitliScrollY > 0) {
      window.scrollTo(0, kayitliScrollY);
    }
  }
}

function oyunArayuzunuKur() {
  odakTuzagiEkle(diyalogKutu);
  odakTuzagiEkle(bilgiPanel);
  odakTuzagiEkle(finalKart);
  const tusYazilariniGuncelle = () => {
    const dokunmatik = dokunmatikCihazMi();
    for (const oge of document.querySelectorAll('[data-klavye-ipucu]')) oge.hidden = dokunmatik;
    iskeleIsteminiGuncelle(yakinIskeleId);
  };
  tusYazilariniGuncelle();
  for (const tur of ['fine', 'coarse']) {
    window.matchMedia(`(pointer: ${tur})`).addEventListener('change', tusYazilariniGuncelle);
  }
  const panelGozlemcisi = new MutationObserver(denizArayuzuGuncelle);
  for (const panel of [siseKart, diyalogKutu, bilgiPanel, finalKart, rozetDialog]) {
    if (panel) panelGozlemcisi.observe(panel, { attributes: true, attributeFilter: ['hidden', 'open'] });
  }

  adayiKesfetBtn?.addEventListener('click', async () => {
    sesEfekt('tik');
    if (!oyunDestekli) {
      document.getElementById('takvim')?.scrollIntoView({ behavior: hareketAzaltAcik ? 'auto' : 'smooth' });
      return;
    }
    await moduUygula('oyun', false);
  });

  modGecisBtn?.addEventListener('click', async () => {
    sesEfekt('tik');
    const sonraki = aktifMod === 'oyun' ? 'sade' : 'oyun';
    await moduUygula(sonraki, false);
  });

  oyunGorevDurumuAyarla(window.innerWidth >= 768);

  oyunGorevAcBtn?.addEventListener('click', () => {
    const acik = oyunGorevAcBtn.getAttribute('aria-expanded') === 'true';
    gorevKullaniciTercihi = !acik;
    oyunGorevDurumuAyarla(!acik);
    sesEfekt('tik');
  });

  oyunBolgeDugmeleri.forEach((btn) => {
    btn.addEventListener('click', () => {
      const id = btn.getAttribute('data-oyun-bolge');
      if (!id) return;
      hedefiAyarla(id);
      ipucuZamanlayiciSifirla();
      if (window.innerWidth < 768) {
        gorevKullaniciTercihi = false;
        oyunGorevDurumuAyarla(false);
      }
      sesEfekt('tik');
    });
  });

  telsizDevamBtn?.addEventListener('click', () => {
    if (!telsizAktif || telsizAktif.sayfalar.length <= 1) return;
    telsizAktif.sayfalar.shift();
    telsizGuncelle();
    if (telsizEylem?.hidden) telsizKapatBtn?.focus();
    sesEfekt('tik');
  });

  telsizKapatBtn?.addEventListener('click', () => {
    telsizKapat();
    sesEfekt('tik');
  });

  karayaCikBtn?.addEventListener('click', () => {
    if (yakinIskeleId) karayaCikIstek(yakinIskeleId);
  });

  diyalogDevamBtn?.addEventListener('click', () => {
    aktifDiyalogIndeks += 1;
    diyaloguCiz();
    sesEfekt('tik');
  });

  diyalogBilgiBtn?.addEventListener('click', () => {
    if (aktifKaraBolgeId) {
      sesEfekt('tik');
      bilgiPaneliniAc(aktifKaraBolgeId);
    }
  });

  diyalogDonBtn?.addEventListener('click', denizeDonIstek);
  bilgiPanelKapatBtn?.addEventListener('click', denizeDonIstek);
  bilgiPanelDonBtn?.addEventListener('click', denizeDonIstek);

  bilgiPanelEylemBtn?.addEventListener('click', () => {
    if (aktifKaraBolgeId === 'basvuru') rozetKazan('erken-kus');
  });

  siseKapatBtn?.addEventListener('click', () => {
    siseKartiKapat();
    sesEfekt('tik');
  });

  finalKalBtn?.addEventListener('click', finalKartKapat);
}

// --- Sahne Olay Bağlantıları ---

function sahneOlaylariniBagla(sahne) {
  if (typeof sahne.olayDinle !== 'function') return;

  sahne.olayDinle('bolge-ustunde', () => {
    bolgeEtiketiniGuncelle(null);
  });

  sahne.olayDinle('bolge-tikla', () => {
    // Arka plan hero sahnesinde etkileşim kapalı; oyun "Adayı keşfet" ile açılır.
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
    telsizGuncelle();
    if (rozetDialog && rozetDialog.open) {
      rozetPaneliniCiz();
    }
    sesEfekt('bug');
  });

  sahne.olayDinle('bug-yakin', () => {
    const metin = dokunmatikCihazMi()
      ? 'Bir böcek gördüğünde yakalamak için üzerine dokun.'
      : 'Bir böcek gördüğünde yakalamak için üzerine tıkla.';
    telsizGoster(metin, 'bug-yakin');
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

  // v3 olayları
  sahne.olayDinle('pusula', pusulayiGuncelle);
  sahne.olayDinle('harita', (veri) => {
    const hedef = derlenenBolgeler.size < BOLGE_IDLERI.length ? veri.hedef : null;
    haritaCiz?.(veri, hedef, BOLGE_KISA_ADLARI[hedef], derlenenBolgeler);
  });

  sahne.olayDinle('iskele-yakin', (veri) => {
    iskeleIsteminiGuncelle(veri ? veri.id : null);
  });

  sahne.olayDinle('kara', (veri) => {
    if (!veri) return;
    karaDurum = veri.durum || 'denizde';
    denizArayuzuGuncelle();

    if (karaDurum === 'iniyor') {
      gemiGirdisiniSifirla();
      iskeleIsteminiGuncelle(null);
      kok.classList.add('kara-acik');
      oyunJoystickGuncelle();
    } else if (karaDurum === 'indi') {
      aktifKaraBolgeId = veri.id;
      aktifDiyalogIndeks = 0;
      kok.classList.add('kara-acik');
      oyunJoystickGuncelle();
      ipucuZamanlayiciSifirla();

      if (veri.id && !derlenenBolgeler.has(veri.id)) {
        derlenenBolgeler.add(veri.id);
        lsDiziYaz(LS_DERLENEN, derlenenBolgeler);
        bolgeGoruldu(veri.id);
        oyunGorevGuncelle();
        siradakiHedefiSec();
        if (typeof sahne.bolgeDerle === 'function') {
          sahne.bolgeDerle(veri.id);
        }
      }

      if (diyalogKutu) {
        diyaloguCiz();
        diyalogKutu.hidden = false;
        (diyalogDevamBtn && !diyalogDevamBtn.hidden ? diyalogDevamBtn : diyalogBilgiBtn)?.focus();
      }
    } else if (karaDurum === 'donuyor') {
      karaPanelleriniKapat();
    } else if (karaDurum === 'denizde') {
      karaPanelleriniKapat();
      aktifKaraBolgeId = null;
      oyunJoystickGuncelle();
      sesOrtamGuncelle();
      if (finalKartBekliyor) {
        finalKartAc();
      }
    }
  });

  sahne.olayDinle('sise', (veri) => {
    if (!veri || !veri.id) return;
    if (typeof veri.toplam === 'number' && veri.toplam > 0) {
      toplamSise = veri.toplam;
    }
    toplananSiseler.add(veri.id);
    lsDiziYaz(LS_SISELER, toplananSiseler);
    oyunGorevGuncelle();
    siseKartiGoster(veri.id);
    ipucuZamanlayiciSifirla();
    sesEfekt('kapi');
  });

  sahne.olayDinle('derlendi', (veri) => {
    if (!veri || !veri.id) return;
    if (!derlenenBolgeler.has(veri.id)) {
      derlenenBolgeler.add(veri.id);
      lsDiziYaz(LS_DERLENEN, derlenenBolgeler);
      bolgeGoruldu(veri.id);
      oyunGorevGuncelle();
      siradakiHedefiSec();
    }
    sesEfekt('rozet');
  });

  sahne.olayDinle('ada-derlendi', () => {
    const kaynak = icerik || YEDEK_ICERIK;
    if (kaynak.telsiz?.final) {
      telsizGoster(kaynak.telsiz.final, 'final');
    }
    ipucuZamanlayiciDurdur();
    sesEfekt('fisek');
    if (!finalKartGosterildi) {
      if (karaDurum === 'denizde' && !modalAcikMi()) {
        finalKartAc();
      } else {
        finalKartBekliyor = true;
      }
    }
  });
}

// --- Açılış ---

function acilisiCalistir(sahne, tamamlandiginda) {
  // Kod yazma açılışı kapalı: başlık ve düğmeler 3B sahneyi ya da animasyonu beklemeden
  // hemen görünür (yavaş bağlantıda/soğuk sunucuda sayfa yarım görünüyordu, 2026-12-14).
  if (true || oturumGorulduMu()) {
    sahne.atla();
    hero.classList.add('hero-gorunur', 'hero-aninda');
    if (typeof tamamlandiginda === 'function') tamamlandiginda();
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

    if (typeof tamamlandiginda === 'function') {
      tamamlandiginda();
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
        const adim = 4;
        birikmis += satir.slice(i, i + adim);
        i += adim;
        kodMetni.textContent = birikmis;
        await beklet(10);
      }
      if (s < KOD_SATIRLARI.length - 1) {
        birikmis += '\n';
        kodMetni.textContent = birikmis;
        await beklet(35);
      }
    }

    if (atlandi) return;
    derlemeDurumu.hidden = false;
    requestAnimationFrame(() => {
      derlemeDolgu.style.width = '100%';
    });
    await beklet(260);

    if (atlandi) return;
    sahne.atla();
    kodBlogu.classList.add('gizli');
    kodImlec.hidden = true;
    derlemeDurumu.hidden = true;
    acilisiBitir(false);
  })();
}

// --- Sahne Başlatma ---

async function sahneModulunuKur(baslangicModu) {
  if (aktifSahne) return true;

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
      mod: baslangicModu,
      derlenenler: Array.from(derlenenBolgeler),
      toplananSiseler: Array.from(toplananSiseler),
    });
  } catch (hata) {
    console.warn('Sahne başlatılamadı, statik sürüme geçiliyor:', hata);
    oyunDestekli = false;
    statikSurumeGec();
    modGecisDugmesiniGuncelle();
    return false;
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

  return true;
}

async function sahneyiBaslat() {
  hareketAzaltAcik = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  const telefonMu = window.innerWidth < 768;
  const params = new URLSearchParams(window.location.search);
  taklitIstendi = params.has('taklit');
  oyunDestekli = taklitIstendi || webgl2VarMi();

  // Asıl bilgi (başlık, Başvur, Adayı keşfet) sahne yüklemesini beklemez.
  if (hero) hero.classList.add('hero-gorunur');

  await icerigiYukle();
  heroGorunurlukGozlemcisiniKur();

  const urlModHam = params.get('mod');
  if (urlModHam === 'oyun' && oyunDestekli) {
    await moduUygula('oyun', false);
    return;
  }

  // Telefon (<768 px), hareket azaltma veya WebGL yoksa 3B sahne açılışta başlatılmaz;
  // "Adayı keşfet" düğmesine basılınca yüklenir.
  if (!oyunDestekli || hareketAzaltAcik || telefonMu) {
    statikSurumeGec();
    modGecisDugmesiniGuncelle();
    return;
  }

  const kuruldu = await sahneModulunuKur('sade');
  if (!kuruldu) return;

  acilisiCalistir(aktifSahne, () => {
    modGecisDugmesiniGuncelle();
    gorunumGuncelle();
  });
}

// Başlatma sırası
geriSayimiVeGorevleriGuncelle();
setInterval(geriSayimiVeGorevleriGuncelle, 60000);
hudGuncelle();
oyunGorevGuncelle();
temaVeMenuyuKur();
rozetDialogunuKur();
konamiyiKur();
dumeniVeJoystickiKur();
oyunArayuzunuKur();
sesiBaslat();
sahneyiBaslat();
