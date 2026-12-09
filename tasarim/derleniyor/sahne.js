import * as THREE from 'three';

const BOLGELER = [
  { id: 'basvuru', oran: 0 },
  { id: 'kamp', oran: 0.33 },
  { id: 'jam', oran: 0.66 },
  { id: 'odul', oran: 1 }
];

const VARSAYILAN_TEMA = {
  zemin: '#0b0e14',
  murekkep: '#e6edf3',
  vurgu1: '#ff6b4a',
  vurgu2: '#f4c95d',
  su: '#12263a',
  kara: '#28363d'
};

const MAKS_PIKSEL = 1500000;
const DERLE_SURESI = 2.2;

// cubic-bezier(0.22, 1, 0.36, 1) yaklasik ease-out (sekmesiz)
function easeOutExpoYumusak(t) {
  const x = Math.max(0, Math.min(1, t));
  return 1 - Math.pow(1 - x, 4);
}

function aralik(deger, bas, bit) {
  if (bit <= bas) return deger >= bit ? 1 : 0;
  return Math.max(0, Math.min(1, (deger - bas) / (bit - bas)));
}

function renkTon(hex, carpan) {
  const c = new THREE.Color(hex);
  c.multiplyScalar(carpan);
  return c;
}

function renkKaristir(hexA, hexB, oran) {
  return new THREE.Color(hexA).lerp(new THREE.Color(hexB), oran);
}

// 2D deger gurultusu (deterministik)
function hash2(x, z) {
  const n = Math.sin(x * 127.1 + z * 311.7) * 43758.5453123;
  return n - Math.floor(n);
}

function gurultu2D(x, z) {
  const ix = Math.floor(x);
  const iz = Math.floor(z);
  const fx = x - ix;
  const fz = z - iz;
  const ux = fx * fx * (3 - 2 * fx);
  const uz = fz * fz * (3 - 2 * fz);
  const a = hash2(ix, iz);
  const b = hash2(ix + 1, iz);
  const c = hash2(ix, iz + 1);
  const d = hash2(ix + 1, iz + 1);
  return a + (b - a) * ux + (c - a) * uz + (a - b - c + d) * ux * uz;
}

function fbm2D(x, z) {
  let toplam = 0;
  let genlik = 0.5;
  let frekans = 1;
  for (let i = 0; i < 4; i++) {
    toplam += genlik * gurultu2D(x * frekans, z * frekans);
    frekans *= 2.03;
    genlik *= 0.5;
  }
  return toplam;
}

// --- BOLUM: ADA VE BOLGELER ---
function adaYukseklik(x, z) {
  const r = Math.hypot(x, z);
  const aci = Math.atan2(z, x);
  const kiyiSapma =
    (fbm2D(x * 0.22 + 3.1, z * 0.22 - 1.7) - 0.5) * 2.8 +
    Math.sin(aci * 3 + 0.6) * 0.65;
  const kiyiYaricap = 9.4 + kiyiSapma;

  if (r >= kiyiYaricap + 2.4) {
    return -2.4;
  }

  const kiyiOran = 1 - Math.max(0, Math.min(1, r / kiyiYaricap));
  let h = -2.4;
  if (r < kiyiYaricap) {
    h = Math.pow(kiyiOran, 0.72) * 1.9 + (fbm2D(x * 0.35 + 7.2, z * 0.35 + 2.4) - 0.5) * 0.95;
  } else {
    const etek = (r - kiyiYaricap) / 2.4;
    h = -etek * 2.4;
  }

  // 1. Liman (guney-bati): alcak kiyi duzlugu + fener burnu
  const dLiman = Math.hypot(x + 4.8, z - 5.2);
  if (dLiman < 3.4) {
    const k = Math.pow(1 - dLiman / 3.4, 2);
    h = h * (1 - k * 0.65) + 0.42 * (k * 0.65);
  }
  const dFener = Math.hypot(x + 6.3, z - 4.1);
  if (dFener < 2.3) {
    h += Math.pow(1 - dFener / 2.3, 2) * 0.85;
  }

  // 2. Kamp (dogu-guney): hafif yukseltili teras
  const dKamp = Math.hypot(x - 4.6, z - 3.6);
  if (dKamp < 3.6) {
    const k = Math.pow(1 - dKamp / 3.6, 1.8);
    h = h * (1 - k * 0.7) + 1.38 * (k * 0.7);
  }

  // 3. Volkan (kuzey-dogu): koyu koni icin taban yukseltisi
  const dVolkan = Math.hypot(x - 3.6, z + 4.4);
  if (dVolkan < 4.5) {
    h += Math.pow(1 - dVolkan / 4.5, 1.5) * 1.25;
  }

  // 4. Kale (kuzey-bati): en yuksek plato
  const dKale = Math.hypot(x + 3.4, z + 3.4);
  if (dKale < 4.7) {
    const k = Math.pow(1 - dKale / 4.7, 1.35);
    h += k * 3.35;
    if (dKale < 1.85) {
      const duz = Math.pow(1 - dKale / 1.85, 2);
      h = h * (1 - duz * 0.72) + 4.25 * (duz * 0.72);
    }
  }

  return h;
}

function adaGeometrisiOlustur() {
  const halkalar = 18;
  const dilimler = 36;
  const maksR = 12.2;
  const konumlar = [];
  const indeksler = [];

  // Merkez nokta (indeks 0)
  konumlar.push(0, adaYukseklik(0, 0), 0);

  for (let h = 1; h <= halkalar; h++) {
    const r = (h / halkalar) * maksR;
    for (let d = 0; d < dilimler; d++) {
      const aci = (d / dilimler) * Math.PI * 2;
      const x = Math.cos(aci) * r;
      const z = Math.sin(aci) * r;
      konumlar.push(x, adaYukseklik(x, z), z);
    }
  }

  // Ilk halka ucgensel yelpaze
  for (let d = 0; d < dilimler; d++) {
    const mevcut = 1 + d;
    const sonraki = 1 + ((d + 1) % dilimler);
    indeksler.push(0, sonraki, mevcut);
  }

  // Dis halkalar
  for (let h = 1; h < halkalar; h++) {
    const icBas = 1 + (h - 1) * dilimler;
    const disBas = 1 + h * dilimler;
    for (let d = 0; d < dilimler; d++) {
      const d2 = (d + 1) % dilimler;
      const a = icBas + d;
      const b = icBas + d2;
      const c = disBas + d;
      const e = disBas + d2;
      indeksler.push(a, b, c);
      indeksler.push(b, e, c);
    }
  }

  const geo = new THREE.BufferGeometry();
  geo.setAttribute('position', new THREE.Float32BufferAttribute(konumlar, 3));
  geo.setIndex(indeksler);
  const nonIndexed = geo.toNonIndexed();
  geo.dispose();
  nonIndexed.computeVertexNormals();
  return nonIndexed;
}

