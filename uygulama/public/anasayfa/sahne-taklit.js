// Taklit sahne (v3): sozlesme.md + sozlesme-v2.md + oyun-v3.md API'sinin WebGL'siz, 2D kanvas hâli.
// ?taklit parametresiyle sade ve oyun modları uçtan uca test edilebilir.

const BOLGELER = [
  { id: 'basvuru', ad: 'Liman', oran: 0, dx: -150, dy: -8, oyunDx: -125, oyunDy: 55 },
  { id: 'kamp', ad: 'Kamp', oran: 0.33, dx: -52, dy: -34, oyunDx: -95, oyunDy: -88 },
  { id: 'jam', ad: 'Volkan', oran: 0.66, dx: 48, dy: -46, oyunDx: 98, oyunDy: -82 },
  { id: 'odul', ad: 'Kale', oran: 1, dx: 146, dy: -20, oyunDx: 126, oyunDy: 52 },
];

const BUG_KONUMLARI = [
  { id: 'bug-1', dx: -185, dy: 28, oyunDx: -90, oyunDy: 20 },
  { id: 'bug-2', dx: -108, dy: -22, oyunDx: -55, oyunDy: -45 },
  { id: 'bug-3', dx: -12, dy: -16, oyunDx: 5, oyunDy: -60 },
  { id: 'bug-4', dx: 82, dy: -28, oyunDx: 62, oyunDy: -38 },
  { id: 'bug-5', dx: 178, dy: 18, oyunDx: 88, oyunDy: 24 },
  { id: 'bug-6', dx: -40, dy: 48, oyunDx: -28, oyunDy: 58 },
  { id: 'bug-7', dx: 96, dy: 42, oyunDx: 38, oyunDy: 52 },
];

const SISE_KONUMLARI = [
  { id: 'sise-1', oyunDx: -210, oyunDy: 130 },
  { id: 'sise-2', oyunDx: -225, oyunDy: -35 },
  { id: 'sise-3', oyunDx: -75, oyunDy: -185 },
  { id: 'sise-4', oyunDx: 115, oyunDy: -180 },
  { id: 'sise-5', oyunDx: 230, oyunDy: -20 },
  { id: 'sise-6', oyunDx: 185, oyunDy: 145 },
];

const KAPI_KONUMLARI = [
  { dx: -175, dy: 82, oyunDx: -255, oyunDy: 65 },
  { dx: 15, dy: 120, oyunDx: 0, oyunDy: -215 },
  { dx: 185, dy: 74, oyunDx: 255, oyunDy: 65 },
];

const BOLGE_ID_KUMESI = new Set(BOLGELER.map((b) => b.id));

function aciNormalize(aci) {
  let a = aci;
  while (a > Math.PI) a -= Math.PI * 2;
  while (a < -Math.PI) a += Math.PI * 2;
  return a;
}

