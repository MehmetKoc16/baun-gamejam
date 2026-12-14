const paletler = {
  bekci: ['#223656', '#345074', '#101c30', '#a97820', '#e9ba43'],
  defterdar: ['#654432', '#966b4b', '#382a2b', '#b7a185', '#d8bf90'],
  mentor: ['#395e45', '#597e50', '#223934', '#a94b2e', '#d77b44'],
  gozcu: ['#525964', '#727982', '#313540', '#884537', '#bf7460'],
  kahya: ['#682e43', '#883f52', '#3e2133', '#977038', '#d5a958'],
};
const turAdlari = Object.keys(paletler);

function kumasDokulari(THREE, dusuk) {
  const boy = dusuk ? 128 : 256;
  const tuval = document.createElement('canvas');
  tuval.width = tuval.height = boy;
  const ctx = tuval.getContext('2d');
  const renk = ctx.createImageData(boy, boy);
  const normal = dusuk ? null : ctx.createImageData(boy, boy);
  const yukseklik = new Float32Array(boy * boy);
  let tohum = 863;
  for (let y = 0; y < boy; y++) {
    for (let x = 0; x < boy; x++) {
      tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0;
      const atki = ((x + (y & 2)) & 3) === 1;
      const cozgu = ((y + (x & 2)) & 3) === 1;
      yukseklik[y * boy + x] = 0.58 * atki + 0.36 * cozgu + (tohum >>> 28) / 80;
    }
  }
  for (let y = 0; y < boy; y++) {
    for (let x = 0; x < boy; x++) {
      const i = y * boy + x;
      const duz = x > boy * 0.93 && y < boy * 0.07;
      const ton = duz ? 255 : 223 + 24 * yukseklik[i];
      renk.data.set([ton, ton, ton, 255], i * 4);
      if (normal) {
        const m = boy - 1;
        const dx = yukseklik[y * boy + ((x - 1) & m)] - yukseklik[y * boy + ((x + 1) & m)];
        const dy = yukseklik[((y + 1) & m) * boy + x] - yukseklik[((y - 1) & m) * boy + x];
        normal.data.set(duz ? [128, 128, 255, 255] : [128 + 23 * dx, 128 + 23 * dy, 254, 255], i * 4);
      }
    }
  }
  function doku(piksel, srgb) {
    const resim = piksel === renk ? tuval : tuval.cloneNode();
    resim.getContext('2d').putImageData(piksel, 0, 0);
    const sonuc = new THREE.CanvasTexture(resim);
    sonuc.wrapS = sonuc.wrapT = THREE.RepeatWrapping;
    if (srgb) sonuc.colorSpace = THREE.SRGBColorSpace;
    return sonuc;
  }
  return { map: doku(renk, true), normalMap: normal && doku(normal, false) };
}

function govdeGeometrisi(THREE, halka, n) {
  const p = [], uv = [], ind = [];
  for (const [y, rx, rz, z = 0] of halka) {
    for (let j = 0; j <= n; j++) {
      const a = j / n * Math.PI * 2;
      p.push(rx * Math.sin(a), y, z + rz * Math.cos(a));
      uv.push(0.08 + j / n * (rx + rz) * 1.2, 0.1 + 0.63 * y);
    }
  }
  for (let i = 0; i < halka.length - 1; i++) {
    for (let j = 0; j < n; j++) {
      const a = i * (n + 1) + j, b = a + n + 1;
      ind.push(a, a + 1, b, a + 1, b + 1, b);
    }
  }
  const ust = (halka.length - 1) * (n + 1);
  for (let j = 1; j < n - 1; j++) {
    ind.push(0, j + 1, j, ust, ust + j, ust + j + 1);
  }
  const geo = new THREE.BufferGeometry();
  geo.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
  geo.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
  geo.setIndex(ind);
  return geo;
}

