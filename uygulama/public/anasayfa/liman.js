function ahsapDokulari(THREE, yuksek) {
  const boyut = yuksek ? 512 : 256;
  const tuval = document.createElement('canvas');
  tuval.width = tuval.height = boyut;
  const ctx = tuval.getContext('2d');
  const renk = ctx.createImageData(boyut, boyut);
  const kabarti = yuksek ? new Float32Array(boyut * boyut) : null;
  const tur = Math.PI * 2;
  for (let y = 0; y < boyut; y++) {
    const v = y / boyut;
    for (let x = 0; x < boyut; x++) {
      const i = y * boyut + x;
      const u = x / boyut;
      const dalga = Math.sin(tur * u * 2 + 1.3 * Math.cos(tur * v * 3));
      const budakX = ((u + 0.20) % 1) - 0.5;
      const budakY = ((v + 0.05) % 1) - 0.5;
      const budak = Math.exp(-95 * budakX * budakX - 280 * budakY * budakY);
      const damar = Math.sin(tur * v * 34 + 2.0 * dalga + 7 * budak);
      const lif = Math.sin(tur * v * 97 + 2.7 * dalga + 4.9 * budak);
      const asinma = Math.sin(tur * v * 8 + dalga) * (1 + Math.cos(tur * u * 3)) * 0.5;
      const n = Math.imul(i ^ 9312, 1597334677);
      const gren = ((n ^ (n >>> 15)) & 255) / 255 - 0.5;
      const catlak = Math.pow(Math.max(0, -damar), 16) * (0.25 + 0.75 * Math.max(0, asinma));
      const ton = 213 + 11 * asinma + 7 * damar + 4 * lif + 12 * gren - 26 * catlak - 25 * budak;
      if (kabarti) kabarti[i] = 0.1 * damar + 0.035 * lif - 0.12 * catlak + 0.035 * gren;
      renk.data.set([ton + 6, ton + 1, ton - 7, 255], i * 4);
    }
  }
  ctx.putImageData(renk, 0, 0);
  function harita(kaynak) {
    const doku = new THREE.CanvasTexture(kaynak);
    doku.wrapS = doku.wrapT = THREE.RepeatWrapping;
    return doku;
  }
  const map = harita(tuval);
  map.colorSpace = THREE.SRGBColorSpace;
  if (!yuksek) return { map };

  const normalTuvali = document.createElement('canvas');
  normalTuvali.width = normalTuvali.height = boyut;
  const normalCtx = normalTuvali.getContext('2d');
  const normal = normalCtx.createImageData(boyut, boyut);
  const maske = boyut - 1;
  const h = (x, y) => kabarti[(y & maske) * boyut + (x & maske)];
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const dx = h(x - 1, y) - h(x + 1, y);
      const dy = h(x, y + 1) - h(x, y - 1);
      const l = Math.hypot(dx, dy, 1);
      normal.data.set([128 + 127 * dx / l, 128 + 127 * dy / l, 128 + 127 / l, 255], (y * boyut + x) * 4);
    }
  }
  normalCtx.putImageData(normal, 0, 0);
  return { map, normalMap: harita(normalTuvali) };
}

