const TAU = Math.PI * 2;
const FENER = '#ffd166';
const ILERI_HIZ = 6, GERI_HIZ = 1.5, DONUS_SURESI = 2.5;
export const GEMI_TEMAS_YARICAPI = 1.7;
const adimSuresi = (dt) => dt > 0 ? Math.min(dt, 0.05) : 0;
const aciFarki = (a, b) => Math.atan2(Math.sin(b - a), Math.cos(b - a));

function dokular(THREE, boyut, kumas, normal) {
  const tuval = () => {
    const c = document.createElement('canvas');
    c.width = c.height = boyut;
    return c.getContext('2d');
  };
  const ctx = tuval();
  const resim = ctx.createImageData(boyut, boyut);
  const yukseklik = normal ? new Float32Array(boyut ** 2) : null;
  const renk = kumas ? [223, 213, 192] : [153, 112, 76];
  const rast = (x, y) => {
    const n = Math.imul(x + 17, 374761393) ^ Math.imul(y + 31, 668265263);
    return ((Math.imul(n ^ (n >>> 13), 1274126177) >>> 16) & 65535) / 65535;
  };

  for (let y = 0; y < boyut; y++) {
    const v = y / boyut;
    const sira = Math.floor(v * (kumas ? 5 : 8));
    const govde = v * (kumas ? 5 : 8) - sira;
    for (let x = 0; x < boyut; x++) {
      const u = x / boyut;
      const i = y * boyut + x;
      const gurultu = rast(x, y) - 0.5;
      let ton;
      if (kumas) {
        const dikis = Math.exp(-Math.pow((govde - 0.035) * 33, 2));
        const iplik = Math.sin(u * TAU * 64) > 0 ? 1 : 0.35;
        const leke = Math.max(0, Math.sin(TAU * (u + v)) * Math.cos(TAU * (2 * u - v)));
        ton = gurultu * 8 + 2 * Math.cos(v * TAU * 96) + 2 * iplik
          - dikis * (9 + 16 * iplik) - 17 * leke ** 3;
      } else {
        const ek = (2 * u + rast(sira, 1)) % 1;
        const damar = Math.sin(TAU * (97 * v + 0.42 * Math.sin(TAU * u)
          + 0.14 * Math.sin(TAU * (3 * u + 8 * v))));
        const aralik = Math.exp(-Math.min(govde, 1 - govde) * 43);
        const katran = aralik * Math.max(0, Math.sin(TAU * (3 * u + rast(sira, 2)))) ** 4;
        const uc = Math.exp(-Math.min(ek, 1 - ek) * 100);
        ton = (rast(sira, 3) - 0.5) * 24 + (ek - 0.5) * 9
          + 6 * damar + gurultu * 8 - 43 * aralik - 33 * katran - 23 * uc;
        if (normal) yukseklik[i] = -2 * aralik - 0.65 * uc + 0.20 * damar + 0.10 * gurultu;
      }
      for (let c = 0; c < 3; c++) resim.data[4 * i + c] = renk[c] + ton;
      resim.data[4 * i + 3] = 255;
    }
  }
  ctx.putImageData(resim, 0, 0);
  const doku = (canvas, srgb = false) => {
    const t = new THREE.CanvasTexture(canvas);
    t.wrapS = t.wrapT = THREE.RepeatWrapping;
    if (srgb) t.colorSpace = THREE.SRGBColorSpace;
    return t;
  };
  const map = doku(ctx.canvas, true);
  if (!normal) return { map };
  const nctx = tuval();
  const nresim = nctx.createImageData(boyut, boyut);
  const h = (x, y) => yukseklik[((y + boyut) % boyut) * boyut + (x + boyut) % boyut];
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const dx = (h(x - 1, y) - h(x + 1, y)) * 0.55;
      const dy = (h(x, y + 1) - h(x, y - 1)) * 0.55;
      const n = 127.5 / Math.hypot(dx, dy, 1);
      const i = 4 * (y * boyut + x);
      nresim.data.set([127.5 + dx * n, 127.5 + dy * n, 127.5 + n, 255], i);
    }
  }
  nctx.putImageData(nresim, 0, 0);
  return { map, normalMap: doku(nctx.canvas) };
}

function yuzey(THREE, p, uv, indis) {
  const g = new THREE.BufferGeometry();
  g.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
  g.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
  g.setIndex(indis);
  g.computeVertexNormals();
  return g;
}