function figur(THREE, tur, dusuk, malzeme, golge) {
  const [ana, acik, koyu, deri, trim] = paletler[tur];
  const el = '#949f9b', metal = '#8b7855';
  const n = dusuk ? 8 : 12;
  const p = [], u = [], c = [], si = [], sw = [], ix = [], vurgular = [];
  const v = (x, y, z) => new THREE.Vector3(x, y, z);
  function ekle(g, r, kemik = 0, kumas = false, vurgu = 0) {
    const pos = g.getAttribute('position'), uv = g.getAttribute('uv');
    const bas = p.length / 3;
    const renk = new THREE.Color(r);
    for (let i = 0; i < pos.count; i++) {
      p.push(pos.getX(i), pos.getY(i), pos.getZ(i));
      u.push(kumas ? uv.getX(i) : 0.975, kumas ? uv.getY(i) : 0.975);
      c.push(renk.r, renk.g, renk.b);
      si.push(kemik, 0, 0, 0);
      sw.push(1, 0, 0, 0);
    }
    if (vurgu) vurgular.push({ bas, son: bas + pos.count, vurgu, r });
    if (g.index) for (const i of g.index.array) ix.push(bas + i);
    else for (let i = 0; i < pos.count; i++) ix.push(bas + i);
    g.dispose();
  }
  function oval(x, y, z, sx, sy, sz, r, b = 0, kumas = false, vurgu = 0) {
    const buyuk = Math.max(sx, sy, sz) > 0.09;
    const g = new THREE.SphereGeometry(1, buyuk ? n - 2 : 6, buyuk ? (dusuk ? 4 : 5) : 3);
    if (kumas) {
      const uv = g.getAttribute('uv');
      for (let i = 0; i < uv.count; i++) uv.setXY(i, 0.08 + uv.getX(i) * sx * 3.6, 0.1 + uv.getY(i) * sy * 1.7);
    }
    ekle(g.scale(sx, sy, sz).translate(x, y, z), r, b, kumas, vurgu);
  }
  function kutu(x, y, z, w, h, d, r, b, egim) {
    ekle(new THREE.BoxGeometry(w, h, d).rotateZ(egim).translate(x, y, z), r, b);
  }
  function boru(a, z, alt, ust, r, b = 0, kumas = false, vurgu = 0) {
    const ilk = v(...a), son = v(...z), yon = son.clone().sub(ilk);
    const g = new THREE.CylinderGeometry(ust, alt, yon.length(), dusuk ? 5 : 7);
    if (kumas) {
      const uv = g.getAttribute('uv');
      for (let i = 0; i < uv.count; i++) uv.setXY(i, 0.08 + uv.getX(i) * (alt + ust) * 1.8, 0.1 + uv.getY(i) * yon.length());
    }
    g.applyQuaternion(new THREE.Quaternion().setFromUnitVectors(v(0, 1, 0), yon.normalize()));
    const m = ilk.lerp(son, 0.5);
    ekle(g.translate(m.x, m.y, m.z), r, b, kumas, vurgu);
  }
  function halka(x, y, z, yaricap, kalinlik, r, b = 0, yatay = false, vurgu = 0) {
    const g = new THREE.TorusGeometry(yaricap, kalinlik, 3, n);
    if (yatay) g.rotateX(Math.PI / 2);
    ekle(g.translate(x, y, z), r, b, false, vurgu);
  }
  function kesit(profil, r, b = 0, vurgu = 0) {
    ekle(govdeGeometrisi(THREE, profil, n), r, b, true, vurgu);
  }
  const uzun = tur === 'kahya' || tur === 'gozcu';
  const etek = tur === 'kahya' ? 0.16 : tur === 'gozcu' ? 0.28 : tur === 'bekci' ? 0.42 : 0.57;
  for (const s of [-1, 1]) {
    oval(s * 0.114, 0.115, 0.044, 0.103, 0.115, 0.148, koyu);
    boru([s * 0.115, 0.14, 0], [s * 0.12, 0.63, 0], 0.074, 0.101, koyu, 0, true);
  }
  kesit([[etek, uzun ? 0.34 : 0.29, 0.193, -0.02],
    [etek + 0.075, uzun ? 0.331 : 0.292, 0.197, -0.015],
    [0.81, 0.225, 0.154], [1.035, 0.253, 0.157], [1.126, 0.151, 0.114]], ana);
  kesit([[etek + 0.006, uzun ? 0.342 : 0.292, 0.196, -0.02],
    [etek + 0.032, uzun ? 0.341 : 0.294, 0.199, -0.018]], tur === 'kahya' ? trim : acik, 0, tur === 'kahya' ? 2 : 0);
  kesit([[1.079, 0.205, 0.14], [1.158, 0.145, 0.122], [1.175, 0.119, 0.106]], acik);
  oval(0, 1.338, 0.027, 0.176, 0.202, 0.154, '#bbc1bd', 1);

  const omuz = v(0.222, 1.035, 0.015);
  const dirsek = [0.333, 0.826, 0.035], bilek = [0.381, 0.751, 0.226];
  const sol = [-0.337, 0.783, 0.085];
  boru(omuz.toArray(), dirsek, 0.099, 0.079, acik, 2, true);
  boru(dirsek, bilek, 0.08, 0.059, ana, 2, true);
  boru([0.375, 0.765, 0.195], bilek, 0.067, 0.067, tur === 'mentor' ? trim : koyu, 2, true, tur === 'mentor' ? 1 : 0);
  oval(0.384, 0.752, 0.26, 0.053, 0.051, 0.064, el, 2);
  boru([-0.218, 1.034, 0.01], sol, 0.092, 0.068, acik, 0, true);
  oval(-0.347, 0.757, 0.11, 0.055, 0.059, 0.058, el);

  let parilti;
  switch (tur) {
    case 'bekci':
      kesit([[1.431, 0.245, 0.196, 0.025], [1.465, 0.249, 0.199, 0.018],
        [1.51, 0.17, 0.155], [1.601, 0.128, 0.118], [1.623, 0.074, 0.072]], trim, 1, 2);
      kesit([[1.476, 0.218, 0.178], [1.504, 0.184, 0.16]], deri, 1, 2);
      boru([0, etek + 0.035, 0.177], [0, 1.08, 0.161], 0.013, 0.01, koyu);
      for (const y of [0.58, 0.73, 0.91]) oval(0.035, y, 0.164, 0.014, 0.014, 0.012, trim);
      halka(0.389, 0.727, 0.288, 0.049, 0.01, metal, 2);
      boru([0.389, 0.65, 0.288], [0.389, 0.682, 0.288], 0.071, 0.045, metal, 2);
      boru([0.389, 0.476, 0.288], [0.389, 0.505, 0.288], 0.06, 0.072, metal, 2);
      for (const x of [-0.05, 0.05]) for (const z of [-0.041, 0.041]) {
        boru([0.389 + x, 0.499, 0.288 + z], [0.389 + x, 0.651, 0.288 + z], 0.007, 0.007, metal, 2);
      }
      parilti = { x: 0.389, y: 0.574, z: 0.288, r: '#ffce6e', guc: 1, menzil: 3.1 };
      break;
    case 'defterdar':
      for (const s of [-1, 1]) boru([s * 0.143, 1.105, 0.112], [s * 0.034, 0.691, 0.17], 0.012, 0.017, trim, 0, true);
      kutu(-0.268, 0.79, 0.18, 0.183, 0.285, 0.093, trim, 0, -0.23);
      for (const z of [0.123, 0.232]) kutu(-0.27, 0.79, z, 0.208, 0.313, 0.028, '#664137', 0, -0.23);
      kutu(-0.35, 0.807, 0.18, 0.037, 0.316, 0.114, koyu, 0, -0.23);
      boru([-0.14, 1.395, -0.104], [-0.177, 1.413, 0.105], 0.011, 0.011, '#c99842', 1);
      boru([-0.177, 1.413, 0.105], [-0.182, 1.415, 0.137], 0.01, 0, koyu, 1);
      break;
    case 'mentor':
      kesit([[0.919, 0.246, 0.166], [1.035, 0.256, 0.16], [1.118, 0.173, 0.122]], deri, 0, 1);
      oval(0, 0.876, -0.195, 0.194, 0.245, 0.122, koyu, 0, true);
      oval(0, 0.953, -0.267, 0.167, 0.124, 0.067, deri, 0, true, 1);
      for (const s of [-1, 1]) boru([s * 0.151, 1.121, 0.076], [s * 0.161, 0.818, 0.129], 0.017, 0.018, koyu, 0, true);
      boru([0, 0.606, 0.194], [0, 1.1, 0.155], 0.009, 0.01, '#d8b88d');
      boru([0.401, 0.703, 0.312], [0.401, 0.828, 0.312], 0.051, 0.064, '#a2adb0', 2);
      halka(0.401, 0.831, 0.312, 0.058, 0.009, '#d2d8d0', 2, true);
      oval(0.401, 0.832, 0.312, 0.049, 0.004, 0.049, '#4e382c', 2);
      halka(0.466, 0.773, 0.31, 0.034, 0.01, '#a2adb0', 2);
      break;
    case 'gozcu':
      oval(0, 1.372, -0.041, 0.224, 0.248, 0.195, koyu, 1, true);
      oval(0, 1.481, 0.017, 0.197, 0.128, 0.149, acik, 1, true);
      oval(0, 1.087, 0.147, 0.045, 0.035, 0.021, trim);
      boru([0.42, 0.143, 0.263], [0.372, 1.157, 0.28], 0.02, 0.031, '#51423f', 2);
      boru([0.375, 1.086, 0.279], [0.369, 1.211, 0.28], 0.035, 0.045, '#737478', 2);
      parilti = { x: 0.368, y: 1.248, z: 0.28, r: '#ff502f', guc: 1.1, menzil: 3.5 };
      break;
    case 'kahya': {
      for (const s of [-1, 1]) {
        boru([s * 0.118, 0.194, 0.165], [s * 0.064, 0.816, 0.157], 0.011, 0.013, trim, 0, true, 2);
        boru([s * 0.064, 0.816, 0.157], [s * 0.103, 1.124, 0.13], 0.013, 0.016, trim, 0, true, 2);
      }
      for (let i = -3; i <= 3; i++) {
        const g = new THREE.TorusGeometry(0.018, 0.004, 3, 6)
          .scale(0.76, 1.13, 1).rotateY(i % 2 ? 0.82 : -0.43)
          .rotateZ(i * 0.22).translate(i * 0.028, 1.014 + 0.009 * i * i, 0.17 - 0.003 * i * i);
        ekle(g, trim, 0, false, 2);
      }
      oval(0, 0.972, 0.174, 0.028, 0.036, 0.013, deri);
      halka(0.39, 0.684, 0.29, 0.058, 0.009, trim, 2, false, 2);
      for (const x of [0.363, 0.411]) {
        halka(x, 0.626, 0.296, 0.018, 0.007, trim, 2);
        boru([x, 0.614, 0.296], [x - 0.013, 0.539, 0.297], 0.009, 0.01, metal, 2);
        kutu(x - 0.002, 0.542, 0.297, 0.036, 0.023, 0.017, trim, 2, -0.18);
      }
      break;
    }
  }

  const geo = new THREE.BufferGeometry();
  geo.setIndex(ix);
  geo.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
  geo.setAttribute('uv', new THREE.Float32BufferAttribute(u, 2));
  geo.setAttribute('color', new THREE.Float32BufferAttribute(c, 3));
  geo.setAttribute('skinIndex', new THREE.Uint16BufferAttribute(si, 4));
  geo.setAttribute('skinWeight', new THREE.Float32BufferAttribute(sw, 4));
  geo.computeVertexNormals();
  const govde = new THREE.SkinnedMesh(geo, malzeme);
  const [kok, bas, kol] = Array.from({ length: 3 }, () => new THREE.Bone());
  bas.position.set(0, 1.178, 0.008);
  kol.position.copy(omuz);
  kok.add(bas, kol);
  govde.add(kok);
  govde.bind(new THREE.Skeleton([kok, bas, kol]));
  govde.boundingSphere = new THREE.Sphere(v(0, 0.83, 0), 1.23);
  govde.castShadow = govde.receiveShadow = golge;
  const donus = new THREE.Group(), nesne = new THREE.Group();
  donus.add(govde);
  nesne.add(donus);
  const parlaklik = tur === 'gozcu' ? 5.1 : 2.35;
  let isin, isik;
  if (parilti) {
    const fener = tur === 'bekci';
    const geo = fener ? new THREE.CylinderGeometry(0.042, 0.044, 0.151, dusuk ? 5 : 7)
      : new THREE.IcosahedronGeometry(0.066).scale(0.78, 1.17, 0.82);
    isin = new THREE.Mesh(geo, new THREE.MeshStandardMaterial({
      emissive: parilti.r, emissiveIntensity: parlaklik, color: '#30211c', flatShading: true,
    }));
    isin.position.set(parilti.x, parilti.y, parilti.z).sub(omuz);
    kol.add(isin);
    isik = { konum: v(parilti.x, parilti.y, parilti.z), renk: parilti.r, guc: parilti.guc, menzil: parilti.menzil };
  }
  return { nesne, donus, govde, bas, kol, isin, isik, vurgular, parlaklik };
}

