const TAS_PERIYODU = 1.12;
const CATI_PERIYODU = 0.76;

function rastgeleUret(tohum) {
  return () => {
    tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0;
    return tohum / 4294967296;
  };
}

function tuvalOlustur(boyut) {
  const tuval = typeof OffscreenCanvas === 'function'
    ? new OffscreenCanvas(boyut, boyut) : document.createElement('canvas');
  tuval.width = tuval.height = boyut;
  return tuval;
}

function tasDokulari(THREE, boyut, arduvaz, normalUret) {
  const rast = rastgeleUret(arduvaz ? 1927 : 145);
  const satirSayisi = arduvaz ? 9 : 8;
  const satirlar = Array.from({ length: satirSayisi }, (_, satir) => {
    const adet = arduvaz ? 6 : (satir % 3 === 0 ? 4 : 5);
    let toplam = 0;
    const bloklar = Array.from({ length: adet }, () => {
      toplam += 0.68 + rast() * 0.64;
      return { son: toplam, ton: rast() - 0.5, iz: rast() * 6.28 };
    });
    for (const blok of bloklar) blok.son /= toplam;
    return { kayma: (satir % 2) * 0.105 + rast() * 0.07, bloklar };
  });
  const tuval = tuvalOlustur(boyut);
  const ctx = tuval.getContext('2d');
  const renk = ctx.createImageData(boyut, boyut);
  const yukseklik = normalUret ? new Float32Array(boyut * boyut) : null;
  const sinirla = (deger) => Math.max(0, Math.min(1, deger));
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const u = (x + 0.5) / boyut;
      const v = (y + 0.5) / boyut;
      const dalga = Math.sin(u * 37.699) * 0.0035 + Math.sin(u * 106.814) * 0.0014;
      const satirY = (v + 1 + dalga) * satirSayisi;
      const { kayma, bloklar } = satirlar[Math.floor(satirY) % satirSayisi];
      const yerelY = satirY % 1;
      const blokX = (u + 1 + kayma + Math.sin(v * 81.681) * 0.0023) % 1;
      let blokNo = 0;
      while (blokX >= bloklar[blokNo].son && blokNo < bloklar.length - 1) blokNo++;
      const { son, ton, iz } = bloklar[blokNo];
      const bas = blokNo === 0 ? 0 : bloklar[blokNo - 1].son;
      const mesafeX = Math.min(blokX - bas, son - blokX);
      const mesafeY = Math.min(yerelY, 1 - yerelY) / satirSayisi;
      const kum = rast() - 0.5;
      const damar = Math.sin(u * 138.23 + v * 69.115 + iz)
        * Math.cos(v * 144.51 - u * 50.265);
      const harc = sinirla((Math.min(mesafeX, mesafeY) - (arduvaz ? 0.0015 : 0.0035)
        + damar * 0.0015) / (arduvaz ? 0.0035 : 0.006));
      const kabarti = arduvaz ? (1 - yerelY) * 16 : damar * 9;
      const taban = arduvaz ? 52 : 125;
      const derz = arduvaz ? 32 : 61;
      const parlaklik = derz + (taban + ton * (arduvaz ? 28 : 47) + kabarti - derz) * harc;
      const i = y * boyut + x;
      const j = i * 4;
      renk.data[j] = parlaklik + kum * 15 + (arduvaz ? -8 : 6);
      renk.data[j + 1] = parlaklik + kum * 15 + (arduvaz ? 1 : 3);
      renk.data[j + 2] = parlaklik + kum * 15 + (arduvaz ? 12 : -2);
      renk.data[j + 3] = 255;
      if (yukseklik) yukseklik[i] = harc * (0.75 + ton * 0.15 + damar * 0.045 + kum * 0.035);
    }
  }
  ctx.putImageData(renk, 0, 0);
  const renkDokusu = new THREE.CanvasTexture(tuval);
  renkDokusu.colorSpace = THREE.SRGBColorSpace;
  renkDokusu.wrapS = renkDokusu.wrapT = THREE.RepeatWrapping;
  renkDokusu.anisotropy = 4;
  if (!yukseklik) return [renkDokusu];

  const normalTuvali = tuvalOlustur(boyut);
  const normalCtx = normalTuvali.getContext('2d');
  const normal = normalCtx.createImageData(boyut, boyut);
  const ornek = (x, y) => yukseklik[((y + boyut) % boyut) * boyut + (x + boyut) % boyut];
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const dx = ornek(x - 1, y) - ornek(x + 1, y);
      const dy = ornek(x, y + 1) - ornek(x, y - 1);
      const olcek = 127.5 / Math.hypot(dx, dy, 1);
      const i = (y * boyut + x) * 4;
      normal.data[i] = 127.5 + dx * olcek;
      normal.data[i + 1] = 127.5 + dy * olcek;
      normal.data[i + 2] = 127.5 + olcek;
      normal.data[i + 3] = 255;
    }
  }
  normalCtx.putImageData(normal, 0, 0);
  const normalDokusu = new THREE.CanvasTexture(normalTuvali);
  normalDokusu.wrapS = normalDokusu.wrapT = THREE.RepeatWrapping;
  normalDokusu.anisotropy = 4;
  return [renkDokusu, normalDokusu];
}