function birlestirici(THREE) {
  const konumlar = [], normaller = [], renkler = [], uvler = [];
  const p = new THREE.Vector3(), n = new THREE.Vector3();
  const renk = new THREE.Color(), altRenk = new THREE.Color();
  const q = new THREE.Quaternion(), m = new THREE.Matrix4(), nm = new THREE.Matrix3();
  const birim = new THREE.Vector3(1, 1, 1);
  return {
    ekle(g, [x, y, z], ton, donus = [0, 0, 0], uvDonustur, yosun) {
      const pos = g.attributes.position, normal = g.attributes.normal, uv = g.attributes.uv;
      const index = g.index;
      m.compose(p.set(x, y, z), q.setFromEuler(new THREE.Euler(...donus)), birim);
      nm.getNormalMatrix(m);
      altRenk.set(0x303f29);
      for (let i = 0; i < (index ? index.count : pos.count); i++) {
        const j = index ? index.getX(i) : i;
        p.fromBufferAttribute(pos, j).applyMatrix4(m);
        n.fromBufferAttribute(normal, j).applyNormalMatrix(nm);
        renk.set(ton);
        if (yosun) {
          const sinir = 0.095 + 0.024 * Math.sin(p.x * 37 + p.z * 27);
          renk.lerp(altRenk, 0.87 * THREE.MathUtils.smoothstep(sinir - p.y, 0, 0.19));
        }
        konumlar.push(p.x, p.y, p.z);
        normaller.push(n.x, n.y, n.z);
        renkler.push(renk.r, renk.g, renk.b);
        if (uvDonustur) uvler.push(...uvDonustur(uv.getX(j), uv.getY(j), j));
        else uvler.push(uv.getX(j), uv.getY(j));
      }
      g.dispose();
    },
    geometri() {
      return new THREE.BufferGeometry()
        .setAttribute('position', new THREE.Float32BufferAttribute(konumlar, 3))
        .setAttribute('normal', new THREE.Float32BufferAttribute(normaller, 3))
        .setAttribute('color', new THREE.Float32BufferAttribute(renkler, 3))
        .setAttribute('uv', new THREE.Float32BufferAttribute(uvler, 2));
    }
  };
}

function kayikKesiti(oran, t, ic = false) {
  const orta = Math.sin(Math.PI * oran);
  const en = 0.023 + 0.375 * Math.pow(Math.max(0, orta), 0.72) * (1.14 - 0.29 * oran);
  const kusak = 0.125 + 0.10 * (1 - orta) + 0.043 * oran;
  const derinlik = 0.108 + 0.27 * Math.pow(Math.max(0, orta), 0.75);
  const aci = t * Math.PI / 2;
  return [
    Math.sin(aci) * (en - (ic ? 0.013 : 0)),
    kusak - (derinlik - (ic ? 0.025 : 0)) * Math.pow(Math.max(0, Math.cos(aci)), 1.28) - (ic ? 0.012 : 0),
    (oran - 0.5) * (ic ? 1.772 : 1.8)
  ];
}

function tekneGeometrisi(THREE, boy, en, bolum) {
  const positions = [], uvs = [], indices = [];
  const ic = bolum === 'ic';
  function nokta(p) {
    positions.push(...p);
    uvs.push(p[2] / 0.94 + 1, (p[0] + p[1] * 0.71) / 0.43 + 1);
  }
  function dortgen(a, b, c, d, ters) {
    if (ters) indices.push(a, c, b, b, c, d);
    else indices.push(a, b, c, b, d, c);
  }
  if (bolum === 'kenar') {
    for (const yon of [-1, 1]) {
      const bas = positions.length / 3;
      for (let i = 0; i <= boy; i++) {
        nokta(kayikKesiti(i / boy, yon, false));
        nokta(kayikKesiti(i / boy, yon, true));
      }
      for (let i = 0; i < boy; i++) {
        const a = bas + i * 2;
        dortgen(a, a + 1, a + 2, a + 3, yon === -1);
      }
    }
    for (const uc of [0, 1]) {
      const bas = positions.length / 3;
      for (let j = 0; j <= en; j++) {
        nokta(kayikKesiti(uc, 2 * j / en - 1));
        nokta(kayikKesiti(uc, 2 * j / en - 1, true));
      }
      for (let j = 0; j < en; j++) {
        const a = bas + j * 2;
        dortgen(a, a + 1, a + 2, a + 3, uc === 1);
      }
    }
  } else {
    for (let i = 0; i <= boy; i++) {
      for (let j = 0; j <= en; j++) nokta(kayikKesiti(i / boy, 2 * j / en - 1, ic));
    }
    for (let i = 0; i < boy; i++) {
      for (let j = 0; j < en; j++) {
        const a = i * (en + 1) + j;
        const c = a + en + 1;
        dortgen(a, a + 1, c, c + 1, ic);
      }
    }
  }
  const g = new THREE.BufferGeometry()
    .setAttribute('position', new THREE.Float32BufferAttribute(positions, 3))
    .setAttribute('uv', new THREE.Float32BufferAttribute(uvs, 2))
    .setIndex(indices);
  g.computeVertexNormals();
  return g;
}

