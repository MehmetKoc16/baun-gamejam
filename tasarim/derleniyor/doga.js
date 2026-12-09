// Prosedürel ada bitkileri. Ölçek 1 için geometri ve UV birimi metredir.
const TURLER = ['cam', 'koknar', 'yaprakli', 'cali', 'kaya', 'cakil'];
const TAU = 2 * Math.PI;
const karistir = (a, b, t) => a + (b - a) * t;
const sinirla = n => Math.max(0, Math.min(1, n));

function rastgele(tohum) {
  return () => {
    tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0;
    return tohum / 4294967296;
  };
}

function ag(THREE) {
  const konum = [], normal = [], renk = [], uv = [], ruzgar = [], indis = [];
  return {
    nokta(x, y, z, nx, ny, nz, ton, u = 0, v = 0, agirlik = 0) {
      const i = konum.length / 3;
      konum.push(x, y, z);
      normal.push(nx, ny, nz);
      renk.push(ton.r, ton.g, ton.b);
      uv.push(u, v);
      ruzgar.push(agirlik);
      return i;
    },
    ucgen(a, b, c) { indis.push(a, b, c); },
    geometri() {
      const g = new THREE.BufferGeometry();
      for (const [ad, dizi, boyut] of [
        ['position', konum, 3], ['normal', normal, 3], ['color', renk, 3],
        ['uv', uv, 2], ['ruzgar', ruzgar, 1]
      ]) g.setAttribute(ad, new THREE.Float32BufferAttribute(dizi, boyut));
      g.setIndex(indis);
      g.normalizeNormals();
      return g;
    }
  };
}

function odun(THREE, agac, hat, kenar, rng, renk) {
  const halkalar = [];
  let mesafe = 0;
  const tonlar = Array.from({ length: kenar }, () => 0.72 + rng() * 0.33);
  for (let j = 0; j < hat.length; j++) {
    const [x, y, z, r] = hat[j];
    const bas = hat[Math.max(0, j - 1)], son = hat[Math.min(j + 1, hat.length - 1)];
    const eksen = new THREE.Vector3(son[0] - bas[0], son[1] - bas[1], son[2] - bas[2]).normalize();
    const u = new THREE.Vector3(1, 0, 0).cross(eksen).normalize();
    const v = new THREE.Vector3().crossVectors(eksen, u);
    if (j) mesafe += Math.hypot(x - bas[0], y - bas[1], z - bas[2]);
    const halka = [];
    for (let i = 0; i <= kenar; i++) {
      const a = TAU * (i % kenar) / kenar;
      const n = u.clone().multiplyScalar(Math.cos(a)).addScaledVector(v, Math.sin(a));
      const yaricap = r * (1 + 0.13 * Math.sin(a * 3 + 0.9));
      const ton = renk.clone().multiplyScalar(tonlar[i % kenar] * (j ? 1 : 0.75));
      halka.push(agac.nokta(x + n.x * yaricap, y + n.y * yaricap, z + n.z * yaricap,
        n.x, n.y, n.z, ton, TAU * hat[0][3] * i / kenar / 0.66, mesafe / 1.35));
    }
    if (j) for (let i = 0; i < kenar; i++) {
      const onceki = halkalar[j - 1];
      agac.ucgen(onceki[i], onceki[i + 1], halka[i]);
      agac.ucgen(onceki[i + 1], halka[i + 1], halka[i]);
    }
    halkalar.push(halka);
  }
  // Uçlar dalların ve yaprakların içine girer. Görünür kesik bırakmayız.
}