function dortgen(indis, a, b, c, d, ters = false) {
  if (ters) indis.push(a, c, b, a, d, c);
  else indis.push(a, b, c, a, c, d);
}

function yigin(THREE, grup, malzeme, golge) {
  const p = [], n = [], uv = [], renk = [], indis = [];
  const boya = new THREE.Color();
  const v = new THREE.Vector3();
  return {
    ekle(g, ton = '#ffffff') {
      const bas = p.length / 3;
      const a = g.attributes;
      if (typeof ton !== 'function') boya.set(ton);
      for (let i = 0; i < a.position.count; i++) {
        v.fromBufferAttribute(a.position, i);
        p.push(v.x, v.y, v.z);
        n.push(a.normal.getX(i), a.normal.getY(i), a.normal.getZ(i));
        uv.push(a.uv.getX(i), a.uv.getY(i));
        if (typeof ton === 'function') boya.set(ton(v));
        renk.push(boya.r, boya.g, boya.b);
      }
      const adet = g.index?.count ?? a.position.count;
      for (let i = 0; i < adet; i++) indis.push(bas + (g.index ? g.index.getX(i) : i));
      g.dispose();
    },
    bitir() {
      const g = new THREE.BufferGeometry();
      g.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
      g.setAttribute('normal', new THREE.Float32BufferAttribute(n, 3));
      g.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
      g.setAttribute('color', new THREE.Float32BufferAttribute(renk, 3));
      g.setIndex(indis);
      const mesh = new THREE.Mesh(g, malzeme);
      mesh.castShadow = mesh.receiveShadow = golge;
      grup.add(mesh);
      return mesh;
    }
  };
}

