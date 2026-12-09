import * as THREE from 'three';
import { EffectComposer } from 'three/addons/postprocessing/EffectComposer.js';
import { RenderPass } from 'three/addons/postprocessing/RenderPass.js';
import { UnrealBloomPass } from 'three/addons/postprocessing/UnrealBloomPass.js';
import { OutputPass } from 'three/addons/postprocessing/OutputPass.js';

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
const HARITA_BOYUT = 34.0;
const AY_YON = new THREE.Vector3(-24, 22, -32).normalize();

function easeOutExpoYumusak(t) {
  const x = Math.max(0, Math.min(1, t));
  return 1 - Math.pow(1 - x, 4);
}

function aralik(deger, bas, bit) {
  if (bit <= bas) return deger >= bit ? 1 : 0;
  return Math.max(0, Math.min(1, (deger - bas) / (bit - bas)));
}

function yumusakAdim(kenar0, kenar1, x) {
  const t = aralik(x, kenar0, kenar1);
  return t * t * (3 - 2 * t);
}

function renkTon(hex, carpan) {
  return new THREE.Color(hex).multiplyScalar(carpan);
}

function renkKaristir(hexA, hexB, oran) {
  return new THREE.Color(hexA).lerp(new THREE.Color(hexB), oran);
}

function temaPaleti(tema) {
  return {
    tepe: renkKaristir(tema.zemin, '#060c1c', 0.4),
    ufuk: renkKaristir(tema.su, '#1d3457', 0.5),
    ayParilti: renkKaristir('#7eaee8', tema.murekkep, 0.25),
    derinSu: renkKaristir(tema.su, '#0a1c34', 0.42),
    sigSu: renkKaristir(tema.su, '#1e5874', 0.58),
    kopuk: renkKaristir('#cce2f5', tema.murekkep, 0.35),
    ortamUst: renkKaristir('#6088c4', tema.murekkep, 0.14),
    ortamAlt: renkKaristir(tema.zemin, '#1f2b42', 0.55)
  };
}

// 2D deterministik deger gurultusu ve fBM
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

// Non-indexed geometrileri tek BufferGeometry'de birlestir (draw call tasarrufu)
function geometriBirlestir(list) {
  const parcalar = list.map((g) => {
    const ni = g.index ? g.toNonIndexed() : g.clone();
    if (!ni.getAttribute('normal')) ni.computeVertexNormals();
    return ni;
  });
  let toplamVert = 0;
  let uvVar = true;
  for (const g of parcalar) {
    toplamVert += g.getAttribute('position').count;
    if (!g.getAttribute('uv')) uvVar = false;
  }
  const pos = new Float32Array(toplamVert * 3);
  const norm = new Float32Array(toplamVert * 3);
  const uvs = uvVar ? new Float32Array(toplamVert * 2) : null;
  let pOfs = 0;
  let uOfs = 0;
  for (const g of parcalar) {
    const pa = g.getAttribute('position').array;
    const na = g.getAttribute('normal').array;
    pos.set(pa, pOfs);
    norm.set(na, pOfs);
    pOfs += pa.length;
    if (uvs) {
      const ua = g.getAttribute('uv').array;
      uvs.set(ua, uOfs);
      uOfs += ua.length;
    }
    g.dispose();
  }
  const sonuc = new THREE.BufferGeometry();
  sonuc.setAttribute('position', new THREE.BufferAttribute(pos, 3));
  sonuc.setAttribute('normal', new THREE.BufferAttribute(norm, 3));
  if (uvs) sonuc.setAttribute('uv', new THREE.BufferAttribute(uvs, 2));
  return sonuc;
}

// --- BOLUM: ARAZI YUKSEKLIK FONKSIYONU ---
function heightAt(x, z) {
  const r = Math.hypot(x, z);
  const aci = Math.atan2(z, x);

  // Acisal organik kiyi + fBM bozulma
  let kiyiR =
    9.5 +
    Math.sin(aci * 2 + 0.45) * 0.85 +
    Math.sin(aci * 3 - 1.1) * 0.65 +
    (fbm2D(x * 0.2 + 3.1, z * 0.2 - 1.7) - 0.5) * 2.9;

  // Liman tarafinda iceri giren kucuk koy (guney-bati)
  const dKoy = Math.hypot(x + 4.3, z - 7.3);
  if (dKoy < 3.4) {
    kiyiR -= (1 - yumusakAdim(0, 3.4, dKoy)) * 2.35;
  }

  const etekGenis = 4.2;
  if (r >= kiyiR + etekGenis) {
    return -2.5;
  }

  let h;
  if (r < kiyiR) {
    const icOran = 1 - r / Math.max(0.5, kiyiR);
    const temel = Math.pow(icOran, 0.66) * 2.15;
    const engebe = (fbm2D(x * 0.34 + 7.2, z * 0.34 + 2.4) - 0.48) * 1.15 * Math.min(1, icOran * 2.6);
    h = temel + engebe;
  } else {
    const t = yumusakAdim(0, etekGenis, r - kiyiR);
    h = -2.5 * t;
  }

  // Koy tabani su altinda hafif oyuk kalsin
  if (dKoy < 2.9) {
    const k = 1 - yumusakAdim(0, 2.9, dKoy);
    h = h * (1 - k * 0.7) - 0.95 * (k * 0.7);
  }

  // 1. Liman fener burnu (guney-bati)
  const dFener = Math.hypot(x + 6.2, z - 3.9);
  if (dFener < 2.7) {
    const k = 1 - yumusakAdim(0, 2.7, dFener);
    h += k * 1.15;
    if (dFener < 1.1) {
      const duz = 1 - yumusakAdim(0, 1.1, dFener);
      h = h * (1 - duz * 0.65) + 1.55 * (duz * 0.65);
    }
  }

  // 2. Kamp duzlugu (dogu-guney)
  const dKamp = Math.hypot(x - 4.6, z - 3.5);
  if (dKamp < 3.7) {
    const k = 1 - yumusakAdim(0, 3.7, dKamp);
    h = h * (1 - k * 0.82) + 1.38 * (k * 0.82);
  }

  // 3. Volkan konisi + krater cukuru (kuzey-dogu)
  const dVolkan = Math.hypot(x - 3.6, z + 4.3);
  if (dVolkan < 4.9) {
    const k = Math.pow(1 - dVolkan / 4.9, 1.15);
    const puruz = (fbm2D(x * 0.9 + 1.3, z * 0.9 - 4.1) - 0.5) * 0.45 * k;
    h += k * 4.65 + puruz;
    // Krater cukuru (tepeyi iceri buk)
    if (dVolkan < 1.65) {
      const krater = 1 - yumusakAdim(0.25, 1.65, dVolkan);
      h -= krater * 2.55;
    }
  }

  // 4. Kale platosu (kuzey-bati)
  const dKale = Math.hypot(x + 3.4, z + 3.4);
  if (dKale < 4.8) {
    const k = Math.pow(1 - dKale / 4.8, 1.25);
    h += k * 3.2;
    if (dKale < 2.25) {
      const duz = 1 - yumusakAdim(0.9, 2.25, dKale);
      h = h * (1 - duz * 0.85) + 4.2 * (duz * 0.85);
    }
  }

  return Math.max(-2.5, h);
}

// 128x128 yukseklik haritasi DataTexture (su shader'inda kiyi kopugu ve derinlik icin)
function yukseklikDokusuOlustur() {
  const boyut = 128;
  const veri = new Uint8Array(boyut * boyut * 4);
  for (let iz = 0; iz < boyut; iz++) {
    const z = (iz / (boyut - 1) - 0.5) * HARITA_BOYUT;
    for (let ix = 0; ix < boyut; ix++) {
      const x = (ix / (boyut - 1) - 0.5) * HARITA_BOYUT;
      const h = heightAt(x, z);
      const norm = Math.max(0, Math.min(1, (h + 3.0) / 10.0));
      const v = Math.round(norm * 255);
      const idx = (iz * boyut + ix) * 4;
      veri[idx] = v;
      veri[idx + 1] = v;
      veri[idx + 2] = v;
      veri[idx + 3] = 255;
    }
  }
  const tex = new THREE.DataTexture(veri, boyut, boyut, THREE.RGBAFormat);
  tex.magFilter = THREE.LinearFilter;
  tex.minFilter = THREE.LinearFilter;
  tex.wrapS = THREE.ClampToEdgeWrapping;
  tex.wrapT = THREE.ClampToEdgeWrapping;
  tex.needsUpdate = true;
  return tex;
}

// Dusuk kalite icin yumusak radyal hale dokusu
function haleDokusuOlustur() {
  const c = document.createElement('canvas');
  c.width = 64;
  c.height = 64;
  const ctx = c.getContext('2d');
  if (ctx) {
    const g = ctx.createRadialGradient(32, 32, 2, 32, 32, 32);
    g.addColorStop(0, 'rgba(255,255,255,0.95)');
    g.addColorStop(0.35, 'rgba(255,255,255,0.38)');
    g.addColorStop(1, 'rgba(255,255,255,0)');
    ctx.fillStyle = g;
    ctx.fillRect(0, 0, 64, 64);
  }
  const tex = new THREE.CanvasTexture(c);
  tex.needsUpdate = true;
  return tex;
}