function igneKatmani(agac, { y, r, h, x, z, aci, koknar, adet }, rng, koyu, acik) {
  const ic = [], dis = [];
  const tepe = agac.nokta(x + r * 0.12, y + h, z, 0, 1, 0, koyu, 0, 0, y + h);
  const alt = agac.nokta(x, y - h * 0.12, z, 0, -1, 0, koyu.clone().multiplyScalar(0.57), 0, 0, y);
  for (let i = 0; i < adet; i++) {
    const a = aci + TAU * i / adet + (rng() - 0.5) * (koknar ? 0.06 : 0.23);
    const nx = Math.cos(a), nz = Math.sin(a);
    const uc = i % 2 === 0;
    const uzunluk = uc ? 1 : (koknar ? 0.74 : 0.55);
    const rr = r * uzunluk * (1 + (rng() - 0.5) * (koknar ? 0.19 : 0.43));
    const yy = y + h * (uc ? -0.23 - rng() * 0.22 : 0.04 + rng() * 0.16);
    ic.push(agac.nokta(x + nx * rr * 0.52, y + h * (0.44 + rng() * 0.26), z + nz * rr * 0.52,
      nx * 0.62, 0.98, nz * 0.62, koyu.clone().lerp(acik, 0.14 + rng() * 0.29), 0, 0, y));
    dis.push(agac.nokta(x + nx * rr, yy, z + nz * rr, nx, 0.29, nz,
      koyu.clone().lerp(acik, (uc ? 0.67 : 0.28) + rng() * 0.28), 0, 0, y));
  }
  for (let i = 0; i < adet; i++) {
    const j = (i + 1) % adet;
    agac.ucgen(tepe, ic[j], ic[i]);
    agac.ucgen(ic[i], ic[j], dis[i]);
    agac.ucgen(ic[j], dis[j], dis[i]);
    agac.ucgen(alt, dis[i], dis[j]);
  }
}

function kume(agac, [x, y, z, rx, ry, rz], enlem, boylam, rng, koyu, acik) {
  const ust = agac.nokta(x, y + ry, z, 0, 1, 0, acik, 0, 0, y + ry);
  const alt = agac.nokta(x, y - ry, z, 0, -1, 0, koyu.clone().multiplyScalar(0.64), 0, 0, y - ry);
  const faz = rng() * TAU;
  let onceki;
  for (let j = 1; j < enlem; j++) {
    const b = Math.PI * j / enlem;
    const halka = [];
    for (let i = 0; i < boylam; i++) {
      const a = faz + TAU * (i + 0.27 * (j % 2)) / boylam;
      const nx = Math.sin(b) * Math.cos(a), ny = Math.cos(b), nz = Math.sin(b) * Math.sin(a);
      const s = 0.95 + 0.11 * Math.sin(3 * a + 4 * b) + (rng() - 0.5) * 0.32;
      const yukseklik = y + ry * ny * s;
      const ton = koyu.clone().lerp(acik, sinirla(0.46 + ny * 0.37 + (s - 1) * 0.9 + rng() * 0.2));
      if (ny < 0) ton.multiplyScalar(1 + ny * 0.28);
      halka.push(agac.nokta(x + rx * nx * s, yukseklik, z + rz * nz * s,
        nx / rx, ny / ry, nz / rz, ton, 0, 0, yukseklik));
    }
    for (let i = 0; i < boylam; i++) {
      const k = (i + 1) % boylam;
      if (onceki) {
        agac.ucgen(onceki[i], onceki[k], halka[i]);
        agac.ucgen(onceki[k], halka[k], halka[i]);
      } else agac.ucgen(ust, halka[k], halka[i]);
      if (j === enlem - 1) agac.ucgen(alt, halka[i], halka[k]);
    }
    onceki = halka;
  }
}