export async function sahneyiKur(canvas, ayarlar = {}) {
  const ctx = canvas.getContext('2d');
  let tema = { ...(ayarlar.tema || {}) };
  let mod = ayarlar.mod === 'oyun' ? 'oyun' : 'sade';
  let oran = 0;
  let adaKuruldu = false;
  let derleSozu = null;
  let derleBitir = null;
  let calisiyor = true;

  const dinleyiciler = new Map();
  const bulunanBuglar = new Set(Array.isArray(ayarlar.bulunanBuglar) ? ayarlar.bulunanBuglar : []);
  const derlenenler = new Set(
    Array.isArray(ayarlar.derlenenler)
      ? ayarlar.derlenenler.filter((id) => BOLGE_ID_KUMESI.has(id))
      : []
  );
  const toplananSiseler = new Set(
    Array.isArray(ayarlar.toplananSiseler) ? ayarlar.toplananSiseler : []
  );
  const yakalamaEfektleri = [];
  const fisekParcaciklari = [];

  let ustundeBolge = null;
  let dumenAcik = false;
  let yarisAktif = false;
  let yarisBaslangic = 0;
  let yarisKapiIndeks = 0;
  let yarisBitti = false;

  // v3 oyun durumu
  let hedefBolgeId = BOLGELER.find((b) => !derlenenler.has(b.id))?.id || 'basvuru';
  let yakinIskeleId = null;
  let karaDurum = 'denizde'; // 'denizde' | 'iniyor' | 'indi' | 'donuyor'
  let karaBolgeId = null;
  let karaZamanlayici = 0;
  let sonPusulaZamani = 0;
  let ayrilisKonumu = null, bugIpucuVerildi = false, haritaArazi;

  const girdi = { ileri: 0, donus: 0 };
  const gemi = { x: 0, y: 0, aci: -Math.PI / 2, hiz: 0 };
  let sonKare = performance.now();

  function hareketAzaltAcikMi() {
    return (
      typeof window !== 'undefined' &&
      window.matchMedia &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches
    );
  }

  function yay(ad, veri) {
    const kume = dinleyiciler.get(ad);
    if (!kume) return;
    kume.forEach((fn) => {
      try {
        fn(veri);
      } catch (hata) {
        console.error('Taklit sahne olay dinleyici hatası:', hata);
      }
    });
  }

  function merkez() {
    if (mod === 'oyun') {
      return {
        cx: canvas.width / 2,
        cy: canvas.height / 2,
      };
    }
    return {
      cx: canvas.width / 2,
      cy: canvas.height * 0.62,
    };
  }

  function olcekHesapla() {
    if (mod === 'oyun') {
      return Math.min(1, Math.min(canvas.width / 640, canvas.height / 540));
    }
    return Math.min(1, canvas.width / 540);
  }

  function bolgeNoktalari() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    return BOLGELER.map((b) => ({
      ...b,
      x: cx + (mod === 'oyun' ? b.oyunDx : b.dx) * olcek,
      y: cy + (mod === 'oyun' ? b.oyunDy : b.dy) * olcek,
      r: (mod === 'oyun' ? 22 : 20) * olcek,
    }));
  }

  function bugNoktalari() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    return BUG_KONUMLARI.filter((b) => !bulunanBuglar.has(b.id)).map((b) => ({
      id: b.id,
      x: cx + (mod === 'oyun' ? b.oyunDx : b.dx) * olcek,
      y: cy + (mod === 'oyun' ? b.oyunDy : b.dy) * olcek,
      r: 9,
    }));
  }

  function siseNoktalari() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    return SISE_KONUMLARI.filter((s) => !toplananSiseler.has(s.id)).map((s) => ({
      id: s.id,
      x: cx + s.oyunDx * olcek,
      y: cy + s.oyunDy * olcek,
      r: 10 * Math.max(0.75, olcek),
    }));
  }

  function kapiNoktalari() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    return KAPI_KONUMLARI.map((k, i) => ({
      indeks: i,
      x: cx + (mod === 'oyun' ? k.oyunDx : k.dx) * olcek,
      y:
        mod === 'oyun'
          ? cy + k.oyunDy * olcek
          : Math.min(canvas.height - 70, cy + k.dy * olcek),
      r: 24 * olcek,
    }));
  }

  function gemiyiOyunBaslangicinaAl() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    gemi.x = cx;
    gemi.y = Math.min(canvas.height - 54, cy + 185 * olcek);
    gemi.aci = -Math.PI / 2;
    gemi.hiz = 0;
  }

  function havaiFisekPatlat() {
    const { cx, cy } = merkez();
    const olcek = olcekHesapla();
    const kale = BOLGELER[3];
    const kaleX = cx + (mod === 'oyun' ? kale.oyunDx : kale.dx) * olcek;
    const kaleY = cy + (mod === 'oyun' ? kale.oyunDy - 35 : -90) * olcek;
    const renkler = [tema.vurgu1, tema.vurgu2, tema.murekkep];

    for (let dalga = 0; dalga < 2; dalga++) {
      const ox = kaleX + (dalga === 0 ? 0 : -45);
      const oy = kaleY + (dalga === 0 ? 0 : -25);
      for (let i = 0; i < 22; i++) {
        const aci = (Math.PI * 2 * i) / 22 + Math.random() * 0.2;
        const surat = 1.4 + Math.random() * 2.6;
        fisekParcaciklari.push({
          x: ox,
          y: oy,
          vx: Math.cos(aci) * surat,
          vy: Math.sin(aci) * surat - 0.8,
          omur: 1,
          renk: renkler[i % renkler.length],
        });
      }
    }
  }

  function boyutla() {
    canvas.width = innerWidth;
    canvas.height = innerHeight;
    if (mod === 'oyun') {
      if (gemi.x === 0 && gemi.y === 0) {
        gemiyiOyunBaslangicinaAl();
      } else {
        gemi.x = Math.max(24, Math.min(canvas.width - 24, gemi.x));
        gemi.y = Math.max(24, Math.min(canvas.height - 24, gemi.y));
      }
    } else if (!dumenAcik) {
      const { cx, cy } = merkez();
      gemi.x = cx - 220;
      gemi.y = cy + 85;
    }
  }
  boyutla();
  addEventListener('resize', boyutla);

  function fareHareketi(e) {
    if (!adaKuruldu || dumenAcik || mod === 'oyun') {
      if (ustundeBolge !== null) {
        ustundeBolge = null;
        yay('bolge-ustunde', { id: null });
      }
      return;
    }

    const kutu = canvas.getBoundingClientRect();
    const x = e.clientX - kutu.left;
    const y = e.clientY - kutu.top;

    let bulunanId = null;
    for (const b of bolgeNoktalari()) {
      if (Math.hypot(x - b.x, y - b.y) <= b.r + 6) {
        bulunanId = b.id;
        break;
      }
    }

    if (bulunanId !== ustundeBolge) {
      ustundeBolge = bulunanId;
      yay('bolge-ustunde', { id: ustundeBolge });
    }
  }

  function tiklamaIsle(e) {
    if (!adaKuruldu) return;
    if (mod === 'sade' && dumenAcik) return;
    if (mod === 'oyun' && (karaDurum === 'iniyor' || karaDurum === 'donuyor')) return;

    const kutu = canvas.getBoundingClientRect();
    const x = e.clientX - kutu.left;
    const y = e.clientY - kutu.top;

    // Bug kontrolü (hem sade hem oyun modunda aktif)
    for (const bug of bugNoktalari()) {
      if (Math.hypot(x - bug.x, y - bug.y) <= bug.r + 10) {
        bulunanBuglar.add(bug.id);
        yakalamaEfektleri.push({ x: bug.x, y: bug.y, omur: 1 });
        const kalan = BUG_KONUMLARI.length - bulunanBuglar.size;
        yay('bug-yakalandi', {
          id: bug.id,
          kalan,
          toplam: BUG_KONUMLARI.length,
        });
        if (kalan === 0) {
          havaiFisekPatlat();
          yay('tum-buglar', {});
        }
        return;
      }
    }

    // Bölge dairesi kontrolü yalnız sade modda
    if (mod === 'sade') {
      for (const b of bolgeNoktalari()) {
        if (Math.hypot(x - b.x, y - b.y) <= b.r + 6) {
          yay('bolge-tikla', { id: b.id });
          return;
        }
      }
    }
  }

  canvas.addEventListener('pointermove', fareHareketi);
  canvas.addEventListener('click', tiklamaIsle);

  function gemiFizikGuncelle(dt, simdi) {
    const oyunKontrolu = mod === 'oyun' && karaDurum === 'denizde';
    const sadeDumen = mod === 'sade' && dumenAcik;
    if (!oyunKontrolu && !sadeDumen) return;

    const hizHedef = girdi.ileri * 195;
    gemi.hiz += (hizHedef - gemi.hiz) * Math.min(1, dt * 6);
    gemi.aci += girdi.donus * 2.5 * dt;

    gemi.x += Math.cos(gemi.aci) * gemi.hiz * dt;
    gemi.y += Math.sin(gemi.aci) * gemi.hiz * dt;

    const { cy } = merkez();
    if (mod === 'oyun') {
      gemi.x = Math.max(24, Math.min(canvas.width - 24, gemi.x));
      gemi.y = Math.max(24, Math.min(canvas.height - 24, gemi.y));
    } else {
      gemi.x = Math.max(24, Math.min(canvas.width - 24, gemi.x));
      gemi.y = Math.max(cy + 14, Math.min(canvas.height - 24, gemi.y));
    }

    // Şamandıra yarışı
    const kapilar = kapiNoktalari();
    if (mod === 'sade' && !yarisBitti) {
      const hedef = kapilar[yarisKapiIndeks];
      if (hedef && Math.hypot(gemi.x - hedef.x, gemi.y - hedef.y) <= hedef.r + 12) {
        yarisKapiIndeks += 1;
        const sureMs = Math.round(simdi - yarisBaslangic);
        if (yarisKapiIndeks >= kapilar.length) {
          yarisBitti = true;
          havaiFisekPatlat();
          yay('yaris', {
            durum: 'bitti',
            kapi: kapilar.length,
            toplam: kapilar.length,
            sureMs,
          });
        } else {
          yay('yaris', {
            durum: 'kapi',
            kapi: yarisKapiIndeks,
            toplam: kapilar.length,
            sureMs,
          });
        }
      }
    } else if (mod === 'oyun') {
      // Oyun modunda ilk kapıdan geçince yarış başlar
      if (!yarisAktif) {
        const ilkKapi = kapilar[0];
        if (ilkKapi && Math.hypot(gemi.x - ilkKapi.x, gemi.y - ilkKapi.y) <= ilkKapi.r + 12) {
          yarisAktif = true;
          yarisBitti = false;
          yarisBaslangic = simdi;
          yarisKapiIndeks = 1;
          yay('yaris', {
            durum: 'basladi',
            kapi: 1,
            toplam: kapilar.length,
            sureMs: 0,
          });
        }
      } else {
        const hedef = kapilar[yarisKapiIndeks];
        if (hedef && Math.hypot(gemi.x - hedef.x, gemi.y - hedef.y) <= hedef.r + 12) {
          yarisKapiIndeks += 1;
          const sureMs = Math.round(simdi - yarisBaslangic);
          if (yarisKapiIndeks >= kapilar.length) {
            yarisAktif = false;
            yarisBitti = true;
            havaiFisekPatlat();
            yay('yaris', {
              durum: 'bitti',
              kapi: kapilar.length,
              toplam: kapilar.length,
              sureMs,
            });
          } else {
            yay('yaris', {
              durum: 'kapi',
              kapi: yarisKapiIndeks,
              toplam: kapilar.length,
              sureMs,
            });
          }
        }
      }

      // Şişe toplama (2.5 birim ≈ 22px)
      const olcek = olcekHesapla();
      const siseYaricap = Math.max(18, 24 * olcek);
      for (const sise of siseNoktalari()) {
        if (Math.hypot(gemi.x - sise.x, gemi.y - sise.y) <= siseYaricap) {
          toplananSiseler.add(sise.id);
          yakalamaEfektleri.push({ x: sise.x, y: sise.y, omur: 1 });
          const kalan = SISE_KONUMLARI.length - toplananSiseler.size;
          yay('sise', {
            id: sise.id,
            kalan,
            toplam: SISE_KONUMLARI.length,
          });
          break;
        }
      }

      // İskele yakınlık kontrolü (6 birim ≈ 42px)
      if (ayrilisKonumu && Math.hypot(gemi.x - ayrilisKonumu.x, gemi.y - ayrilisKonumu.y) >= 12 * olcek) {
        ayrilisKonumu = null;
      }
      const iskeleYaricap = Math.max(34, 44 * olcek);
      let enYakin = null;
      let enKisa = Infinity;
      for (const b of ayrilisKonumu ? [] : bolgeNoktalari()) {
        const d = Math.hypot(gemi.x - b.x, gemi.y - b.y);
        if (d <= iskeleYaricap && d < enKisa) {
          enKisa = d;
          enYakin = b.id;
        }
      }
      if (enYakin !== yakinIskeleId) {
        yakinIskeleId = enYakin;
        yay('iskele-yakin', { id: yakinIskeleId });
      }
    }
  }

  function pusulaGuncelle(simdi) {
    if (mod !== 'oyun' || !adaKuruldu) return;
    if (simdi - sonPusulaZamani < 100) return;
    sonPusulaZamani = simdi;

    const noktalar = bolgeNoktalari();
    const hedef = noktalar.find((b) => b.id === hedefBolgeId) || noktalar[0];
    if (!hedef) return;

    const dx = hedef.x - gemi.x;
    const dy = hedef.y - gemi.y;
    const hedefAci = Math.atan2(dy, dx);
    const bagilAci = aciNormalize(hedefAci - gemi.aci);
    const olcek = Math.max(0.45, olcekHesapla());
    const mesafe = Math.max(0, Math.round(Math.hypot(dx, dy) / (6 * olcek)));

    if (!bugIpucuVerildi && (karaDurum === 'denizde' || karaDurum === 'indi') &&
        bugNoktalari().some((b) => b.x > 0 && b.x < canvas.width && b.y > 0 && b.y < canvas.height)) {
      bugIpucuVerildi = true;
      yay('bug-yakin', {});
    }
    if (karaDurum === 'denizde' && !document.hidden) {
      const { cx, cy } = merkez();
      const haritaOlcegi = olcekHesapla();
      const yaricap = Math.max(cx, cy) / haritaOlcegi;
      if (haritaArazi?.yaricap !== yaricap) {
        haritaArazi = { yaricap, heightAt: (x, z) => 1 - (x / 138) ** 2 - (z / 102) ** 2 };
      }
      const konum = ({ x, y }) => ({ x: (x - cx) / haritaOlcegi, z: (y - cy) / haritaOlcegi });
      const iskeleler = noktalar.map((b) => ({ id: b.id, ...konum(b) }));
      yay('harita', { arazi: haritaArazi, iskeleler, konum: konum(gemi), yon: Math.PI / 2 - gemi.aci, hedef: hedef.id });
    }

    yay('pusula', {
      hedef: hedef.id,
      aci: bagilAci,
      mesafe,
    });
  }

  function ucgenGemiCiz() {
    ctx.save();
    ctx.translate(gemi.x, gemi.y);
    ctx.rotate(gemi.aci);
    ctx.beginPath();
    ctx.moveTo(15, 0);
    ctx.lineTo(-11, -9);
    ctx.lineTo(-7, 0);
    ctx.lineTo(-11, 9);
    ctx.closePath();
    ctx.fillStyle = tema.vurgu1;
    ctx.fill();
    ctx.lineWidth = 1.5;
    ctx.strokeStyle = tema.murekkep;
    ctx.stroke();
    ctx.restore();
  }

  function kapilariCiz() {
    const kapilar = kapiNoktalari();
    for (const k of kapilar) {
      const gecildi = (mod === 'sade' || yarisAktif) && k.indeks < yarisKapiIndeks;
      const siradaki =
        mod === 'oyun'
          ? (!yarisAktif && k.indeks === 0) || (yarisAktif && k.indeks === yarisKapiIndeks)
          : !yarisBitti && k.indeks === yarisKapiIndeks;
      ctx.beginPath();
      ctx.arc(k.x, k.y, k.r, 0, Math.PI * 2);
      ctx.lineWidth = siradaki ? 2.4 : 1.4;
      ctx.strokeStyle = gecildi ? tema.kara : siradaki ? tema.vurgu2 : tema.murekkep;
      ctx.globalAlpha = gecildi ? 0.35 : 0.85;
      ctx.stroke();
      ctx.globalAlpha = 1;

      ctx.fillStyle = siradaki ? tema.vurgu2 : tema.murekkep;
      ctx.font = '500 11px "JetBrains Mono", monospace';
      ctx.textAlign = 'center';
      ctx.fillText(`K${k.indeks + 1}`, k.x, k.y + 4);
    }
    ctx.textAlign = 'start';
  }

  function ciz(simdi) {
    if (!calisiyor) return;
    const dt = Math.min(0.05, Math.max(0.001, (simdi - sonKare) / 1000));
    sonKare = simdi;

    ctx.fillStyle = tema.zemin;
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    if (adaKuruldu) {
      const { cx, cy } = merkez();
      const olcek = olcekHesapla();
      const nabiz = 0.72 + Math.sin(simdi * 0.006) * 0.28;

      if (mod === 'oyun') {
        // Tam ekran deniz
        ctx.fillStyle = tema.su;
        ctx.fillRect(0, 0, canvas.width, canvas.height);

        // Üstten ada kütlesi
        ctx.fillStyle = tema.kara;
        ctx.beginPath();
        ctx.ellipse(cx, cy, 138 * olcek, 102 * olcek, 0, 0, Math.PI * 2);
        ctx.fill();
        ctx.lineWidth = 2;
        ctx.strokeStyle = tema.zemin;
        ctx.globalAlpha = 0.35;
        ctx.stroke();
        ctx.globalAlpha = 1;

        // 4 İskele noktası + hedef ışık sütunu halkası
        for (const b of bolgeNoktalari()) {
          const derlendi = derlenenler.has(b.id);
          const hedefMi = b.id === hedefBolgeId;
          const yakinMi = b.id === yakinIskeleId;

          if (hedefMi) {
            ctx.beginPath();
            ctx.arc(b.x, b.y, b.r + 10 + Math.sin(simdi * 0.005) * 4, 0, Math.PI * 2);
            ctx.strokeStyle = tema.vurgu2;
            ctx.globalAlpha = 0.55;
            ctx.lineWidth = 2;
            ctx.stroke();
            ctx.globalAlpha = 1;
          }

          ctx.beginPath();
          ctx.arc(b.x, b.y, b.r, 0, Math.PI * 2);
          ctx.fillStyle = derlendi ? tema.vurgu1 : tema.zemin;
          ctx.globalAlpha = derlendi ? 0.9 : 0.78;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.lineWidth = yakinMi ? 3 : hedefMi ? 2 : 1.4;
          ctx.strokeStyle = yakinMi || derlendi ? tema.vurgu2 : tema.murekkep;
          ctx.stroke();

          ctx.fillStyle = tema.murekkep;
          ctx.font = '500 11px "JetBrains Mono", monospace';
          ctx.textAlign = 'center';
          ctx.fillText(derlendi ? `${b.ad} [OK]` : b.ad, b.x, b.y - b.r - 7);
        }
        ctx.textAlign = 'start';

        // 6 Yüzen şişe
        for (const sise of siseNoktalari()) {
          ctx.beginPath();
          ctx.arc(sise.x, sise.y, sise.r * 0.55, 0, Math.PI * 2);
          ctx.fillStyle = tema.vurgu2;
          ctx.globalAlpha = 0.45 + nabiz * 0.5;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.lineWidth = 1.5;
          ctx.strokeStyle = tema.murekkep;
          ctx.stroke();
        }

        // 7 Bug noktası
        for (const bug of bugNoktalari()) {
          ctx.beginPath();
          ctx.arc(bug.x, bug.y, bug.r * 0.65, 0, Math.PI * 2);
          ctx.fillStyle = tema.vurgu1;
          ctx.globalAlpha = nabiz;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.lineWidth = 1.4;
          ctx.strokeStyle = tema.vurgu2;
          ctx.stroke();
        }

        // Şamandıra kapıları + gemi fiziği
        gemiFizikGuncelle(dt, simdi);
        pusulaGuncelle(simdi);
        kapilariCiz();
        ucgenGemiCiz();
      } else {
        // SADE MOD (v2 görünümü)
        ctx.fillStyle = tema.su;
        ctx.fillRect(0, cy, canvas.width, canvas.height - cy);

        ctx.fillStyle = tema.kara;
        ctx.beginPath();
        ctx.ellipse(cx, cy, 220 * olcek, 62 * olcek, 0, Math.PI, 0);
        ctx.fill();

        const aktifBolge = BOLGELER.reduce((a, b) =>
          Math.abs(b.oran - oran) < Math.abs(a.oran - oran) ? b : a
        );

        for (const b of bolgeNoktalari()) {
          const secili = b.id === aktifBolge.id || b.id === ustundeBolge;
          ctx.beginPath();
          ctx.arc(b.x, b.y, b.r, 0, Math.PI * 2);
          ctx.fillStyle = secili ? tema.vurgu1 : tema.zemin;
          ctx.globalAlpha = secili ? 0.85 : 0.72;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.lineWidth = secili ? 2 : 1.2;
          ctx.strokeStyle = secili ? tema.vurgu2 : tema.murekkep;
          ctx.stroke();

          ctx.fillStyle = tema.murekkep;
          ctx.font = '500 11px "JetBrains Mono", monospace';
          ctx.textAlign = 'center';
          ctx.fillText(b.ad, b.x, b.y - b.r - 6);
        }
        ctx.textAlign = 'start';

        for (const bug of bugNoktalari()) {
          ctx.beginPath();
          ctx.arc(bug.x, bug.y, bug.r * 0.65, 0, Math.PI * 2);
          ctx.fillStyle = tema.vurgu2;
          ctx.globalAlpha = nabiz;
          ctx.fill();
          ctx.globalAlpha = 1;
          ctx.lineWidth = 1.4;
          ctx.strokeStyle = tema.vurgu1;
          ctx.stroke();
        }

        if (dumenAcik) {
          gemiFizikGuncelle(dt, simdi);
          kapilariCiz();
          ucgenGemiCiz();
        }
      }

      // Yakalama halka efektleri
      for (let i = yakalamaEfektleri.length - 1; i >= 0; i--) {
        const ef = yakalamaEfektleri[i];
        ef.omur -= dt * 2.2;
        if (ef.omur <= 0) {
          yakalamaEfektleri.splice(i, 1);
          continue;
        }
        ctx.beginPath();
        ctx.arc(ef.x, ef.y, 10 + (1 - ef.omur) * 26, 0, Math.PI * 2);
        ctx.strokeStyle = tema.vurgu2;
        ctx.globalAlpha = ef.omur;
        ctx.lineWidth = 2;
        ctx.stroke();
        ctx.globalAlpha = 1;
      }

      // Havai fişek parçacıkları
      for (let i = fisekParcaciklari.length - 1; i >= 0; i--) {
        const p = fisekParcaciklari[i];
        p.x += p.vx;
        p.y += p.vy;
        p.vy += 0.04;
        p.omur -= dt * 0.7;
        if (p.omur <= 0) {
          fisekParcaciklari.splice(i, 1);
          continue;
        }
        ctx.beginPath();
        ctx.arc(p.x, p.y, 2.6, 0, Math.PI * 2);
        ctx.fillStyle = p.renk;
        ctx.globalAlpha = Math.max(0, p.omur);
        ctx.fill();
        ctx.globalAlpha = 1;
      }

      // Taklit durum etiketi
      ctx.fillStyle = tema.murekkep;
      ctx.globalAlpha = 0.65;
      ctx.font = '12px "JetBrains Mono", monospace';
      if (mod === 'oyun') {
        ctx.fillText(
          `[taklit v3] mod=oyun derlenen=${derlenenler.size}/4 sise=${toplananSiseler.size}/6 bug=${bulunanBuglar.size}/${BUG_KONUMLARI.length} kara=${karaDurum}`,
          16,
          canvas.height - 16
        );
      } else {
        const aktifBolge = BOLGELER.reduce((a, b) =>
          Math.abs(b.oran - oran) < Math.abs(a.oran - oran) ? b : a
        );
        ctx.fillText(
          `[taklit v3] mod=sade oran=${oran.toFixed(2)} bolge=${aktifBolge.id} bug=${bulunanBuglar.size}/${BUG_KONUMLARI.length}${dumenAcik ? ' dumen=ACIK' : ''}`,
          16,
          canvas.height - 16
        );
      }
      ctx.globalAlpha = 1;
    }

    requestAnimationFrame(ciz);
  }
  requestAnimationFrame(ciz);

  return {
    bolgeler: BOLGELER.map(({ id, oran: bOran }) => ({ id, oran: bOran })),
    derle() {
      if (derleSozu) return derleSozu;
      derleSozu = new Promise((resolve) => {
        derleBitir = () => {
          adaKuruldu = true;
          if (mod === 'oyun') gemiyiOyunBaslangicinaAl();
          resolve();
        };
        setTimeout(() => derleBitir && derleBitir(), 2200);
      });
      return derleSozu;
    },
    atla() {
      if (!derleSozu) this.derle();
      derleBitir && derleBitir();
    },
    ilerle(yeni) {
      oran = Math.min(1, Math.max(0, yeni));
    },
    temaUygula(yeniTema) {
      tema = { ...tema, ...yeniTema };
    },
    olayDinle(ad, fn) {
      if (typeof fn !== 'function') return () => {};
      if (!dinleyiciler.has(ad)) {
        dinleyiciler.set(ad, new Set());
      }
      dinleyiciler.get(ad).add(fn);
      return () => {
        const kume = dinleyiciler.get(ad);
        if (kume) kume.delete(fn);
      };
    },
    modDegistir(yeniMod) {
      const hedefMod = yeniMod === 'oyun' ? 'oyun' : 'sade';
      if (hedefMod === mod) return;

      if (karaZamanlayici) {
        clearTimeout(karaZamanlayici);
        karaZamanlayici = 0;
      }
      karaDurum = 'denizde';
      karaBolgeId = null;
      ayrilisKonumu = null;
      girdi.ileri = 0;
      girdi.donus = 0;

      if (yakinIskeleId !== null) {
        yakinIskeleId = null;
        yay('iskele-yakin', { id: null });
      }

      if (hedefMod === 'oyun') {
        if (dumenAcik) {
          dumenAcik = false;
          yay('dumen', { acik: false });
        }
        ustundeBolge = null;
        yay('bolge-ustunde', { id: null });
        mod = 'oyun';
        yarisAktif = false;
        yarisBitti = false;
        yarisKapiIndeks = 0;
        gemiyiOyunBaslangicinaAl();
        sonPusulaZamani = 0;
      } else {
        mod = 'sade';
        yarisAktif = false;
        yarisBitti = false;
        yarisKapiIndeks = 0;
      }
    },
    karayaCik(id) {
      if (mod !== 'oyun' || !BOLGE_ID_KUMESI.has(id)) return;
      if (karaDurum !== 'denizde') return;

      girdi.ileri = 0;
      girdi.donus = 0;
      gemi.hiz = 0;
      karaBolgeId = id;
      karaDurum = 'iniyor';

      if (yakinIskeleId !== null) {
        yakinIskeleId = null;
        yay('iskele-yakin', { id: null });
      }

      yay('kara', { id, durum: 'iniyor' });
      const sure = hareketAzaltAcikMi() ? 0 : 450;
      karaZamanlayici = setTimeout(() => {
        karaZamanlayici = 0;
        if (mod !== 'oyun' || karaDurum !== 'iniyor') return;
        karaDurum = 'indi';
        yay('kara', { id: karaBolgeId, durum: 'indi' });
      }, sure);
    },
    denizeDon() {
      if (mod !== 'oyun') return;
      if (karaDurum === 'denizde' || karaDurum === 'donuyor') return;

      if (karaZamanlayici) {
        clearTimeout(karaZamanlayici);
        karaZamanlayici = 0;
      }
      const eskiId = karaBolgeId;
      const iskele = bolgeNoktalari().find((b) => b.id === eskiId);
      if (iskele) {
        const { cx, cy } = merkez();
        const dx = iskele.x - cx, dy = iskele.y - cy;
        gemi.aci = Math.atan2(dy, dx);
        gemi.x = Math.min(canvas.width - 24, Math.max(24, iskele.x + Math.cos(gemi.aci) * 32 * olcekHesapla()));
        gemi.y = Math.min(canvas.height - 24, Math.max(24, iskele.y + Math.sin(gemi.aci) * 32 * olcekHesapla()));
        ayrilisKonumu = { x: gemi.x, y: gemi.y };
      }
      karaDurum = 'donuyor';
      yay('kara', { id: eskiId, durum: 'donuyor' });

      const sure = hareketAzaltAcikMi() ? 0 : 300;
      karaZamanlayici = setTimeout(() => {
        karaZamanlayici = 0;
        karaDurum = 'denizde';
        karaBolgeId = null;
        yay('kara', { id: null, durum: 'denizde' });
      }, sure);
    },
    bolgeDerle(id) {
      if (!BOLGE_ID_KUMESI.has(id) || derlenenler.has(id)) return;
      derlenenler.add(id);
      yay('derlendi', { id, toplam: derlenenler.size });
      if (derlenenler.size >= BOLGELER.length) {
        havaiFisekPatlat();
        yay('ada-derlendi', {});
      }
    },
    hedefSec(id) {
      if (!BOLGE_ID_KUMESI.has(id)) return;
      hedefBolgeId = id;
      sonPusulaZamani = 0;
    },
    dumenAc() {
      if (dumenAcik || mod === 'oyun') return;
      dumenAcik = true;
      ustundeBolge = null;
      yay('bolge-ustunde', { id: null });

      const { cx, cy } = merkez();
      const olcek = olcekHesapla();
      gemi.x = cx - 220 * olcek;
      gemi.y = Math.min(canvas.height - 70, cy + 82 * olcek);
      gemi.aci = 0;
      gemi.hiz = 0;

      yarisKapiIndeks = 0;
      yarisBitti = false;
      yarisBaslangic = performance.now();

      yay('dumen', { acik: true });
      yay('yaris', {
        durum: 'basladi',
        kapi: 0,
        toplam: KAPI_KONUMLARI.length,
        sureMs: 0,
      });
    },
    dumenKapat() {
      if (!dumenAcik) return;
      dumenAcik = false;
      girdi.ileri = 0;
      girdi.donus = 0;
      if (!yarisBitti) {
        yay('yaris', {
          durum: 'iptal',
          kapi: yarisKapiIndeks,
          toplam: KAPI_KONUMLARI.length,
          sureMs: Math.round(performance.now() - yarisBaslangic),
        });
      }
      yay('dumen', { acik: false });
    },
    dumenGirdisi(yeniGirdi) {
      if (!yeniGirdi) return;
      if (mod === 'oyun' && karaDurum !== 'denizde') {
        girdi.ileri = 0;
        girdi.donus = 0;
        return;
      }
      if (typeof yeniGirdi.ileri === 'number') {
        girdi.ileri = Math.max(-1, Math.min(1, yeniGirdi.ileri));
      }
      if (typeof yeniGirdi.donus === 'number') {
        girdi.donus = Math.max(-1, Math.min(1, yeniGirdi.donus));
      }
    },
    havaiFisek() {
      havaiFisekPatlat();
    },
    duraklat() {
      calisiyor = false;
    },
    devamEt() {
      if (!calisiyor) {
        calisiyor = true;
        sonKare = performance.now();
        requestAnimationFrame(ciz);
      }
    },
    yokEt() {
      calisiyor = false;
      if (karaZamanlayici) {
        clearTimeout(karaZamanlayici);
        karaZamanlayici = 0;
      }
      removeEventListener('resize', boyutla);
      canvas.removeEventListener('pointermove', fareHareketi);
      canvas.removeEventListener('click', tiklamaIsle);
      dinleyiciler.clear();
    },
  };
}