function adaKur(tema, kalite) {
  const grup = new THREE.Group();
  const geometriler = [];
  const malzemeler = [];
  const opakMalzemeler = [];
  const yuzeyNoktalari = [];

  function geoKaydet(g) {
    geometriler.push(g);
    return g;
  }
  function matKaydet(m, opakYonet = true) {
    malzemeler.push(m);
    if (opakYonet) opakMalzemeler.push(m);
    return m;
  }

  function stdMat(color, roughness, metalness = 0.04, ek) {
    return matKaydet(new THREE.MeshStandardMaterial({ color, flatShading: true, roughness, metalness, ...ek }));
  }

  // Tema tabanli malzemeler
  const karaMat = stdMat(tema.kara, 0.92);
  const kayaMat = stdMat(renkTon(tema.kara, 0.72), 0.95);
  const acikTasMat = stdMat(renkKaristir(tema.kara, tema.murekkep, 0.28), 0.86, 0.06);
  const fenerGovdeMat = stdMat(renkKaristir(tema.kara, tema.murekkep, 0.45), 0.8, 0.05);
  const ahsapMat = stdMat(renkKaristir(tema.kara, tema.vurgu1, 0.16), 0.9, 0.03);
  const agacMat = stdMat(renkKaristir(tema.kara, tema.su, 0.32), 0.92, 0.02);
  const cadirMat = stdMat(renkKaristir(tema.kara, tema.murekkep, 0.34), 0.88, 0.02);
  const vurgu1Mat = stdMat(tema.vurgu1, 0.5, 0.04, { emissive: new THREE.Color(tema.vurgu1), emissiveIntensity: 1.35 });
  const vurgu2Mat = stdMat(tema.vurgu2, 0.35, 0.25, { emissive: new THREE.Color(tema.vurgu2), emissiveIntensity: 1.25 });
  const volkanKayaMat = stdMat(renkTon(tema.kara, 0.52), 0.96);
  const kraterLavMat = stdMat(tema.vurgu1, 0.55, 0.04, { emissive: new THREE.Color(tema.vurgu1), emissiveIntensity: 0.95 });
  const huzmeMat = matKaydet(new THREE.ShaderMaterial({
    uniforms: {
      uRenk: { value: new THREE.Color(tema.vurgu2) },
      uOpaklik: { value: 0.0 }
    },
    vertexShader: /* glsl */ `
      varying vec2 vUv;
      varying vec3 vNorm;
      varying vec3 vGorus;
      void main() {
        vUv = uv;
        vec4 mvPos = modelViewMatrix * vec4(position, 1.0);
        vNorm = normalize(normalMatrix * normal);
        vGorus = normalize(-mvPos.xyz);
        gl_Position = projectionMatrix * mvPos;
      }
    `,
    fragmentShader: /* glsl */ `
      uniform vec3 uRenk;
      uniform float uOpaklik;
      varying vec2 vUv;
      varying vec3 vNorm;
      varying vec3 vGorus;
      void main() {
        float boy = clamp(vUv.y, 0.0, 1.0);
        float ucSonus = pow(boy, 1.85);
        float basYumusak = smoothstep(1.0, 0.88, boy);
        float kenar = pow(abs(dot(normalize(vNorm), normalize(vGorus))), 1.2);
        float alfa = ucSonus * basYumusak * kenar * uOpaklik;
        gl_FragColor = vec4(uRenk, alfa);
      }
    `,
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    side: THREE.FrontSide
  }), false);

  // Ana ada mesh'i
  const adaGeo = geoKaydet(adaGeometrisiOlustur());
  const adaMesh = new THREE.Mesh(adaGeo, karaMat);
  grup.add(adaMesh);

  // Ada yuzeyinden parcacik hedef noktalari ornekle
  const posAttr = adaGeo.getAttribute('position');
  for (let i = 0; i < posAttr.count; i += 3) {
    const ax = posAttr.getX(i), ay = posAttr.getY(i), az = posAttr.getZ(i);
    const bx = posAttr.getX(i + 1), by = posAttr.getY(i + 1), bz = posAttr.getZ(i + 1);
    const cx = posAttr.getX(i + 2), cy = posAttr.getY(i + 2), cz = posAttr.getZ(i + 2);
    if (ay < -0.15 && by < -0.15 && cy < -0.15) continue;
    const ornekSayisi = ay > 1.8 || by > 1.8 ? 5 : 3;
    for (let s = 0; s < ornekSayisi; s++) {
      let u = hash2(i + s * 13.7, ax + cz);
      let v = hash2(i * 1.9 + s * 7.3, az - cx);
      if (u + v > 1) {
        u = 1 - u;
        v = 1 - v;
      }
      const w = 1 - u - v;
      const py = ay * u + by * v + cy * w;
      if (py > -0.05) {
        yuzeyNoktalari.push(
          ax * u + bx * v + cx * w,
          py,
          az * u + bz * v + cz * w
        );
      }
    }
  }

  function hedefEkle(x, y, z, tekrar = 8, dagilim = 0.45) {
    for (let i = 0; i < tekrar; i++) {
      yuzeyNoktalari.push(
        x + (hash2(x + i * 3.1, z) - 0.5) * dagilim,
        y + (hash2(y + i * 5.7, x) - 0.5) * dagilim,
        z + (hash2(z + i * 2.3, y) - 0.5) * dagilim
      );
    }
  }

  // --- BOLGE 1: LIMAN (iskele + fener) ---
  const limanGrup = new THREE.Group();
  const iskeleGeo = geoKaydet(new THREE.BoxGeometry(1.1, 0.14, 3.2));
  const iskele = new THREE.Mesh(iskeleGeo, ahsapMat);
  iskele.position.set(-5.0, 0.34, 7.6);
  iskele.rotation.y = -0.35;
  limanGrup.add(iskele);

  const kazikGeo = geoKaydet(new THREE.CylinderGeometry(0.06, 0.07, 1.1, 5));
  const kazikOfset = [
    [-0.42, -1.2], [0.42, -1.2],
    [-0.42, 0.0], [0.42, 0.0],
    [-0.42, 1.25], [0.42, 1.25]
  ];
  for (const [kx, kz] of kazikOfset) {
    const kazik = new THREE.Mesh(kazikGeo, ahsapMat);
    const cos = Math.cos(-0.35), sin = Math.sin(-0.35);
    kazik.position.set(-5.0 + kx * cos + kz * sin, 0.0, 7.6 - kx * sin + kz * cos);
    limanGrup.add(kazik);
  }

  // Kucuk kayik
  const kayikGeo = geoKaydet(new THREE.ConeGeometry(0.42, 1.35, 5));
  kayikGeo.rotateX(Math.PI / 2);
  kayikGeo.scale(1, 0.48, 1);
  const kayik = new THREE.Mesh(kayikGeo, ahsapMat);
  kayik.position.set(-3.7, 0.1, 8.3);
  kayik.rotation.y = 0.55;
  limanGrup.add(kayik);

  // Fener kulesi
  const fenerX = -6.3;
  const fenerZ = 4.1;
  const fenerY = adaYukseklik(fenerX, fenerZ);
  const fenerGrup = new THREE.Group();
  fenerGrup.position.set(fenerX, fenerY - 0.15, fenerZ);

  const fenerTaban = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.48, 0.72, 2.5, 7)), fenerGovdeMat);
  fenerTaban.position.y = 1.25;
  const fenerBalkon = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.62, 0.56, 0.16, 7)), kayaMat);
  fenerBalkon.position.y = 2.55;
  const fenerCam = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.36, 0.38, 0.58, 7)), vurgu2Mat);
  fenerCam.position.y = 2.9;
  const fenerCati = new THREE.Mesh(geoKaydet(new THREE.ConeGeometry(0.54, 0.65, 7)), kayaMat);
  fenerCati.position.y = 3.5;

  // Donen fener isik huzmesi (ince, kisa, uca dogru sonen ikincil sus)
  const fenerDoner = new THREE.Group();
  fenerDoner.position.y = 2.92;
  const huzmeGeo = geoKaydet(new THREE.ConeGeometry(0.46, 5.2, 12, 1, true));
  huzmeGeo.translate(0, -2.6, 0);
  huzmeGeo.rotateX(Math.PI / 2);
  const huzme1 = new THREE.Mesh(huzmeGeo, huzmeMat);
  const huzme2 = new THREE.Mesh(huzmeGeo, huzmeMat);
  huzme2.rotation.y = Math.PI;
  fenerDoner.add(huzme1, huzme2);

  const fenerIsik = new THREE.PointLight(tema.vurgu2, 0, 14, 1.7);
  fenerIsik.position.set(0, 2.95, 0);

  fenerGrup.add(fenerTaban, fenerBalkon, fenerCam, fenerCati, fenerDoner, fenerIsik);
  limanGrup.add(fenerGrup);
  grup.add(limanGrup);
  hedefEkle(fenerX, fenerY + 1.8, fenerZ, 28, 1.2);
  hedefEkle(-5.0, 0.4, 7.6, 16, 1.4);

  // --- BOLGE 2: KAMP (3 cadir + kamp atesi + kivilcimlar) ---
  const kampX = 4.6;
  const kampZ = 3.6;
  const kampY = adaYukseklik(kampX, kampZ);
  const kampGrup = new THREE.Group();

  const cadirGeo = geoKaydet(new THREE.CylinderGeometry(0.02, 0.85, 1.15, 3));
  const cadirKonumlari = [
    [kampX + 1.45, kampZ - 0.6, 0.7],
    [kampX - 1.35, kampZ - 0.9, -0.5],
    [kampX + 0.55, kampZ + 1.45, 2.1]
  ];
  for (const [cx, cz, rot] of cadirKonumlari) {
    const cy = adaYukseklik(cx, cz);
    const cadir = new THREE.Mesh(cadirGeo, cadirMat);
    cadir.position.set(cx, cy + 0.5, cz);
    cadir.rotation.y = rot;
    kampGrup.add(cadir);
    hedefEkle(cx, cy + 0.6, cz, 14, 0.9);
  }

  // Kamp atesi (odun + tas + alev + isik)
  const atesGrup = new THREE.Group();
  atesGrup.position.set(kampX, kampY, kampZ);
  const odunGeo = geoKaydet(new THREE.CylinderGeometry(0.06, 0.06, 0.85, 5));
  for (let i = 0; i < 3; i++) {
    const odun = new THREE.Mesh(odunGeo, ahsapMat);
    odun.rotation.z = Math.PI / 2;
    odun.rotation.y = (i * Math.PI) / 3;
    odun.position.y = 0.08;
    atesGrup.add(odun);
  }
  const alevGeo = geoKaydet(new THREE.ConeGeometry(0.28, 0.78, 5));
  const alevMesh = new THREE.Mesh(alevGeo, vurgu1Mat);
  alevMesh.position.y = 0.42;
  const kampIsik = new THREE.PointLight(tema.vurgu1, 0, 11, 1.8);
  kampIsik.position.set(0, 0.95, 0);
  atesGrup.add(alevMesh, kampIsik);
  kampGrup.add(atesGrup);

  // Kivilcim parcaciklari (tek Points)
  const kivilcimSayisi = kalite === 'yuksek' ? 22 : 10;
  const kivilcimPos = new Float32Array(kivilcimSayisi * 3);
  const kivilcimFaz = new Float32Array(kivilcimSayisi);
  for (let i = 0; i < kivilcimSayisi; i++) {
    kivilcimFaz[i] = hash2(i * 4.3, 19.1);
  }
  const kivilcimGeo = geoKaydet(new THREE.BufferGeometry());
  kivilcimGeo.setAttribute('position', new THREE.BufferAttribute(kivilcimPos, 3));
  const kivilcimMat = matKaydet(new THREE.PointsMaterial({
    color: tema.vurgu1,
    size: 0.14,
    transparent: true,
    opacity: 0.85,
    depthWrite: false
  }), false);
  const kivilcimPoints = new THREE.Points(kivilcimGeo, kivilcimMat);
  kivilcimPoints.position.set(kampX, kampY + 0.35, kampZ);
  kampGrup.add(kivilcimPoints);
  grup.add(kampGrup);

  // --- BOLGE 3: VOLKAN (koyu kayalik koni + tepede hafif parlayan krater + duman) ---
  const volkanX = 3.6;
  const volkanZ = -4.4;
  const volkanTabanY = adaYukseklik(volkanX, volkanZ) - 0.55;
  const volkanGrup = new THREE.Group();

  const profil = [
    new THREE.Vector2(3.65, 0.0),
    new THREE.Vector2(2.85, 1.15),
    new THREE.Vector2(1.95, 2.4),
    new THREE.Vector2(1.22, 3.55),
    new THREE.Vector2(0.96, 3.6),
    new THREE.Vector2(0.8, 3.25),
    new THREE.Vector2(0.52, 2.72)
  ];
  const hamKoni = new THREE.LatheGeometry(profil, 9);
  const kPos = hamKoni.getAttribute('position');
  for (let i = 0; i < kPos.count; i++) {
    const vx = kPos.getX(i);
    const vy = kPos.getY(i);
    const vz = kPos.getZ(i);
    const r = Math.hypot(vx, vz);
    if (r > 0.6 && vy > 0.1) {
      const aci = Math.atan2(vz, vx);
      const sapma = (hash2(Math.round(aci * 10), Math.round(vy * 4)) - 0.5) * 0.24;
      const olcek = 1 + sapma / Math.max(1.0, r);
      const ySapma = vy > 3.3 ? (hash2(Math.round(aci * 7), 13.1) - 0.5) * 0.16 : 0;
      kPos.setXYZ(i, vx * olcek, vy + ySapma, vz * olcek);
    }
  }
  const volkanKoniGeo = geoKaydet(hamKoni.toNonIndexed());
  hamKoni.dispose();
  volkanKoniGeo.computeVertexNormals();
  const volkanKoni = new THREE.Mesh(volkanKoniGeo, volkanKayaMat);
  volkanKoni.position.set(volkanX, volkanTabanY, volkanZ);
  volkanGrup.add(volkanKoni);

  const lavDisk = new THREE.Mesh(
    geoKaydet(new THREE.CircleGeometry(0.62, 9)),
    kraterLavMat
  );
  lavDisk.rotation.x = -Math.PI / 2;
  lavDisk.position.set(volkanX, volkanTabanY + 2.8, volkanZ);
  volkanGrup.add(lavDisk);

  const volkanIsik = new THREE.PointLight(tema.vurgu1, 0, 5.5, 2.0);
  volkanIsik.position.set(volkanX, volkanTabanY + 3.25, volkanZ);
  volkanGrup.add(volkanIsik);

  // Ara sira yukselen 3-5 duman kuresi
  const dumanSayisi = kalite === 'yuksek' ? 5 : 3;
  const dumanGeo = geoKaydet(new THREE.IcosahedronGeometry(0.34, 1));
  const dumanMat = matKaydet(new THREE.MeshStandardMaterial({
    color: renkKaristir(tema.zemin, tema.murekkep, 0.24),
    flatShading: true,
    transparent: true,
    opacity: 0.28,
    depthWrite: false
  }), false);
  const dumanlar = [];
  for (let i = 0; i < dumanSayisi; i++) {
    const dm = new THREE.Mesh(dumanGeo, dumanMat);
    volkanGrup.add(dm);
    dumanlar.push({
      mesh: dm,
      faz: i / dumanSayisi,
      ofsetX: (hash2(i * 9.1, 2.3) - 0.5) * 0.45,
      ofsetZ: (hash2(4.7, i * 6.3) - 0.5) * 0.45
    });
  }
  grup.add(volkanGrup);
  hedefEkle(volkanX, volkanTabanY + 2.2, volkanZ, 34, 2.1);

  // --- BOLGE 4: KALE (tepede kucuk kale + ustunde parlayan kupa) ---
  const kaleX = -3.4;
  const kaleZ = -3.4;
  const kaleY = adaYukseklik(kaleX, kaleZ);
  const kaleGrup = new THREE.Group();
  kaleGrup.position.set(kaleX, kaleY - 0.15, kaleZ);

  const kaleGovde = new THREE.Mesh(geoKaydet(new THREE.BoxGeometry(2.1, 1.4, 2.1)), acikTasMat);
  kaleGovde.position.y = 0.7;
  kaleGrup.add(kaleGovde);

  const kuleGeo = geoKaydet(new THREE.CylinderGeometry(0.34, 0.38, 2.05, 6));
  const kuleCatiGeo = geoKaydet(new THREE.ConeGeometry(0.46, 0.72, 6));
  const koseKoord = [[-1.02, -1.02], [1.02, -1.02], [-1.02, 1.02], [1.02, 1.02]];
  for (const [kx, kz] of koseKoord) {
    const kule = new THREE.Mesh(kuleGeo, acikTasMat);
    kule.position.set(kx, 1.0, kz);
    const cati = new THREE.Mesh(kuleCatiGeo, kayaMat);
    cati.position.set(kx, 2.38, kz);
    kaleGrup.add(kule, cati);
  }

  const merkezBurc = new THREE.Mesh(geoKaydet(new THREE.BoxGeometry(1.1, 1.2, 1.1)), acikTasMat);
  merkezBurc.position.y = 1.95;
  kaleGrup.add(merkezBurc);

  // Parlayan kupa (kaide + govde + canak + isik)
  const kupaGrup = new THREE.Group();
  kupaGrup.position.y = 2.62;
  const kupaKaide = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.24, 0.3, 0.16, 6)), vurgu2Mat);
  kupaKaide.position.y = 0.08;
  const kupaSap = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.08, 0.1, 0.32, 6)), vurgu2Mat);
  kupaSap.position.y = 0.3;
  const kupaCanak = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.36, 0.18, 0.48, 7)), vurgu2Mat);
  kupaCanak.position.y = 0.66;
  const kupaIsik = new THREE.PointLight(tema.vurgu2, 0, 12, 1.7);
  kupaIsik.position.set(0, 0.85, 0);
  kupaGrup.add(kupaKaide, kupaSap, kupaCanak, kupaIsik);
  kaleGrup.add(kupaGrup);

  grup.add(kaleGrup);
  hedefEkle(kaleX, kaleY + 1.8, kaleZ, 36, 1.6);

  // --- CEVRE DETAYLARI: LOW-POLY CAM AGACLARI VE KAYALAR ---
  const agacKonumlari = [
    [-1.4, 3.8, 0.95], [-2.8, 2.2, 1.1], [1.2, 4.9, 0.85],
    [2.1, 1.4, 1.05], [6.2, 1.1, 0.9], [0.4, -1.8, 1.15],
    [-0.8, -5.2, 0.9], [-5.8, -0.5, 1.0], [5.9, -1.6, 0.85],
    [-2.4, 5.6, 0.8], [2.4, 6.2, 0.85]
  ];
  const govdeGeo = geoKaydet(new THREE.CylinderGeometry(0.08, 0.11, 0.45, 5));
  const yaprakAltGeo = geoKaydet(new THREE.ConeGeometry(0.55, 1.05, 5));
  const yaprakUstGeo = geoKaydet(new THREE.ConeGeometry(0.38, 0.85, 5));
  for (const [ax, az, olcek] of agacKonumlari) {
    const ay = adaYukseklik(ax, az);
    if (ay < 0.2) continue;
    const agac = new THREE.Group();
    agac.position.set(ax, ay - 0.05, az);
    agac.scale.setScalar(olcek);
    const govde = new THREE.Mesh(govdeGeo, ahsapMat);
    govde.position.y = 0.22;
    const y1 = new THREE.Mesh(yaprakAltGeo, agacMat);
    y1.position.y = 0.85;
    const y2 = new THREE.Mesh(yaprakUstGeo, agacMat);
    y2.position.y = 1.42;
    agac.add(govde, y1, y2);
    grup.add(agac);
  }

  const kayaGeo = geoKaydet(new THREE.DodecahedronGeometry(0.48, 0));
  const kayaKonumlari = [
    [-4.1, 1.8, 1.0], [0.9, 2.6, 0.8], [5.4, -0.4, 1.1],
    [-1.6, -1.1, 0.9], [1.6, -6.1, 1.2], [-6.1, -2.5, 0.95]
  ];
  for (const [rx, rz, olcek] of kayaKonumlari) {
    const ry = adaYukseklik(rx, rz);
    if (ry < 0.0) continue;
    const kaya = new THREE.Mesh(kayaGeo, kayaMat);
    kaya.position.set(rx, ry + 0.12, rz);
    kaya.scale.set(olcek, olcek * 0.65, olcek);
    kaya.rotation.set(rx, rz, rx * 0.5);
    grup.add(kaya);
  }

  // Gorunurluk ve isik yonetimi
  let sonOpak = -1;
  function gorunurlukAyarla(p) {
    const k = Math.max(0, Math.min(1, p));
    const olcek = 0.9 + 0.1 * k;
    grup.scale.setScalar(olcek);
    grup.position.y = -0.55 * (1 - k);

    const saydam = k < 0.995;
    if (Math.abs(k - sonOpak) > 0.002) {
      sonOpak = k;
      for (const m of opakMalzemeler) {
        if (m.transparent !== saydam) {
          m.transparent = saydam;
          m.depthWrite = !saydam;
          m.needsUpdate = true;
        }
        m.opacity = k;
      }
      kivilcimMat.opacity = 0.85 * k;
    }
  }

  let hedefIsik = 0;
  function isikSiddetiAyarla(p) {
    hedefIsik = Math.max(0, Math.min(1, p));
    fenerIsik.intensity = 5.2 * hedefIsik;
    kampIsik.intensity = 5.0 * hedefIsik;
    volkanIsik.intensity = 2.8 * hedefIsik;
    kupaIsik.intensity = 4.2 * hedefIsik;
    huzmeMat.uniforms.uOpaklik.value = 0.12 * hedefIsik;
    vurgu1Mat.emissiveIntensity = 0.35 + 1.15 * hedefIsik;
    vurgu2Mat.emissiveIntensity = 0.3 + 1.05 * hedefIsik;
    kraterLavMat.emissiveIntensity = 0.25 + 0.85 * hedefIsik;
  }

  function temaGuncelle(yeniTema) {
    karaMat.color.set(yeniTema.kara);
    kayaMat.color.copy(renkTon(yeniTema.kara, 0.72));
    volkanKayaMat.color.copy(renkTon(yeniTema.kara, 0.52));
    acikTasMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.murekkep, 0.28));
    fenerGovdeMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.murekkep, 0.45));
    ahsapMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.vurgu1, 0.16));
    agacMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.su, 0.32));
    cadirMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.murekkep, 0.34));
    vurgu1Mat.color.set(yeniTema.vurgu1);
    vurgu1Mat.emissive.set(yeniTema.vurgu1);
    kraterLavMat.color.set(yeniTema.vurgu1);
    kraterLavMat.emissive.set(yeniTema.vurgu1);
    vurgu2Mat.color.set(yeniTema.vurgu2);
    vurgu2Mat.emissive.set(yeniTema.vurgu2);
    huzmeMat.uniforms.uRenk.value.set(yeniTema.vurgu2);
    kivilcimMat.color.set(yeniTema.vurgu1);
    dumanMat.color.copy(renkKaristir(yeniTema.zemin, yeniTema.murekkep, 0.24));
    fenerIsik.color.set(yeniTema.vurgu2);
    kampIsik.color.set(yeniTema.vurgu1);
    volkanIsik.color.set(yeniTema.vurgu1);
    kupaIsik.color.set(yeniTema.vurgu2);
  }

  function guncelle(dt, zaman, isikCarpan) {
    // 1. Fener doner (sakin hiz)
    fenerDoner.rotation.y += dt * 0.72;

    // 2. Kamp atesi titrer + kivilcimlar yukselir
    const titresim = 0.88 + Math.sin(zaman * 9.5) * 0.08 + Math.sin(zaman * 16.3) * 0.04;
    kampIsik.intensity = 5.2 * isikCarpan * titresim;
    alevMesh.scale.set(1, 0.92 + Math.sin(zaman * 11.2) * 0.12, 1);

    const kAttr = kivilcimGeo.getAttribute('position');
    for (let i = 0; i < kivilcimSayisi; i++) {
      const t = (zaman * 0.42 + kivilcimFaz[i]) % 1;
      const aci = kivilcimFaz[i] * Math.PI * 2 + zaman * 1.1;
      const r = 0.08 + t * 0.28;
      kAttr.setXYZ(i, Math.cos(aci) * r, t * 1.65, Math.sin(aci) * r);
    }
    kAttr.needsUpdate = true;

    // 3. Volkan kraterinden ara sira yukselen 3-5 duman kuresi
    for (const d of dumanlar) {
      const dongu = (zaman * 0.15 + d.faz) % 1;
      d.mesh.position.set(
        volkanX + d.ofsetX + Math.sin(zaman * 0.55 + d.faz * 6) * 0.22,
        volkanTabanY + 3.2 + dongu * 3.1,
        volkanZ + d.ofsetZ
      );
      const buyume = Math.sin(dongu * Math.PI);
      d.mesh.scale.setScalar(0.32 + buyume * 0.72);
      d.mesh.visible = isikCarpan > 0.2 && buyume > 0.04;
    }
  }

  function temizle() {
    for (const g of geometriler) g.dispose();
    for (const m of malzemeler) m.dispose();
  }

  return {
    grup,
    yuzeyNoktalari,
    temaGuncelle,
    gorunurlukAyarla,
    isikSiddetiAyarla,
    guncelle,
    temizle
  };
}

