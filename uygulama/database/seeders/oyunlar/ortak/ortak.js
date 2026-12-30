'use strict';
// Örnek oyunların ortak altyapısı: ekran, sabit adımlı döngü, klavye/dokunma, ses, parçacık.
// Oyunlar yalıtılmış (kökeni "null") çerçevede çalışır; depolama ve modül betiği kullanılmaz.
const O = (() => {
  const GEN = 960, YUK = 540, ADIM = 1 / 60;
  const tuval = document.querySelector('canvas');
  const g = tuval.getContext('2d');
  const perde = document.getElementById('perde');
  const dugmeler = document.getElementById('dugmeler');
  const sesDugmesi = document.getElementById('ses');
  const hareketAz = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const HARITA = {
    ArrowLeft: 'sol', KeyA: 'sol', ArrowRight: 'sag', KeyD: 'sag', ArrowUp: 'yukari', KeyW: 'yukari',
    ArrowDown: 'asagi', KeyS: 'asagi', Space: 'eylem', Enter: 'eylem', KeyR: 'geri', KeyT: 'bastan',
  };
  const tus = new Set(), yeni = new Set();
  const isaret = { x: 0, y: 0, basili: false, yeni: false };
  let oyun, durum = 'giris', olcek = 1, birikim = 0, onceki = 0, sarsinti = 0;
  let parcaciklar = [], sesAcik = true, ses_ = null;

  function boyutla() {
    const dpr = Math.min(devicePixelRatio || 1, 2);
    const s = Math.min(innerWidth / GEN, innerHeight / YUK);
    tuval.style.width = GEN * s + 'px';
    tuval.style.height = YUK * s + 'px';
    tuval.width = Math.round(GEN * s * dpr);
    tuval.height = Math.round(YUK * s * dpr);
    olcek = tuval.width / GEN;
  }

  function ses(frekans, sure = 0.12, tip = 'sine', hacim = 0.12, bitis = frekans) {
    if (!ses_ || !sesAcik) return;
    const t = ses_.currentTime, o = ses_.createOscillator(), k = ses_.createGain();
    o.type = tip;
    o.frequency.setValueAtTime(frekans, t);
    o.frequency.exponentialRampToValueAtTime(Math.max(20, bitis), t + sure);
    k.gain.setValueAtTime(0.0001, t);
    k.gain.exponentialRampToValueAtTime(hacim, t + Math.min(0.012, sure / 4));
    k.gain.exponentialRampToValueAtTime(0.0001, t + sure);
    o.connect(k).connect(ses_.destination);
    o.start(t);
    o.stop(t + sure + 0.02);
  }

  function kart(baslik, satirlar, kontroller, dugme, tikla) {
    const k = document.createElement('div');
    k.className = 'kart';
    const h = document.createElement('h1');
    h.textContent = baslik;
    k.append(h);
    for (const s of satirlar) {
      const p = document.createElement('p');
      p.textContent = s;
      k.append(p);
    }
    if (kontroller) {
      const ul = document.createElement('ul');
      for (const [tuslar, aciklama] of kontroller) {
        const li = document.createElement('li');
        for (const t of tuslar) {
          const kbd = document.createElement('kbd');
          kbd.textContent = t;
          li.append(kbd);
        }
        li.append(' ' + aciklama);
        ul.append(li);
      }
      k.append(ul);
    }
    const b = document.createElement('button');
    b.type = 'button';
    b.textContent = dugme;
    b.addEventListener('click', tikla);
    k.append(b);
    perde.replaceChildren(k);
    perde.hidden = false;
    return b;
  }

  function oyna() {
    try {
      ses_ ??= new AudioContext();
      ses_.resume();
    } catch { /* Ses yoksa oyun sessiz sürer. */ }
    tus.clear();
    yeni.clear();
    isaret.basili = isaret.yeni = false;
    perde.hidden = true;
    durum = 'oyun';
    tuval.focus();
  }

  function yeniden() {
    parcaciklar = [];
    sarsinti = 0;
    oyun.kur();
    oyna();
  }

  function bitir(kazandi, baslik, satirlar) {
    if (durum !== 'oyun') return;
    durum = 'bitti';
    (kazandi ? [523, 659, 784, 1047] : [330, 262, 196]).forEach((f, i) => setTimeout(() => ses(f, 0.3, 'triangle', 0.14), i * 130));
    // Son hareket görünsün ve basılı tuş kartı hemen kapatmasın diye kısa gecikme.
    setTimeout(() => kart(baslik, satirlar, null, 'Yeniden oyna', yeniden).focus(), 700);
  }

  function duraklat() {
    if (durum !== 'oyun') return;
    durum = 'durakladi';
    kart('Duraklatıldı', ['Kaldığın yerden devam edebilirsin.'], oyun.kontroller, 'Devam et', oyna).focus();
  }

  addEventListener('keydown', (e) => {
    if (durum !== 'oyun') return;
    if (e.code === 'Escape' || e.code === 'KeyP') return duraklat();
    const t = HARITA[e.code];
    if (!t) return;
    e.preventDefault();
    if (!e.repeat) {
      tus.add(t);
      yeni.add(t);
    }
  });
  addEventListener('keyup', (e) => tus.delete(HARITA[e.code]));
  addEventListener('blur', duraklat);
  document.addEventListener('visibilitychange', () => document.hidden && duraklat());
  addEventListener('resize', boyutla);

  function konumla(e) {
    const r = tuval.getBoundingClientRect();
    isaret.x = ((e.clientX - r.left) / r.width) * GEN;
    isaret.y = ((e.clientY - r.top) / r.height) * YUK;
  }
  tuval.addEventListener('pointerdown', (e) => {
    konumla(e);
    isaret.basili = isaret.yeni = true;
    tuval.setPointerCapture(e.pointerId);
  });
  tuval.addEventListener('pointermove', konumla);
  for (const ad of ['pointerup', 'pointercancel']) tuval.addEventListener(ad, () => { isaret.basili = false; });

  sesDugmesi.addEventListener('click', () => {
    sesAcik = !sesAcik;
    sesDugmesi.textContent = sesAcik ? 'Ses: açık' : 'Ses: kapalı';
    sesDugmesi.setAttribute('aria-pressed', String(sesAcik));
    if (durum === 'oyun') tuval.focus();
  });

  function dokunmatikKur() {
    if (!oyun.dokunma || !matchMedia('(pointer: coarse)').matches) return;
    for (const grup of oyun.dokunma) {
      const d = document.createElement('div');
      for (const [yazi, t] of grup) {
        const b = document.createElement('button');
        b.type = 'button';
        b.textContent = yazi;
        b.addEventListener('pointerdown', (e) => {
          e.preventDefault();
          b.setPointerCapture(e.pointerId);
          b.classList.add('basili');
          tus.add(t);
          yeni.add(t);
        });
        for (const ad of ['pointerup', 'pointercancel']) b.addEventListener(ad, () => { b.classList.remove('basili'); tus.delete(t); });
        d.append(b);
      }
      dugmeler.append(d);
    }
    dugmeler.hidden = false;
  }

  function parcacik(x, y, adet, renk, hiz = 120, omur = 0.6) {
    for (let i = 0; i < adet; i++) {
      const a = Math.random() * Math.PI * 2, v = hiz * (0.3 + Math.random() * 0.7);
      parcaciklar.push({ x, y, vx: Math.cos(a) * v, vy: Math.sin(a) * v, omur, kalan: omur * (0.5 + Math.random() * 0.5), renk, r: 1.5 + Math.random() * 2.5 });
    }
  }

  function kare(simdi) {
    birikim += Math.min(0.1, (simdi - onceki) / 1000);
    onceki = simdi;
    while (birikim >= ADIM) {
      birikim -= ADIM;
      if (durum === 'oyun') {
        oyun.guncelle(ADIM);
        yeni.clear();
        isaret.yeni = false;
      }
      if (durum !== 'durakladi') {
        sarsinti = Math.max(0, sarsinti - ADIM * 30);
        for (const p of parcaciklar) {
          p.x += p.vx * ADIM;
          p.y += p.vy * ADIM;
          p.vx *= 0.96;
          p.vy *= 0.96;
          p.kalan -= ADIM;
        }
        parcaciklar = parcaciklar.filter((p) => p.kalan > 0);
      }
    }
    const s = hareketAz ? 0 : sarsinti;
    g.setTransform(olcek, 0, 0, olcek, (Math.random() - 0.5) * s * olcek, (Math.random() - 0.5) * s * olcek);
    oyun.ciz(g);
    for (const p of parcaciklar) {
      g.globalAlpha = Math.max(0, p.kalan / p.omur);
      g.fillStyle = p.renk;
      g.fillRect(p.x - p.r / 2, p.y - p.r / 2, p.r, p.r);
    }
    g.globalAlpha = 1;
    requestAnimationFrame(kare);
  }

  return {
    GEN, YUK, tus, yeni, isaret, ses, bitir, parcacik, hareketAz,
    salla: (n) => { sarsinti = Math.max(sarsinti, n); },
    yazi(metin, x, y, boy, renk, hiza = 'left', agirlik = 600, aile = 'system-ui, "Segoe UI", sans-serif') {
      g.font = `${agirlik} ${boy}px ${aile}`;
      g.fillStyle = renk;
      g.textAlign = hiza;
      g.textBaseline = 'middle';
      g.fillText(metin, x, y);
    },
    baslat(ayar) {
      oyun = ayar;
      document.documentElement.style.setProperty('--vurgu', ayar.renk);
      boyutla();
      dokunmatikKur();
      oyun.kur();
      kart(ayar.ad, ayar.anlatim, ayar.kontroller, 'Başla', oyna);
      requestAnimationFrame((t) => { onceki = t; kare(t); });
    },
  };
})();