export function gemiOlustur(THREE, secenekler = {}) {
  const {
    kalite = 'yuksek', golge = false, tema,
    rota = Array.from({ length: 6 }, (_, i) => [16 * Math.cos(i * TAU / 6), 16 * Math.sin(i * TAU / 6)]),
    hiz = 0.9, olcek = 1, suYuksekligi = () => 0,
    engelDerinligi = () => -1, sinirYaricap = 34
  } = secenekler;
  const yuksek = kalite === 'yuksek';
  const grup = new THREE.Group();
  grup.scale.setScalar(olcek);
  grup.rotation.order = 'YXZ';
  const kaynaklar = new Set();
  const sahip = (nesne) => { kaynaklar.add(nesne); return nesne; };
  const ahsap = dokular(THREE, yuksek ? 512 : 256, false, yuksek);
  const bez = dokular(THREE, yuksek ? 512 : 256, true, false);
  Object.values(ahsap).concat(Object.values(bez)).forEach(sahip);
  const tahta = sahip(new THREE.MeshStandardMaterial({ ...ahsap, roughness: 0.92, vertexColors: true }));
  const boya = sahip(new THREE.MeshStandardMaterial({ roughness: 0.88, vertexColors: true }));
  const alev = sahip(new THREE.MeshStandardMaterial({
    color: 0x332315, emissive: tema?.vurgu2 ?? FENER, emissiveIntensity: 2.2, roughness: 0.55
  }));
  const govde = yigin(THREE, grup, tahta, golge);
  const guverte = yigin(THREE, grup, tahta, golge);
  const donanim = yigin(THREE, grup, boya, golge);
  const cam = yigin(THREE, grup, alev, false);
  const V = (x, y, z) => new THREE.Vector3(x, y, z);
  const kereste = '#c6b1a0';
  const kenar = '#514e4a';
  const demir = '#303943';
  const pirinc = '#807051';

  function sandik(yigin, x, y, z, en, boy, derinlik, ton) {
    const g = new THREE.BoxGeometry(en, boy, derinlik);
    const uv = g.attributes.uv;
    const olculer = [[derinlik, boy], [derinlik, boy], [derinlik, en],
      [derinlik, en], [en, boy], [en, boy]];
    for (let i = 0; i < uv.count; i++) {
      const [u, v] = olculer[i >> 2];
      uv.setXY(i, (i >= 8 && i < 16 ? uv.getY(i) : uv.getX(i)) * u / 2.4,
        (i >= 8 && i < 16 ? uv.getX(i) : uv.getY(i)) * v / 0.78);
    }
    yigin.ekle(g.translate(x, y, z), ton);
  }

  function cubuk(yigin, a, b, r1, r2, ton, kenarAdedi = yuksek ? 8 : 6) {
    const d = b.clone().sub(a);
    const l = d.length();
    const g = new THREE.CylinderGeometry(r2, r1, l, kenarAdedi);
    const uv = g.attributes.uv;
    for (let i = 0; i < uv.count; i++) uv.setXY(i, uv.getY(i) * l / 2.4, uv.getX(i) * 0.38);
    const q = new THREE.Quaternion().setFromUnitVectors(V(0, 1, 0), d.normalize());
    g.applyQuaternion(q).translate(...a.clone().lerp(b, 0.5).toArray());
    yigin.ekle(g, ton);
  }

  const kesitAdedi = yuksek ? 16 : 12;
  const kesitler = Array.from({ length: kesitAdedi }, (_, i) => {
    const t = i / (kesitAdedi - 1);
    const z = 3.2 * t - 1.6;
    const s = Math.sin(Math.PI * t);
    const en = 0.023 + 0.48 * s ** 0.72 * (1.12 - 0.24 * t) + 0.13 * (1 - t) ** 8;
    return { z, en, y: 0.255 + 0.23 * (1 - t) ** 5 + 0.18 * t ** 6,
      dip: -0.35 + 0.40 * (1 - t) ** 4 + 0.43 * t ** 5 };
  });

  const p = [], uv = [], ind = [];
  const adim = yuksek ? 10 : 7;
  for (const { z, en, y, dip } of kesitler) {
    const su = Math.max(0.12, Math.min(0.90, (0.025 - dip) / (y - dip)));
    const seviyeler = [0, su * 0.2, su * 0.55, su - 0.055, su + 0.055, (1 + su) / 2, 1];
    if (yuksek) seviyeler.splice(1, 0, su * 0.08, su * 0.13);
    if (yuksek) seviyeler.splice(-1, 0, (3 + su) / 4);
    for (let j = -(adim - 1); j < adim; j++) {
      const h = seviyeler[Math.abs(j)];
      const x = Math.sign(j) * en * Math.sqrt(1 - (1 - h) ** 2.8);
      const yy = THREE.MathUtils.lerp(dip, y, h);
      p.push(x, yy, z);
      uv.push(z / 2.4, yy / 0.78);
    }
  }
  const halka = 2 * adim - 1;
  for (let i = 1; i < kesitler.length; i++) {
    for (let j = 1; j < halka; j++) {
      const a = (i - 1) * halka + j - 1;
      dortgen(ind, a, a + 1, a + 1 + halka, a + halka);
    }
  }
  govde.ekle(yuzey(THREE, p, uv, ind), ({ y }) => y < 0.025 ? '#89474b' : '#dbd0bd');
  for (const i of [0, kesitler.length - 1]) {
    const { z, y } = kesitler[i];
    const pp = [0, y - 0.04, z], tt = [0, y / 0.78], ii = [];
    for (let j = 0; j < halka; j++) {
      const k = 3 * (i * halka + j);
      pp.push(p[k], p[k + 1], z);
      tt.push(p[k] / 2.4, p[k + 1] / 0.78);
      if (j) ii.push(0, j + (i ? 0 : 1), j + (i ? 1 : 0));
    }
    govde.ekle(yuzey(THREE, pp, tt, ii), ({ y }) => y < 0.025 ? '#89474b' : '#dbd0bd');
  }

  function serit(yigin, kenarlar, ton, ters = false, dik = false) {
    const pp = [], tt = [], ii = [];
    for (const c of kesitler) {
      for (const [x, y] of kenarlar(c)) {
        pp.push(x, y, c.z);
        tt.push(c.z / 2.4, (dik ? y : x) / 0.78);
      }
    }
    for (let i = 2; i < pp.length / 3; i += 2) dortgen(ii, i - 2, i, i + 1, i - 1, ters);
    yigin.ekle(yuzey(THREE, pp, tt, ii), ton);
  }

  for (const [a, b] of [[-1, 0], [0, 1]]) {
    serit(guverte, ({ en, y }) => [[en * a, y + (1 - Math.abs(a)) * 0.022],
      [en * b, y + (1 - Math.abs(b)) * 0.022]], '#e5d2ba');
  }
  for (const taraf of [-1, 1]) {
    const borda = ({ en, y }) => [[en * taraf, y - 0.015], [en * taraf * 1.025, y + 0.105]];
    serit(govde, borda, kereste, taraf > 0, true);
    serit(guverte, borda, '#967659', taraf < 0, true);
    serit(donanim, ({ en, y }) => [[(en * 1.025 - 0.017) * taraf, y + 0.109],
      [(en * 1.025 + 0.023) * taraf, y + 0.109]], kenar, taraf < 0);
    for (let i = 1; i < kesitler.length; i++) {
      const a = kesitler[i - 1], b = kesitler[i];
      const nokta = (c, ust) => V(taraf * c.en * (ust ? 1.01 : 0.99),
        c.y + (ust ? 0.215 : 0.077), c.z);
      cubuk(donanim, nokta(a, true), nokta(b, true), 0.012, 0.012, kenar, 5);
      if (yuksek || i % 2) cubuk(donanim, nokta(a, false), nokta(a, true), 0.012, 0.010, kereste, 5);
      if (yuksek) cubuk(donanim, V(taraf * (a.en + 0.003), a.y - 0.045, a.z),
        V(taraf * (b.en + 0.003), b.y - 0.045, b.z), 0.012, 0.012, '#8a7257', 5);
    }
  }

  sandik(guverte, 0, 0.510, -1.175, 0.48, 0.257, 0.49, kereste);
  sandik(donanim, 0, 0.404, -1.175, 0.49, 0.036, 0.50, kenar);
  const cp = [], ct = [], ci = [];
  for (let j = 0; j <= 8; j++) {
    const x = j / 8 * 0.56 - 0.28;
    const y = 0.638 + 0.071 * (1 - (x / 0.28) ** 2);
    cp.push(x, y - 0.02, -1.45, x, y, -0.895);
    ct.push(x, 0, x, 1);
    if (j) dortgen(ci, 2 * j - 2, 2 * j - 1, 2 * j + 1, 2 * j);
    if (yuksek || j % 2 === 0) {
      cubuk(donanim, V(x, y - 0.017, -1.45), V(x, y + 0.003, -0.895), 0.008, 0.008, '#565d59', 5);
    }
  }
  donanim.ekle(yuzey(THREE, cp, ct, ci), '#3a4447');
  for (const x of [-0.155, 0, 0.155]) {
    sandik(donanim, x, 0.55, -1.422, 0.117, 0.108, 0.023, kenar);
    sandik(cam, x, 0.55, -1.437, 0.088, 0.079, 0.012);
    sandik(donanim, x, 0.55, -1.445, 0.012, 0.093, 0.012, pirinc);
    if (yuksek) sandik(donanim, x, 0.55, -1.445, 0.099, 0.011, 0.012, pirinc);
  }
  sandik(donanim, 0, -0.064, -1.591, 0.081, 0.48, 0.135, '#694941');
  sandik(guverte, 0, 0.31, -0.55, 0.37, 0.073, 0.33, kereste);
  for (let i = -3; i <= 3; i++) sandik(donanim, i * 0.041, 0.354, -0.55, 0.018, 0.015, 0.25, kenar);
  for (const x of [-0.17, 0.17]) {
    sandik(guverte, x, 0.385, 0.96, 0.043, 0.12, 0.043, kereste);
    sandik(donanim, x, 0.447, 0.96, 0.088, 0.023, 0.038, demir);
  }
  if (yuksek) {
    for (const [x, z] of [[-0.27, -0.69], [0.26, 0.62], [0.25, 0.81]]) {
      cubuk(guverte, V(x, 0.29, z), V(x, 0.385, z), 0.054, 0.068, kereste);
      cubuk(guverte, V(x, 0.385, z), V(x, 0.48, z), 0.068, 0.054, kereste);
      for (const y of [0.327, 0.429]) cubuk(donanim, V(x, y, z), V(x, y + 0.012, z), 0.063, 0.064, demir);
    }
  }

  const direk = V(0, 2.57, 0.18);
  const civadra = V(0, 0.74, 1.96);
  const ana = [V(0.01, 1.13, 0.99), V(0.11, 0.89, -0.98), V(0.01, 2.64, -0.37)];
  const flok = [V(0, 0.77, 1.89), V(0.10, 0.77, 0.48), V(0, 2.27, 0.47)];
  cubuk(guverte, V(0, 0.27, 0.25), direk, 0.060, 0.027, kereste);
  cubuk(guverte, V(0, 0.37, 1.25), civadra, 0.055, 0.015, kereste);
  const seren = ana[2].clone().sub(ana[0]);
  cubuk(guverte, ana[0].clone().addScaledVector(seren, -0.075),
    ana[2].clone().addScaledVector(seren, 0.075), 0.024, 0.014, kereste);

  const fenerKic = V(0, 0.912, -1.47);
  function fener(nokta) {
    const taban = nokta.clone().add(V(0, -0.055, 0));
    const tepe = nokta.clone().add(V(0, 0.052, 0));
    cubuk(cam, taban, tepe, 0.034, 0.037, undefined, 6);
    cubuk(donanim, taban.clone().add(V(0, -0.031, 0)), taban, 0.028, 0.048, pirinc, 6);
    cubuk(donanim, tepe, tepe.clone().add(V(0, 0.035, 0)), 0.051, 0.017, demir, 6);
    for (let i = 0; i < 6; i++) {
      const aci = i * TAU / 6;
      const cerceve = V(0.039 * Math.cos(aci), 0, 0.039 * Math.sin(aci));
      cubuk(donanim, taban.clone().add(cerceve), tepe.clone().add(cerceve), 0.0045, 0.0045, pirinc, 4);
    }
  }
  cubuk(donanim, V(0, 0.62, -1.44), fenerKic, 0.013, 0.010, demir);
  fener(fenerKic);
  const fenerDirek = V(0, 1.43, 0.095);
  cubuk(donanim, V(0, 1.58, 0.21), fenerDirek, 0.009, 0.007, demir);
  fener(fenerDirek);
  for (const y of [govde, guverte, donanim, cam]) sahip(y.bitir().geometry);

  const hatlar = [];
  function halat(a, b, sarkma = 0) {
    let once = a;
    for (let i = 1; i <= 5; i++) {
      const t = i / 5;
      const v = a.clone().lerp(b, t);
      v.y -= 4 * t * (1 - t) * sarkma;
      hatlar.push(...once.toArray(), ...v.toArray());
      once = v;
    }
  }
  halat(direk, civadra, 0.01);
  halat(direk, V(0, 0.55, -1.43), 0.025);
  halat(ana[1], V(0.29, 0.40, -1.14), 0.025);
  halat(flok[1], V(0.33, 0.36, 0.34), 0.017);
  halat(V(0, 2.50, 0.18), ana[0].clone().lerp(ana[2], 0.51));
  for (const taraf of [-1, 1]) {
    for (const z of yuksek ? [-0.41, -0.19, 0.04] : [-0.40, 0.04]) {
      halat(direk, V(taraf * 0.49, 0.37, z), 0.018);
    }
    halat(civadra, V(taraf * 0.19, 0.49, 1.42), 0.012);
    if (yuksek) {
      for (let i = 1; i <= 5; i++) {
        const t = i * 0.075;
        const dis = taraf * 0.49 * (1 - t);
        const y = THREE.MathUtils.lerp(0.37, direk.y, t) - 0.072 * t * (1 - t);
        halat(V(dis, y, THREE.MathUtils.lerp(-0.41, direk.z, t)),
          V(dis, y, THREE.MathUtils.lerp(0.04, direk.z, t)), 0.005);
      }
    }
  }
  const ip = sahip(new THREE.BufferGeometry());
  ip.setAttribute('position', new THREE.Float32BufferAttribute(hatlar, 3));
  const arma = new THREE.LineSegments(ip, sahip(new THREE.LineBasicMaterial({ color: 0x917e65 })));
  grup.add(arma);

  const yp = [], yt = [], yi = [], agirlik = [];
  function yelken([taka, iskota, tepe], bolum, bombe) {
    const bas = yp.length / 3;
    for (let j = 0; j <= bolum; j++) {
      for (let i = 0; i <= bolum - j; i++) {
        const u = i / bolum, v = j / bolum, w = 1 - u - v;
        const p = taka.clone().multiplyScalar(w).addScaledVector(iskota, u).addScaledVector(tepe, v);
        const orta = 27 * u * v * w;
        p.x += bombe * orta + 0.09 * u * w;
        yp.push(...p.toArray());
        yt.push(p.z / 1.75, p.y / 1.38);
        agirlik.push(orta);
      }
    }
    let sira = bas;
    for (let j = 0; j < bolum; j++) {
      const genislik = bolum - j + 1;
      for (let i = 0; i < genislik - 1; i++) {
        const a = sira + i, b = a + genislik;
        yi.push(a, a + 1, b);
        if (i < genislik - 2) yi.push(a + 1, b + 1, b);
      }
      sira += genislik;
    }
  }
  yelken(ana, yuksek ? 24 : 12, 0.29);
  yelken(flok, yuksek ? 18 : 9, 0.19);
  const yg = sahip(yuzey(THREE, yp, yt, yi));
  yg.setAttribute('yelkenAgirlik', new THREE.Float32BufferAttribute(agirlik, 1));
  yg.computeBoundingSphere();
  yg.boundingSphere.radius += 0.16;
  const uZaman = { value: 0 };
  const uSisme = { value: 0 };
  const ruzgar = (shader) => {
    shader.uniforms.uZaman = uZaman;
    shader.uniforms.uSisme = uSisme;
    shader.vertexShader = shader.vertexShader.replace('#include <common>',
      '#include <common>\nuniform float uZaman, uSisme;\nattribute float yelkenAgirlik;')
      .replace('#include <begin_vertex>', `#include <begin_vertex>
        float soluk = sin(uZaman * 1.45 + position.y * 2.4);
        float dalga = sin(uZaman * 4.3 + position.z * 8.0 + position.y * 5.5);
        transformed.x += yelkenAgirlik * (0.083 * uSisme + 0.053 * soluk + 0.022 * dalga);`);
  };
  const yelkenMalzeme = sahip(new THREE.MeshStandardMaterial({
    ...bez, side: THREE.DoubleSide, roughness: 0.95
  }));
  yelkenMalzeme.onBeforeCompile = ruzgar;
  const yelkenMesh = new THREE.Mesh(yg, yelkenMalzeme);
  if (golge) {
    yelkenMesh.castShadow = yelkenMesh.receiveShadow = true;
    yelkenMesh.customDepthMaterial = sahip(new THREE.MeshDepthMaterial({
      depthPacking: THREE.RGBADepthPacking, side: THREE.DoubleSide
    }));
    yelkenMesh.customDistanceMaterial = sahip(new THREE.MeshDistanceMaterial({ side: THREE.DoubleSide }));
    yelkenMesh.customDepthMaterial.onBeforeCompile = ruzgar;
    yelkenMesh.customDistanceMaterial.onBeforeCompile = ruzgar;
  }
  grup.add(yelkenMesh);

  const noktalar = rota.map(([x, z]) => V(x, 0, z));
  if (noktalar.length > 3 && noktalar[0].equals(noktalar.at(-1))) noktalar.pop();
  const egri = new THREE.CatmullRomCurve3(noktalar, true);
  egri.arcLengthDivisions = Math.max(512, noktalar.length * 96);
  const uzunluk = egri.getLength();
  const konum = V(0, 0, 0), teget = V(0, 0, 1);
  const iz = { konum: V(0, 0, 0), yon: new THREE.Vector2(0, 1), hiz: Math.abs(hiz) };
  const odakKonumu = V(0, 0, 0);
  const isiklar = [{ konum: V(0, 0, 0), renk: tema?.vurgu2 ?? FENER, guc: 4, menzil: 5 }];
  const { clamp, lerp } = THREE.MathUtils;
  const aday = V(0, 0, 0), rotaHedefi = V(0, 0, 0), donusBasi = V(0, 0, 0);
  const kameraHedefi = V(0, 0, 0), bakis = V(0, 0, 0);
  const otomatikHiz = Math.abs(hiz), rotaIsareti = Math.sign(hiz) || 1;
  let oncekiZaman;
  let elle = false, donusSuresi = DONUS_SURESI, rotaOfseti = 0, hedefU = 0;
  let yon = 0, seyirHizi = otomatikHiz, ilkYon = 0, hedefYon = 0, ilkHiz = 0;
  let ileri = 0, donus = 0, dumenYalpasi = 0;
  const rotaTuru = (zaman) => uzunluk ? zaman * hiz / uzunluk : 0;
  const sar = (u) => u - Math.floor(u);

  function enYakinNokta() {
    const adet = egri.arcLengthDivisions;
    const uzaklik = (u) => egri.getPointAt(sar(u), aday).distanceToSquared(konum);
    let enYakin = 0, enKisa = Infinity;
    for (let i = 0; i < adet; i++) {
      const u = i / adet, d = uzaklik(u);
      if (d < enKisa) { enYakin = u; enKisa = d; }
    }
    let sol = enYakin - 1 / adet, sag = enYakin + 1 / adet;
    for (let i = 0; i < 20; i++) {
      const a = lerp(sol, sag, 1 / 3), b = lerp(sol, sag, 2 / 3);
      if (uzaklik(a) < uzaklik(b)) sag = b;
      else sol = a;
    }
    return sar((sol + sag) / 2);
  }

  function girdi({ ileri: gaz = 0, donus: dumen = 0 }) {
    ileri = clamp(gaz, -1, 1);
    donus = clamp(dumen, -1, 1);
  }

  function elleKontrol(acik) {
    if (acik === elle) return;
    elle = acik;
    girdi({});
    if (elle) {
      seyirHizi = clamp(seyirHizi, -GERI_HIZ, ILERI_HIZ);
      return;
    }
    hedefU = enYakinNokta();
    egri.getPointAt(hedefU, rotaHedefi);
    egri.getTangentAt(hedefU, teget);
    donusBasi.copy(konum);
    ilkYon = yon;
    hedefYon = Math.atan2(teget.x * rotaIsareti, teget.z * rotaIsareti);
    ilkHiz = seyirHizi;
    donusSuresi = 0;
  }

  function sinirla(nokta, dt) {
    const r = Math.hypot(nokta.x, nokta.z);
    const yakinlik = clamp((r - sinirYaricap + 2) / 2, 0, 1);
    if (r > 0 && yakinlik > 0) {
      nokta.multiplyScalar(clamp(r - 3 * dt * yakinlik ** 2, 0, sinirYaricap) / r);
    }
  }

  function kiyiBoyuncaIlerle(mx, mz, dt) {
    let { x, z } = konum;
    aday.set(x + mx, 0, z + mz);
    sinirla(aday, dt);
    mx = aday.x - x;
    mz = aday.z - z;
    const derinlik = engelDerinligi(x, z);
    if (derinlik <= 0 && engelDerinligi(aday.x, aday.z) <= 0) {
      konum.copy(aday);
      return;
    }

    const e = 0.12;
    let nx = engelDerinligi(x - e, z) - engelDerinligi(x + e, z);
    let nz = engelDerinligi(x, z - e) - engelDerinligi(x, z + e);
    let uzunluk = Math.hypot(nx, nz);
    if (uzunluk < 1e-6) {
      // Düz zeminde adanın dışına doğru bir çıkış ara.
      nx = x || 1e-6;
      nz = z;
      uzunluk = Math.hypot(nx, nz);
    }
    nx /= uzunluk;
    nz /= uzunluk;
    const dik = Math.min(0, mx * nx + mz * nz);
    mx -= dik * nx;
    mz -= dik * nz;

    if (derinlik > 0) {
      const itme = Math.min(2, 0.45 + 3 * derinlik) * dt;
      const yeniX = x + nx * itme, yeniZ = z + nz * itme;
      if (engelDerinligi(yeniX, yeniZ) <= derinlik) {
        x = yeniX;
        z = yeniZ;
      }
    }

    // Teğet adım eğri bir kıyıda tekrar içeri girebilir.
    const izin = Math.max(0, engelDerinligi(x, z));
    let oran = 1;
    if (engelDerinligi(x + mx, z + mz) > izin) {
      let alt = 0, ust = 1;
      for (let i = 0; i < 8; i++) {
        const ara = (alt + ust) / 2;
        if (engelDerinligi(x + mx * ara, z + mz * ara) <= izin) alt = ara;
        else ust = ara;
      }
      oran = alt;
    }
    konum.set(x + mx * oran, 0, z + mz * oran);
  }

  function elleIlerle(dt) {
    const ivme = ileri > 0 ? 7 : 3.4;
    const ivmeOrani = -Math.expm1(-1.1 * dt);
    seyirHizi = clamp(lerp(seyirHizi, ileri * ivme / 1.1, ivmeOrani), -GERI_HIZ, ILERI_HIZ);
    if (ileri === 0 && Math.abs(seyirHizi) < 0.015) seyirHizi = 0;
    const oran = Math.abs(seyirHizi) / ILERI_HIZ;
    const acisalHiz = -donus * (0.6 + 0.9 * oran) * (seyirHizi < -0.015 ? -1 : 1);
    yon += acisalHiz * dt;
    const dx = Math.sin(yon), dz = Math.cos(yon);
    const hareket = seyirHizi * dt;
    kiyiBoyuncaIlerle(dx * hareket, dz * hareket, dt);
    return acisalHiz * 0.16 * oran;
  }

  function takipKamerasi(kamera, dt) {
    const dx = Math.sin(yon), dz = Math.cos(yon);
    grup.getWorldPosition(bakis);
    kameraHedefi.copy(bakis);
    kameraHedefi.x -= dx * 9;
    kameraHedefi.y += 4.5;
    kameraHedefi.z -= dz * 9;
    kamera.position.lerp(kameraHedefi, 1 - Math.exp(-5 * adimSuresi(dt)));
    bakis.x += dx * 2;
    bakis.y += 0.9;
    bakis.z += dz * 2;
    kamera.lookAt(bakis);
  }

  function guncelle(zamanSn) {
    const gecen = zamanSn - oncekiZaman;
    const dt = adimSuresi(gecen);
    const denetimli = elle || donusSuresi < DONUS_SURESI;
    const alfa = denetimli ? 1 - Math.exp(-dt * 6) : gecen >= 0 ? 1 - Math.exp(-gecen * 6) : 1;
    oncekiZaman = zamanSn;
    uZaman.value = zamanSn;
    const tur = rotaTuru(zamanSn);
    let yalpa = 0;
    if (elle && dt > 0) {
      yalpa = elleIlerle(dt);
    } else if (!elle && denetimli) {
      donusSuresi = Math.min(DONUS_SURESI, donusSuresi + dt);
      const t = donusSuresi / DONUS_SURESI;
      const s = t * t * (3 - 2 * t);
      konum.copy(donusBasi).lerp(rotaHedefi, s);
      yon = ilkYon + aciFarki(ilkYon, hedefYon) * s;
      seyirHizi = lerp(ilkHiz, otomatikHiz, s);
      if (t === 1) rotaOfseti = hedefU - tur;
    } else if (!elle) {
      const u = sar(tur + rotaOfseti);
      egri.getPointAt(u, konum);
      egri.getTangentAt(u, teget);
      if (teget.lengthSq() > 0) iz.yon.set(teget.x, teget.z).normalize().multiplyScalar(rotaIsareti);
      yon = Math.atan2(iz.yon.x, iz.yon.y);
      seyirHizi = otomatikHiz;
    }
    if (denetimli) iz.yon.set(Math.sin(yon), Math.cos(yon));
    iz.hiz = Math.abs(seyirHizi);
    dumenYalpasi = lerp(dumenYalpasi, yalpa, alfa);
    uSisme.value = lerp(uSisme.value, denetimli ? Math.max(0, seyirHizi) / ILERI_HIZ : 0, alfa);
    const { x: dx, y: dz } = iz.yon;
    const ornek = (x, z) => suYuksekligi(konum.x + x, konum.z + z, zamanSn);
    const boy = 3.2 * olcek, en = olcek;
    const pruva = ornek(dx * boy / 2, dz * boy / 2);
    const kic = ornek(-dx * boy / 2, -dz * boy / 2);
    const sancak = ornek(-dz * en / 2, dx * en / 2);
    const iskele = ornek(dz * en / 2, -dx * en / 2);
    const heave = (pruva + kic + sancak + iskele) / 4;
    grup.position.set(konum.x, THREE.MathUtils.lerp(grup.position.y, heave, alfa), konum.z);
    grup.rotation.y = Math.atan2(dx, dz);
    grup.rotation.x = THREE.MathUtils.lerp(grup.rotation.x, -Math.atan2(pruva - kic, boy), alfa);
    grup.rotation.z = THREE.MathUtils.lerp(grup.rotation.z,
      -Math.atan2(sancak - iskele, en) - 0.07 + dumenYalpasi, alfa);
    iz.konum.set(konum.x - dx * boy / 2, kic, konum.z - dz * boy / 2);
    odakKonumu.copy(grup.position);
    odakKonumu.y += 1.13 * olcek;
    grup.updateMatrixWorld(true);
    isiklar[0].konum.copy(fenerKic).applyMatrix4(grup.matrixWorld);
  }

  function temaUygula(yeniTema) {
    const renk = yeniTema?.vurgu2 ?? FENER;
    alev.emissive.set(renk);
    isiklar[0].renk = renk;
  }

  function konumlandir(x, z, yeniYon, zamanSn) {
    konum.set(x, 0, z);
    yon = yeniYon;
    seyirHizi = 0;
    girdi({});
    oncekiZaman = zamanSn;
    guncelle(zamanSn);
  }

  function yokEt() {
    grup.removeFromParent();
    grup.clear();
    kaynaklar.forEach((nesne) => nesne.dispose());
    kaynaklar.clear();
  }

  guncelle(0);
  return {
    grup, isiklar, odakKonumu, guncelle, temaUygula, yokEt, iz, elleKontrol, girdi, takipKamerasi, konumlandir,
    get konum() { return grup.getWorldPosition(V(0, 0, 0)); },
    get yon() { return grup.rotation.y; },
    get hiz() { return seyirHizi; }
  };
}