function bosParti() {
  return { konum: [], normal: [], uv: [], renk: [] };
}

// Yerel UV'leri dünya birimiyle ölçekle ve parçayı malzeme partisine ekle.
function birlestir(parti, geo, [x, y, z], aci, ayar) {
  const { tur = 'duz', periyot = TAS_PERIYODU, cevre = 0, boy = 0,
    ton = 1, kir = false, palet } = ayar;
  const { position, normal, uv } = geo.attributes;
  const s = Math.sin(aci);
  const c = Math.cos(aci);
  const adet = geo.index ? geo.index.count : position.count;
  for (let i = 0; i < adet; i++) {
    const j = geo.index ? geo.index.getX(i) : i;
    const px = position.getX(j), py = position.getY(j), pz = position.getZ(j);
    const nx = normal.getX(j), ny = normal.getY(j), nz = normal.getZ(j);
    parti.konum.push(x + c * px + s * pz, y + py, z - s * px + c * pz);
    parti.normal.push(c * nx + s * nz, ny, -s * nx + c * nz);
    if (tur === 'yuvarlak' && Math.abs(ny) < 0.999) {
      parti.uv.push(uv.getX(j) * cevre / periyot, uv.getY(j) * boy / periyot);
    } else if (Math.abs(ny) > 0.66 && Math.abs(ny) > Math.abs(nz) && Math.abs(ny) > Math.abs(nx)) {
      parti.uv.push(px / periyot, pz / periyot);
    } else {
      parti.uv.push((Math.abs(nx) > Math.abs(nz) ? pz : px) / periyot, (y + py) / periyot);
    }
    const yosun = kir ? Math.max(0, Math.min(1, (0.47 - y - py) / 0.64)) : 0;
    const t = palet ? palet[j % palet.length] : ton;
    parti.renk.push(t * (1 - yosun * 0.58), t * (1 - yosun * 0.44), t * (1 - yosun * 0.60));
  }
  geo.dispose();
}

function partiGeometrisi(THREE, parti) {
  const geo = new THREE.BufferGeometry();
  geo.setAttribute('position', new THREE.Float32BufferAttribute(parti.konum, 3));
  geo.setAttribute('normal', new THREE.Float32BufferAttribute(parti.normal, 3));
  geo.setAttribute('uv', new THREE.Float32BufferAttribute(parti.uv, 2));
  geo.setAttribute('color', new THREE.Float32BufferAttribute(parti.renk, 3));
  return geo;
}

