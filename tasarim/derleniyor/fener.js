const TAS_OLCEGI = 0.92;

function tasDokulari(THREE, yuksek) {
  const boyut = yuksek ? 512 : 256;
  const yukseklik = new Float32Array(boyut * boyut);
  const renkTuvali = document.createElement('canvas');
  renkTuvali.width = renkTuvali.height = boyut;
  const renkCtx = renkTuvali.getContext('2d');
  const renk = renkCtx.createImageData(boyut, boyut);
  const rastgele = (x, y) => {
    const n = Math.imul(x + 193, 374761393) ^ Math.imul(y + 67, 668265263);
    return ((Math.imul(n ^ (n >>> 13), 1274126177) >>> 0) / 4294967295);
  };
  for (let y = 0; y < boyut; y++) {
    const sira = Math.floor(y * 6 / boyut);
    const siraY = y * 6 / boyut - sira;
    for (let x = 0; x < boyut; x++) {
      const i = y * boyut + x;
      const sutunX = x * 3 / boyut + (sira % 2) * 0.5;
      const sutun = Math.floor(sutunX);
      const blokX = sutunX - sutun;
      const gren = rastgele(x, y) - 0.5;
      const leke = Math.sin(x * 2 * Math.PI / boyut * 13 + Math.cos(y * 2 * Math.PI / boyut * 7));
      const derz = Math.min(blokX, 1 - blokX, siraY * 0.52, (1 - siraY) * 0.52);
      const yuz = Math.min(1, Math.max(0, (derz - 0.006 + leke * 0.004) / 0.024));
      const blokTonu = rastgele(sutun, sira) - 0.5;
      const ton = 184 + yuz * (48 + blokTonu * 18) + gren * 12 + leke * 3;
      yukseklik[i] = yuz * (0.24 + blokTonu * 0.12) + gren * 0.07 + leke * 0.025;
      renk.data.set([ton - 2, ton, ton + 3, 255], i * 4);
    }
  }
  renkCtx.putImageData(renk, 0, 0);
  function doku(tuval) {
    const harita = new THREE.CanvasTexture(tuval);
    harita.wrapS = harita.wrapT = THREE.RepeatWrapping;
    return harita;
  }
  const map = doku(renkTuvali);
  map.colorSpace = THREE.SRGBColorSpace;
  if (!yuksek) return { map };

  const normalTuvali = document.createElement('canvas');
  normalTuvali.width = normalTuvali.height = boyut;
  const normalCtx = normalTuvali.getContext('2d');
  const normal = normalCtx.createImageData(boyut, boyut);
  const h = (x, y) => yukseklik[((y + boyut) % boyut) * boyut + (x + boyut) % boyut];
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const dx = (h(x - 1, y) - h(x + 1, y)) * 1.8;
      const dy = (h(x, y + 1) - h(x, y - 1)) * 1.8;
      const uzunluk = Math.hypot(dx, dy, 1);
      normal.data.set([128 + 127 * dx / uzunluk, 128 + 127 * dy / uzunluk, 128 + 127 / uzunluk, 255], (y * boyut + x) * 4);
    }
  }
  normalCtx.putImageData(normal, 0, 0);
  return { map, normalMap: doku(normalTuvali) };
}

