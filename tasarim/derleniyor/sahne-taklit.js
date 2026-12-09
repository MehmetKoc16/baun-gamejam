// Taklit sahne (v2): sozlesme.md + sozlesme-v2.md API'sinin WebGL'siz, 2D kanvas hâli.
// ?taklit parametresiyle tüm üst katman oyun akışlarını uçtan uca test etmek için kullanılır.

const BOLGELER = [
  { id: 'basvuru', ad: 'Liman', oran: 0, dx: -150, dy: -8 },
  { id: 'kamp', ad: 'Kamp', oran: 0.33, dx: -52, dy: -34 },
  { id: 'jam', ad: 'Volkan', oran: 0.66, dx: 48, dy: -46 },
  { id: 'odul', ad: 'Kale', oran: 1, dx: 146, dy: -20 },
];

const BUG_KONUMLARI = [
  { id: 'bug-1', dx: -185, dy: 28 },
  { id: 'bug-2', dx: -108, dy: -22 },
  { id: 'bug-3', dx: -12, dy: -16 },
  { id: 'bug-4', dx: 82, dy: -28 },
  { id: 'bug-5', dx: 178, dy: 18 },
  { id: 'bug-6', dx: -40, dy: 48 },
  { id: 'bug-7', dx: 96, dy: 42 },
];

const KAPI_KONUMLARI = [
  { dx: -175, dy: 82 },
  { dx: 15, dy: 120 },
  { dx: 185, dy: 74 },
];