// --- BOLUM: KAMERA EGRILERI ---
function kameraYoluKur() {
  // 0.00: basvuru (ada tumu alt-sag-orta + ufuk), 0.33: kamp (sag), 0.66: jam/volkan (sag), 1.00: odul/kale (sag)
  const pozisyonEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-18.0, 14.5, 32.0),
    new THREE.Vector3(19.5, 9.8, 16.5),
    new THREE.Vector3(18.5, 11.5, -17.5),
    new THREE.Vector3(-18.0, 12.6, -16.8)
  ], false, 'catmullrom', 0.5);

  // Yatay ekranda yapiyi sag yariya (hero'da alt-sag-ortaya) oturtan bakis hedefleri
  const hedefEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-5.7, 7.2, -3.2),
    new THREE.Vector3(1.5, 2.6, 7.2),
    new THREE.Vector3(6.8, 3.6, -0.8),
    new THREE.Vector3(-0.2, 5.6, -6.9)
  ], false, 'catmullrom', 0.5);

  // Dikey ekranda (aspect < 1) ortalanan gercek odak merkezleri ve mesafe olcekleme dayanaklari
  const odakEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(0.0, 1.5, 0.0),
    new THREE.Vector3(4.6, 1.8, 3.6),
    new THREE.Vector3(3.6, 3.0, -4.4),
    new THREE.Vector3(-3.4, 5.2, -3.4)
  ], false, 'catmullrom', 0.5);

  return { pozisyonEgrisi, hedefEgrisi, odakEgrisi };
}