function birlestirici(THREE) {
  const konumlar = [], normaller = [], renkler = [], uvler = [];
  const p = new THREE.Vector3(), n = new THREE.Vector3(), renk = new THREE.Color();
  const q = new THREE.Quaternion(), m = new THREE.Matrix4(), nm = new THREE.Matrix3();
  const birim = new THREE.Vector3(1, 1, 1);
  return {
    ekle(geometri, [x, y, z], ton, donus = [0, 0, 0], uvOlcek = [1, 1]) {
      const konum = geometri.attributes.position, normal = geometri.attributes.normal;
      const uv = geometri.attributes.uv, index = geometri.index;
      m.compose(p.set(x, y, z), q.setFromEuler(new THREE.Euler(...donus)), birim);
      nm.getNormalMatrix(m);
      renk.set(ton);
      for (let i = 0; i < (index ? index.count : konum.count); i++) {
        const j = index ? index.getX(i) : i;
        p.fromBufferAttribute(konum, j).applyMatrix4(m);
        n.fromBufferAttribute(normal, j).applyNormalMatrix(nm);
        konumlar.push(p.x, p.y, p.z);
        normaller.push(n.x, n.y, n.z);
        renkler.push(renk.r, renk.g, renk.b);
        uvler.push(uv.getX(j) * uvOlcek[0], uv.getY(j) * uvOlcek[1]);
      }
      geometri.dispose();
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

function kayalik(THREE, adet, xOlcek, yOlcek, zOlcek, sapma) {
  const konum = [], uv = [];
  const halkalar = [
    [-0.30, 0.78], [-0.20, 1], [-0.065, 0.94], [0.036, 0.78]
  ];
  function nokta(sira, i) {
    const aci = i * Math.PI * 2 / adet;
    const [y, cap] = halkalar[sira];
    const kirik = 0.90 + 0.08 * Math.sin(aci * 3 + sapma) + 0.05 * Math.cos(aci * 7 + sira);
    const dalga = sira === 0 ? 0 : 0.024 * Math.sin(aci * 5 + sira * 0.7 + sapma);
    return [cap * kirik * xOlcek * Math.cos(aci), (y + dalga) * yOlcek,
      cap * kirik * zOlcek * Math.sin(aci)];
  }
  function ucgen(a, b, c, yatayDegil = false, aci = 0) {
    for (const p of [a, b, c]) {
      konum.push(...p);
      const u = yatayDegil ? p[0] * -Math.sin(aci) + p[2] * Math.cos(aci) : p[0];
      uv.push(u / TAS_OLCEGI, p[yatayDegil ? 1 : 2] / TAS_OLCEGI);
    }
  }
  for (let i = 0; i < adet; i++) {
    const aci = (i + 0.5) * Math.PI * 2 / adet;
    for (let s = 0; s < halkalar.length - 1; s++) {
      const a = nokta(s, i), b = nokta(s, i + 1);
      const c = nokta(s + 1, i), d = nokta(s + 1, i + 1);
      ucgen(a, c, b, true, aci);
      ucgen(b, c, d, true, aci);
    }
    ucgen(nokta(3, i + 1), nokta(3, i), [0, 0.055 * yOlcek, 0]);
    ucgen(nokta(0, i), nokta(0, i + 1), [0, -0.30 * yOlcek, 0]);
  }
  const geometri = new THREE.BufferGeometry()
    .setAttribute('position', new THREE.Float32BufferAttribute(konum, 3))
    .setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
  geometri.computeVertexNormals();
  return geometri;
}

function huzme(THREE, yuksek) {
  const konum = [], eksen = [];
  const dilim = yuksek ? 14 : 10;
  function nokta(yon, uc, i) {
    const aci = i * Math.PI * 2 / dilim;
    const yaricap = uc ? 0.18 : 0.028;
    konum.push(yon * (uc ? 2.8 : 0.24), yaricap * Math.cos(aci), yaricap * Math.sin(aci));
    eksen.push(uc);
  }
  for (const yon of [-1, 1]) {
    for (let i = 0; i < dilim; i++) {
      nokta(yon, 0, i); nokta(yon, 1, i); nokta(yon, 0, i + 1);
      nokta(yon, 0, i + 1); nokta(yon, 1, i); nokta(yon, 1, i + 1);
    }
  }
  const geometri = new THREE.BufferGeometry()
    .setAttribute('position', new THREE.Float32BufferAttribute(konum, 3))
    .setAttribute('eksen', new THREE.Float32BufferAttribute(eksen, 1));
  // Radyal normal, dilimler arasındaki Fresnel geçişini kesintisiz tutar.
  const normal = konum.map((deger, i) => {
    const taban = i - i % 3;
    return i % 3 === 0 ? 0 : deger / Math.hypot(konum[taban + 1], konum[taban + 2]);
  });
  geometri.setAttribute('normal', new THREE.Float32BufferAttribute(normal, 3));
  const malzeme = new THREE.ShaderMaterial({
    uniforms: THREE.UniformsUtils.merge([THREE.UniformsLib.fog, { renk: { value: new THREE.Color() } }]),
    fog: true, transparent: true, depthWrite: false, side: THREE.DoubleSide,
    forceSinglePass: true, blending: THREE.AdditiveBlending,
    vertexShader: `
      attribute float eksen;
      varying float boyunca;
      varying vec3 bakis, yuzey;
      #include <fog_pars_vertex>
      void main() {
        vec4 mvPosition = modelViewMatrix * vec4(position, 1.0);
        boyunca = eksen;
        bakis = -mvPosition.xyz;
        yuzey = normalMatrix * normal;
        gl_Position = projectionMatrix * mvPosition;
        #include <fog_vertex>
      }`,
    fragmentShader: `
      uniform vec3 renk;
      varying float boyunca;
      varying vec3 bakis, yuzey;
      #include <fog_pars_fragment>
      void main() {
        float kenar = smoothstep(0.03, 0.78, abs(dot(normalize(bakis), normalize(yuzey))));
        float alfa = 0.21 * kenar * (1.0 - smoothstep(0.03, 1.0, boyunca));
        #ifdef USE_FOG
          #ifdef FOG_EXP2
            alfa *= exp(-fogDensity * fogDensity * vFogDepth * vFogDepth);
          #else
            alfa *= 1.0 - smoothstep(fogNear, fogFar, vFogDepth);
          #endif
        #endif
        gl_FragColor = vec4(renk, alfa);
        #include <tonemapping_fragment>
        #include <colorspace_fragment>
      }`
  });
  const mesh = new THREE.Mesh(geometri, malzeme);
  mesh.renderOrder = 2;
  return mesh;
}

export function fenerOlustur(THREE, secenekler = {}) {
  const yuksek = secenekler.kalite !== 'dusuk';
  const grup = new THREE.Group();
  grup.name = 'deniz feneri';
  const tas = birlestirici(THREE), metal = birlestirici(THREE);
  const dokular = tasDokulari(THREE, yuksek);
  const tx = -0.32, tz = -0.25, lambaY = 2.97;
  const dilim = yuksek ? 40 : 22, korkulukAdedi = yuksek ? 16 : 10;
  const koyu = 0x343d40, demir = 0x475154;

  function kutu(hedef, ton, x, y, z, w, h, d, donus) {
    const g = new THREE.BoxGeometry(w, h, d);
    const uv = g.attributes.uv;
    for (let i = 0; i < uv.count; i++) {
      const yuz = Math.floor(i / 4);
      uv.setXY(i, uv.getX(i) * (yuz < 2 ? d : w) / TAS_OLCEGI,
        uv.getY(i) * (yuz === 2 || yuz === 3 ? d : h) / TAS_OLCEGI);
    }
    hedef.ekle(g, [x, y, z], ton, donus);
  }
  function halka(hedef, ton, y, ust, alt, h, adet = dilim) {
    hedef.ekle(new THREE.CylinderGeometry(ust, alt, h, adet), [tx, y, tz], ton,
      undefined, [Math.PI * (ust + alt) / TAS_OLCEGI, h / TAS_OLCEGI]);
  }
  function cubuk(a, b, r, ton = demir, uclar = 5) {
    const yon = new THREE.Vector3(...b).sub(new THREE.Vector3(...a));
    const d = new THREE.Quaternion().setFromUnitVectors(new THREE.Vector3(0, 1, 0), yon.clone().normalize());
    const e = new THREE.Euler().setFromQuaternion(d);
    const merkez = a.map((v, i) => (v + b[i]) / 2);
    metal.ekle(new THREE.CylinderGeometry(r, r, yon.length(), uclar, 1, true),
      merkez, ton, [e.x, e.y, e.z]);
  }
  const daire = (r, a, y) => [tx + Math.cos(a) * r, y, tz + Math.sin(a) * r];

  tas.ekle(kayalik(THREE, yuksek ? 19 : 13, 1.04, 1, 1.06, 0.9), [0, 0, 0], 0x626f7b);
  tas.ekle(kayalik(THREE, 8, 0.37, 0.72, 0.33, 2), [-0.66, -0.012, 0.43], 0x77828d);
  tas.ekle(kayalik(THREE, 7, 0.30, 0.61, 0.29, 1), [0.62, -0.035, -0.49], 0x556470);
  halka(tas, 0x9aa3a8, 0.15, 0.453, 0.476, 0.24);
  halka(tas, 0xc5c4b8, 0.278, 0.423, 0.466, 0.06);
  halka(tas, 0xf0e9d7, 1.405, 0.310, 0.422, 2.21);
  halka(tas, 0xd5d4c7, 2.502, 0.385, 0.319, 0.09);
  halka(tas, 0xe2ddcd, 2.555, 0.400, 0.390, 0.046);
  halka(metal, koyu, 2.600, 0.485, 0.446, 0.054);
  halka(metal, 0x5a6260, 2.638, 0.500, 0.500, 0.025);

  // Gövde mazgalları, eşik ve söve taşları.
  for (const [y, z] of [[0.89, 0.142], [1.53, 0.103], [2.11, 0.07]]) {
    kutu(metal, 0x24292c, tx, y, z, 0.078, 0.142, 0.020);
    kutu(tas, 0xc0bdb0, tx, y - 0.079, z + 0.011, 0.119, 0.025, 0.042);
    kutu(tas, 0xc8c3b5, tx, y + 0.075, z + 0.006, 0.113, 0.026, 0.044);
  }
  for (let i = 0; i < korkulukAdedi; i++) {
    const aci = i * Math.PI * 2 / korkulukAdedi;
    const sonraki = (i + 1) * Math.PI * 2 / korkulukAdedi;
    cubuk(daire(0.479, aci, 2.649), daire(0.479, aci, 2.823), 0.009);
    cubuk(daire(0.479, aci, 2.815), daire(0.479, sonraki, 2.815), 0.009);
    cubuk(daire(0.479, aci, 2.708), daire(0.479, sonraki, 2.708), 0.006);
    if (i % 2 === 0) cubuk(daire(0.336, aci, 2.35), daire(0.457, aci, 2.588), 0.021, koyu);
  }

  halka(metal, koyu, 2.680, 0.322, 0.35, 0.064);
  halka(metal, demir, 2.722, 0.301, 0.323, 0.022);
  halka(metal, demir, 3.152, 0.327, 0.304, 0.028);
  const kayit = yuksek ? 12 : 8;
  for (let i = 0; i < kayit; i++) {
    const aci = i * Math.PI * 2 / kayit;
    cubuk(daire(0.292, aci, 2.716), daire(0.292, aci, 3.154), 0.010, koyu);
  }
  const kubbe = [[0.012, 0.205], [0.077, 0.199], [0.151, 0.171], [0.221, 0.128],
    [0.282, 0.074], [0.319, 0.018], [0.345, 0.003], [0.348, -0.015], [0.294, -0.020]];
  metal.ekle(new THREE.LatheGeometry(kubbe.slice().reverse().map(([x, y]) => new THREE.Vector2(x, y)), dilim),
    [tx, 3.169, tz], 0x414b51);
  if (yuksek) {
    for (let i = 0; i < kayit; i++) {
      const a = i * Math.PI * 2 / kayit;
      for (let j = 1; j < 6; j++) {
        const [r1, y1] = kubbe[j - 1], [r2, y2] = kubbe[j];
        cubuk(daire(r1, a, 3.173 + y1), daire(r2, a, 3.173 + y2), 0.004, demir, 4);
      }
    }
  }
  halka(metal, demir, 3.391, 0.008, 0.030, 0.051, 8);
  halka(metal, 0x8d7961, 3.442, 0.0025, 0.005, 0.097, 6);
  halka(metal, koyu, 2.800, 0.062, 0.117, 0.127, 12);
  halka(metal, 0x726448, 2.865, 0.109, 0.083, 0.022, 12);
  halka(metal, 0x726448, 3.068, 0.085, 0.106, 0.019, 12);

  // Bekçi kulübesi, taş basamaklar, söveler ve bindirmeli kiremitler.
  const evX = 0.50, evZ = 0.27, duvarUstu = 0.64, onZ = 0.61;
  kutu(tas, 0x8f9ba4, evX, 0.102, evZ, 0.84, 0.19, 0.72);
  kutu(tas, 0xb1b4b1, evX, 0.374, evZ, 0.80, 0.53, 0.68);
  const catiAcisi = 0.5;
  const mahya = 0.875;
  function alinlik(z, yon) {
    const a = [-0.40, duvarUstu, 0], b = [0.40, duvarUstu, 0], c = [0, mahya, 0];
    const noktalar = yon === 1 ? [a, b, c] : [b, a, c];
    const g = new THREE.BufferGeometry()
      .setAttribute('position', new THREE.Float32BufferAttribute(noktalar.flat(), 3))
      .setAttribute('uv', new THREE.Float32BufferAttribute(noktalar.flatMap(([x, y]) => [x / TAS_OLCEGI, y / TAS_OLCEGI]), 2));
    g.computeVertexNormals();
    tas.ekle(g, [evX, 0, z], 0xabaeab);
  }
  alinlik(onZ, 1);
  alinlik(-0.07, -1);
  for (const yon of [-1, 1]) {
    const d = [0, 0, -yon * catiAcisi];
    kutu(metal, 0x694b43, evX + yon * 0.23, 0.755, evZ, 0.515, 0.033, 0.83, d);
    const kolon = yuksek ? 11 : 8, siraAdedi = yuksek ? 5 : 4;
    for (let sira = 0; sira < siraAdedi; sira++) {
      const satir = (sira + 0.5) / siraAdedi;
      for (let k = 0; k < kolon; k++) {
        const tonlar = [0x85554a, 0x936154, 0x794e46, 0xa36c56, 0x8d5b4c];
        const z = evZ - 0.394 + (k + 0.5) * 0.788 / kolon;
        const r = 0.788 / kolon * 0.64;
        metal.ekle(new THREE.CylinderGeometry(r, r * 0.93, 0.56 / siraAdedi, 5, 1, true, 3.90, 1.63),
          [evX + yon * 0.46 * satir, mahya - 0.254 * satir - r + 0.007, z],
          tonlar[(3 * k + 2 * sira + yon + 5) % tonlar.length], [0, 0, -Math.PI / 2 - yon * catiAcisi]);
      }
    }
    cubuk([evX, mahya + 0.009, evZ + yon * 0.419], [evX, mahya + 0.009, evZ], 0.024, 0x84574b, 8);
  }
  kutu(tas, 0x879096, 0.72, 0.830, 0.085, 0.125, 0.29, 0.132);
  kutu(tas, 0xb0ae9f, 0.72, 0.986, 0.085, 0.155, 0.039, 0.162);
  kutu(metal, 0x373234, 0.72, 1.007, 0.085, 0.093, 0.006, 0.10);
  for (let i = 0; i < 3; i++) {
    kutu(tas, 0x89969f, 0.33, 0.041 + i * 0.027, 0.906 - i * 0.087,
      0.319 - i * 0.022, 0.085 + i * 0.043, 0.125);
  }
  const kapiX = 0.33;
  kutu(metal, 0x433b35, kapiX, 0.315, 0.619, 0.202, 0.343, 0.020);
  for (let i = 0; i < 5; i++) {
    kutu(metal, i % 2 ? 0x695648 : 0x5e4c3e, kapiX + (i - 2) * 0.038, 0.315, 0.631, 0.035, 0.325, 0.012);
  }
  for (const yan of [-1, 1]) {
    kutu(tas, 0xc4c1b4, kapiX + 0.116 * yan, 0.318, 0.628, 0.033, 0.360, 0.046);
    kutu(tas, 0xb7b8ad, 0.70 + 0.083 * yan, 0.434, 0.628, 0.027, 0.158, 0.040);
  }
  kutu(tas, 0xc5c1b4, kapiX, 0.503, 0.629, 0.263, 0.035, 0.050);
  kutu(metal, 0xb59a60, 0.397, 0.327, 0.647, 0.019, 0.023, 0.018);
  kutu(tas, 0xa9aa9d, 0.70, 0.347, 0.640, 0.194, 0.024, 0.065);
  kutu(tas, 0xbfc0b4, 0.70, 0.521, 0.630, 0.191, 0.028, 0.044);
  kutu(metal, koyu, 0.70, 0.434, 0.635, 0.010, 0.154, 0.012);
  kutu(metal, koyu, 0.70, 0.434, 0.635, 0.146, 0.010, 0.012);

  const tasMesh = new THREE.Mesh(tas.geometri(), new THREE.MeshStandardMaterial({
    ...dokular, vertexColors: true, roughness: 0.90, normalScale: new THREE.Vector2(0.55, 0.55)
  }));
  const metalMesh = new THREE.Mesh(metal.geometri(), new THREE.MeshStandardMaterial({
    vertexColors: true, roughness: 0.73, metalness: 0.16
  }));
  for (const mesh of [tasMesh, metalMesh]) mesh.castShadow = mesh.receiveShadow = !!secenekler.golge;
  const cam = new THREE.Mesh(new THREE.CylinderGeometry(0.292, 0.292, 0.435, kayit, 1, true),
    new THREE.MeshBasicMaterial({ color: 0xa9c3c9, transparent: true, opacity: 0.13, depthWrite: false }));
  cam.position.set(tx, 2.932, tz);
  cam.renderOrder = 3;
  const lens = [[0.06, -0.105], [0.093, -0.081], [0.096, -0.054], [0.085, -0.043],
    [0.100, -0.021], [0.102, 0.021], [0.088, 0.037], [0.096, 0.052], [0.091, 0.079], [0.060, 0.090]];
  const lamba = new THREE.Mesh(new THREE.LatheGeometry(
    lens.map(([r, y]) => new THREE.Vector2(r, y)), yuksek ? 20 : 12),
    new THREE.MeshStandardMaterial({ color: 0x553921, emissiveIntensity: 3.05, roughness: 0.40 }));
  lamba.position.set(tx, lambaY, tz);
  const pencere = new THREE.Mesh(new THREE.PlaneGeometry(0.143, 0.151),
    new THREE.MeshBasicMaterial());
  pencere.position.set(0.70, 0.433, 0.632);
  const isin = huzme(THREE, yuksek);
  isin.position.copy(lamba.position);
  const meshler = [tasMesh, metalMesh, cam, lamba, pencere, isin];
  grup.add(...meshler);
  const isiklar = [
    { konum: lamba.position.clone(), renk: '#ffd166', guc: 4.5, menzil: 4.2 },
    { konum: new THREE.Vector3(0.70, 0.435, 0.69), renk: '#ff974f', guc: 0.055, menzil: 0.65 }
  ];
  function temaUygula(tema) {
    const sari = tema?.vurgu2 ?? isiklar[0].renk;
    const turuncu = tema?.vurgu1 ?? isiklar[1].renk;
    lamba.material.emissive.set(sari);
    isin.material.uniforms.renk.value.set(sari);
    pencere.material.color.set(turuncu).lerp(lamba.material.emissive, 0.53);
    isiklar[0].renk = sari;
    isiklar[1].renk = turuncu;
  }
  temaUygula(secenekler.tema);
  return {
    grup, isiklar, odakKonumu: new THREE.Vector3(0, 1.62, 0),
    guncelle(zamanSn) { isin.rotation.y = (zamanSn * 0.35 % 1) * Math.PI * 2; },
    temaUygula,
    yokEt() {
      grup.removeFromParent();
      for (const mesh of meshler) {
        mesh.geometry.dispose();
        mesh.material.dispose();
        mesh.removeFromParent();
      }
      for (const doku of Object.values(dokular)) doku.dispose();
    }
  };
}