// --- BOLUM: GOKYUZU KUBBESI VE YILDIZLAR ---
function gokyuzuKur(tema, kalite) {
  const palet = temaPaleti(tema);
  const kubbeGeo = new THREE.SphereGeometry(320, 24, 16);
  const kubbeUniforms = {
    uTepe: { value: palet.tepe.clone() },
    uUfuk: { value: palet.ufuk.clone() },
    uZemin: { value: new THREE.Color(tema.zemin) },
    uAyYon: { value: AY_YON.clone() },
    uAyParilti: { value: palet.ayParilti.clone() },
    uAcilis: { value: 0.0 }
  };

  const kubbeMat = new THREE.ShaderMaterial({
    side: THREE.BackSide,
    depthWrite: false,
    fog: false,
    uniforms: kubbeUniforms,
    vertexShader: /* glsl */ `
      varying vec3 vYon;
      void main() {
        vYon = normalize(position);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: /* glsl */ `
      uniform vec3 uTepe, uUfuk, uZemin, uAyYon, uAyParilti;
      uniform float uAcilis;
      varying vec3 vYon;
      void main() {
        vec3 d = normalize(vYon);
        float h = clamp(d.y * 1.15 + 0.06, 0.0, 1.0);
        vec3 gok = mix(uUfuk, uTepe, pow(h, 0.58));
        float ayAcisi = max(dot(d, uAyYon), 0.0);
        float ayHale = pow(ayAcisi, 28.0) * 0.42 + pow(ayAcisi, 240.0) * 0.9;
        gok += uAyParilti * ayHale;
        vec3 col = mix(uZemin, gok, uAcilis);
        gl_FragColor = vec4(col, 1.0);
        ${kalite === 'dusuk' ? '#include <tonemapping_fragment>\n#include <colorspace_fragment>' : ''}
      }
    `
  });

  const kubbe = new THREE.Mesh(kubbeGeo, kubbeMat);
  kubbe.visible = false;

  // Yildizlar (tek THREE.Points, fog: false)
  const yildizSayi = kalite === 'yuksek' ? 320 : 140;
  const yPos = new Float32Array(yildizSayi * 3);
  const yTohum = new Float32Array(yildizSayi * 2);
  for (let i = 0; i < yildizSayi; i++) {
    const u = hash2(i * 3.17, 11.7);
    const v = hash2(i * 7.31, 29.3);
    const theta = u * Math.PI * 2;
    const phi = Math.acos(0.12 + v * 0.88);
    const r = 240 + hash2(i, 5.2) * 35;
    yPos[i * 3] = r * Math.sin(phi) * Math.cos(theta);
    yPos[i * 3 + 1] = r * Math.cos(phi);
    yPos[i * 3 + 2] = r * Math.sin(phi) * Math.sin(theta);
    yTohum[i * 2] = hash2(i * 1.9, 41.2) * Math.PI * 2;
    yTohum[i * 2 + 1] = 0.65 + hash2(i * 5.7, 3.3) * 1.2;
  }
  const yildizGeo = new THREE.BufferGeometry();
  yildizGeo.setAttribute('position', new THREE.BufferAttribute(yPos, 3));
  yildizGeo.setAttribute('aTohum', new THREE.BufferAttribute(yTohum, 2));

  const yildizUniforms = {
    uZaman: { value: 0 },
    uAcilis: { value: 0 },
    uDpr: { value: 1 },
    uRenk: { value: renkKaristir('#d8e8ff', tema.murekkep, 0.35) }
  };

  const yildizMat = new THREE.ShaderMaterial({
    transparent: true,
    depthWrite: false,
    fog: false,
    blending: THREE.AdditiveBlending,
    uniforms: yildizUniforms,
    vertexShader: /* glsl */ `
      attribute vec2 aTohum;
      uniform float uZaman, uDpr;
      varying float vParlak;
      void main() {
        float tit = 0.68 + 0.32 * sin(uZaman * (1.2 + aTohum.y) + aTohum.x);
        vParlak = tit * clamp(position.y / 65.0, 0.25, 1.0);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
        gl_PointSize = (1.5 + aTohum.y * 1.35) * uDpr;
      }
    `,
    fragmentShader: /* glsl */ `
      uniform vec3 uRenk;
      uniform float uAcilis;
      varying float vParlak;
      void main() {
        float d = length(gl_PointCoord - 0.5);
        if (d > 0.5) discard;
        float yum = smoothstep(0.5, 0.08, d);
        gl_FragColor = vec4(uRenk, yum * vParlak * uAcilis * 0.85);
      }
    `
  });

  const yildizlar = new THREE.Points(yildizGeo, yildizMat);
  yildizlar.visible = false;
  yildizlar.frustumCulled = false;

  const grup = new THREE.Group();
  grup.add(kubbe, yildizlar);

  function acilisAyarla(p) {
    const k = Math.max(0, Math.min(1, p));
    kubbe.visible = k > 0.001;
    yildizlar.visible = k > 0.05;
    kubbeUniforms.uAcilis.value = k;
    yildizUniforms.uAcilis.value = k;
  }

  function temaGuncelle(yeniTema) {
    const p = temaPaleti(yeniTema);
    kubbeUniforms.uTepe.value.copy(p.tepe);
    kubbeUniforms.uUfuk.value.copy(p.ufuk);
    kubbeUniforms.uZemin.value.set(yeniTema.zemin);
    kubbeUniforms.uAyParilti.value.copy(p.ayParilti);
    yildizUniforms.uRenk.value.copy(renkKaristir('#d8e8ff', yeniTema.murekkep, 0.35));
  }

  function dprAyarla(dpr) {
    yildizUniforms.uDpr.value = Math.max(1, dpr);
  }

  function guncelle(zaman) {
    yildizUniforms.uZaman.value = zaman;
  }

  function temizle() {
    kubbeGeo.dispose();
    kubbeMat.dispose();
    yildizGeo.dispose();
    yildizMat.dispose();
  }

  return { grup, acilisAyarla, temaGuncelle, dprAyarla, guncelle, temizle };
}

// --- BOLUM: ADA, YAPILAR, AGACLAR VE ATMOSFER ---
function adaGeometrisiOlustur(kalite) {
  const seg = kalite === 'yuksek' ? 68 : 44;
  const geo = new THREE.PlaneGeometry(HARITA_BOYUT, HARITA_BOYUT, seg, seg);
  geo.rotateX(-Math.PI / 2);
  const pos = geo.getAttribute('position');
  for (let i = 0; i < pos.count; i++) {
    const x = pos.getX(i);
    const z = pos.getZ(i);
    pos.setY(i, heightAt(x, z));
  }
  geo.computeVertexNormals();
  geo.setAttribute('color', new THREE.BufferAttribute(new Float32Array(pos.count * 3), 3));
  return geo;
}

function araziRenkleriniBoya(geo, tema) {
  const pos = geo.getAttribute('position');
  const norm = geo.getAttribute('normal');
  const col = geo.getAttribute('color');

  const kum = renkKaristir('#8b7a62', tema.kara, 0.22);
  const cimen = renkKaristir('#2e5c4c', tema.kara, 0.3);
  const kaya = renkKaristir('#46526a', tema.kara, 0.28);
  const bazalt = renkKaristir('#2c2836', tema.kara, 0.25);
  const kor = renkKaristir('#8f2c1e', tema.vurgu1, 0.45);
  const gecici = new THREE.Color();

  for (let i = 0; i < pos.count; i++) {
    const x = pos.getX(i);
    const y = pos.getY(i);
    const z = pos.getZ(i);
    const egim = norm.getY(i);
    const dVolkan = Math.hypot(x - 3.6, z + 4.3);

    if (dVolkan < 1.35 && y > 2.1) {
      gecici.copy(kor).lerp(bazalt, yumusakAdim(0.65, 1.35, dVolkan));
    } else if (dVolkan < 3.9 && y > 1.55) {
      gecici.copy(bazalt).lerp(kaya, yumusakAdim(2.1, 3.9, dVolkan) * 0.45);
    } else if (y < 0.42) {
      gecici.copy(kum);
    } else if (egim < 0.8 || y > 3.7) {
      gecici.copy(kaya);
    } else {
      gecici.copy(cimen);
    }

    const sapma = (hash2(x * 1.7 + i * 0.03, z * 1.7) - 0.5) * 0.06;
    gecici.offsetHSL(0, 0, sapma);
    col.setXYZ(i, gecici.r, gecici.g, gecici.b);
  }
  col.needsUpdate = true;
}

function adaKur(tema, kalite) {
  const grup = new THREE.Group();
  const geometriler = [];
  const malzemeler = [];
  const opakMalzemeler = [];
  const dokular = [];
  const yuzeyNoktalari = [];
  const golgeAcik = kalite === 'yuksek';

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

  const araziMat = matKaydet(new THREE.MeshStandardMaterial({
    vertexColors: true,
    flatShading: true,
    roughness: 0.88,
    metalness: 0.04
  }));
  const kayaMat = stdMat(renkKaristir('#4c576e', tema.kara, 0.35), 0.92);
  const acikTasMat = stdMat(renkKaristir(tema.kara, tema.murekkep, 0.42), 0.82, 0.06);
  const fenerGovdeMat = stdMat(renkKaristir('#d5dce8', tema.murekkep, 0.35), 0.72, 0.05);
  const ahsapMat = stdMat(renkKaristir('#6a4d3b', tema.vurgu1, 0.14), 0.88, 0.03);
  const agacMat = stdMat('#ffffff', 0.88, 0.02); // renk InstancedMesh setColorAt ile
  const cadirMat = stdMat(renkKaristir('#c9b79c', tema.murekkep, 0.25), 0.85, 0.02);

  // Yalniz yuksek emissive nesneler bloom'da (> 1.02) parlar
  const vurgu1Mat = stdMat(tema.vurgu1, 0.45, 0.02, {
    emissive: new THREE.Color(tema.vurgu1),
    emissiveIntensity: 0
  });
  const vurgu2Mat = stdMat(tema.vurgu2, 0.3, 0.22, {
    emissive: new THREE.Color(tema.vurgu2),
    emissiveIntensity: 0
  });
  const kraterLavMat = stdMat(tema.vurgu1, 0.5, 0.02, {
    emissive: new THREE.Color(tema.vurgu1),
    emissiveIntensity: 0
  });

  // Sahte volumetrik deniz feneri huzmesi (Fresnel kenar erimesi)
  const huzmeMat = matKaydet(new THREE.ShaderMaterial({
    uniforms: {
      uRenk: { value: new THREE.Color(tema.vurgu2) },
      uOpaklik: { value: 0.0 }
    },
    vertexShader: /* glsl */ `
      varying vec2 vUv;
      varying vec3 vN, vV;
      void main() {
        vUv = uv;
        vN = normalize(normalMatrix * normal);
        vec4 mv = modelViewMatrix * vec4(position, 1.0);
        vV = normalize(-mv.xyz);
        gl_Position = projectionMatrix * mv;
      }
    `,
    fragmentShader: /* glsl */ `
      uniform vec3 uRenk;
      uniform float uOpaklik;
      varying vec2 vUv;
      varying vec3 vN, vV;
      void main() {
        float boy = clamp(vUv.y, 0.0, 1.0);
        float edge = pow(abs(dot(normalize(vN), normalize(vV))), 1.75);
        float fade = pow(boy, 1.7) * smoothstep(1.0, 0.88, boy);
        gl_FragColor = vec4(uRenk, edge * fade * uOpaklik);
      }
    `,
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    side: THREE.DoubleSide
  }), false);

  // Ana ada arazisi
  const adaGeo = geoKaydet(adaGeometrisiOlustur(kalite));
  araziRenkleriniBoya(adaGeo, tema);
  const adaMesh = new THREE.Mesh(adaGeo, araziMat);
  adaMesh.receiveShadow = golgeAcik;
  adaMesh.castShadow = golgeAcik;
  grup.add(adaMesh);

  // Parcacik hedef noktalari (su ustu arazi)
  const posAttr = adaGeo.getAttribute('position');
  for (let i = 0; i < posAttr.count; i++) {
    const py = posAttr.getY(i);
    if (py > -0.05) {
      yuzeyNoktalari.push(posAttr.getX(i), py, posAttr.getZ(i));
      if (py > 1.6) {
        yuzeyNoktalari.push(
          posAttr.getX(i) + (hash2(i, 1.3) - 0.5) * 0.4,
          py + 0.15,
          posAttr.getZ(i) + (hash2(i, 7.1) - 0.5) * 0.4
        );
      }
    }
  }

  function hedefEkle(x, y, z, tekrar = 10, dagilim = 0.5) {
    for (let i = 0; i < tekrar; i++) {
      yuzeyNoktalari.push(
        x + (hash2(x + i * 3.1, z) - 0.5) * dagilim,
        y + (hash2(y + i * 5.7, x) - 0.5) * dagilim,
        z + (hash2(z + i * 2.3, y) - 0.5) * dagilim
      );
    }
  }

  const dummy = new THREE.Object3D();

  // --- BOLGE 1: LIMAN (iskele + kaziklar + kayik + fener) ---
  const iskele = new THREE.Mesh(geoKaydet(new THREE.BoxGeometry(1.15, 0.14, 3.4)), ahsapMat);
  iskele.position.set(-4.5, 0.36, 7.1);
  iskele.rotation.y = -0.38;
  iskele.castShadow = golgeAcik;
  iskele.receiveShadow = golgeAcik;
  grup.add(iskele);

  const kazikOfset = [
    [-0.44, -1.3], [0.44, -1.3],
    [-0.44, 0.0], [0.44, 0.0],
    [-0.44, 1.35], [0.44, 1.35]
  ];
  const kazikInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.CylinderGeometry(0.06, 0.075, 1.3, 5)),
    ahsapMat,
    kazikOfset.length
  );
  const kCos = Math.cos(-0.38), kSin = Math.sin(-0.38);
  kazikOfset.forEach(([kx, kz], idx) => {
    dummy.position.set(-4.5 + kx * kCos + kz * kSin, -0.1, 7.1 - kx * kSin + kz * kCos);
    dummy.rotation.set(0, 0, 0);
    dummy.scale.setScalar(1);
    dummy.updateMatrix();
    kazikInst.setMatrixAt(idx, dummy.matrix);
  });
  kazikInst.instanceMatrix.needsUpdate = true;
  grup.add(kazikInst);

  const kayikGeo = geoKaydet(new THREE.ConeGeometry(0.42, 1.38, 5));
  kayikGeo.rotateX(Math.PI / 2);
  kayikGeo.scale(1, 0.48, 1);
  const kayik = new THREE.Mesh(kayikGeo, ahsapMat);
  kayik.position.set(-3.2, 0.1, 7.9);
  kayik.rotation.y = 0.55;
  kayik.castShadow = golgeAcik;
  grup.add(kayik);

  const fenerX = -6.2;
  const fenerZ = 3.9;
  const fenerY = heightAt(fenerX, fenerZ);
  const fenerGrup = new THREE.Group();
  fenerGrup.position.set(fenerX, fenerY - 0.12, fenerZ);

  const fenerTaban = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.48, 0.72, 2.55, 7)), fenerGovdeMat);
  fenerTaban.position.y = 1.27;
  fenerTaban.castShadow = golgeAcik;
  fenerTaban.receiveShadow = golgeAcik;

  const fenerBalkonGeo = new THREE.CylinderGeometry(0.64, 0.56, 0.16, 7);
  fenerBalkonGeo.translate(0, 2.6, 0);
  const fenerCatiGeo = new THREE.ConeGeometry(0.54, 0.66, 7);
  fenerCatiGeo.translate(0, 3.55, 0);
  const fenerDetay = new THREE.Mesh(geoKaydet(geometriBirlestir([fenerBalkonGeo, fenerCatiGeo])), kayaMat);
  fenerBalkonGeo.dispose();
  fenerCatiGeo.dispose();
  fenerDetay.castShadow = golgeAcik;

  const fenerCam = new THREE.Mesh(geoKaydet(new THREE.CylinderGeometry(0.36, 0.38, 0.58, 7)), vurgu2Mat);
  fenerCam.position.y = 2.95;

  // Tek geometriye birlestirilmis cift yonlu ince fener huzmesi
  const h1 = new THREE.ConeGeometry(0.46, 5.2, 12, 1, true);
  h1.translate(0, -2.6, 0);
  h1.rotateX(Math.PI / 2);
  const h2 = h1.clone();
  h2.rotateY(Math.PI);
  const huzmeMesh = new THREE.Mesh(geoKaydet(geometriBirlestir([h1, h2])), huzmeMat);
  h1.dispose();
  h2.dispose();
  huzmeMesh.position.y = 2.96;

  const fenerIsik = new THREE.PointLight(tema.vurgu2, 0, 15, 2);
  fenerIsik.position.set(0, 3.0, 0);

  fenerGrup.add(fenerTaban, fenerDetay, fenerCam, huzmeMesh, fenerIsik);
  grup.add(fenerGrup);
  hedefEkle(fenerX, fenerY + 1.8, fenerZ, 28, 1.2);
  hedefEkle(-4.5, 0.4, 7.1, 16, 1.4);

  // --- BOLGE 2: KAMP (3 cadir + odunlar + kamp atesi) ---
  const kampX = 4.6;
  const kampZ = 3.5;
  const kampY = heightAt(kampX, kampZ);

  const cadirKonumlari = [
    [kampX + 1.45, kampZ - 0.6, 0.7],
    [kampX - 1.35, kampZ - 0.9, -0.5],
    [kampX + 0.55, kampZ + 1.45, 2.1]
  ];
  const cadirInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.CylinderGeometry(0.02, 0.85, 1.15, 3)),
    cadirMat,
    cadirKonumlari.length
  );
  cadirInst.castShadow = golgeAcik;
  cadirInst.receiveShadow = golgeAcik;
  cadirKonumlari.forEach(([cx, cz, rot], idx) => {
    const cy = heightAt(cx, cz);
    dummy.position.set(cx, cy + 0.5, cz);
    dummy.rotation.set(0, rot, 0);
    dummy.scale.setScalar(1);
    dummy.updateMatrix();
    cadirInst.setMatrixAt(idx, dummy.matrix);
    hedefEkle(cx, cy + 0.6, cz, 14, 0.9);
  });
  cadirInst.instanceMatrix.needsUpdate = true;
  grup.add(cadirInst);

  const odunInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.CylinderGeometry(0.06, 0.065, 0.88, 5)),
    ahsapMat,
    3
  );
  for (let i = 0; i < 3; i++) {
    dummy.position.set(kampX, kampY + 0.08, kampZ);
    dummy.rotation.set(0, (i * Math.PI) / 3, Math.PI / 2);
    dummy.scale.setScalar(1);
    dummy.updateMatrix();
    odunInst.setMatrixAt(i, dummy.matrix);
  }
  odunInst.instanceMatrix.needsUpdate = true;
  grup.add(odunInst);

  const alevMesh = new THREE.Mesh(geoKaydet(new THREE.ConeGeometry(0.28, 0.8, 5)), vurgu1Mat);
  alevMesh.position.set(kampX, kampY + 0.42, kampZ);
  const kampIsik = new THREE.PointLight(tema.vurgu1, 0, 14, 2);
  kampIsik.position.set(kampX, kampY + 1.1, kampZ);
  grup.add(alevMesh, kampIsik);

  // --- BOLGE 3: VOLKAN (arazi krateri icinde lav + isik + duman) ---
  const volkanX = 3.6;
  const volkanZ = -4.3;
  const volkanMerkezY = heightAt(volkanX, volkanZ);

  const lavDisk = new THREE.Mesh(geoKaydet(new THREE.CircleGeometry(0.88, 9)), kraterLavMat);
  lavDisk.rotation.x = -Math.PI / 2;
  lavDisk.position.set(volkanX, volkanMerkezY + 0.25, volkanZ);
  grup.add(lavDisk);

  const volkanIsik = new THREE.PointLight(tema.vurgu1, 0, 11, 2);
  volkanIsik.position.set(volkanX, volkanMerkezY + 1.45, volkanZ);
  grup.add(volkanIsik);

  const dumanSayisi = kalite === 'yuksek' ? 5 : 3;
  const dumanMat = matKaydet(new THREE.MeshStandardMaterial({
    color: renkKaristir(tema.zemin, tema.murekkep, 0.28),
    flatShading: true,
    transparent: true,
    opacity: 0.26,
    depthWrite: false
  }), false);
  const dumanInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.IcosahedronGeometry(0.34, 1)),
    dumanMat,
    dumanSayisi
  );
  const dumanVeri = [];
  for (let i = 0; i < dumanSayisi; i++) {
    dumanVeri.push({
      faz: i / dumanSayisi,
      ofsetX: (hash2(i * 9.1, 2.3) - 0.5) * 0.5,
      ofsetZ: (hash2(4.7, i * 6.3) - 0.5) * 0.5
    });
  }
  grup.add(dumanInst);
  hedefEkle(volkanX, volkanMerkezY + 0.6, volkanZ, 30, 1.8);

  // --- BOLGE 4: KALE (plato ustunde kale + parlayan kupa) ---
  const kaleX = -3.4;
  const kaleZ = -3.4;
  const kaleY = heightAt(kaleX, kaleZ);
  const kaleGrup = new THREE.Group();
  kaleGrup.position.set(kaleX, kaleY - 0.18, kaleZ);

  const g1 = new THREE.BoxGeometry(2.1, 1.4, 2.1);
  g1.translate(0, 0.7, 0);
  const g2 = new THREE.BoxGeometry(1.12, 1.2, 1.12);
  g2.translate(0, 1.95, 0);
  const kaleGovde = new THREE.Mesh(geoKaydet(geometriBirlestir([g1, g2])), acikTasMat);
  g1.dispose();
  g2.dispose();
  kaleGovde.castShadow = golgeAcik;
  kaleGovde.receiveShadow = golgeAcik;
  kaleGrup.add(kaleGovde);

  const koseKoord = [[-1.02, -1.02], [1.02, -1.02], [-1.02, 1.02], [1.02, 1.02]];
  const kuleInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.CylinderGeometry(0.34, 0.38, 2.05, 6)),
    acikTasMat,
    4
  );
  const catiInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.ConeGeometry(0.46, 0.72, 6)),
    kayaMat,
    4
  );
  kuleInst.castShadow = golgeAcik;
  kuleInst.receiveShadow = golgeAcik;
  catiInst.castShadow = golgeAcik;
  koseKoord.forEach(([kx, kz], idx) => {
    dummy.rotation.set(0, 0, 0);
    dummy.scale.setScalar(1);
    dummy.position.set(kx, 1.0, kz);
    dummy.updateMatrix();
    kuleInst.setMatrixAt(idx, dummy.matrix);
    dummy.position.set(kx, 2.38, kz);
    dummy.updateMatrix();
    catiInst.setMatrixAt(idx, dummy.matrix);
  });
  kuleInst.instanceMatrix.needsUpdate = true;
  catiInst.instanceMatrix.needsUpdate = true;
  kaleGrup.add(kuleInst, catiInst);

  // Parlayan kupa (tek birlestirilmis mesh)
  const kk1 = new THREE.CylinderGeometry(0.24, 0.3, 0.16, 6);
  kk1.translate(0, 0.08, 0);
  const kk2 = new THREE.CylinderGeometry(0.08, 0.1, 0.32, 6);
  kk2.translate(0, 0.3, 0);
  const kk3 = new THREE.CylinderGeometry(0.36, 0.18, 0.48, 7);
  kk3.translate(0, 0.66, 0);
  const kupaMesh = new THREE.Mesh(geoKaydet(geometriBirlestir([kk1, kk2, kk3])), vurgu2Mat);
  kk1.dispose();
  kk2.dispose();
  kk3.dispose();
  kupaMesh.position.y = 2.6;
  kaleGrup.add(kupaMesh);

  grup.add(kaleGrup);
  hedefEkle(kaleX, kaleY + 1.8, kaleZ, 34, 1.6);

  // --- CEVRE: 3 KATMANLI CAM AGACLARI (InstancedMesh) VE KAYALAR ---
  const tumAgacAdaylari = [
    [-1.4, 3.8], [-2.8, 2.2], [1.2, 4.9], [2.1, 1.4], [6.4, 1.1], [0.4, -1.6],
    [-0.8, -5.2], [-5.8, -0.5], [6.2, -1.4], [-2.3, 5.5], [2.4, 6.1], [0.1, 2.1],
    [-4.3, 1.4], [-0.4, 6.2], [7.2, 2.6], [3.1, 6.4], [-6.8, -2.1], [-1.7, -6.5],
    [1.1, -6.6], [7.4, -0.2], [1.4, -0.3], [-4.5, -0.4], [-1.9, 0.8], [5.8, 5.5],
    [-3.1, 3.8], [0.9, 3.4], [-5.6, 1.9], [2.7, 0.1]
  ];
  const agacNoktalari = [];
  const hedefAgac = kalite === 'yuksek' ? tumAgacAdaylari.length : 14;
  for (let i = 0; i < tumAgacAdaylari.length && agacNoktalari.length < hedefAgac; i++) {
    const [ax, az] = tumAgacAdaylari[i];
    const ay = heightAt(ax, az);
    if (ay < 0.45) continue;
    agacNoktalari.push([ax, ay, az, i]);
  }

  // 3 katmanli cam yapragi tek geometride birlesik
  const yAlt = new THREE.ConeGeometry(0.62, 0.95, 6);
  yAlt.translate(0, 0.82, 0);
  const yOrta = new THREE.ConeGeometry(0.48, 0.85, 6);
  yOrta.translate(0, 1.32, 0);
  const yUst = new THREE.ConeGeometry(0.32, 0.72, 6);
  yUst.translate(0, 1.78, 0);
  const camYaprakGeo = geoKaydet(geometriBirlestir([yAlt, yOrta, yUst]));
  yAlt.dispose();
  yOrta.dispose();
  yUst.dispose();

  const camGovdeGeo = geoKaydet(new THREE.CylinderGeometry(0.08, 0.12, 0.52, 5));
  camGovdeGeo.translate(0, 0.24, 0);

  const agacGovdeInst = new THREE.InstancedMesh(camGovdeGeo, ahsapMat, agacNoktalari.length);
  const agacYaprakInst = new THREE.InstancedMesh(camYaprakGeo, agacMat, agacNoktalari.length);
  agacYaprakInst.castShadow = golgeAcik;
  agacYaprakInst.receiveShadow = golgeAcik;

  function agacRenkleriniUygula(t) {
    const baz = renkKaristir('#2a5e4e', t.kara, 0.25);
    const c = new THREE.Color();
    for (let i = 0; i < agacNoktalari.length; i++) {
      c.copy(baz);
      c.offsetHSL((hash2(i, 4.1) - 0.5) * 0.05, (hash2(i, 9.2) - 0.5) * 0.08, (hash2(i, 2.7) - 0.5) * 0.09);
      agacYaprakInst.setColorAt(i, c);
    }
    if (agacYaprakInst.instanceColor) agacYaprakInst.instanceColor.needsUpdate = true;
  }

  agacNoktalari.forEach(([ax, ay, az, tohum], idx) => {
    const olcek = 0.74 + hash2(tohum * 3.7, 1.9) * 0.54;
    const boyOlcek = olcek * (0.9 + hash2(tohum * 1.3, 8.4) * 0.28);
    dummy.position.set(ax, ay - 0.08, az);
    dummy.rotation.set(
      (hash2(tohum, 2.1) - 0.5) * 0.12,
      hash2(tohum, 6.7) * Math.PI * 2,
      (hash2(tohum, 5.3) - 0.5) * 0.12
    );
    dummy.scale.set(olcek, boyOlcek, olcek);
    dummy.updateMatrix();
    agacGovdeInst.setMatrixAt(idx, dummy.matrix);
    agacYaprakInst.setMatrixAt(idx, dummy.matrix);
  });
  agacGovdeInst.instanceMatrix.needsUpdate = true;
  agacYaprakInst.instanceMatrix.needsUpdate = true;
  agacRenkleriniUygula(tema);
  grup.add(agacGovdeInst, agacYaprakInst);

  // Kayalar (InstancedMesh)
  const kayaAday = [
    [-4.1, 1.8, 1.0], [0.9, 2.6, 0.8], [5.4, -0.4, 1.1], [-1.6, -1.1, 0.9],
    [1.6, -6.1, 1.2], [-6.1, -2.5, 0.95], [7.8, 0.5, 0.85], [-7.5, 2.1, 1.05],
    [4.4, 6.3, 0.9], [-1.2, 7.1, 0.8], [6.6, -3.8, 1.15], [-5.2, -5.4, 1.0],
    [0.2, -3.5, 0.85], [-2.9, 6.7, 0.75]
  ];
  const kayaSec = kayaAday.slice(0, kalite === 'yuksek' ? kayaAday.length : 8);
  const kayaInst = new THREE.InstancedMesh(
    geoKaydet(new THREE.DodecahedronGeometry(0.46, 0)),
    kayaMat,
    kayaSec.length
  );
  kayaInst.castShadow = golgeAcik;
  kayaInst.receiveShadow = golgeAcik;
  kayaSec.forEach(([rx, rz, s], idx) => {
    const ry = heightAt(rx, rz);
    dummy.position.set(rx, ry + 0.08, rz);
    dummy.rotation.set(rx, rz, rx * 0.5);
    dummy.scale.set(s, s * 0.62, s);
    dummy.updateMatrix();
    kayaInst.setMatrixAt(idx, dummy.matrix);
  });
  kayaInst.instanceMatrix.needsUpdate = true;
  grup.add(kayaInst);

  // --- ATMOSFER PARCACIKLARI (tek THREE.Points: ates bocekleri + kamp/volkan kivilcimlari) ---
  const atmSayi = kalite === 'yuksek' ? 160 : 64;
  const atmPos = new Float32Array(atmSayi * 3);
  const atmTohum = new Float32Array(atmSayi * 3); // x: faz, y: tip (0 bocek, 1 kamp, 2 volkan), z: hiz/boyut
  for (let i = 0; i < atmSayi; i++) {
    const oran = i / atmSayi;
    let tip = 0;
    let px, py, pz;
    if (oran < 0.46) {
      // Ates bocekleri (ada uzerinde)
      tip = 0;
      const aci = hash2(i * 2.1, 7.3) * Math.PI * 2;
      const r = 1.5 + hash2(i * 4.7, 1.9) * 7.8;
      px = Math.cos(aci) * r;
      pz = Math.sin(aci) * r;
      py = Math.max(0.4, heightAt(px, pz)) + 0.65 + hash2(i, 12.4) * 2.4;
    } else if (oran < 0.73) {
      // Kamp kivilcimlari
      tip = 1;
      px = kampX;
      py = kampY + 0.4;
      pz = kampZ;
    } else {
      // Volkan kivilcimlari
      tip = 2;
      px = volkanX;
      py = volkanMerkezY + 0.55;
      pz = volkanZ;
    }
    atmPos[i * 3] = px;
    atmPos[i * 3 + 1] = py;
    atmPos[i * 3 + 2] = pz;
    atmTohum[i * 3] = hash2(i * 5.3, 19.7);
    atmTohum[i * 3 + 1] = tip;
    atmTohum[i * 3 + 2] = 0.7 + hash2(i * 3.1, 8.9) * 0.8;
  }

  const atmGeo = geoKaydet(new THREE.BufferGeometry());
  atmGeo.setAttribute('position', new THREE.BufferAttribute(atmPos, 3));
  atmGeo.setAttribute('aTohum', new THREE.BufferAttribute(atmTohum, 3));

  const atmUniforms = {
    uZaman: { value: 0 },
    uSiddet: { value: 0 },
    uDpr: { value: 1 },
    uVurgu1: { value: new THREE.Color(tema.vurgu1) },
    uVurgu2: { value: new THREE.Color(tema.vurgu2) }
  };

  const atmMat = matKaydet(new THREE.ShaderMaterial({
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    uniforms: atmUniforms,
    vertexShader: /* glsl */ `
      attribute vec3 aTohum;
      uniform float uZaman, uDpr;
      varying float vTip;
      varying float vAlfa;
      void main() {
        vec3 p = position;
        float faz = aTohum.x;
        float tip = aTohum.y;
        float hiz = aTohum.z;
        vTip = tip;

        if (tip < 0.5) {
          // Ates bocegi: yavas salinim
          float t = uZaman * 0.55 * hiz + faz * 6.2831;
          p.x += sin(t) * 0.85;
          p.y += sin(t * 1.4 + faz * 3.0) * 0.45;
          p.z += cos(t * 0.85) * 0.85;
          vAlfa = 0.45 + 0.55 * sin(uZaman * 2.4 * hiz + faz * 12.0);
        } else if (tip < 1.5) {
          // Kamp kivilcimi
          float t = fract(uZaman * 0.36 * hiz + faz);
          float aci = faz * 6.2831 + uZaman * 1.2;
          float r = 0.08 + t * 0.45;
          p.x += cos(aci) * r;
          p.y += t * 2.4;
          p.z += sin(aci) * r;
          vAlfa = sin(t * 3.14159);
        } else {
          // Volkan kivilcimi
          float t = fract(uZaman * 0.28 * hiz + faz);
          float aci = faz * 6.2831 - uZaman * 0.9;
          float r = 0.18 + t * 0.85;
          p.x += cos(aci) * r;
          p.y += t * 3.6;
          p.z += sin(aci) * r;
          vAlfa = sin(t * 3.14159);
        }

        vec4 mv = modelViewMatrix * vec4(p, 1.0);
        gl_Position = projectionMatrix * mv;
        float bazBoyut = tip < 0.5 ? 115.0 : 95.0;
        gl_PointSize = clamp((bazBoyut * hiz / max(4.0, -mv.z)) * uDpr, 2.0, 14.0);
      }
    `,
    fragmentShader: /* glsl */ `
      uniform vec3 uVurgu1, uVurgu2;
      uniform float uSiddet;
      varying float vTip;
      varying float vAlfa;
      void main() {
        float d = length(gl_PointCoord - 0.5);
        if (d > 0.5) discard;
        float parlak = pow(1.0 - d * 2.0, 2.1);
        vec3 col = vTip < 0.5 ? uVurgu2 : mix(uVurgu1, uVurgu2, 0.25);
        gl_FragColor = vec4(col * 1.35, parlak * vAlfa * uSiddet * 0.9);
      }
    `
  }), false);

  const atmPoints = new THREE.Points(atmGeo, atmMat);
  atmPoints.frustumCulled = false;
  grup.add(atmPoints);

  // Dusuk kalitede bloom yerine ucuz Sprite haleleri
  const haleler = [];
  if (kalite === 'dusuk') {
    const haleTex = haleDokusuOlustur();
    dokular.push(haleTex);
    const haleVeri = [
      { renk: tema.vurgu2, pos: [fenerX, fenerY + 2.85, fenerZ], olcek: 2.2, tip: 2 },
      { renk: tema.vurgu1, pos: [kampX, kampY + 0.65, kampZ], olcek: 2.0, tip: 1 },
      { renk: tema.vurgu2, pos: [kaleX, kaleY + 3.05, kaleZ], olcek: 1.8, tip: 2 }
    ];
    for (const hv of haleVeri) {
      const sm = matKaydet(new THREE.SpriteMaterial({
        map: haleTex,
        color: hv.renk,
        transparent: true,
        opacity: 0,
        depthWrite: false,
        blending: THREE.AdditiveBlending
      }), false);
      const sp = new THREE.Sprite(sm);
      sp.position.set(hv.pos[0], hv.pos[1], hv.pos[2]);
      sp.scale.setScalar(hv.olcek);
      grup.add(sp);
      haleler.push({ mat: sm, tip: hv.tip });
    }
  }

  let sonOpak = -1;
  function gorunurlukAyarla(p) {
    const k = Math.max(0, Math.min(1, p));
    grup.scale.setScalar(0.9 + 0.1 * k);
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
    }
  }

  function isikSiddetiAyarla(p) {
    const k = Math.max(0, Math.min(1, p));
    fenerIsik.intensity = 11.5 * k;
    kampIsik.intensity = 14.0 * k;
    volkanIsik.intensity = 10.5 * k;
    huzmeMat.uniforms.uOpaklik.value = 0.24 * k;
    atmUniforms.uSiddet.value = k;
    // Yuksek kalitede bloom esigi (> 1.02) icin guclu emissive
    const emCarpan = kalite === 'yuksek' ? 1.0 : 0.65;
    vurgu1Mat.emissiveIntensity = 2.8 * emCarpan * k;
    vurgu2Mat.emissiveIntensity = 2.5 * emCarpan * k;
    kraterLavMat.emissiveIntensity = 2.3 * emCarpan * k;
    for (const h of haleler) {
      h.mat.opacity = 0.55 * k;
    }
  }

  function temaGuncelle(yeniTema) {
    araziRenkleriniBoya(adaGeo, yeniTema);
    agacRenkleriniUygula(yeniTema);
    kayaMat.color.copy(renkKaristir('#4c576e', yeniTema.kara, 0.35));
    acikTasMat.color.copy(renkKaristir(yeniTema.kara, yeniTema.murekkep, 0.42));
    fenerGovdeMat.color.copy(renkKaristir('#d5dce8', yeniTema.murekkep, 0.35));
    ahsapMat.color.copy(renkKaristir('#6a4d3b', yeniTema.vurgu1, 0.14));
    cadirMat.color.copy(renkKaristir('#c9b79c', yeniTema.murekkep, 0.25));
    vurgu1Mat.color.set(yeniTema.vurgu1);
    vurgu1Mat.emissive.set(yeniTema.vurgu1);
    kraterLavMat.color.set(yeniTema.vurgu1);
    kraterLavMat.emissive.set(yeniTema.vurgu1);
    vurgu2Mat.color.set(yeniTema.vurgu2);
    vurgu2Mat.emissive.set(yeniTema.vurgu2);
    huzmeMat.uniforms.uRenk.value.set(yeniTema.vurgu2);
    atmUniforms.uVurgu1.value.set(yeniTema.vurgu1);
    atmUniforms.uVurgu2.value.set(yeniTema.vurgu2);
    dumanMat.color.copy(renkKaristir(yeniTema.zemin, yeniTema.murekkep, 0.28));
    fenerIsik.color.set(yeniTema.vurgu2);
    kampIsik.color.set(yeniTema.vurgu1);
    volkanIsik.color.set(yeniTema.vurgu1);
    for (const h of haleler) {
      h.mat.color.set(h.tip === 1 ? yeniTema.vurgu1 : yeniTema.vurgu2);
    }
  }

  function dprAyarla(dpr) {
    atmUniforms.uDpr.value = Math.max(1, dpr);
  }

  function guncelle(dt, zaman, isikCarpan) {
    huzmeMesh.rotation.y += dt * 0.68;
    kayik.position.y = 0.08 + Math.sin(zaman * 1.7) * 0.04;
    kayik.rotation.z = Math.sin(zaman * 1.35) * 0.05;

    const titresim = 0.88 + Math.sin(zaman * 9.5) * 0.08 + Math.sin(zaman * 16.3) * 0.04;
    kampIsik.intensity = 14.0 * isikCarpan * titresim;
    alevMesh.scale.set(1, 0.92 + Math.sin(zaman * 11.2) * 0.14, 1);

    atmUniforms.uZaman.value = zaman;

    // Volkan dumanlari (InstancedMesh)
    for (let i = 0; i < dumanVeri.length; i++) {
      const d = dumanVeri[i];
      const dongu = (zaman * 0.14 + d.faz) % 1;
      const buyume = isikCarpan > 0.2 ? Math.sin(dongu * Math.PI) : 0;
      const olcek = buyume > 0.04 ? 0.3 + buyume * 0.78 : 0.0001;
      dummy.position.set(
        volkanX + d.ofsetX + Math.sin(zaman * 0.55 + d.faz * 6) * 0.25,
        volkanMerkezY + 0.7 + dongu * 3.4,
        volkanZ + d.ofsetZ
      );
      dummy.rotation.set(zaman * 0.2 + i, zaman * 0.3, 0);
      dummy.scale.setScalar(olcek);
      dummy.updateMatrix();
      dumanInst.setMatrixAt(i, dummy.matrix);
    }
    dumanInst.instanceMatrix.needsUpdate = true;
  }

  function temizle() {
    for (const g of geometriler) g.dispose();
    for (const m of malzemeler) m.dispose();
    for (const t of dokular) t.dispose();
  }

  return {
    grup,
    yuzeyNoktalari,
    temaGuncelle,
    dprAyarla,
    gorunurlukAyarla,
    isikSiddetiAyarla,
    guncelle,
    temizle
  };
}

// --- BOLUM: KAMERA EGRILERI ---
function kameraYoluKur() {
  const pozisyonEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-18.0, 14.5, 32.0),
    new THREE.Vector3(19.5, 9.8, 16.5),
    new THREE.Vector3(18.5, 11.5, -17.5),
    new THREE.Vector3(-18.0, 12.6, -16.8)
  ], false, 'catmullrom', 0.5);

  const hedefEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(-5.7, 7.2, -3.2),
    new THREE.Vector3(1.5, 2.6, 7.2),
    new THREE.Vector3(6.8, 3.6, -0.8),
    new THREE.Vector3(-0.2, 5.6, -6.9)
  ], false, 'catmullrom', 0.5);

  const odakEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(0.0, 1.5, 0.0),
    new THREE.Vector3(4.6, 1.8, 3.5),
    new THREE.Vector3(3.6, 3.0, -4.3),
    new THREE.Vector3(-3.4, 5.1, -3.4)
  ], false, 'catmullrom', 0.5);

  return { pozisyonEgrisi, hedefEgrisi, odakEgrisi };
}

// --- BOLUM: STILIZE GECE SUYU + KIYI KOPUGU + FARE DALGALARI ---
function suKur(tema, kalite, yukseklikDokusu) {
  const HALKA_SAYISI = 8;
  const seg = kalite === 'yuksek' ? 64 : 32;
  const geo = new THREE.PlaneGeometry(2, 2, seg, seg);
  geo.rotateX(-Math.PI / 2);

  // Ada cevresinde yuksek cozunurluk, ufukta 400x400 genislik (non-linear dagilim)
  const pos = geo.getAttribute('position');
  for (let i = 0; i < pos.count; i++) {
    const ux = pos.getX(i);
    const uz = pos.getZ(i);
    const sx = Math.sign(ux) * Math.pow(Math.abs(ux), 1.65) * 200;
    const sz = Math.sign(uz) * Math.pow(Math.abs(uz), 1.65) * 200;
    pos.setXYZ(i, sx, 0, sz);
  }
  pos.needsUpdate = true;
  geo.computeBoundingSphere();

  const halkalar = Array.from({ length: HALKA_SAYISI }, () => new THREE.Vector4(999, 999, -99, 0));
  let halkaIndeks = 0;
  const palet = temaPaleti(tema);

  const uniforms = {
    uZaman: { value: 0 },
    uDerinRenk: { value: palet.derinSu.clone() },
    uSigRenk: { value: palet.sigSu.clone() },
    uKopukRenk: { value: palet.kopuk.clone() },
    uUfukRenk: { value: palet.ufuk.clone() },
    uAyYon: { value: AY_YON.clone() },
    uYukseklikHarita: { value: yukseklikDokusu },
    uHaritaBoyut: { value: HARITA_BOYUT },
    uSisYogunluk: { value: 0.0085 },
    uHalkalar: { value: halkalar }
  };

  const vertexShader = /* glsl */ `
    uniform float uZaman;
    uniform vec4 uHalkalar[${HALKA_SAYISI}];
    varying vec3 vDunyaPos;
    varying float vDalga;
    varying float vHalkaParlak;
    varying float vSisMesafe;

    void main() {
      vec3 p = position;
      float w =
        sin(p.x * 0.38 + uZaman * 1.15) * 0.075 +
        cos(p.z * 0.44 - uZaman * 0.95) * 0.075 +
        sin((p.x - p.z) * 0.25 + uZaman * 0.7) * 0.04;
      float halkaParlak = 0.0;

      #if ${kalite === 'yuksek' ? 1 : 0}
      for (int i = 0; i < ${HALKA_SAYISI}; i++) {
        vec4 h = uHalkalar[i];
        if (h.w > 0.5) {
          float yas = uZaman - h.z;
          if (yas > 0.0 && yas < 3.2) {
            float d = length(p.xz - h.xy);
            float yaricap = yas * 3.2;
            float fark = d - yaricap;
            float zarf = exp(-fark * fark * 0.85) * exp(-yas * 1.15);
            float titresim = sin(fark * 4.2);
            w += titresim * zarf * 0.2;
            halkaParlak += max(0.0, titresim) * zarf;
          }
        }
      }
      #endif

      p.y += w;
      vDalga = w;
      vHalkaParlak = min(1.0, halkaParlak);

      vec4 wp = modelMatrix * vec4(p, 1.0);
      vDunyaPos = wp.xyz;
      vec4 mv = viewMatrix * wp;
      vSisMesafe = length(mv.xyz);
      gl_Position = projectionMatrix * mv;
    }
  `;

  const fragmentShader = /* glsl */ `
    uniform float uZaman, uHaritaBoyut, uSisYogunluk;
    uniform vec3 uDerinRenk, uSigRenk, uKopukRenk, uUfukRenk, uAyYon;
    uniform sampler2D uYukseklikHarita;
    varying vec3 vDunyaPos;
    varying float vDalga;
    varying float vHalkaParlak;
    varying float vSisMesafe;

    void main() {
      vec2 uv = (vDunyaPos.xz / uHaritaBoyut) + 0.5;
      float araziH = (uv.x > 0.0 && uv.x < 1.0 && uv.y > 0.0 && uv.y < 1.0)
        ? (texture2D(uYukseklikHarita, uv).r * 10.0 - 3.0)
        : -3.0;
      float derinlik = max(0.0, -araziH);

      // Dalga + ince kirilim normali (WebGL2 dFdx/dFdy)
      float mikroX = sin(vDunyaPos.x * 1.7 + uZaman * 1.4) * 0.04;
      float mikroZ = cos(vDunyaPos.z * 1.6 - uZaman * 1.2) * 0.04;
      vec3 N = normalize(vec3(-dFdx(vDalga) * 2.4 + mikroX, 1.0, -dFdy(vDalga) * 2.4 + mikroZ));
      vec3 V = normalize(cameraPosition - vDunyaPos);

      // Derinlige gore sig/derin renk + Fresnel
      vec3 col = mix(uSigRenk, uDerinRenk, smoothstep(0.0, 2.3, derinlik));
      float fresnel = pow(1.0 - max(dot(N, V), 0.0), 3.0);
      col = mix(col, mix(uUfukRenk, vec3(0.24, 0.44, 0.68), 0.45), fresnel * 0.68);

      // Kiyi kopugu
      float kopukDalga = sin(derinlik * 16.0 - uZaman * 2.6 + vDunyaPos.x * 0.6 + vDunyaPos.z * 0.6) * 0.5 + 0.5;
      float kiyiCizgi = smoothstep(0.32, 0.02, derinlik);
      float kopukBant = smoothstep(0.75, 0.08, derinlik) * smoothstep(0.52, 0.72, kopukDalga + (0.35 - derinlik));
      float kopuk = clamp(max(kiyiCizgi * 0.82, kopukBant * 0.72), 0.0, 0.88);
      col = mix(col, uKopukRenk, kopuk);

      // Ay yansimasi seridi
      vec3 H = normalize(uAyYon + V);
      float specKeskin = pow(max(dot(N, H), 0.0), 76.0);
      float specYumusak = pow(max(dot(N, H), 0.0), 14.0);
      col += vec3(0.86, 0.93, 1.0) * (specKeskin * 0.92 + specYumusak * 0.16);

      // Fare halkasi pariltisi
      col = mix(col, uKopukRenk, vHalkaParlak * 0.38);

      // Ufuk sisi (FogExp2 ile birebir ayni renk ve yogunluk)
      float sis = 1.0 - exp(-pow(vSisMesafe * uSisYogunluk, 2.0));
      col = mix(col, uUfukRenk, clamp(sis, 0.0, 1.0));

      float alfa = mix(0.82, 0.96, smoothstep(0.0, 0.38, derinlik));
      gl_FragColor = vec4(col, max(alfa, sis));
      ${kalite === 'dusuk' ? '#include <tonemapping_fragment>\n#include <colorspace_fragment>' : ''}
    }
  `;

  const mat = new THREE.ShaderMaterial({
    uniforms,
    vertexShader,
    fragmentShader,
    transparent: true,
    depthWrite: true,
    fog: false
  });

  const mesh = new THREE.Mesh(geo, mat);
  mesh.position.y = -3.2;

  function yukseklikAyarla(y) {
    mesh.position.y = y;
  }

  function temaGuncelle(yeniTema) {
    const p = temaPaleti(yeniTema);
    uniforms.uDerinRenk.value.copy(p.derinSu);
    uniforms.uSigRenk.value.copy(p.sigSu);
    uniforms.uKopukRenk.value.copy(p.kopuk);
    uniforms.uUfukRenk.value.copy(p.ufuk);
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

  return { mesh, yukseklikAyarla, sisAyarla, temaGuncelle, dalgaEkle, guncelle, temizle };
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
  if (toplam <= maksSayi) return hamNoktalar;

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
      float bas = 0.15 + aTohum.x * 0.22;
      float t = clamp((uGecen - bas) / 1.62, 0.0, 1.0);
      float e = 1.0 - pow(1.0 - t, 4.0);

      vec3 pos = mix(position, aHedef, e);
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

      float sonusT = clamp((uGecen - 1.65) / 0.5, 0.0, 1.0);
      vAlfa = 1.0 - (1.0 - pow(1.0 - sonusT, 3.0));
      vGirdap = zarf;

      vec4 mvPos = modelViewMatrix * vec4(pos, 1.0);
      gl_Position = projectionMatrix * mvPos;
      float metinBoyut = uNoktaBoyut * 0.85;
      float dunyaBoyut = uNoktaBoyut * clamp(28.0 / max(4.0, -mvPos.z), 0.75, 1.85);
      gl_PointSize = mix(metinBoyut, dunyaBoyut, smoothstep(0.0, 0.25, e));
    }
  `;

  const fragmentShader = /* glsl */ `
    uniform vec3 uRenk, uVurguRenk;
    varying float vAlfa, vGirdap;
    void main() {
      float d = length(gl_PointCoord - 0.5);
      if (d > 0.5) discard;
      float kenar = smoothstep(0.5, 0.18, d);
      vec3 renk = mix(uRenk, uVurguRenk, vGirdap * 0.22);
      gl_FragColor = vec4(renk, kenar * vAlfa);
      ${kalite === 'dusuk' ? '#include <colorspace_fragment>' : ''}
    }
  `;

  const mat = new THREE.ShaderMaterial({
    uniforms,
    vertexShader,
    fragmentShader,
    transparent: true,
    depthWrite: false,
    fog: false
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
      const ox = (((px - tLeft) / w) * 2 - 1) * yariW;
      const oy = (-((py - tTop) / h) * 2 + 1) * yariH;

      baslangic[i * 3] = geciciMerkez.x + geciciSag.x * ox + geciciYukari.x * oy;
      baslangic[i * 3 + 1] = geciciMerkez.y + geciciSag.y * ox + geciciYukari.y * oy;
      baslangic[i * 3 + 2] = geciciMerkez.z + geciciSag.z * ox + geciciYukari.z * oy;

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

  return { points, hazirla, ilerlemeAyarla, dprAyarla, gizle, temaGuncelle, temizle };
}

// --- ANA GIRIS NOKTASI ---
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
  renderer.toneMapping = THREE.AgXToneMapping;
  renderer.toneMappingExposure = 1.18;
  renderer.shadowMap.enabled = kalite === 'yuksek';
  renderer.shadowMap.type = THREE.PCFShadowMap;

  const palet = temaPaleti(tema);
  const sahne = new THREE.Scene();
  sahne.background = new THREE.Color(tema.zemin);
  sahne.fog = new THREE.FogExp2(palet.ufuk.getHex(), 0.0085);

  const kamera = new THREE.PerspectiveCamera(42, 1, 0.2, 560);
  const { pozisyonEgrisi, hedefEgrisi, odakEgrisi } = kameraYoluKur();
  const geciciPoz = new THREE.Vector3();
  const geciciHedef = new THREE.Vector3();
  const geciciOdak = new THREE.Vector3();
  const geciciSag = new THREE.Vector3();
  const geciciYukari = new THREE.Vector3();

  // Isiklar: soguk gece dolgu + yan-arkadan ay isigi (rim/key)
  const ortamIsigi = new THREE.HemisphereLight(palet.ortamUst, palet.ortamAlt, 1.08);
  const ayIsigi = new THREE.DirectionalLight('#c6deff', 1.85);
  ayIsigi.position.copy(AY_YON).multiplyScalar(44);
  if (kalite === 'yuksek') {
    ayIsigi.castShadow = true;
    ayIsigi.shadow.mapSize.set(1024, 1024);
    ayIsigi.shadow.radius = 3;
    ayIsigi.shadow.bias = -0.0006;
    ayIsigi.shadow.normalBias = 0.03;
    ayIsigi.shadow.camera.left = -16;
    ayIsigi.shadow.camera.right = 16;
    ayIsigi.shadow.camera.top = 16;
    ayIsigi.shadow.camera.bottom = -16;
    ayIsigi.shadow.camera.near = 10;
    ayIsigi.shadow.camera.far = 88;
  }
  sahne.add(ortamIsigi, ayIsigi);

  // Alt sistemler
  const gokyuzu = gokyuzuKur(tema, kalite);
  sahne.add(gokyuzu.grup);

  const yukseklikDokusu = yukseklikDokusuOlustur();
  const ada = adaKur(tema, kalite);
  ada.grup.visible = false;
  sahne.add(ada.grup);

  const su = suKur(tema, kalite, yukseklikDokusu);
  su.mesh.visible = false;
  sahne.add(su.mesh);

  const parcaciklar = parcacikSistemiKur(
    { tema, kalite, kodSatirlari, kodFontu },
    ada.yuzeyNoktalari
  );
  sahne.add(parcaciklar.points);

  // Post-processing: yalniz yuksek kalitede tek gecisli esik-tabanli bloom
  let composer = null;
  let renderPass = null;
  let bloomPass = null;
  let outputPass = null;
  if (kalite === 'yuksek') {
    composer = new EffectComposer(renderer);
    renderPass = new RenderPass(sahne, kamera);
    bloomPass = new UnrealBloomPass(new THREE.Vector2(1, 1), 0.5, 0.45, 1.02);
    outputPass = new OutputPass();
    composer.addPass(renderPass);
    composer.addPass(bloomPass);
    composer.addPass(outputPass);
  }

  let durum = 'bekliyor';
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

  // Fare dalgasi ve paralaks durumu
  const isin = new THREE.Raycaster();
  const fareNdc = new THREE.Vector2();
  const suDuzlemi = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0);
  const kesisimNoktasi = new THREE.Vector3();
  const sonDalgaKonum = new THREE.Vector2(9999, 9999);
  let sonDalgaZamani = -1;
  let hedefParalaksX = 0;
  let hedefParalaksY = 0;
  let mevcutParalaksX = 0;
  let mevcutParalaksY = 0;

  function mesafeCarpaniHesapla(aspect, oran) {
    if (aspect >= 1) {
      return Math.max(1, 1.25 / aspect);
    }
    // Dikey ekranda (375x812 vb.): hero'da ada genisligin ~%85'ini kaplar
    const dikeyHero = Math.max(1.15, 0.76 / aspect);
    const dikeyBolge = Math.max(1.2, 0.86 / aspect);
    const bolgeGecis = aralik(oran, 0, 0.3);
    return dikeyHero * (1 - bolgeGecis) + dikeyBolge * bolgeGecis;
  }

  function kameraKonumla(oran, canliEfekt = false) {
    const t = Math.max(0, Math.min(1, oran));
    const aspect = Math.max(0.3, kamera.aspect || 1);
    const mesafeCarpan = mesafeCarpaniHesapla(aspect, t);
    const dikeyKarisim = 1 - aralik(aspect, 0.72, 1.0);

    pozisyonEgrisi.getPointAt(t, geciciPoz);
    hedefEgrisi.getPointAt(t, geciciHedef);
    odakEgrisi.getPointAt(t, geciciOdak);

    geciciPoz.sub(geciciOdak).multiplyScalar(mesafeCarpan).add(geciciOdak);
    geciciHedef.lerp(geciciOdak, dikeyKarisim);

    // Dikey ekranda hero'da ada alt yarida ortali (ust yarida baslik ve dugmeler)
    if (dikeyKarisim > 0.001) {
      const heroAgirlik = 1 - aralik(t, 0, 0.28);
      geciciHedef.y += dikeyKarisim * (heroAgirlik * 9.8 + (1 - heroAgirlik) * 1.6);
    }

    kamera.position.copy(geciciPoz);
    kamera.lookAt(geciciHedef);

    if (canliEfekt) {
      kamera.updateMatrixWorld();
      geciciSag.setFromMatrixColumn(kamera.matrixWorld, 0).normalize();
      geciciYukari.setFromMatrixColumn(kamera.matrixWorld, 1).normalize();
      const nefes = Math.sin(toplamSure * 0.75) * 0.1;
      kamera.position.addScaledVector(geciciSag, mevcutParalaksX * 0.3);
      kamera.position.addScaledVector(geciciYukari, nefes + mevcutParalaksY * 0.16);
      kamera.lookAt(geciciHedef);
    }

    kamera.updateMatrixWorld();
  }

  function sahneyiCiz() {
    if (composer && durum !== 'bekliyor') {
      composer.render();
    } else {
      renderer.render(sahne, kamera);
    }
  }

  function boyutGuncelle() {
    if (yokEdildi) return;
    const w = Math.max(1, window.innerWidth || canvas.clientWidth || 1);
    const h = Math.max(1, window.innerHeight || canvas.clientHeight || 1);
    const maxDpr = kalite === 'yuksek' ? 1.5 : 1;
    let dpr = Math.min(window.devicePixelRatio || 1, maxDpr);
    if (w * h * dpr * dpr > MAKS_PIKSEL) {
      dpr = Math.sqrt(MAKS_PIKSEL / (w * h));
    }

    renderer.setPixelRatio(dpr);
    renderer.setSize(w, h, false);
    if (composer) {
      composer.setPixelRatio(dpr);
      composer.setSize(w, h);
      bloomPass.setSize(w, h);
    }

    parcaciklar.dprAyarla(dpr);
    gokyuzu.dprAyarla(dpr);
    ada.dprAyarla(dpr);

    kamera.aspect = w / h;
    kamera.updateProjectionMatrix();

    const mesafeCarpan = mesafeCarpaniHesapla(Math.max(0.3, kamera.aspect), mevcutOran);
    const sisYogunluk = 0.0085 / Math.max(1, mesafeCarpan * 0.92);
    sahne.fog.density = sisYogunluk;
    su.sisAyarla(sisYogunluk);

    if (durum !== 'derleniyor') {
      kameraKonumla(mevcutOran, durum === 'hazir');
    }
  }

  function temaUygula(yeniTema) {
    if (yokEdildi || !yeniTema) return;
    tema = { ...tema, ...yeniTema };
    const p = temaPaleti(tema);
    sahne.background.set(tema.zemin);
    sahne.fog.color.copy(p.ufuk);
    renderer.setClearColor(tema.zemin, 1);
    ortamIsigi.color.copy(p.ortamUst);
    ortamIsigi.groundColor.copy(p.ortamAlt);
    gokyuzu.temaGuncelle(tema);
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
    kameraKonumla(mevcutOran, true);
    gokyuzu.acilisAyarla(1);
    ada.grup.visible = true;
    ada.gorunurlukAyarla(1);
    ada.isikSiddetiAyarla(1);
    su.mesh.visible = true;
    su.yukseklikAyarla(0);
    parcaciklar.gizle();
    ada.guncelle(0, toplamSure, 1);
    su.guncelle(toplamSure);
    gokyuzu.guncelle(toplamSure);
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

      parcaciklar.ilerlemeAyarla(gecen);

      const gokP = easeOutExpoYumusak(aralik(gecen, 0.75, 1.95));
      gokyuzu.acilisAyarla(gokP);
      gokyuzu.guncelle(toplamSure);

      const adaP = easeOutExpoYumusak(aralik(gecen, 1.2, 1.95));
      ada.grup.visible = adaP > 0.001;
      ada.gorunurlukAyarla(adaP);

      const suP = easeOutExpoYumusak(aralik(gecen, 1.4, 2.15));
      su.mesh.visible = suP > 0.001;
      su.yukseklikAyarla(-3.2 * (1 - suP));

      const isikP = easeOutExpoYumusak(aralik(gecen, 1.8, 2.2));
      ada.isikSiddetiAyarla(isikP);

      ada.guncelle(dt, toplamSure, isikP);
      su.guncelle(toplamSure);

      if (p >= 1) {
        bitmisDurumaGec();
      }
    } else if (durum === 'hazir') {
      const yumusak = 1 - Math.exp(-5.0 * dt);
      mevcutOran += (hedefOran - mevcutOran) * yumusak;
      if (Math.abs(hedefOran - mevcutOran) < 0.0001) mevcutOran = hedefOran;

      const pYumusak = 1 - Math.exp(-4.0 * dt);
      mevcutParalaksX += (hedefParalaksX - mevcutParalaksX) * pYumusak;
      mevcutParalaksY += (hedefParalaksY - mevcutParalaksY) * pYumusak;

      kameraKonumla(mevcutOran, true);
      ada.guncelle(dt, toplamSure, 1);
      su.guncelle(toplamSure);
      gokyuzu.guncelle(toplamSure);
    }

    sahneyiCiz();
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
    if (e.pointerType !== 'mouse' || durum !== 'hazir' || duraklatildi) return;
    const w = window.innerWidth || 1;
    const h = window.innerHeight || 1;
    const nx = (e.clientX / w) * 2 - 1;
    const ny = -(e.clientY / h) * 2 + 1;
    hedefParalaksX = nx;
    hedefParalaksY = ny;

    if (kalite !== 'yuksek') return;
    fareNdc.set(nx, ny);
    isin.setFromCamera(fareNdc, kamera);
    if (isin.ray.intersectPlane(suDuzlemi, kesisimNoktasi)) {
      if (Math.hypot(kesisimNoktasi.x, kesisimNoktasi.z) > 58) return;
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
  window.addEventListener('pointermove', fareHareketi, { passive: true });

  // Ilk kurulum: yalniz tema.zemin renginde siyah/gece ekran
  boyutGuncelle();
  kameraKonumla(0, false);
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
    kameraKonumla(mevcutOran, false);
    const tuvalKutu = typeof canvas.getBoundingClientRect === 'function'
      ? canvas.getBoundingClientRect()
      : null;
    parcaciklar.hazirla(kutu, kamera, tuvalKutu);
    derleBaslangic = performance.now();
    if (!duraklatildi && !document.hidden) {
      sahneyiCiz();
    }
    donguyuBaslat();

    return derleSozu;
  }

  function atla() {
    if (yokEdildi) return;
    bitmisDurumaGec();
    if (!duraklatildi && !document.hidden) {
      sahneyiCiz();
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
    window.removeEventListener('pointermove', fareHareketi);
    if (derleCoz) {
      const coz = derleCoz;
      derleCoz = null;
      derleSozu = null;
      coz();
    }
    gokyuzu.temizle();
    ada.temizle();
    su.temizle();
    parcaciklar.temizle();
    yukseklikDokusu.dispose();
    if (composer) {
      if (typeof bloomPass.dispose === 'function') bloomPass.dispose();
      if (typeof outputPass.dispose === 'function') outputPass.dispose();
      if (typeof renderPass.dispose === 'function') renderPass.dispose();
      if (typeof composer.dispose === 'function') composer.dispose();
    }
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