// --- BOLUM: SU VE FARE DALGALARI ---
function suKur(tema, kalite) {
  const HALKA_SAYISI = 10;
  const seg = kalite === 'yuksek' ? 96 : 44;
  const geo = new THREE.PlaneGeometry(400, 400, seg, seg);
  geo.rotateX(-Math.PI / 2);

  const halkalar = [];
  for (let i = 0; i < HALKA_SAYISI; i++) {
    halkalar.push(new THREE.Vector4(0, 0, -99, 0));
  }
  let halkaIndeks = 0;

  const uniforms = {
    uZaman: { value: 0 },
    uSuRengi: { value: new THREE.Color(tema.su) },
    uZeminRengi: { value: new THREE.Color(tema.zemin) },
    uParlakRenk: { value: new THREE.Color(tema.murekkep) },
    uSisYogunluk: { value: 0.01 },
    uHalkalar: { value: halkalar }
  };

  const vertexShader = /* glsl */ `
    uniform float uZaman;
    uniform vec4 uHalkalar[${HALKA_SAYISI}];
    varying float vYukseklik;
    varying float vHalkaParlak;
    varying float vSisMesafe;

    void main() {
      vec3 p = position;
      float w1 = sin(p.x * 0.28 + uZaman * 0.75) * cos(p.z * 0.24 + uZaman * 0.62) * 0.065;
      float w2 = sin((p.x * 0.42 - p.z * 0.36) + uZaman * 1.05) * 0.038;
      float dalga = w1 + w2;
      float halkaParlak = 0.0;

      #if ${kalite === 'yuksek' ? 1 : 0}
      for (int i = 0; i < ${HALKA_SAYISI}; i++) {
        vec4 h = uHalkalar[i];
        if (h.w > 0.5) {
          float yas = uZaman - h.z;
          if (yas > 0.0 && yas < 2.8) {
            float d = length(p.xz - h.xy);
            float yaricap = yas * 3.4;
            float fark = d - yaricap;
            float zarf = exp(-fark * fark * 0.95) * exp(-yas * 1.25);
            float titresim = sin(fark * 4.4);
            dalga += titresim * zarf * 0.22;
            halkaParlak += max(0.0, titresim) * zarf;
          }
        }
      }
      #endif

      p.y += dalga;
      vYukseklik = dalga;
      vHalkaParlak = min(1.0, halkaParlak);

      vec4 mvPos = modelViewMatrix * vec4(p, 1.0);
      vSisMesafe = length(mvPos.xyz);
      gl_Position = projectionMatrix * mvPos;
    }
  `;

  const fragmentShader = /* glsl */ `
    uniform vec3 uSuRengi;
    uniform vec3 uZeminRengi;
    uniform vec3 uParlakRenk;
    uniform float uSisYogunluk;
    varying float vYukseklik;
    varying float vHalkaParlak;
    varying float vSisMesafe;

    void main() {
      float ton = clamp(vYukseklik * 3.8 + 0.5, 0.0, 1.0);
      vec3 koyuSu = uSuRengi * 0.76;
      vec3 acikSu = mix(uSuRengi, uParlakRenk, 0.14);
      vec3 renk = mix(koyuSu, acikSu, ton);

      // Fare halkasi hafif ay isigi pariltisi
      renk = mix(renk, uParlakRenk, vHalkaParlak * 0.28);

      // FogExp2 uyumlu ufuk sisi
      float sisFaktor = 1.0 - exp(-pow(vSisMesafe * uSisYogunluk, 2.0));
      renk = mix(renk, uZeminRengi, clamp(sisFaktor, 0.0, 1.0));

      gl_FragColor = vec4(renk, 1.0);
    }
  `;

  const mat = new THREE.ShaderMaterial({
    uniforms,
    vertexShader,
    fragmentShader
  });

  const mesh = new THREE.Mesh(geo, mat);
  mesh.position.y = -3.2;

  function yukseklikAyarla(y) {
    mesh.position.y = y;
  }

  function temaGuncelle(yeniTema) {
    uniforms.uSuRengi.value.set(yeniTema.su);
    uniforms.uZeminRengi.value.set(yeniTema.zemin);
    uniforms.uParlakRenk.value.set(yeniTema.murekkep);
  }

  function dalgaEkle(x, z, zaman) {
    if (kalite !== 'yuksek') return;
    halkalar[halkaIndeks].set(x, z, zaman, 1);
    halkaIndeks = (halkaIndeks + 1) % HALKA_SAYISI;
  }

  function sisAyarla(yogunluk) {
    uniforms.uSisYogunluk.value = yogunluk;
  }

  function guncelle(zaman) {
    uniforms.uZaman.value = zaman;
  }

  function temizle() {
    geo.dispose();
    mat.dispose();
  }

  return {
    mesh,
    yukseklikAyarla,
    sisAyarla,
    temaGuncelle,
    dalgaEkle,
    guncelle,
    temizle
  };
}