export async function sahneyiKur(canvas, ayarlar) {
  const ctx = canvas.getContext('2d');
  let tema = { ...ayarlar.tema };
  let oran = 0;
  let adaKuruldu = false;
  let derleSozu = null;
  let derleBitir = null;
  let calisiyor = true;

  const dinleyiciler = new Map();
  const bulunanBuglar = new Set(Array.isArray(ayarlar.bulunanBuglar) ? ayarlar.bulunanBuglar : []);
  const yakalamaEfektleri = [];
  const fisekParcaciklari = [];

  let ustundeBolge = null;
  let dumenAcik = false;
  let yarisBaslangic = 0;
  let yarisKapiIndeks = 0;
  let yarisBitti = false;

  const girdi = { ileri: 0, donus: 0 };
  const gemi = { x: 0, y: 0, aci: 0, hiz: 0 };
  let sonKare = performance.now();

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
    return {
      cx: canvas.width / 2,
      cy: canvas.height * 0.62,
    };
  }

  function bolgeNoktalari() {
    const { cx, cy } = merkez();
    const olcek = Math.min(1, canvas.width / 540);
    return BOLGELER.map((b) => ({
      ...b,
      x: cx + b.dx * olcek,
      y: cy + b.dy * olcek,
      r: 20 * olcek,
    }));
  }

  function bugNoktalari() {
    const { cx, cy } = merkez();
    const olcek = Math.min(1, canvas.width / 540);
    return BUG_KONUMLARI.filter((b) => !bulunanBuglar.has(b.id)).map((b) => ({
      id: b.id,
      x: cx + b.dx * olcek,
      y: cy + b.dy * olcek,
      r: 9,
    }));
  }

  function kapiNoktalari() {
    const { cx, cy } = merkez();
    const olcek = Math.min(1, canvas.width / 540);
    return KAPI_KONUMLARI.map((k, i) => ({
      indeks: i,
      x: cx + k.dx * olcek,
      y: Math.min(canvas.height - 70, cy + k.dy * olcek),
      r: 24 * olcek,
    }));
  }

  function havaiFisekPatlat() {
    const { cx, cy } = merkez();
    const olcek = Math.min(1, canvas.width / 540);
    const kaleX = cx + 146 * olcek;
    const kaleY = cy - 90 * olcek;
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
    if (!dumenAcik) {
      const { cx, cy } = merkez();
      gemi.x = cx - 220;
      gemi.y = cy + 85;
    }
  }
  boyutla();
  addEventListener('resize', boyutla);

  function fareHareketi(e) {
    if (!adaKuruldu || dumenAcik) {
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
    if (!adaKuruldu || dumenAcik) return;
    const kutu = canvas.getBoundingClientRect();
    const x = e.clientX - kutu.left;
    const y = e.clientY - kutu.top;

    // Önce bug kontrolü
    for (const bug of bugNoktalari()) {
      if (Math.hypot(x - bug.x, y - bug.y) <= bug.r + 8) {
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

    // Bölge dairesi kontrolü
    for (const b of bolgeNoktalari()) {
      if (Math.hypot(x - b.x, y - b.y) <= b.r + 6) {
        yay('bolge-tikla', { id: b.id });
        return;
      }
    }
  }

  canvas.addEventListener('pointermove', fareHareketi);
  canvas.addEventListener('click', tiklamaIsle);

  function dumenFizikGuncelle(dt) {
    if (!dumenAcik) return;
    const hizHedef = girdi.ileri * 190;
    gemi.hiz += (hizHedef - gemi.hiz) * Math.min(1, dt * 6);
    gemi.aci += girdi.donus * 2.4 * dt;

    gemi.x += Math.cos(gemi.aci) * gemi.hiz * dt;
    gemi.y += Math.sin(gemi.aci) * gemi.hiz * dt;

    const { cy } = merkez();
    gemi.x = Math.max(24, Math.min(canvas.width - 24, gemi.x));
    gemi.y = Math.max(cy + 14, Math.min(canvas.height - 24, gemi.y));

    if (!yarisBitti) {
      const kapilar = kapiNoktalari();
      const hedef = kapilar[yarisKapiIndeks];
      if (hedef && Math.hypot(gemi.x - hedef.x, gemi.y - hedef.y) <= hedef.r + 12) {
        yarisKapiIndeks += 1;
        const sureMs = Math.round(performance.now() - yarisBaslangic);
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
    }
  }

  function ciz(simdi) {
    if (!calisiyor) return;
    const dt = Math.min(0.05, Math.max(0.001, (simdi - sonKare) / 1000));
    sonKare = simdi;

    ctx.fillStyle = tema.zemin;
    ctx.fillRect(0, 0, canvas.width, canvas.height);

    if (adaKuruldu) {
      const { cx, cy } = merkez();
      const olcek = Math.min(1, canvas.width / 540);

      // Su
      ctx.fillStyle = tema.su;
      ctx.fillRect(0, cy, canvas.width, canvas.height - cy);

      // Ada silüeti
      ctx.fillStyle = tema.kara;
      ctx.beginPath();
      ctx.ellipse(cx, cy, 220 * olcek, 62 * olcek, 0, Math.PI, 0);
      ctx.fill();

      // 4 Bölge dairesi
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

      // 7 Bug noktası
      const nabiz = 0.75 + Math.sin(simdi * 0.006) * 0.25;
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

      // Dümen modu: kapılar ve üçgen gemi
      if (dumenAcik) {
        dumenFizikGuncelle(dt);

        const kapilar = kapiNoktalari();
        for (const k of kapilar) {
          const gecildi = k.indeks < yarisKapiIndeks;
          const siradaki = !yarisBitti && k.indeks === yarisKapiIndeks;
          ctx.beginPath();
          ctx.arc(k.x, k.y, k.r, 0, Math.PI * 2);
          ctx.lineWidth = siradaki ? 2.5 : 1.5;
          ctx.strokeStyle = gecildi ? tema.kara : siradaki ? tema.vurgu2 : tema.murekkep;
          ctx.globalAlpha = gecildi ? 0.35 : 0.9;
          ctx.stroke();
          ctx.globalAlpha = 1;

          ctx.fillStyle = siradaki ? tema.vurgu2 : tema.murekkep;
          ctx.font = '500 11px "JetBrains Mono", monospace';
          ctx.textAlign = 'center';
          ctx.fillText(`K${k.indeks + 1}`, k.x, k.y + 4);
        }
        ctx.textAlign = 'start';

        // Üçgen gemi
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
      ctx.fillText(
        `[taklit v2] oran=${oran.toFixed(2)} bolge=${aktifBolge.id} bug=${bulunanBuglar.size}/${BUG_KONUMLARI.length}${dumenAcik ? ' dumen=ACIK' : ''}`,
        16,
        canvas.height - 16
      );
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
    dumenAc() {
      if (dumenAcik) return;
      dumenAcik = true;
      ustundeBolge = null;
      yay('bolge-ustunde', { id: null });

      const { cx, cy } = merkez();
      const olcek = Math.min(1, canvas.width / 540);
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
      removeEventListener('resize', boyutla);
      canvas.removeEventListener('pointermove', fareHareketi);
      canvas.removeEventListener('click', tiklamaIsle);
      dinleyiciler.clear();
    },
  };
}