function bitki(THREE, tur, yuksek) {
  const yaprak = ag(THREE);
  const koknar = tur === 'koknar';
  const birlesik = koknar && !yuksek;
  const govde = birlesik ? yaprak : ag(THREE);
  const rng = rastgele(341 + TURLER.indexOf(tur) * 79);
  const renkler = {
    cam: [0x233e32, 0x688366], koknar: [0x152d28, 0x466652],
    yaprakli: [0x2c422f, 0x819465], cali: [0x263c2c, 0x72885a]
  };
  const [koyu, acik] = renkler[tur].map(r => new THREE.Color(r));
  const kabuk = new THREE.Color(birlesik ? 0x52463b : 0x8f806f);
  const dal = (hat, kenar) => odun(THREE, govde, hat, kenar, rng, kabuk);
  if (tur === 'cam' || koknar) {
    const boy = koknar ? 6.7 : 6.45;
    const egim = koknar ? 0.12 : 0.51;
    const hat = [[0, -0.12, 0, 0.23], [0.04, 0.85, -0.02, 0.17],
      [-egim * 0.3, 2.6, 0.09, 0.11], [egim, boy - 0.38, 0.08, 0.018]];
    if (!yuksek) hat.splice(1, 1);
    dal(hat, yuksek ? 6 : 4);
    if (!koknar) {
      dal([[-0.1, 1.75, 0.05, 0.108], [-0.49, 2.75, -0.1, 0.058],
        [-0.87, 3.9, -0.35, 0.014]], yuksek ? 5 : 3);
      if (yuksek) for (let i = 0; i < 3; i++) {
        const a = i * 2.34 + 0.37, y = 2.12 + i * 0.59;
        dal([[0, y, 0, 0.075], [Math.cos(a) * 0.91, y + 0.23, Math.sin(a) * 0.91, 0.017]], 4);
      }
    }
    const kat = (koknar ? 4 : 3) + Number(yuksek);
    for (let i = 0; i < kat; i++) {
      const t = i / (kat - 1);
      igneKatmani(yaprak, {
        y: karistir(koknar ? 1.48 : 2.25, boy - 1.05, t),
        r: karistir(koknar ? 1.73 : 1.99, 0.54, t), h: koknar ? 1.37 : 1.49,
        x: egim * t + (koknar ? 0 : -0.37 * Math.sin(i * 2.3)), z: 0.11 * Math.cos(i * 1.9),
        aci: i * 2.39, koknar, adet: yuksek ? (koknar ? 12 : 14) : 8
      }, rng, koyu, acik);
    }
  } else if (tur === 'yaprakli') {
    const hat = [[0, -0.1, 0, 0.32], [0.13, 0.65, 0.04, 0.24],
      [0.25, 1.83, -0.08, 0.16], [0.1, 4.03, -0.05, 0.043]];
    if (!yuksek) hat.splice(1, 1);
    dal(hat, yuksek ? 6 : 4);
    for (let i = 0; i < (yuksek ? 4 : 3); i++) {
      const a = i * (yuksek ? 1.63 : 2.11), x = Math.cos(a), z = Math.sin(a);
      if (yuksek || i < 2) dal([[0.22, 1.79 + 0.18 * i, -0.07, 0.125],
        [x * 0.81, 2.69, z * 0.68, 0.082], [x * 1.52, 3.61, z * 1.41, 0.026]], yuksek ? 4 : 3);
      kume(yaprak, [x * 1.26, 3.65 + 0.34 * Math.sin(a + 0.5), z * 1.13, 1.19, 1.12, 1.16],
        yuksek ? 4 : 3, yuksek ? 8 : 6, rng, koyu, acik);
    }
    kume(yaprak, [0.27, 4.48, -0.15, 1.42, 1.24, 1.39],
      yuksek ? 4 : 3, yuksek ? 8 : 6, rng, koyu, acik);
  } else {
    for (const hacim of [[-0.5, 0.43, 0.12, 0.75, 0.47, 0.57],
      [0.14, 0.64, -0.15, 0.82, 0.63, 0.71], [0.77, 0.42, 0.24, 0.57, 0.43, 0.52]]) {
      kume(yaprak, hacim, yuksek ? 4 : 3, yuksek ? 8 : 5, rng, koyu, acik);
    }
  }
  return { yaprak: yaprak.geometri(), govde: birlesik || tur === 'cali' ? null : govde.geometri() };
}

function tas(THREE, cakil, yuksek) {
  const g = new THREE.IcosahedronGeometry(1, yuksek ? 1 : 0);
  const p = g.attributes.position;
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i), y = p.getY(i), z = p.getZ(i);
    const s = 0.98 + 0.13 * Math.sin(8 * x + 4 * y + 2 * z) + 0.08 * Math.cos(11 * z - 6 * y);
    const kesik = Math.max(-0.61, Math.min(0.86 - 0.3 * x + 0.12 * z, s * y));
    const b = cakil ? 0.28 : 1;
    p.setXYZ(i, b * (x * s * (cakil ? 1.18 : 1.43) + kesik * 0.14),
      b * (kesik * (cakil ? 0.66 : 1.12) + (cakil ? 0.29 : 0.57)), b * z * s * 0.96);
  }
  g.computeVertexNormals();
  const n = g.attributes.normal, uv = g.attributes.uv;
  const renkler = [];
  const tasRengi = new THREE.Color(cakil ? 0x899499 : 0x768894);
  const yosun = new THREE.Color(0x657c4d);
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i), y = p.getY(i), z = p.getZ(i);
    const yukari = sinirla((n.getY(i) - 0.26) * 1.25);
    const leke = 0.58 + 0.24 * Math.sin(5.5 * x + 3.3 * z) + 0.17 * Math.cos(10.7 * z - 3 * y);
    const ton = tasRengi.clone().lerp(yosun, yukari * leke * (cakil ? 0.61 : 1));
    ton.multiplyScalar(0.69 + 0.23 * sinirla(y * (cakil ? 4 : 0.95)) + leke * 0.23);
    renkler.push(ton.r, ton.g, ton.b);
    uv.setXY(i, (x * 0.84 + z * 0.53) / 0.93, (y + x * 0.36 - z * 0.44) / 0.93);
  }
  g.setAttribute('color', new THREE.Float32BufferAttribute(renkler, 3));
  return g;
}