// --- BOLUM: KOD PARCACIKLARI ---
function metindenPikselOrnekle(kodSatirlari, kodFontu, kutu, ekranW, ekranH, maksSayi) {
  const fontBoyutEslesme = /(\d+(?:\.\d+)?)px/.exec(kodFontu);
  const fontBoyutu = fontBoyutEslesme ? parseFloat(fontBoyutEslesme[1]) : 15;

  const kutuGecerli =
    kutu &&
    Number.isFinite(kutu.width) &&
    Number.isFinite(kutu.height) &&
    kutu.width > 10 &&
    kutu.height > 10;

  const varsayilanSatir = fontBoyutu * 1.55;
  const kutuW = kutuGecerli ? kutu.width : Math.min(520, ekranW * 0.72);
  const kutuH = kutuGecerli
    ? kutu.height
    : Math.max(120, kodSatirlari.length * varsayilanSatir + 16);
  const kutuLeft = kutuGecerli ? kutu.left : (ekranW - kutuW) * 0.5;
  const kutuTop = kutuGecerli ? kutu.top : (ekranH - kutuH) * 0.42;
  const satirYukseklik =
    kutuGecerli && kodSatirlari.length > 0
      ? Math.min(fontBoyutu * 1.85, Math.max(fontBoyutu * 1.15, kutuH / kodSatirlari.length))
      : varsayilanSatir;

  const olcek = 2;
  const cw = Math.max(32, Math.min(2048, Math.ceil(kutuW * olcek)));
  const ch = Math.max(32, Math.min(2048, Math.ceil(kutuH * olcek)));

  const c2d = document.createElement('canvas');
  c2d.width = cw;
  c2d.height = ch;
  const ctx = c2d.getContext('2d', { willReadFrequently: true });
  if (!ctx) return [];

  ctx.clearRect(0, 0, cw, ch);
  ctx.save();
  ctx.scale(olcek, olcek);
  ctx.font = kodFontu;
  ctx.fillStyle = '#ffffff';
  ctx.textBaseline = 'top';

  for (let i = 0; i < kodSatirlari.length; i++) {
    ctx.fillText(String(kodSatirlari[i] ?? ''), 0, i * satirYukseklik);
  }
  ctx.restore();

  const veri = ctx.getImageData(0, 0, cw, ch).data;
  const hamNoktalar = [];
  for (let y = 0; y < ch; y++) {
    const satirOfset = y * cw * 4;
    for (let x = 0; x < cw; x++) {
      if (veri[satirOfset + x * 4 + 3] > 36) {
        hamNoktalar.push(kutuLeft + x / olcek, kutuTop + y / olcek);
      }
    }
  }

  const toplam = hamNoktalar.length / 2;
  if (toplam === 0) return [];

  if (toplam <= maksSayi) {
    return hamNoktalar;
  }

  const secilen = [];
  const adim = toplam / maksSayi;
  for (let i = 0; i < maksSayi; i++) {
    const idx = Math.min(toplam - 1, Math.floor(i * adim)) * 2;
    secilen.push(hamNoktalar[idx], hamNoktalar[idx + 1]);
  }
  return secilen;
}