export function limanOlustur(THREE, secenekler = {}) {
  const yuksek = secenekler.kalite !== 'dusuk';
  const grup = new THREE.Group();
  const kayik = new THREE.Group();
  grup.add(kayik);
  const dokular = ahsapDokulari(THREE, yuksek);
  const ahsapMat = new THREE.MeshStandardMaterial({
    ...dokular, vertexColors: true, roughness: 0.89, normalScale: new THREE.Vector2(0.84, 0.84)
  });
  const detayMat = new THREE.MeshStandardMaterial({ vertexColors: true, roughness: 0.91 });
  const iskele = birlestirici(THREE), donanim = birlestirici(THREE);
  const kayikAhsap = birlestirici(THREE);
  const tahtaTonlari = [0x837562, 0x756854, 0x91826d, 0x807465, 0x9c8a70, 0x6e6657, 0x897c6a];
  const halatTonu = 0x9c8c68;
  const iskeleX = -0.37;

  function kutu(hedef, ton, x, y, z, w, h, d, donus, damarZ = false) {
    hedef.ekle(new THREE.BoxGeometry(w, h, d), [x, y, z], ton, donus, (u, v, i) => {
      const yuz = Math.floor(i / 4);
      const uMetre = u * (yuz < 2 ? d : w);
      const vMetre = v * (yuz === 2 || yuz === 3 ? d : h);
      const damarV = damarZ && (yuz === 2 || yuz === 3);
      return damarV ? [vMetre / 0.94 + z * 0.43, uMetre / 0.43 + x + y]
        : [uMetre / 0.94 + z * 0.43, vMetre / 0.43 + x + y];
    });
  }
  function kazik(x, z, ust, alt, r, ton) {
    const h = ust - alt;
    iskele.ekle(new THREE.CylinderGeometry(r * 0.94, r, h, yuksek ? 10 : 7, 4),
      [x, (ust + alt) / 2, z], ton, [0.025 * Math.sin(z * 5), z, 0.026 * Math.cos(z * 4)],
      (u, v) => [v * h / 0.94 + z, u * r * 2 * Math.PI / 0.43], true);
  }
  function cubuk(hedef, ton, a, b, r, dilim = 6) {
    const yon = new THREE.Vector3(...b).sub(new THREE.Vector3(...a));
    const q = new THREE.Quaternion().setFromUnitVectors(new THREE.Vector3(0, 1, 0), yon.clone().normalize());
    const e = new THREE.Euler().setFromQuaternion(q);
    const h = yon.length();
    hedef.ekle(new THREE.CylinderGeometry(r, r, h, dilim, 1, true),
      a.map((v, i) => (v + b[i]) / 2), ton, [e.x, e.y, e.z],
      (u, v) => [v * h / 0.94, u * 2 * Math.PI * r / 0.43]);
  }
  function sargi(hedef, x, y, z, yaricap, sarim, yukseklik) {
    const cizgi = [];
    const parca = (yuksek ? 12 : 8) * sarim;
    for (let i = 0; i <= parca; i++) {
      const t = i / parca, a = t * Math.PI * 2 * sarim;
      cizgi.push(new THREE.Vector3(x + Math.cos(a) * yaricap, y + t * yukseklik, z + Math.sin(a) * yaricap));
    }
    const egri = new THREE.CatmullRomCurve3(cizgi);
    hedef.ekle(new THREE.TubeGeometry(egri, parca, 0.010, yuksek ? 5 : 4, false), [0, 0, 0], halatTonu);
  }

  const kiyi = new THREE.PlaneGeometry(2.30, 1, 8, 2);
  const kiyiPos = kiyi.attributes.position;
  for (let i = 0; i < 9; i++) {
    const x = -1.12 + i * 0.2875, z = -1.68 + 0.056 * Math.sin(i * 2.12);
    kiyiPos.setXYZ(i, x, 0.315, -2.07);
    kiyiPos.setXYZ(i + 9, x, 0.235 + 0.025 * Math.sin(i * 1.3), z);
    kiyiPos.setXYZ(i + 18, x, -0.27, z + 0.087);
  }
  kiyi.computeVertexNormals();
  donanim.ekle(kiyi, [0, 0, 0], 0x4e5555);
  for (let i = 0; i < (yuksek ? 21 : 14); i++) {
    const x = -1.05 + i / (yuksek ? 20 : 13) * 2.12;
    const z = -1.71 + 0.09 * Math.sin(i * 2.16);
    const g = new THREE.IcosahedronGeometry(0.14 + 0.022 * Math.cos(i * 2.83), 0);
    g.scale(0.82, 0.66 + 0.17 * Math.sin(i * 6), 0.75);
    donanim.ekle(g, [x, 0.08 + 0.047 * Math.sin(i), z],
      [0x63707a, 0x737b80, 0x525e62, 0x566456][i % 4], [i * 1.23, i * 0.7, 0]);
  }
  for (const yan of [-1, 1]) {
    const x = iskeleX + yan * 0.445;
    kutu(iskele, 0x706352, x, 0.238, 0.25, 0.10, 0.103, 3.77, undefined, true);
    for (const z of [-1.41, -0.47, 0.49, 1.43, 1.97]) kazik(x, z, 0.265, -0.56, 0.071, 0x786c58);
    for (const z of [-1.41, 0.49, 1.97]) {
      if (yan === -1) kutu(iskele, 0x716453, iskeleX, 0.179, z, 1.08, 0.094, 0.092);
      cubuk(iskele, 0x645e4b, [x, -0.28, z - 0.31], [x, 0.18, z], 0.034, 5);
    }
  }
  const kalaslar = yuksek ? 30 : 25;
  for (let i = 0; i < kalaslar; i++) {
    const z = -1.624 + (i + 0.5) * 3.75 / kalaslar;
    const y = 0.321 + 0.005 * Math.cos(i * 2.94);
    kutu(iskele, tahtaTonlari[(i * 5) % tahtaTonlari.length], iskeleX + 0.016 * Math.sin(i), y, z,
      1.115 + 0.035 * Math.cos(i * 4.17), 0.051, 3.75 / kalaslar - 0.007, [0, 0.004 * Math.sin(i), 0.004 * Math.cos(i)]);
  }
  const babaX = iskeleX + 0.516, babaZ = 1.24;
  for (const [x, z] of [[babaX, babaZ], [babaX, -0.59], [iskeleX - 0.492, 1.90]]) {
    kazik(x, z, 0.559, 0.184, 0.051, 0x756650);
    sargi(donanim, x, 0.394, z, 0.053, 2, 0.053);
  }
  function sandik(x, z, w, h, d) {
    const y = 0.345;
    kutu(iskele, 0x76634f, x, y + h / 2, z, w, h, d);
    for (let i = 0; i < 3; i++) {
      const yy = y + (i + 0.5) * h / 3;
      const tonu = tahtaTonlari[(i + 2) % tahtaTonlari.length];
      kutu(iskele, tonu, x, yy, z + d / 2, w, h / 3 - 0.004, 0.017);
      kutu(iskele, tonu, x + w / 2, yy, z, 0.016, h / 3 - 0.004, d);
    }
    for (const yan of [-1, 1]) {
      kutu(iskele, 0x9b886e, x + yan * w * 0.37, y + h * 0.5, z + d / 2 + 0.017, 0.031, h, 0.025);
    }
  }
  sandik(-0.66, -0.79, 0.29, 0.188, 0.27);
  sandik(-0.59, -1.12, 0.23, 0.145, 0.21);

  function fici(x, z, r, h) {
    const y = 0.347;
    const dilim = yuksek ? 14 : 9;
    const profil = [[0.002, 0], [r * 0.83, 0], [r, h * 0.42], [r, h * 0.58],
      [r * 0.83, h], [r * 0.70, h], [r * 0.68, h - 0.017], [0.002, h - 0.017]];
    iskele.ekle(new THREE.LatheGeometry(profil.map(([w, yy]) => new THREE.Vector2(w, yy)), dilim),
      [x, y, z], 0x8a7055, undefined, (u, v) => [v * h / 0.94, u * 2 * Math.PI * r / 0.43]);
    for (const f of [0.16, 0.84]) {
      const r1 = r * (0.83 + 0.17 * 0.16 / 0.42) + 0.006;
      donanim.ekle(new THREE.CylinderGeometry(r1, r1, 0.022, dilim, 1, true),
        [x, y + h * f, z], 0x465158);
    }
  }
  fici(-0.70, 0.67, 0.114, 0.273);
  fici(-0.43, 0.76, 0.092, 0.219);
  const fx = -0.75, fz = 1.995, fy = 1.014;
  kazik(fx, fz, 1.009, 0.20, 0.033, 0x89755e);
  kutu(donanim, 0x444b4b, fx, fy - 0.025, fz, 0.113, 0.030, 0.113);
  for (const xx of [-1, 1]) {
    for (const zz of [-1, 1]) {
      kutu(donanim, 0x4e5553, fx + xx * 0.042, fy + 0.044, fz + zz * 0.042, 0.013, 0.117, 0.013);
    }
  }
  kutu(donanim, 0x474e4d, fx, fy + 0.104, fz, 0.112, 0.014, 0.112);
  donanim.ekle(new THREE.CylinderGeometry(0.021, 0.083, 0.052, 4), [fx, fy + 0.130, fz], 0x58605b, [0, Math.PI / 4, 0]);
  const lamba = new THREE.Mesh(new THREE.BoxGeometry(0.073, 0.089, 0.073),
    new THREE.MeshStandardMaterial({ color: 0x43301a, emissiveIntensity: 2.7, roughness: 0.63 }));
  lamba.position.set(fx, fy + 0.045, fz);
  grup.add(lamba);

  const boy = yuksek ? 25 : 15, en = yuksek ? 16 : 10;
  for (const [bolum, renk] of [['dis', 0x98765a], ['ic', 0xa18b71], ['kenar', 0x6e5744]]) {
    kayikAhsap.ekle(tekneGeometrisi(THREE, boy, en, bolum), [0, 0, 0], renk, undefined, undefined, bolum === 'dis');
  }
  for (const oran of [0.24, 0.49, 0.72]) {
    const [w, y, z] = kayikKesiti(oran, 0.78, true);
    kutu(kayikAhsap, 0x9e866b, 0, y + 0.014, z, w * 1.92, 0.033, 0.147);
    for (const s of [-1, 1]) {
      kutu(kayikAhsap, 0x74634e, s * w * 0.81, y - 0.024, z, 0.041, 0.067, 0.084, [0, 0, -s * 0.28]);
    }
  }
  kutu(kayikAhsap, 0x7c6955, 0, -0.15, -0.025, 0.19, 0.023, 0.82, undefined, true);
  for (const yan of [-1, 1]) {
    const a = [yan * 0.056, 0.106, -0.42 + yan * 0.066];
    const b = [yan * 0.245, 0.153, 0.402 + yan * 0.066];
    cubuk(kayikAhsap, 0xb29a74, a, b, 0.015, yuksek ? 8 : 6);
    const palet = new THREE.SphereGeometry(1, 8, 4).scale(0.040, 0.119, 0.009);
    kayikAhsap.ekle(palet, [a[0] - yan * 0.023, a[1] - 0.009, a[2] - 0.096],
      0xa28462, [Math.PI / 2, 0, -yan * 0.22], (u, v) => [v * 0.25, u * 0.18]);
  }
  const bagX = -0.039, bagY = 0.228, bagZ = 0.73;
  kutu(kayikAhsap, 0x515250, bagX, bagY, bagZ, 0.037, 0.021, 0.083);

  const meshler = [lamba];
  function ekle(hedef, birlesim, malzeme) {
    const mesh = new THREE.Mesh(birlesim.geometri(), malzeme);
    mesh.castShadow = mesh.receiveShadow = !!secenekler.golge;
    hedef.add(mesh);
    meshler.push(mesh);
  }
  ekle(grup, iskele, ahsapMat);
  ekle(grup, donanim, detayMat);
  ekle(kayik, kayikAhsap, ahsapMat);

  const halatDilim = yuksek ? 6 : 4, halatBoy = yuksek ? 14 : 9;
  const halatGeometri = new THREE.BufferGeometry();
  const halatKonum = new THREE.Float32BufferAttribute(new Float32Array((halatBoy + 1) * halatDilim * 3), 3);
  const halatNormal = halatKonum.clone();
  const halatIndex = [];
  for (let i = 0; i < halatBoy; i++) {
    for (let j = 0; j < halatDilim; j++) {
      const a = i * halatDilim + j, b = i * halatDilim + (j + 1) % halatDilim;
      halatIndex.push(a, b, a + halatDilim, b, b + halatDilim, a + halatDilim);
    }
  }
  halatGeometri.setAttribute('position', halatKonum).setAttribute('normal', halatNormal).setIndex(halatIndex);
  const halatMat = new THREE.MeshStandardMaterial({ color: halatTonu, roughness: 0.95 });
  const halat = new THREE.Mesh(halatGeometri, halatMat);
  halat.frustumCulled = false;
  grup.add(halat);
  meshler.push(halat);
  const bas = new THREE.Vector3(babaX + 0.052, 0.444, babaZ);
  const bag = new THREE.Vector3(bagX, bagY, bagZ), son = new THREE.Vector3();
  const merkez = new THREE.Vector3(), yan = new THREE.Vector3(), dik = new THREE.Vector3();
  const teget = new THREE.Vector3(), n = new THREE.Vector3(), yukari = new THREE.Vector3(0, 1, 0);
  const cember = Array.from({ length: halatDilim }, (_, i) => {
    const aci = i * Math.PI * 2 / halatDilim;
    return [Math.cos(aci), Math.sin(aci)];
  });
  function guncelle(zamanSn) {
    const dalga = zamanSn * 1.45;
    kayik.position.set(0.657 + 0.012 * Math.sin(dalga), 0.046 + 0.025 * Math.sin(dalga + 0.8),
      0.68 + 0.014 * Math.cos(dalga * 0.75));
    kayik.rotation.set(0.036 * Math.cos(dalga * 0.83), -0.10 + 0.020 * Math.cos(dalga), 0.061 * Math.sin(dalga));
    son.copy(bag).applyQuaternion(kayik.quaternion).add(kayik.position);
    for (let i = 0; i <= halatBoy; i++) {
      const t = i / halatBoy;
      merkez.lerpVectors(bas, son, t);
      merkez.y -= 0.30 * t * (1 - t);
      teget.subVectors(son, bas);
      teget.y += 0.30 * (2 * t - 1);
      teget.normalize();
      yan.crossVectors(yukari, teget).normalize();
      dik.crossVectors(teget, yan);
      for (let j = 0; j < halatDilim; j++) {
        n.copy(yan).multiplyScalar(cember[j][0]).addScaledVector(dik, cember[j][1]);
        const k = i * halatDilim + j;
        halatNormal.setXYZ(k, n.x, n.y, n.z);
        halatKonum.setXYZ(k, merkez.x + 0.010 * n.x, merkez.y + 0.010 * n.y, merkez.z + 0.010 * n.z);
      }
    }
    halatKonum.needsUpdate = halatNormal.needsUpdate = true;
  }
  const isiklar = [
    { konum: lamba.position.clone().add(new THREE.Vector3(0, 0, 0.08)), renk: '#ffd166', guc: 0.64, menzil: 2.0 }
  ];
  function temaUygula(tema) {
    const renk = tema?.vurgu2 ?? isiklar[0].renk;
    lamba.material.emissive.set(renk);
    isiklar[0].renk = renk;
  }
  temaUygula(secenekler.tema);
  guncelle(0);
  return {
    grup, isiklar, odakKonumu: new THREE.Vector3(-0.06, 0.29, 0.10), guncelle, temaUygula,
    yokEt() {
      grup.removeFromParent();
      for (const mesh of meshler) {
        mesh.geometry.dispose();
        mesh.removeFromParent();
      }
      for (const kaynak of [ahsapMat, detayMat, lamba.material, halatMat, ...Object.values(dokular)]) kaynak.dispose();
      kayik.removeFromParent();
    }
  };
}