export function kaleOlustur(THREE, secenekler = {}) {
  const yuksek = secenekler.kalite !== 'dusuk';
  const golge = secenekler.golge === true;
  const boyut = yuksek ? 512 : 256;
  const [tas, normal] = tasDokulari(THREE, boyut, false, yuksek);
  const [arduvaz] = tasDokulari(THREE, boyut, true, false);
  const dokular = normal ? [tas, arduvaz, normal] : [tas, arduvaz];
  const grup = new THREE.Group();
  grup.name = 'kale';
  const malzemeler = {
    tas: new THREE.MeshStandardMaterial({ map: tas, normalMap: normal ?? null,
      normalScale: new THREE.Vector2(0.87, 0.87), roughness: 0.91, vertexColors: true }),
    cati: new THREE.MeshStandardMaterial({ map: arduvaz, roughness: 0.87, vertexColors: true }),
    karanlik: new THREE.MeshStandardMaterial({ color: 0x221b19, roughness: 0.88, vertexColors: true }),
    ahsap: new THREE.MeshStandardMaterial({ color: 0x4a2e20, roughness: 0.93, vertexColors: true }),
    isik: new THREE.MeshStandardMaterial({ color: 0x78451d, roughness: 0.58 }),
    kupa: new THREE.MeshStandardMaterial({ color: 0xffcb62, metalness: 0.62, roughness: 0.32,
      emissiveIntensity: 2.5, vertexColors: true }),
    bayrak: new THREE.MeshStandardMaterial({ roughness: 0.88, side: THREE.DoubleSide })
  };
  // Kulplar, çanak ve ayak aynı altın malzemeyle farklı parlaklıkta görünür.
  malzemeler.kupa.onBeforeCompile = (shader) => {
    shader.fragmentShader = shader.fragmentShader.replace('#include <emissivemap_fragment>',
      '#include <emissivemap_fragment>\n totalEmissiveRadiance *= vColor.rgb;');
  };
  const partiler = {};
  const disliler = [];
  const ekle = (id, geo, konum, aci = 0, ayar = {}) => {
    partiler[id] ??= bosParti();
    birlestir(partiler[id], geo, konum, aci, { kir: id === 'tas', ...ayar });
  };
  const kutu = (id, w, h, d, konum, aci = 0, ton = 1) =>
    ekle(id, new THREE.BoxGeometry(w, h, d), konum, aci, { ton });
  const yuvarlak = (id, ust, alt, h, konum, ton = 1, adet = yuksek ? 24 : 12) => {
    const periyot = id === 'cati' ? CATI_PERIYODU : TAS_PERIYODU;
    const tekrar = Math.max(1, Math.round(Math.PI * (ust + alt) / periyot));
    const catiTekrari = Math.max(1, Math.round(2 * Math.PI * alt / periyot));
    const cevre = (id === 'cati' ? catiTekrari : tekrar) * periyot;
    ekle(id, new THREE.CylinderGeometry(ust, alt, h, adet), konum, 0,
      { tur: 'yuvarlak', periyot, cevre, boy: Math.hypot(h, ust - alt), ton });
  };
  const dis = (x, y, z, aci, w = 1, h = 1, d = 1) => disliler.push({ x, y, z, aci, w, h, d });

  function egimliKaide(w, d, h, artis, konum, aci = 0) {
    const geo = new THREE.BoxGeometry(w, h, d);
    const p = geo.attributes.position;
    for (let i = 0; i < p.count; i++) {
      if (p.getY(i) < 0) p.setXYZ(i, p.getX(i) * (1 + artis / w), p.getY(i), p.getZ(i) * (1 + artis / d));
    }
    geo.computeVertexNormals();
    ekle('tas', geo, konum, aci, { ton: 0.82 });
  }

  function yerel(konum, aci, x, y, z) {
    const s = Math.sin(aci), c = Math.cos(aci);
    return [konum[0] + c * x + s * z, konum[1] + y, konum[2] - s * x + c * z];
  }

  function sur(a, b, ust) {
    const dx = b[0] - a[0], dz = b[1] - a[1];
    const w = Math.hypot(dx, dz);
    const aci = -Math.atan2(dz, dx);
    const merkez = [(a[0] + b[0]) / 2, 0, (a[1] + b[1]) / 2];
    const k = (x, y, z = 0) => yerel(merkez, aci, x, y, z);
    egimliKaide(w, 0.23, 0.52, 0.13, k(0, 0.01), aci);
    kutu('tas', w, ust - 0.22, 0.23, k(0, (ust + 0.22) / 2), aci);
    kutu('tas', w, 0.066, 0.275, k(0, ust - 0.12), aci, 1.18);
    kutu('tas', w, 0.14, 0.13, k(0, ust - 0.015, 0.08), aci);
    const adet = Math.max(2, Math.round(w / (yuksek ? 0.215 : 0.29)));
    for (let i = 0; i < adet; i++) {
      const [x, y, z] = k(((i + 0.5) / adet - 0.5) * w, ust + 0.103, 0.08);
      dis(x, y, z, aci, yuksek ? 1 : 1.23);
    }
  }

  function aciklik(konum, aci, w, h, sicak, cerceve) {
    const sekil = new THREE.Shape();
    sekil.moveTo(-w / 2, -h / 2);
    sekil.lineTo(w / 2, -h / 2);
    sekil.lineTo(w / 2, h / 2 - w * 0.55);
    sekil.quadraticCurveTo(w * 0.42, h / 2 - w * 0.14, 0, h / 2);
    sekil.quadraticCurveTo(-w * 0.42, h / 2 - w * 0.14, -w / 2, h / 2 - w * 0.55);
    sekil.closePath();
    const k = (x, y, z) => yerel(konum, aci, x, y, z);
    if (cerceve) {
      kutu('tas', w + 0.062, 0.031, 0.066, k(0, -h / 2 - 0.009, 0.008), aci, 1.13);
      ekle('karanlik', new THREE.ShapeGeometry(sekil, 2).scale(1.42, 1.11, 1),
        k(0, 0, 0.002), aci, { ton: 0.38 });
    }
    ekle(sicak ? 'isik' : 'karanlik', new THREE.ShapeGeometry(sekil, 2),
      k(0, 0, 0.006), aci, { ton: 0.36 });
  }

  function kule(x, z, r, tepe, cati, konsol, pencereler) {
    yuvarlak('tas', r, r * 1.20, 0.55, [x, 0.025, z], 0.78);
    yuvarlak('tas', r - 0.018, r, tepe - 0.26, [x, (tepe + 0.26) / 2, z]);
    yuvarlak('tas', r * 1.09, r * 1.09, 0.053, [x, 0.28, z], 1.09);
    if (yuksek) yuvarlak('tas', r, r * 1.01, 0.035, [x, tepe - 0.28, z], 1.15);
    for (const [aci, y, acik] of pencereler) {
      const yaricap = r - 0.009;
      aciklik([x + Math.sin(aci) * yaricap, y, z + Math.cos(aci) * yaricap],
        aci, acik ? 0.071 : 0.033, acik ? 0.16 : 0.135, acik, acik);
    }
    if (cati) {
      yuvarlak('tas', r * 1.11, r * 0.98, 0.09, [x, tepe - 0.015, z], 1.16);
      yuvarlak('cati', 0.025, r * 1.17, cati, [x, tepe + cati / 2, z], 1);
      yuvarlak('cati', r * 1.16, r * 1.19, 0.042, [x, tepe + 0.015, z], 0.73);
      yuvarlak('karanlik', 0.01, 0.032, 0.092, [x, tepe + cati + 0.015, z], 1, 8);
    } else {
      const artis = konsol ? 0.075 : 0.045;
      yuvarlak('tas', r + artis, r, 0.12, [x, tepe - 0.12, z], 0.86);
      yuvarlak('tas', r + artis, r + artis, 0.11, [x, tepe - 0.018, z], 1.1);
      const adet = konsol ? (yuksek ? 13 : 9) : (yuksek ? 9 : 6);
      for (let i = 0; i < adet; i++) {
        const a = i * Math.PI * 2 / adet;
        const merkez = r + artis - 0.049;
        dis(x + Math.sin(a) * merkez, tepe + 0.095, z + Math.cos(a) * merkez,
          a, yuksek ? 0.96 : 1.14, 0.91);
        if (konsol) {
          const k = [x + Math.sin(a) * (r + 0.013), tepe - 0.205, z + Math.cos(a) * (r + 0.013)];
          kutu('tas', 0.075, 0.135, 0.12, k, a, 0.76);
          if (yuksek) kutu('tas', 0.083, 0.042, 0.156, [k[0], k[1] + 0.05, k[2]], a, 0.98);
        }
      }
    }
  }

  const koseler = [[-1.31, 1.28], [1.12, 1.36], [1.65, 0.27], [1.03, -1.38],
    [-0.73, -1.54], [-1.60, -0.41]];
  const surTepeleri = [0.96, 0.87, 0.96, 0.91, 0.86, 0.93];
  const onX = (koseler[0][0] + koseler[1][0]) / 2;
  const onZ = (koseler[0][1] + koseler[1][1]) / 2;
  const onAci = -Math.atan2(koseler[1][1] - koseler[0][1], koseler[1][0] - koseler[0][0]);
  const kapiMerkezi = [onX, 0, onZ];
  const kapiYerel = (x, y, z = 0) => yerel(kapiMerkezi, onAci, x, y, z);
  const sol = kapiYerel(-0.45, 0);
  const sag = kapiYerel(0.45, 0);
  sur(koseler[0], [sol[0], sol[2]], surTepeleri[0]);
  sur([sag[0], sag[2]], koseler[1], surTepeleri[0]);
  for (let i = 1; i < koseler.length; i++) sur(koseler[i], koseler[(i + 1) % koseler.length], surTepeleri[i]);
  kule(...koseler[0], 0.31, 1.57, 0.62, false, [[-0.45, 1.25, true], [0.78, 1.12, false]]);
  kule(...koseler[1], 0.355, 1.68, 0, true, [[0.38, 1.23, true], [1.59, 1.12, false]]);
  kule(...koseler[3], 0.29, 1.51, 0.57, false, [[2.42, 1.24, false]]);
  kule(...koseler[4], 0.34, 1.68, 0.63, false, [[-2.18, 1.30, true]]);
  kule(...koseler[5], 0.31, 1.46, 0, false, [[-1.32, 1.13, false]]);

  const kemerR = 0.229;
  const kemerY = 0.515;
  const kemer = yuksek ? 14 : 8;
  const portal = new THREE.Shape();
  portal.moveTo(-0.49, -0.25);
  portal.lineTo(-kemerR, -0.25);
  portal.lineTo(-kemerR, kemerY);
  portal.absarc(0, kemerY, kemerR, Math.PI, 0, true);
  portal.lineTo(kemerR, -0.25);
  portal.lineTo(0.49, -0.25);
  portal.lineTo(0.49, 1.04);
  portal.lineTo(-0.49, 1.04);
  portal.closePath();
  const ekstrude = (sekil, depth) => new THREE.ExtrudeGeometry(sekil,
    { depth, bevelEnabled: false, curveSegments: kemer / 2 });
  ekle('tas', ekstrude(portal, 0.34), kapiYerel(0, 0, -0.18), onAci);
  kutu('tas', 0.98, 0.059, 0.405, kapiYerel(0, 1.043), onAci, 1.14);
  for (const x of [-0.27, 0, 0.27]) dis(...kapiYerel(x, 1.139, 0.134), onAci, 1.05);
  for (const x of [-0.49, 0.49]) {
    const [px, , pz] = kapiYerel(x, 0, 0.045);
    kule(px, pz, 0.178, x < 0 ? 1.24 : 1.28, 0, false, []);
    aciklik(kapiYerel(x, 0.96, 0.222), onAci, 0.034, 0.127, false, false);
  }
  const disKemer = 0.304;
  for (let i = 0; i < kemer; i++) {
    const a = i * Math.PI / kemer + 0.009;
    const b = (i + 1) * Math.PI / kemer - 0.009;
    const tasSekli = new THREE.Shape();
    tasSekli.moveTo(kemerR * Math.cos(a), kemerY + kemerR * Math.sin(a));
    for (const [r, aci] of [[disKemer, a], [disKemer, b], [kemerR, b]]) {
      tasSekli.lineTo(r * Math.cos(aci), kemerY + r * Math.sin(aci));
    }
    tasSekli.closePath();
    ekle('tas', ekstrude(tasSekli, 0.048), kapiYerel(0, 0, 0.151), onAci,
      { ton: [1.18, 1.37, 1.25][i % 3] });
  }
  for (const isaret of [-1, 1]) {
    for (let i = 0; i < 5; i++) {
      kutu('tas', 0.072, 0.098, 0.078, kapiYerel(isaret * 0.267, 0.05 + i * 0.103, 0.163),
        onAci, i % 2 ? 1.26 : 1.12);
    }
  }
  // Ayrı meşe tahtaları kemer yayıyla aynı eğriyi izler.
  const tahtaAdet = yuksek ? 12 : 8;
  const kapiR = 0.233;
  const rast = rastgeleUret(72);
  const tahtaTepe = (x) => kemerY + Math.sqrt(kapiR * kapiR - x * x);
  const tahtaArka = new THREE.Shape();
  tahtaArka.moveTo(-kapiR, -0.23);
  tahtaArka.lineTo(kapiR, -0.23);
  tahtaArka.lineTo(kapiR, kemerY);
  tahtaArka.absarc(0, kemerY, kapiR, 0, Math.PI, false);
  tahtaArka.closePath();
  ekle('karanlik', new THREE.ShapeGeometry(tahtaArka, kemer), kapiYerel(0, 0, -0.075), onAci);
  for (let i = 0; i < tahtaAdet; i++) {
    const a = -kapiR + i * 2 * kapiR / tahtaAdet + 0.0015;
    const b = -kapiR + (i + 1) * 2 * kapiR / tahtaAdet - 0.0015;
    const tahta = new THREE.Shape();
    tahta.moveTo(a, -0.22);
    tahta.lineTo(b, -0.22);
    tahta.lineTo(b, tahtaTepe(b));
    tahta.lineTo((a + b) / 2, tahtaTepe((a + b) / 2));
    tahta.lineTo(a, tahtaTepe(a));
    tahta.closePath();
    ekle('ahsap', new THREE.ShapeGeometry(tahta), kapiYerel(0, 0, -0.057), onAci,
      { ton: 0.64 + rast() * 0.53 });
  }
  for (const y of [0.15, 0.39]) {
    for (const x of [-0.124, 0.124]) {
      kutu('karanlik', 0.194, 0.029, 0.014, kapiYerel(x, y, -0.048), onAci);
      if (yuksek) kutu('karanlik', 0.038, 0.055, 0.018, kapiYerel(x * 1.73, y, -0.046), onAci, 1.4);
    }
  }
  kutu('karanlik', 0.020, 0.62, 0.010, kapiYerel(0, 0.30, -0.049), onAci, 0.7);

  const donjon = [0.04, 0, -0.34];
  const d = (x, y, z) => [donjon[0] + x, y, donjon[2] + z];
  egimliKaide(1.10, 1.05, 0.54, 0.16, d(0, 0.02, 0));
  kutu('tas', 1.08, 2.25, 1.02, d(0, 1.36, 0));
  kutu('tas', 1.16, 0.065, 1.10, d(0, 1.65, 0), 0, 0.94);
  for (const x of [-0.51, 0.51]) {
    for (const z of [-0.48, 0.48]) {
      kutu('tas', 0.23, 0.36, 0.22, d(x, 0.415, z), 0, 0.90);
      kutu('tas', 0.178, 1.55, 0.176, d(x, 1.35, z), 0, 1.13);
      kutu('tas', 0.197, 0.071, 0.194, d(x, 2.125, z), 0, 1.23);
      if (yuksek) {
        for (let i = 0; i < 6; i++) {
          const uzatma = i % 2 ? 0.240 : 0.207;
          kutu('tas', uzatma, 0.045, 0.184, d(x, 0.73 + i * 0.217, z), 0, 1.25);
        }
      }
    }
  }
  kutu('tas', 1.28, 0.074, 1.21, d(0, 2.39, 0), 0, 0.83);
  kutu('tas', 1.36, 0.152, 1.29, d(0, 2.48, 0), 0, 1.17);
  const donjonDisleri = yuksek ? 5 : 4;
  for (let i = 0; i < 4; i++) {
    const aci = i * Math.PI / 2;
    const kenar = i % 2 ? 0.61 : 0.575;
    const merlonHatti = i % 2 ? 1.11 : 1.18;
    for (let j = 0; j < donjonDisleri; j++) {
      const x = (j / (donjonDisleri - 1) - 0.5) * merlonHatti;
      if (i % 2 && (j === 0 || j === donjonDisleri - 1)) continue;
      const [px, y, pz] = yerel(donjon, aci, x, 2.629, kenar);
      dis(px, y, pz, aci, 1.13, 1.10, 1.05);
    }
  }
  aciklik(d(-0.20, 2.13, 0.510), 0, 0.084, 0.222, true, true);
  aciklik(d(0.20, 2.13, 0.510), 0, 0.084, 0.222, true, true);
  aciklik(d(0, 1.40, 0.510), 0, 0.047, 0.21, false, true);
  aciklik(d(0.540, 2.08, 0.01), Math.PI / 2, 0.066, 0.198, false, true);
  aciklik(d(-0.540, 2.08, -0.01), -Math.PI / 2, 0.046, 0.178, false, true);
  aciklik(d(0, 2.08, -0.510), Math.PI, 0.046, 0.178, false, false);

  kutu('tas', 0.35, 0.14, 0.34, d(0, 2.62, -0.02), 0, 1.16);
  kutu('tas', 0.43, 0.052, 0.40, d(0, 2.71, -0.02), 0, 1.27);
  const k = (x, y, z = 0) => d(x, y, z - 0.02);
  yuvarlak('kupa', 0.116, 0.143, 0.058, k(0, 2.761), 0.51);
  yuvarlak('kupa', 0.045, 0.109, 0.059, k(0, 2.815), 0.72);
  yuvarlak('kupa', 0.046, 0.049, 0.115, k(0, 2.897), 0.72);
  const profil = [[0, 2.94, 0.62], [0.05, 2.94, 0.66], [0.10, 2.975, 0.73],
    [0.151, 3.04, 0.82], [0.185, 3.119, 1], [0.196, 3.202, 0.87],
    [0.197, 3.22, 1], [0.174, 3.22, 0.8], [0.160, 3.11, 0.46],
    [0.125, 3.04, 0.36], [0.068, 3.00, 0.31], [0, 3.00, 0.31]];
  const bolumler = yuksek ? 28 : 16;
  const canak = new THREE.LatheGeometry(profil.map(([r, y]) => new THREE.Vector2(r, y)), bolumler);
  ekle('kupa', canak, k(0, 0), 0, { tur: 'yuvarlak', cevre: 1.2, boy: 0.3,
    palet: profil.map(([, , ton]) => ton) });
  for (const isaret of [-1, 1]) {
    const yol = new THREE.CatmullRomCurve3([
      new THREE.Vector3(isaret * 0.179, 3.187, 0), new THREE.Vector3(isaret * 0.261, 3.190, 0),
      new THREE.Vector3(isaret * 0.267, 3.116, 0), new THREE.Vector3(isaret * 0.217, 3.061, 0),
      new THREE.Vector3(isaret * 0.143, 3.033, 0)
    ]);
    ekle('kupa', new THREE.TubeGeometry(yol, yuksek ? 16 : 9, 0.018, yuksek ? 8 : 5, false),
      k(0, 0), 0, { ton: 0.74 });
  }
  const kupaKonumu = new THREE.Vector3(...k(0, 3.10));

  const direk = d(0.36, 2.96, -0.34);
  yuvarlak('karanlik', 0.016, 0.024, 0.86, direk, 1.4, 8);
  yuvarlak('karanlik', 0.011, 0.028, 0.052, [direk[0], 3.39, direk[2]], 1.9, 8);
  const bayrakGeo = new THREE.PlaneGeometry(0.46, 0.237, yuksek ? 13 : 7, yuksek ? 5 : 3);
  const bayrakP = bayrakGeo.attributes.position;
  const bayrakUV = bayrakGeo.attributes.uv;
  bayrakP.setUsage(THREE.DynamicDrawUsage);
  bayrakGeo.attributes.normal.setUsage(THREE.DynamicDrawUsage);
  bayrakGeo.boundingSphere = new THREE.Sphere(new THREE.Vector3(0.23, -0.12, 0), 0.32);
  const bayrak = new THREE.Mesh(bayrakGeo, malzemeler.bayrak);
  bayrak.name = 'Bayrak';
  bayrak.position.set(direk[0] + 0.011, 3.343, direk[2]);
  bayrak.castShadow = golge && yuksek;
  grup.add(bayrak);

  for (const [id, parti] of Object.entries(partiler)) {
    const parca = new THREE.Mesh(partiGeometrisi(THREE, parti), malzemeler[id]);
    parca.name = id;
    parca.castShadow = golge && (id === 'tas' || id === 'cati' || id === 'kupa');
    parca.receiveShadow = golge && id !== 'isik' && id !== 'kupa';
    grup.add(parca);
  }
  const disPartisi = bosParti();
  birlestir(disPartisi, new THREE.BoxGeometry(0.126, 0.139, 0.110), [0, 0, 0], 0, {});
  const disMesh = new THREE.InstancedMesh(partiGeometrisi(THREE, disPartisi), malzemeler.tas, disliler.length);
  disMesh.name = 'Merlonlar';
  disMesh.castShadow = disMesh.receiveShadow = golge;
  const donusum = new THREE.Object3D();
  for (const [i, { x, y, z, aci, w, h, d: derinlik }] of disliler.entries()) {
    donusum.position.set(x, y, z);
    donusum.rotation.y = aci;
    donusum.scale.set(w, h, derinlik);
    donusum.updateMatrix();
    disMesh.setMatrixAt(i, donusum.matrix);
  }
  disMesh.instanceMatrix.needsUpdate = true;
  disMesh.computeBoundingSphere();
  grup.add(disMesh);
  const parcalar = [...grup.children];

  const bal = new THREE.Color(0xffa24e);
  const altin = new THREE.Color(0xffd166);
  function temaUygula(tema = {}) {
    malzemeler.bayrak.color.set(tema.vurgu1 ?? '#bd4151');
    malzemeler.kupa.emissive.set(tema.vurgu2 ?? '#ffd166');
    malzemeler.kupa.color.copy(altin).lerp(malzemeler.kupa.emissive, 0.24);
    malzemeler.isik.emissive.copy(bal).lerp(malzemeler.kupa.emissive, 0.28);
  }

  function guncelle(zamanSn) {
    for (let i = 0; i < bayrakP.count; i++) {
      const u = bayrakUV.getX(i), v = bayrakUV.getY(i);
      const genlik = u * u;
      const y = (v - 1) * (0.237 - 0.055 * u) - 0.041 * u;
      const salinim = Math.sin(u * 9 - zamanSn * 4.7 + v) * 0.069
        + Math.sin(u * 15 - zamanSn * 7.1 - v * 2) * 0.019;
      bayrakP.setXYZ(i, u * 0.46, y + genlik * salinim * 0.15, genlik * salinim);
    }
    bayrakP.needsUpdate = true;
    bayrakGeo.computeVertexNormals();
    malzemeler.isik.emissiveIntensity = 1.34 + 0.09 * Math.sin(zamanSn * 5.3)
      + 0.045 * Math.sin(zamanSn * 13.7 + 0.4);
  }

  temaUygula(secenekler.tema);
  guncelle(0);
  let yokEdildi = false;
  function yokEt() {
    if (yokEdildi) return;
    yokEdildi = true;
    grup.removeFromParent();
    for (const parca of parcalar) {
      parca.removeFromParent();
      parca.geometry.dispose();
    }
    disMesh.dispose();
    for (const malzeme of Object.values(malzemeler)) malzeme.dispose();
    for (const doku of dokular) doku.dispose();
  }

  return { grup, kupaKonumu, odakKonumu: new THREE.Vector3(0, 1.22, 0), guncelle, temaUygula, yokEt };
}