function parcacikSistemiKur(ayarlar, adaYuzeyNoktalari) {
  const { tema, kalite, kodSatirlari, kodFontu } = ayarlar;
  const maksSayi = kalite === 'yuksek' ? 11500 : 2800;

  let geo = new THREE.BufferGeometry();
  const uniforms = {
    uGecen: { value: 0 },
    uRenk: { value: new THREE.Color(tema.murekkep) },
    uVurguRenk: { value: new THREE.Color(tema.vurgu2) },
    uNoktaBoyut: { value: kalite === 'yuksek' ? 2.8 : 3.4 }
  };

  const vertexShader = /* glsl */ `
    attribute vec3 aHedef;
    attribute vec3 aTohum;
    uniform float uGecen;
    uniform float uNoktaBoyut;
    varying float vAlfa;
    varying float vGirdap;

    void main() {
      // 0 - 150ms: metin olarak sabit durus
      float bas = 0.15 + aTohum.x * 0.22;
      float sure = 1.62;
      float t = clamp((uGecen - bas) / sure, 0.0, 1.0);
      // ease-out (cubic-bezier(.22, 1, .36, 1) esdegeri, sekmesiz)
      float e = 1.0 - pow(1.0 - t, 4.0);

      vec3 pos = mix(position, aHedef, e);

      // Girdap donusu ve yumusak dagilma (basta ve sonda 0)
      float zarf = sin(e * 3.14159265);
      float aci = zarf * (2.15 + aTohum.y * 1.45);
      float cs = cos(aci);
      float sn = sin(aci);

      vec3 merkez = vec3(0.0, 1.4, 0.0);
      vec3 goreli = pos - merkez;
      vec3 donmus = vec3(
        goreli.x * cs - goreli.z * sn,
        goreli.y + zarf * aTohum.z * 0.85,
        goreli.x * sn + goreli.z * cs
      );
      pos = merkez + donmus + normalize(goreli + vec3(0.001)) * (zarf * aTohum.z * 0.65);

      // Sonus: 1650ms - 2150ms
      float sonusT = clamp((uGecen - 1.65) / 0.5, 0.0, 1.0);
      float sonusE = 1.0 - pow(1.0 - sonusT, 3.0);
      vAlfa = 1.0 - sonusE;
      vGirdap = zarf;

      vec4 mvPos = modelViewMatrix * vec4(pos, 1.0);
      gl_Position = projectionMatrix * mvPos;
      float metinBoyut = uNoktaBoyut * 0.85;
      float dunyaBoyut = uNoktaBoyut * clamp(28.0 / max(4.0, -mvPos.z), 0.75, 1.85);
      gl_PointSize = mix(metinBoyut, dunyaBoyut, smoothstep(0.0, 0.25, e));
    }
  `;

  const fragmentShader = /* glsl */ `
    uniform vec3 uRenk;
    uniform vec3 uVurguRenk;
    varying float vAlfa;
    varying float vGirdap;

    void main() {
      vec2 uv = gl_PointCoord - 0.5;
      float d = length(uv);
      if (d > 0.5) discard;
      float kenar = smoothstep(0.5, 0.18, d);
      vec3 renk = mix(uRenk, uVurguRenk, vGirdap * 0.22);
      gl_FragColor = vec4(renk, kenar * vAlfa);
    }
  `;

  const mat = new THREE.ShaderMaterial({
    uniforms,
    vertexShader,
    fragmentShader,
    transparent: true,
    depthWrite: false
  });

  const points = new THREE.Points(geo, mat);
  points.visible = false;
  points.frustumCulled = false;

  const geciciSag = new THREE.Vector3();
  const geciciYukari = new THREE.Vector3();
  const geciciIleri = new THREE.Vector3();
  const geciciMerkez = new THREE.Vector3();

  function hazirla(kutu, kamera, tuvalKutu) {
    const tLeft = tuvalKutu ? tuvalKutu.left : 0;
    const tTop = tuvalKutu ? tuvalKutu.top : 0;
    const w = Math.max(1, (tuvalKutu && tuvalKutu.width) || window.innerWidth || 1);
    const h = Math.max(1, (tuvalKutu && tuvalKutu.height) || window.innerHeight || 1);
    const pikseller = metindenPikselOrnekle(kodSatirlari, kodFontu, kutu, w, h, maksSayi);
    const adet = pikseller.length / 2;

    if (adet === 0) {
      points.visible = false;
      return;
    }

    const baslangic = new Float32Array(adet * 3);
    const hedef = new Float32Array(adet * 3);
    const tohum = new Float32Array(adet * 3);

    // Kameranin 5 birim onundeki ekrani tam kaplayan duzleme bire bir izdusum
    kamera.updateMatrixWorld();
    geciciSag.setFromMatrixColumn(kamera.matrixWorld, 0).normalize();
    geciciYukari.setFromMatrixColumn(kamera.matrixWorld, 1).normalize();
    geciciIleri.setFromMatrixColumn(kamera.matrixWorld, 2).negate().normalize();
    const duzlemMesafe = 5.0;
    const yariH = duzlemMesafe * Math.tan(THREE.MathUtils.degToRad(kamera.fov * 0.5));
    const yariW = yariH * kamera.aspect;
    geciciMerkez.copy(kamera.position).addScaledVector(geciciIleri, duzlemMesafe);

    const hedefSayisi = Math.max(1, Math.floor(adaYuzeyNoktalari.length / 3));

    for (let i = 0; i < adet; i++) {
      const px = pikseller[i * 2];
      const py = pikseller[i * 2 + 1];

      const ndcX = ((px - tLeft) / w) * 2 - 1;
      const ndcY = -((py - tTop) / h) * 2 + 1;
      const ox = ndcX * yariW;
      const oy = ndcY * yariH;

      baslangic[i * 3] = geciciMerkez.x + geciciSag.x * ox + geciciYukari.x * oy;
      baslangic[i * 3 + 1] = geciciMerkez.y + geciciSag.y * ox + geciciYukari.y * oy;
      baslangic[i * 3 + 2] = geciciMerkez.z + geciciSag.z * ox + geciciYukari.z * oy;

      // Karisik deterministik indeks ile ada yuzeyine dagit
      const hIdx = Math.floor(hash2(i * 1.37, adet * 0.13) * hedefSayisi) * 3;
      hedef[i * 3] = adaYuzeyNoktalari[hIdx] ?? 0;
      hedef[i * 3 + 1] = adaYuzeyNoktalari[hIdx + 1] ?? 0.5;
      hedef[i * 3 + 2] = adaYuzeyNoktalari[hIdx + 2] ?? 0;

      tohum[i * 3] = hash2(i * 0.73, 11.4);
      tohum[i * 3 + 1] = hash2(i * 2.19, 3.7) - 0.5;
      tohum[i * 3 + 2] = (hash2(i * 5.13, 8.9) - 0.35) * 2.4;
    }

    const yeniGeo = new THREE.BufferGeometry();
    yeniGeo.setAttribute('position', new THREE.BufferAttribute(baslangic, 3));
    yeniGeo.setAttribute('aHedef', new THREE.BufferAttribute(hedef, 3));
    yeniGeo.setAttribute('aTohum', new THREE.BufferAttribute(tohum, 3));

    geo.dispose();
    geo = yeniGeo;
    points.geometry = geo;
    uniforms.uGecen.value = 0;
    points.visible = true;
  }

  function ilerlemeAyarla(gecenSn) {
    uniforms.uGecen.value = gecenSn;
  }

  function gizle() {
    points.visible = false;
  }

  function temaGuncelle(yeniTema) {
    uniforms.uRenk.value.set(yeniTema.murekkep);
    uniforms.uVurguRenk.value.set(yeniTema.vurgu2);
  }

  function dprAyarla(dpr) {
    uniforms.uNoktaBoyut.value = (kalite === 'yuksek' ? 2.4 : 3.0) * Math.max(1, dpr);
  }

  function temizle() {
    geo.dispose();
    mat.dispose();
  }

  return {
    points,
    hazirla,
    ilerlemeAyarla,
    dprAyarla,
    gizle,
    temaGuncelle,
    temizle
  };
}