export function karakterlerOlustur(THREE, secenekler = {}) {
  const grup = new THREE.Group();
  const isiklar = [], karakterler = Object.create(null), fig = Object.create(null);
  const odakKonumu = new THREE.Vector3(0, 0.86, 0);
  const gecici = new THREE.Vector3();
  const turler = [...new Set(secenekler.turler ?? turAdlari)].filter(tur => Object.hasOwn(paletler, tur));
  const dusuk = secenekler.kalite === 'dusuk';
  const dokular = turler.length ? kumasDokulari(THREE, dusuk) : {};
  const malzeme = turler.length ? new THREE.MeshStandardMaterial({
    ...dokular, vertexColors: true, flatShading: true, roughness: 0.89,
    normalScale: new THREE.Vector2(0.23, 0.23),
  }) : null;
  for (const tur of turler) {
    const f = figur(THREE, tur, dusuk, malzeme, secenekler.golge === true);
    Object.assign(f, { acik: false, konusma: 0, faz: turAdlari.indexOf(tur) * 1.73 });
    fig[tur] = f;
    karakterler[tur] = f.nesne;
    grup.add(f.nesne);
    if (f.isik) isiklar.push(f.isik);
  }
  const kayitlar = Object.values(fig);
  const temel = new THREE.Color(), temaRengi = new THREE.Color();
  let onceki, silindi = false;

  function temaUygula(tema) {
    if (silindi || !tema) return;
    for (const f of kayitlar) {
      const renk = f.govde.geometry.getAttribute('color');
      for (const { bas, son, vurgu, r } of f.vurgular) {
        temel.set(r);
        const yeni = tema['vurgu' + vurgu];
        if (yeni) temel.lerp(temaRengi.set(yeni), 0.55);
        for (let i = bas; i < son; i++) renk.setXYZ(i, temel.r, temel.g, temel.b);
      }
      renk.needsUpdate = true;
    }
  }
  function guncelle(zamanSn) {
    if (silindi || !Number.isFinite(zamanSn)) return;
    const dt = Math.max(0, Math.min(0.1, zamanSn - (onceki ?? zamanSn - 1 / 60)));
    onceki = zamanSn;
    for (const f of kayitlar) {
      const t = zamanSn + f.faz;
      f.konusma += (Number(f.acik) - f.konusma) * (1 - Math.exp(-8 * dt));
      if (f.hedef) {
        f.nesne.worldToLocal(gecici.copy(f.hedef));
        if (Math.hypot(gecici.x, gecici.z) > 0.0001) {
          const fark = Math.atan2(gecici.x, gecici.z) - f.donus.rotation.y;
          f.donus.rotation.y += Math.atan2(Math.sin(fark), Math.cos(fark)) * (1 - Math.exp(-3.4 * dt));
        }
      }
      f.govde.scale.y = 1 + 0.008 * Math.sin(t * 2.1);
      f.govde.rotation.z = 0.023 * Math.sin(t * 1.3);
      f.bas.rotation.y = 0.19 * Math.pow(Math.sin(t * 0.63), 7);
      f.bas.rotation.x = 0.016 * Math.sin(t * 1.3) + f.konusma * 0.092 * Math.sin(t * 7);
      f.kol.rotation.x = 0.027 * Math.sin(t * 1.6) - f.konusma * (0.15 + 0.083 * Math.sin(t * 5.8));
      f.kol.rotation.z = f.konusma * 0.083 * Math.sin(t * 4.9);
      if (f.isin) {
        f.isin.material.emissiveIntensity = f.parlaklik + 0.24 * Math.sin(t * 11);
        f.isin.getWorldPosition(f.isik.konum);
        grup.worldToLocal(f.isik.konum);
      }
    }
  }
  function konus(tur, acik) {
    if (!silindi && fig[tur]) fig[tur].acik = Boolean(acik);
  }
  function bak(tur, hedefKonum) {
    if (silindi || !fig[tur]) return;
    const f = fig[tur];
    f.hedef = hedefKonum == null ? null : (f.hedef ?? new THREE.Vector3()).copy(hedefKonum);
  }
  function yokEt() {
    if (silindi) return;
    silindi = true;
    for (const f of kayitlar) {
      f.govde.geometry.dispose();
      f.govde.skeleton.dispose();
      f.isin?.geometry.dispose();
      f.isin?.material.dispose();
      f.nesne.removeFromParent();
    }
    malzeme?.dispose();
    dokular.map?.dispose();
    dokular.normalMap?.dispose();
    grup.removeFromParent();
  }
  temaUygula(secenekler.tema);
  return { grup, isiklar, odakKonumu, guncelle, temaUygula, yokEt, karakterler, konus, bak };
}