function dokular(THREE, kabuk, yuksek) {
  const boy = yuksek ? 512 : 256;
  const rng = rastgele(kabuk ? 9124 : 9177);
  const yukseklik = new Float32Array(boy * boy);
  const tuval = () => {
    const c = document.createElement('canvas');
    c.width = c.height = boy;
    return c.getContext('2d');
  };
  const renk = tuval(), veri = renk.createImageData(boy, boy);
  const normal = yuksek ? tuval() : null;
  const normalVeri = normal?.createImageData(boy, boy);
  for (let y = 0; y < boy; y++) for (let x = 0; x < boy; x++) {
    const u = TAU * x / boy, v = TAU * y / boy;
    const tane = (rng() - 0.5) * 0.095;
    if (kabuk) {
      const egri = u + 0.028 * Math.sin(2 * v + 2 * u) + 0.018 * Math.sin(5 * v - 4 * u);
      const yarik = Math.pow(0.5 + 0.5 * Math.sin(17 * egri + 0.85 * Math.sin(7 * u + v)), 9);
      yukseklik[y * boy + x] = 0.61 - 0.34 * yarik + 0.09 * Math.sin(36 * egri + 2 * v) + tane;
    } else {
      const damar = Math.abs(Math.sin(2 * u + 4 * v + 1.15 * Math.sin(u - v) + 0.37 * Math.cos(6 * u)));
      yukseklik[y * boy + x] = 0.66 - 0.2 * Math.exp(-18 * damar)
        + 0.09 * Math.sin(5 * u + 6 * v) * Math.cos(7 * u - 3 * v) + tane;
    }
  }
  for (let y = 0; y < boy; y++) for (let x = 0; x < boy; x++) {
    const i = y * boy + x, j = i * 4;
    const a = (kabuk ? 112 : 159) + yukseklik[i] * (kabuk ? 183 : 125);
    veri.data.set([a, a * (kabuk ? 0.95 : 0.99), a * (kabuk ? 0.88 : 1.025), 255], j);
    if (normalVeri) {
      const dx = yukseklik[y * boy + (x + 1) % boy] - yukseklik[y * boy + (x + boy - 1) % boy];
      const dy = yukseklik[((y + 1) % boy) * boy + x] - yukseklik[((y + boy - 1) % boy) * boy + x];
      const nx = -dx * 3.6, ny = dy * 3.6, s = 127.5 / Math.hypot(nx, ny, 1);
      normalVeri.data.set([127.5 + nx * s, 127.5 + ny * s, 127.5 + s, 255], j);
    }
  }
  const doku = (ctx, im, srgb) => {
    ctx.putImageData(im, 0, 0);
    const t = new THREE.CanvasTexture(ctx.canvas);
    t.wrapS = t.wrapT = THREE.RepeatWrapping;
    if (srgb) t.colorSpace = THREE.SRGBColorSpace;
    return t;
  };
  return { map: doku(renk, veri, true), normalMap: normal ? doku(normal, normalVeri, false) : null };
}