export async function sahneyiKur(canvas, ayarlar = {}) {
  if (!canvas || typeof canvas.getContext !== 'function') {
    throw new Error('webgl-yok');
  }

  const kalite = ayarlar.kalite === 'dusuk' ? 'dusuk' : 'yuksek';
  const gl2 = canvas.getContext('webgl2', {
    antialias: kalite === 'yuksek',
    alpha: false,
    depth: true,
    powerPreference: 'high-performance'
  });

  if (!gl2) {
    throw new Error('webgl-yok');
  }

  let tema = { ...VARSAYILAN_TEMA, ...(ayarlar.tema || {}) };
  const kodSatirlari = Array.isArray(ayarlar.kodSatirlari) && ayarlar.kodSatirlari.length > 0
    ? ayarlar.kodSatirlari
    : ['const dunya = new Ada();', 'dunya.derle();'];
  const kodFontu = ayarlar.kodFontu || '500 15px "JetBrains Mono", monospace';

  const renderer = new THREE.WebGLRenderer({
    canvas,
    context: gl2,
    antialias: kalite === 'yuksek',
    alpha: false,
    powerPreference: 'high-performance'
  });
  renderer.outputColorSpace = THREE.SRGBColorSpace;
  renderer.toneMapping = THREE.ACESFilmicToneMapping;
  renderer.toneMappingExposure = 1.05;

  const sahne = new THREE.Scene();
  sahne.background = new THREE.Color(tema.zemin);
  sahne.fog = new THREE.FogExp2(tema.zemin, 0.01);

  const kamera = new THREE.PerspectiveCamera(42, 1, 0.2, 550);
  const { pozisyonEgrisi, hedefEgrisi, odakEgrisi } = kameraYoluKur();
  const geciciPoz = new THREE.Vector3();
  const geciciHedef = new THREE.Vector3();
  const geciciOdak = new THREE.Vector3();

  // Zayif ay isigi + ortam isigi (gece, sakin diorama)
  const ortamIsigi = new THREE.HemisphereLight('#9fb4d4', tema.zemin, 0.55);
  const ayIsigi = new THREE.DirectionalLight('#c9d8f0', 0.85);
  ayIsigi.position.set(-14, 24, 10);
  const arkaDolgu = new THREE.DirectionalLight('#6b82a8', 0.25);
  arkaDolgu.position.set(16, 10, -14);
  sahne.add(ortamIsigi, ayIsigi, arkaDolgu);

  // Alt sistemler
  const ada = adaKur(tema, kalite);
  ada.grup.visible = false;
  sahne.add(ada.grup);

  const su = suKur(tema, kalite);
  su.mesh.visible = false;
  sahne.add(su.mesh);

  const parcaciklar = parcacikSistemiKur(
    { tema, kalite, kodSatirlari, kodFontu },
    ada.yuzeyNoktalari
  );
  sahne.add(parcaciklar.points);

  // Durum degiskenleri
  let durum = 'bekliyor'; // 'bekliyor' | 'derleniyor' | 'hazir'
  let hedefOran = 0;
  let mevcutOran = 0;
  let derleBaslangic = 0;
  let derleSozu = null;
  let derleCoz = null;
  let duraklatildi = false;
  let yokEdildi = false;
  let rafId = null;
  let sonZaman = 0;
  let toplamSure = 0;

  // Raycast (fare dalgalari icin y = 0 duzlemi)
  const isin = new THREE.Raycaster();
  const fareNdc = new THREE.Vector2();
  const suDuzlemi = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0);
  const kesisimNoktasi = new THREE.Vector3();
  const sonDalgaKonum = new THREE.Vector2(9999, 9999);
  let sonDalgaZamani = -1;

  function kameraKonumla(oran) {
    const t = Math.max(0, Math.min(1, oran));
    const aspect = Math.max(0.3, kamera.aspect || 1);
    const mesafeCarpan = Math.max(1, 1.25 / aspect);
    const dikeyKarisim = 1 - aralik(aspect, 0.72, 1.0);

    pozisyonEgrisi.getPointAt(t, geciciPoz);
    hedefEgrisi.getPointAt(t, geciciHedef);
    odakEgrisi.getPointAt(t, geciciOdak);

    geciciPoz.sub(geciciOdak).multiplyScalar(mesafeCarpan).add(geciciOdak);
    geciciHedef.lerp(geciciOdak, dikeyKarisim);

    kamera.position.copy(geciciPoz);
    kamera.lookAt(geciciHedef);
    kamera.updateMatrixWorld();
  }

  function boyutGuncelle() {
    if (yokEdildi) return;
    const w = Math.max(1, window.innerWidth || canvas.clientWidth || 1);
    const h = Math.max(1, window.innerHeight || canvas.clientHeight || 1);
    const maxDpr = kalite === 'yuksek' ? 1.5 : 1;
    let dpr = Math.min(window.devicePixelRatio || 1, maxDpr);
    const toplamPiksel = w * h * dpr * dpr;
    if (toplamPiksel > MAKS_PIKSEL) {
      dpr = Math.sqrt(MAKS_PIKSEL / (w * h));
    }
    renderer.setPixelRatio(dpr);
    renderer.setSize(w, h, false);
    parcaciklar.dprAyarla(dpr);
    kamera.aspect = w / h;
    kamera.updateProjectionMatrix();

    const mesafeCarpan = Math.max(1, 1.25 / Math.max(0.3, kamera.aspect));
    const sisYogunluk = 0.01 / mesafeCarpan;
    sahne.fog.density = sisYogunluk;
    su.sisAyarla(sisYogunluk);
    if (durum !== 'derleniyor') {
      kameraKonumla(mevcutOran);
    }
  }

  function temaUygula(yeniTema) {
    if (yokEdildi || !yeniTema) return;
    tema = { ...tema, ...yeniTema };
    sahne.background.set(tema.zemin);
    sahne.fog.color.set(tema.zemin);
    renderer.setClearColor(tema.zemin, 1);
    ortamIsigi.groundColor.set(tema.zemin);
    ada.temaGuncelle(tema);
    su.temaGuncelle(tema);
    parcaciklar.temaGuncelle(tema);
    if (durum === 'bekliyor' && !duraklatildi && !document.hidden) {
      renderer.render(sahne, kamera);
    }
  }

  function bitmisDurumaGec() {
    durum = 'hazir';
    mevcutOran = hedefOran;
    kameraKonumla(mevcutOran);
    ada.grup.visible = true;
    ada.gorunurlukAyarla(1);
    ada.isikSiddetiAyarla(1);
    su.mesh.visible = true;
    su.yukseklikAyarla(0);
    parcaciklar.gizle();
    ada.guncelle(0, toplamSure, 1);
    su.guncelle(toplamSure);
    if (derleCoz) {
      const coz = derleCoz;
      derleCoz = null;
      derleSozu = null;
      coz();
    }
  }

  function kareCiz(simdiMs) {
    rafId = null;
    if (yokEdildi || duraklatildi || document.hidden) return;

    const dt = sonZaman > 0 ? Math.min(0.05, (simdiMs - sonZaman) * 0.001) : 0.016;
    sonZaman = simdiMs;
    toplamSure += dt;

    if (durum === 'bekliyor') {
      renderer.render(sahne, kamera);
      return;
    }

    if (durum === 'derleniyor') {
      const gecen = Math.max(0, (simdiMs - derleBaslangic) * 0.001);
      const p = Math.min(1, gecen / DERLE_SURESI);

      parcaciklar.ilerlemeAyarla(gecen, DERLE_SURESI);

      // Ada belirmesi: 1200ms - 1950ms
      const adaP = easeOutExpoYumusak(aralik(gecen, 1.2, 1.95));
      ada.grup.visible = adaP > 0.001;
      ada.gorunurlukAyarla(adaP);

      // Su yukselisi: 1400ms - 2150ms (son %20'de bitirir)
      const suP = easeOutExpoYumusak(aralik(gecen, 1.4, 2.15));
      su.mesh.visible = suP > 0.001;
      su.yukseklikAyarla(-3.2 * (1 - suP));

      // Ada isiklari: ada belirdikten sonra 1850ms - 2200ms
      const isikP = easeOutExpoYumusak(aralik(gecen, 1.85, 2.2));
      ada.isikSiddetiAyarla(isikP);

      ada.guncelle(dt, toplamSure, isikP);
      su.guncelle(toplamSure);

      if (p >= 1) {
        bitmisDurumaGec();
      }
    } else if (durum === 'hazir') {
      const yumusak = 1 - Math.exp(-5.0 * dt);
      mevcutOran += (hedefOran - mevcutOran) * yumusak;
      if (Math.abs(hedefOran - mevcutOran) < 0.0001) {
        mevcutOran = hedefOran;
      }
      kameraKonumla(mevcutOran);
      ada.guncelle(dt, toplamSure, 1);
      su.guncelle(toplamSure);
    }

    renderer.render(sahne, kamera);
    rafId = window.requestAnimationFrame(kareCiz);
  }

  function donguyuBaslat() {
    if (yokEdildi || duraklatildi || document.hidden || rafId !== null) return;
    sonZaman = 0;
    rafId = window.requestAnimationFrame(kareCiz);
  }

  function donguyuDurdur() {
    if (rafId !== null) {
      window.cancelAnimationFrame(rafId);
      rafId = null;
    }
  }

  function fareHareketi(e) {
    if (kalite !== 'yuksek' || e.pointerType !== 'mouse' || durum !== 'hazir' || duraklatildi) {
      return;
    }
    const w = window.innerWidth || 1;
    const h = window.innerHeight || 1;
    fareNdc.set((e.clientX / w) * 2 - 1, -(e.clientY / h) * 2 + 1);
    isin.setFromCamera(fareNdc, kamera);
    if (isin.ray.intersectPlane(suDuzlemi, kesisimNoktasi)) {
      const uzaklikMerkez = Math.hypot(kesisimNoktasi.x, kesisimNoktasi.z);
      if (uzaklikMerkez > 58) return;
      const adim = Math.hypot(
        kesisimNoktasi.x - sonDalgaKonum.x,
        kesisimNoktasi.z - sonDalgaKonum.y
      );
      if (adim >= 0.7 && toplamSure - sonDalgaZamani >= 0.09) {
        su.dalgaEkle(kesisimNoktasi.x, kesisimNoktasi.z, toplamSure);
        sonDalgaKonum.set(kesisimNoktasi.x, kesisimNoktasi.z);
        sonDalgaZamani = toplamSure;
      }
    }
  }

  function gorunurlukDegisti() {
    if (document.hidden) {
      donguyuDurdur();
    } else if (!duraklatildi && !yokEdildi && durum !== 'bekliyor') {
      donguyuBaslat();
    }
  }

  window.addEventListener('resize', boyutGuncelle, { passive: true });
  window.addEventListener('visibilitychange', gorunurlukDegisti);
  if (kalite === 'yuksek') {
    window.addEventListener('pointermove', fareHareketi, { passive: true });
  }

  // Ilk kurulum: yalniz tema.zemin renginde siyah/gece ekran
  boyutGuncelle();
  kameraKonumla(0);
  renderer.setClearColor(tema.zemin, 1);
  renderer.render(sahne, kamera);

  function derle({ kutu } = {}) {
    if (yokEdildi) return Promise.resolve();
    if (durum === 'hazir') return Promise.resolve();
    if (durum === 'derleniyor' && derleSozu) return derleSozu;

    derleSozu = new Promise((resolve) => {
      derleCoz = resolve;
    });

    durum = 'derleniyor';
    mevcutOran = hedefOran;
    boyutGuncelle();
    kameraKonumla(mevcutOran);
    const tuvalKutu = typeof canvas.getBoundingClientRect === 'function'
      ? canvas.getBoundingClientRect()
      : null;
    parcaciklar.hazirla(kutu, kamera, tuvalKutu);
    derleBaslangic = performance.now();
    if (!duraklatildi && !document.hidden) {
      renderer.render(sahne, kamera);
    }
    donguyuBaslat();

    return derleSozu;
  }

  function atla() {
    if (yokEdildi) return;
    bitmisDurumaGec();
    if (!duraklatildi && !document.hidden) {
      renderer.render(sahne, kamera);
      donguyuBaslat();
    }
  }

  function ilerle(oran) {
    if (yokEdildi) return;
    const temiz = Number(oran);
    if (!Number.isFinite(temiz)) return;
    hedefOran = Math.max(0, Math.min(1, temiz));
  }

  function duraklat() {
    duraklatildi = true;
    donguyuDurdur();
  }

  function devamEt() {
    if (yokEdildi) return;
    duraklatildi = false;
    if (!document.hidden && durum !== 'bekliyor') {
      donguyuBaslat();
    }
  }

  function yokEt() {
    if (yokEdildi) return;
    yokEdildi = true;
    donguyuDurdur();
    window.removeEventListener('resize', boyutGuncelle);
    window.removeEventListener('visibilitychange', gorunurlukDegisti);
    if (kalite === 'yuksek') {
      window.removeEventListener('pointermove', fareHareketi);
    }
    if (derleCoz) {
      const coz = derleCoz;
      derleCoz = null;
      derleSozu = null;
      coz();
    }
    ada.temizle();
    su.temizle();
    parcaciklar.temizle();
    renderer.dispose();
  }

  return {
    bolgeler: BOLGELER.map((b) => ({ ...b })),
    derle,
    atla,
    ilerle,
    temaUygula,
    duraklat,
    devamEt,
    yokEt
  };
}