export function dogaOlustur(THREE, secenekler = {}) {
  const { noktalar = [], kalite = 'yuksek', golge = true } = secenekler;
  const yuksek = kalite !== 'dusuk';
  const grup = new THREE.Group();
  grup.name = 'Ada doğası';
  const odakKonumu = new THREE.Vector3();
  const kovalar = new Map(TURLER.map(tur => [tur, []]));
  for (const nokta of noktalar) {
    kovalar.get(nokta.tur)?.push(nokta);
    odakKonumu.x += nokta.x;
    odakKonumu.y += nokta.y;
    odakKonumu.z += nokta.z;
  }
  if (noktalar.length) odakKonumu.divideScalar(noktalar.length);

  const uZaman = { value: 0 };
  const malzemeler = new Map(), dokularListesi = [];
  function malzeme(ad) {
    if (malzemeler.has(ad)) return malzemeler.get(ad);
    const ayar = { vertexColors: true, roughness: ad === 'yaprak' ? 0.91 : 0.94 };
    if (ad !== 'yaprak') {
      Object.assign(ayar, dokular(THREE, ad === 'kabuk', yuksek));
      dokularListesi.push(ayar.map);
      if (ayar.normalMap) dokularListesi.push(ayar.normalMap);
    }
    const m = new THREE.MeshStandardMaterial(ayar);
    if (ad === 'yaprak') {
      m.onBeforeCompile = shader => {
        shader.uniforms.uZaman = uZaman;
        shader.vertexShader = 'uniform float uZaman;\nattribute float ruzgar;\n' + shader.vertexShader;
        shader.vertexShader = shader.vertexShader.replace('#include <begin_vertex>', `#include <begin_vertex>
          vec3 kok = instanceMatrix[3].xyz;
          float faz = dot(kok.xz, vec2(0.23, 0.31));
          float pay = max(ruzgar, 0.0) * 0.012;
          transformed.x += pay * sin(uZaman * 1.16 + faz + position.y * 0.32);
          transformed.z += pay * 0.57 * sin(uZaman * 1.49 + faz + position.x * 0.6);`);
      };
      m.customProgramCacheKey = () => 'doga-yaprak-ruzgar';
    }
    malzemeler.set(ad, m);
    return m;
  }
  const rng = rastgele(38761);
  const nesne = new THREE.Object3D();
  const renk = new THREE.Color();
  for (const [tur, liste] of kovalar) {
    if (!liste.length) continue;
    const kayalik = tur === 'kaya' || tur === 'cakil';
    const parcalar = [];
    const ekle = (g, ad) => {
      const mesh = new THREE.InstancedMesh(g, malzeme(ad), liste.length);
      mesh.name = `${tur} ${ad}`;
      mesh.castShadow = mesh.receiveShadow = golge;
      parcalar.push(mesh);
      grup.add(mesh);
    };
    if (kayalik) ekle(tas(THREE, tur === 'cakil', yuksek), 'tas');
    else {
      const { yaprak, govde } = bitki(THREE, tur, yuksek);
      if (govde) ekle(govde, 'kabuk');
      ekle(yaprak, 'yaprak');
    }
    liste.forEach(({ x, y, z, olcek, donus }, i) => {
      const s = olcek ?? karistir(0.72, 1.28, rng());
      const egim = kayalik ? 0.52 : 0.19;
      nesne.position.set(x, y, z);
      nesne.rotation.set((rng() - 0.5) * egim, donus ?? TAU * rng(), (rng() - 0.5) * egim, 'YXZ');
      nesne.scale.set(s, s * karistir(0.9, 1.12, rng()), s * karistir(0.9, 1.12, rng()));
      nesne.updateMatrix();
      const t = karistir(0.77, 1.11, rng());
      renk.setRGB(t * karistir(0.94, 1.06, rng()), t, t * karistir(0.93, 1.07, rng()));
      for (const mesh of parcalar) {
        mesh.setMatrixAt(i, nesne.matrix);
        mesh.setColorAt(i, renk);
      }
    });
    for (const mesh of parcalar) {
      mesh.computeBoundingSphere();
      if (mesh.material === malzemeler.get('yaprak')) mesh.boundingSphere.radius += 0.19;
    }
  }

  let silindi = false;
  return {
    grup, isiklar: [], odakKonumu,
    guncelle(zamanSn) { uZaman.value = zamanSn; },
    temaUygula(tema) { /* Doğal palette vurgu malzemesi bulunmaz. */ },
    yokEt() {
      if (silindi) return;
      silindi = true;
      grup.removeFromParent();
      for (const mesh of grup.children) {
        mesh.dispose();
        mesh.geometry.dispose();
      }
      grup.clear();
      for (const m of malzemeler.values()) m.dispose();
      for (const d of dokularListesi) d.dispose();
    }
  };
}
