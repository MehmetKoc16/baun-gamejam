import * as THREE from 'three';
import { EffectComposer } from 'three/addons/postprocessing/EffectComposer.js';
import { RenderPass } from 'three/addons/postprocessing/RenderPass.js';
import { UnrealBloomPass } from 'three/addons/postprocessing/UnrealBloomPass.js';
import { OutputPass } from 'three/addons/postprocessing/OutputPass.js';
import { kaleOlustur } from './kale.js';
import { fenerOlustur } from './fener.js';
import { limanOlustur } from './liman.js';
import { kampOlustur } from './kamp.js';
import { volkanOlustur } from './volkan.js';
import { dogaOlustur } from './doga.js';
import { kuslarOlustur } from './kuslar.js';
import { gemiOlustur, GEMI_TEMAS_YARICAPI } from './gemi.js';
import { buglarOlustur } from './buglar.js';
import { havaiFisekOlustur } from './havaifisek.js';
import { yarisOlustur } from './yaris.js';
import { siselerOlustur } from './siseler.js';
import { karakterlerOlustur } from './karakterler.js';

const BOLGELER = [
  { id: 'basvuru', oran: 0 },
  { id: 'kamp', oran: 0.33 },
  { id: 'jam', oran: 0.66 },
  { id: 'odul', oran: 1 }
];
const BOLGE_IDLERI = ['basvuru', 'kamp', 'jam', 'odul'];
const BOLGE_KARAKTER = { basvuru: 'defterdar', kamp: 'mentor', jam: 'gozcu', odul: 'kahya' };

const VARSAYILAN_TEMA = { zemin: '#0b0e14', murekkep: '#e6edf3', vurgu1: '#ff6b4a', vurgu2: '#f4c95d', su: '#12263a', kara: '#28363d' };

const MAKS_PIKSEL = 1500000;
const DERLE_SURESI = 2.2;
const TUTUNMA_SURESI = 0.22;
const HARITA_BOYUT = 52.0;
const HARITA_ALT = -3.5;
const HARITA_ARALIK = 12.0;

const KALE_X = -5.4, KALE_Z = -5.2;
const VOLKAN_X = 5.6, VOLKAN_Z = -6.2, VOLKAN_KRATER_R = 1.65;
const KAMP_X = 7.0, KAMP_Z = 5.2;
const FENER_X = -9.6, FENER_Z = 5.8;
const KOY_X = -6.4, KOY_Z = 10.6;

const KAMERA_POZ = [
  [-26.0, 21.2, 46.5],
  [27.5, 10.2, 23.0],
  [28.5, 12.6, -25.5],
  [-31.5, 16.5, -28.5]
];
const KAMERA_HEDEF = [
  [-8.2, 8.6, -4.5],
  [2.8, 3.8, 10.2],
  [9.8, 5.8, -1.5],
  [-0.2, 8.2, -10.8]
];

const AY_YON = new THREE.Vector3(21.5, 3.6, -29.5).normalize();
const TELEFON_AY_YON = new THREE.Vector3(33.0, 2.2, -16.5).normalize();
const AY_ISIK_YON = new THREE.Vector3(21.5, 13.5, -29.5).normalize();

const GERSTNER_DALGALAR = [
  { dx: 0.82, dz: 0.57, boy: 15.0, diklik: 0.075, hiz: 0.85 },
  { dx: -0.45, dz: 0.89, boy: 10.2, diklik: 0.068, hiz: 0.92 },
  { dx: 0.34, dz: -0.94, boy: 6.8, diklik: 0.058, hiz: 0.98 },
  { dx: -0.88, dz: -0.47, boy: 4.6, diklik: 0.048, hiz: 1.05 },
  { dx: 0.95, dz: -0.31, boy: 3.2, diklik: 0.038, hiz: 1.1 },
  { dx: -0.22, dz: 0.97, boy: 2.3, diklik: 0.030, hiz: 1.15 }
].map((w) => {
  const l = Math.hypot(w.dx, w.dz) || 1;
  return { dx: w.dx / l, dz: w.dz / l, boy: w.boy, diklik: w.diklik, hiz: w.hiz };
});

const GEMI_ROTA = [
  [-22.5, 11.0], [-11.5, 22.5], [8.5, 22.8], [23.0, 12.0],
  [23.5, -8.5], [11.5, -22.5], [-10.0, -23.0], [-23.5, -9.0]
];
const GEMI_OYUN_ROTA = [
  [-15.2, 25.4], [-11.8, 19.6], [8.5, 22.8], [23.0, 12.0],
  [23.5, -8.5], [11.5, -22.5], [-10.0, -23.0], [-23.5, -9.0], [-18.5, 31.0]
];
const SISE_ADAYLARI = [
  { id: 'sise-1', x: -1.5, z: 20.5 },
  { id: 'sise-2', x: 11.8, z: 17.6 },
  { id: 'sise-3', x: 20.8, z: 2.4 },
  { id: 'sise-4', x: 14.8, z: -16.2 },
  { id: 'sise-5', x: -1.6, z: -21.2 },
  { id: 'sise-6', x: -19.8, z: -3.2 }
];

const YARIS_KAPI_ACILARI = [2.05, 3.1, 4.15, 5.2, 0.0, 1.02];
const YARIS_KAPI_R = 21.5;
const ARAYUZ_SECICI = 'a,button,input,select,textarea,label,dialog,[role="dialog"],nav,header,aside,footer,.ust-cubuk,.menu-sarici,.ana-menu,.gorev-gunlugu,.bolge-panel,.duraklar,.oyun-hud,.dumen-katmani,.rozet-dialog,.basarim-bildirim,.panel,.oyun-katmani,.mod-secim-katmani,.diyalog-kutu,.bilgi-panel,.telsiz-kutu,.sise-kart,.final-kart,.pusula-sarici,.oyun-gorev,.sanal-joystick,[data-arayuz]';

let sisChunkYamalandi = false;

const GOK_GRADYAN_GLSL = `
vec3 gokRengi(vec3 d,vec3 tepe,vec3 ufuk,vec3 ayYon,vec3 ayParilti){
float h=clamp(max(d.y,0.0)*2.6,0.0,1.0);
vec3 g=mix(ufuk,tepe,pow(h,0.62));
float ay=max(dot(d,ayYon),0.0);
float sac=pow(ay,7.0)*0.24*(1.0-h*0.65);
float hale=pow(ay,26.0)*0.34+pow(ay,220.0)*0.72;
g+=ayParilti*(sac+hale)*smoothstep(-0.04,0.06,d.y);
return g;
}`;

function sisChunklariniOzellestir() {
  if (sisChunkYamalandi) return;
  sisChunkYamalandi = true;
  THREE.ShaderChunk.fog_pars_vertex = `#ifdef USE_FOG
varying float vFogDepth;
varying vec3 vSisDunyaPos;
#endif`;
  THREE.ShaderChunk.fog_vertex = `#ifdef USE_FOG
vFogDepth = - mvPosition.z;
vec3 sisV = mvPosition.xyz - viewMatrix[3].xyz;
vSisDunyaPos = vec3( dot( viewMatrix[0].xyz, sisV ), dot( viewMatrix[1].xyz, sisV ), dot( viewMatrix[2].xyz, sisV ) );
#endif`;
  THREE.ShaderChunk.fog_pars_fragment = `#ifdef USE_FOG
uniform vec3 fogColor;
varying float vFogDepth;
varying vec3 vSisDunyaPos;
uniform vec3 uSisAyYon;
uniform vec3 uSisParilti;
uniform float uSisZaman;
uniform float uSisGurultu;
#ifdef FOG_EXP2
uniform float fogDensity;
#else
uniform float fogNear;
uniform float fogFar;
#endif
float sisHash(vec2 p){return fract(sin(dot(p,vec2(127.1,311.7)))*43758.5453);}
float sisVal(vec2 p){
vec2 i=floor(p),f=fract(p);f=f*f*(3.0-2.0*f);
return mix(mix(sisHash(i),sisHash(i+vec2(1.0,0.0)),f.x),mix(sisHash(i+vec2(0.0,1.0)),sisHash(i+vec2(1.0,1.0)),f.x),f.y);
}
#endif`;
  THREE.ShaderChunk.fog_fragment = `#ifdef USE_FOG
#ifdef FOG_EXP2
float mesafeSis = 1.0 - exp( - fogDensity * fogDensity * vFogDepth * vFogDepth );
#else
float mesafeSis = smoothstep( fogNear, fogFar, vFogDepth );
#endif
float yukY = max( vSisDunyaPos.y, 0.0 );
float yukCarpan = 0.15 + 0.85 * exp( - yukY * 0.28 ) * ( 1.0 - 0.62 * smoothstep( 4.0, 7.0, vSisDunyaPos.y ) );
float katmanSis = exp( - yukY * 0.45 ) * smoothstep( 16.0, 68.0, vFogDepth ) * 0.22;
float gKat = 0.0;
if ( uSisGurultu > 0.5 ) {
vec2 gp = vSisDunyaPos.xz * 0.036 + vec2( uSisZaman * 0.035, -uSisZaman * 0.022 );
float g = sisVal( gp ) * 0.65 + sisVal( gp * 2.1 - vec2( uSisZaman * 0.05, uSisZaman * 0.03 ) ) * 0.35;
gKat = ( g - 0.45 ) * 0.24 * exp( - yukY * 0.38 ) * smoothstep( 14.0, 62.0, vFogDepth );
}
float fogFactor = clamp( mesafeSis * yukCarpan + katmanSis + gKat, 0.0, 1.0 );
vec3 sisBakis = normalize( vSisDunyaPos - cameraPosition );
float sisIleri = pow( max( dot( sisBakis, uSisAyYon ), 0.0 ), 6.0 );
vec3 sisRenk = mix( fogColor, uSisParilti, sisIleri * 0.68 );
gl_FragColor.rgb = mix( gl_FragColor.rgb, sisRenk, fogFactor );
#endif`;
}

function sisUniformBagla(nesne, sisUniformlari) {
  const bagla = (m) => {
    if (!m || m.fog === false || m.userData._sisBagli) return;
    m.userData._sisBagli = true;
    if (m.isShaderMaterial) {
      if (m.uniforms) Object.assign(m.uniforms, sisUniformlari);
      return;
    }
    const eski = m.onBeforeCompile;
    m.onBeforeCompile = (shader, renderer) => {
      if (eski) eski(shader, renderer);
      Object.assign(shader.uniforms, sisUniformlari);
    };
  };
  if (nesne.isMaterial) { bagla(nesne); return; }
  nesne.traverse((o) => {
    if (!o.material) return;
    if (Array.isArray(o.material)) o.material.forEach(bagla);
    else bagla(o.material);
  });
}

const easeOutExpoYumusak = (t) => {
  const x = Math.max(0, Math.min(1, t));
  return 1 - Math.pow(1 - x, 4);
};

const aralik = (d, bas, bit) => (bit <= bas ? (d >= bit ? 1 : 0) : Math.max(0, Math.min(1, (d - bas) / (bit - bas))));
const yumusakAdim = (k0, k1, x) => {
  const t = aralik(x, k0, k1);
  return t * t * (3 - 2 * t);
};
const renkKaristir = (a, b, o) => new THREE.Color(a).lerp(new THREE.Color(b), o);

function temaPaleti(tema) {
  return {
    tepe: renkKaristir(tema.zemin, '#060c1c', 0.4),
    ufuk: renkKaristir(tema.su, '#1d3457', 0.5),
    ayParilti: renkKaristir('#7eaee8', tema.murekkep, 0.25),
    derinSu: renkKaristir(tema.su, '#071428', 0.52),
    sigSu: renkKaristir(tema.su, '#1e647a', 0.58),
    kopuk: renkKaristir('#6d93b8', tema.murekkep, 0.18),
    ortamUst: renkKaristir('#567db8', tema.murekkep, 0.12),
    ortamAlt: renkKaristir(tema.zemin, '#141d2e', 0.55)
  };
}

function hash2(x, z) {
  const n = Math.sin(x * 127.1 + z * 311.7) * 43758.5453123;
  return n - Math.floor(n);
}

function gurultu2D(x, z) {
  const ix = Math.floor(x), iz = Math.floor(z);
  const fx = x - ix, fz = z - iz;
  const ux = fx * fx * (3 - 2 * fx), uz = fz * fz * (3 - 2 * fz);
  const a = hash2(ix, iz), b = hash2(ix + 1, iz);
  const c = hash2(ix, iz + 1), d = hash2(ix + 1, iz + 1);
  return a + (b - a) * ux + (c - a) * uz + (a - b - c + d) * ux * uz;
}

function fbm2D(x, z) {
  let toplam = 0, genlik = 0.5, frekans = 1;
  for (let i = 0; i < 4; i++) {
    toplam += genlik * gurultu2D(x * frekans, z * frekans);
    frekans *= 2.03;
    genlik *= 0.5;
  }
  return toplam;
}

function heightAt(x, z) {
  const r = Math.hypot(x, z);
  const aci = Math.atan2(z, x);
  let kiyiR =
    14.2 +
    Math.sin(aci * 2 + 0.45) * 1.25 +
    Math.sin(aci * 3 - 1.1) * 0.95 +
    (fbm2D(x * 0.135 + 3.1, z * 0.135 - 1.7) - 0.5) * 4.2;

  const dKoy = Math.hypot(x - KOY_X, z - KOY_Z);
  if (dKoy < 4.9) kiyiR -= (1 - yumusakAdim(0, 4.9, dKoy)) * 3.35;

  const dFener = Math.hypot(x - FENER_X, z - FENER_Z);
  if (dFener < 4.2) kiyiR += (1 - yumusakAdim(0, 4.2, dFener)) * 1.7;

  const etekGenis = 6.2;
  if (r >= kiyiR + etekGenis) return -3.2;

  let h;
  if (r < kiyiR) {
    const icOran = 1 - r / Math.max(0.5, kiyiR);
    h = Math.pow(icOran, 0.66) * 2.65 +
      (fbm2D(x * 0.22 + 7.2, z * 0.22 + 2.4) - 0.48) * 1.4 * Math.min(1, icOran * 2.6);
  } else {
    h = -3.2 * yumusakAdim(0, etekGenis, r - kiyiR);
  }

  if (dKoy < 4.1) {
    const k = (1 - yumusakAdim(0, 4.1, dKoy)) * 0.72;
    h = h * (1 - k) - 1.15 * k;
  }

  if (dFener < 4.2) {
    h += (1 - yumusakAdim(0, 4.2, dFener)) * 1.75;
    if (dFener < 1.65) {
      const duz = (1 - yumusakAdim(0.6, 1.65, dFener)) * 0.72;
      h = h * (1 - duz) + 2.15 * duz;
    }
  }

  const dKamp = Math.hypot(x - KAMP_X, z - KAMP_Z);
  if (dKamp < 5.0) {
    const k = (1 - yumusakAdim(2.8, 5.0, dKamp)) * 0.94;
    h = h * (1 - k) + 1.75 * k;
  }

  const dVolkan = Math.hypot(x - VOLKAN_X, z - VOLKAN_Z);
  if (dVolkan < 7.2) {
    const k = Math.pow(1 - dVolkan / 7.2, 1.12);
    h += k * 5.8 + (fbm2D(x * 0.6 + 1.3, z * 0.6 - 4.1) - 0.5) * 0.55 * k;
    if (dVolkan < 1.8) h -= (1 - yumusakAdim(0.35, 1.8, dVolkan)) * 2.15;
  }

  const dKale = Math.hypot(x - KALE_X, z - KALE_Z);
  if (dKale < 7.6) {
    h += Math.pow(1 - dKale / 7.6, 1.2) * 4.0;
    if (dKale < 3.8) {
      const duz = 1 - yumusakAdim(2.8, 3.8, dKale);
      h = h * (1 - duz * 0.96) + 5.25 * (duz * 0.96);
    }
  }

  return Math.max(-3.2, h);
}

function suYuksekligiOlustur(dalgalar) {
  return function suYuksekligi(x, z, t) {
    const der = Math.max(0, -heightAt(x, z));
    const sonum = yumusakAdim(0.0, 2.2, der);
    let y = 0;
    for (let i = 0; i < dalgalar.length; i++) {
      const w = dalgalar[i];
      const q = w.diklik * sonum;
      const k = (Math.PI * 2) / w.boy;
      const c = Math.sqrt(9.8 / k) * w.hiz;
      const f = k * (w.dx * x + w.dz * z - c * t);
      y += (q / k) * Math.sin(f);
    }
    return y;
  };
}

function yukseklikDokusuOlustur() {
  const boyut = 128;
  const veri = new Uint8Array(boyut * boyut * 4);
  for (let iz = 0; iz < boyut; iz++) {
    const z = (iz / (boyut - 1) - 0.5) * HARITA_BOYUT;
    for (let ix = 0; ix < boyut; ix++) {
      const x = (ix / (boyut - 1) - 0.5) * HARITA_BOYUT;
      const v = Math.round(Math.max(0, Math.min(1, (heightAt(x, z) - HARITA_ALT) / HARITA_ARALIK)) * 255);
      const idx = (iz * boyut + ix) * 4;
      veri[idx] = veri[idx + 1] = veri[idx + 2] = v;
      veri[idx + 3] = 255;
    }
  }
  const tex = new THREE.DataTexture(veri, boyut, boyut, THREE.RGBAFormat);
  tex.magFilter = tex.minFilter = THREE.LinearFilter;
  tex.wrapS = tex.wrapT = THREE.ClampToEdgeWrapping;
  tex.needsUpdate = true;
  return tex;
}

function haleDokusuOlustur() {
  const c = document.createElement('canvas');
  c.width = c.height = 64;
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

function gokyuzuKur(tema, kalite) {
  const palet = temaPaleti(tema);
  const kubbeGeo = new THREE.SphereGeometry(420, 24, 16);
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
    vertexShader: `varying vec3 vYon;void main(){vYon=normalize(position);gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.0);}`,
    fragmentShader: `uniform vec3 uTepe,uUfuk,uZemin,uAyYon,uAyParilti;uniform float uAcilis;varying vec3 vYon;
${GOK_GRADYAN_GLSL}
void main(){
vec3 d=normalize(vYon);
vec3 gok=gokRengi(d,uTepe,uUfuk,uAyYon,uAyParilti);
float ay=max(dot(d,uAyYon),0.0);
gok+=uAyParilti*smoothstep(0.9984,0.9994,ay)*0.65*smoothstep(-0.02,0.05,d.y);
gl_FragColor=vec4(mix(uZemin,gok,uAcilis),1.0);
}`
  });

  const kubbe = new THREE.Mesh(kubbeGeo, kubbeMat);
  kubbe.visible = false;

  const yildizSayi = kalite === 'yuksek' ? 320 : 140;
  const yPos = new Float32Array(yildizSayi * 3);
  const yTohum = new Float32Array(yildizSayi * 2);
  for (let i = 0; i < yildizSayi; i++) {
    const theta = hash2(i * 3.17, 11.7) * Math.PI * 2;
    const v = hash2(i * 7.31, 29.3);
    const cosPhi = 0.035 + Math.pow(v, 1.45) * 0.78;
    const sinPhi = Math.sqrt(Math.max(0, 1 - cosPhi * cosPhi));
    const r = 320 + hash2(i, 5.2) * 45;
    yPos[i * 3] = r * sinPhi * Math.cos(theta);
    yPos[i * 3 + 1] = r * cosPhi;
    yPos[i * 3 + 2] = r * sinPhi * Math.sin(theta);
    yTohum[i * 2] = hash2(i * 1.9, 41.2) * Math.PI * 2;
    yTohum[i * 2 + 1] = 0.65 + hash2(i * 5.7, 3.3) * 1.15;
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
    vertexShader: `attribute vec2 aTohum;uniform float uZaman,uDpr;varying float vParlak;
void main(){
float tit=0.68+0.32*sin(uZaman*(1.2+aTohum.y)+aTohum.x);
float yuk=normalize(position).y;
vParlak=tit*smoothstep(0.025,0.09,yuk);
gl_Position=projectionMatrix*modelViewMatrix*vec4(position,1.0);
gl_PointSize=(1.4+aTohum.y*1.25)*uDpr;}`,
    fragmentShader: `uniform vec3 uRenk;uniform float uAcilis;varying float vParlak;
void main(){
float d=length(gl_PointCoord-0.5);if(d>0.5)discard;
gl_FragColor=vec4(uRenk,smoothstep(0.5,0.08,d)*vParlak*uAcilis*0.85);}`
  });

  const yildizlar = new THREE.Points(yildizGeo, yildizMat);
  yildizlar.visible = false;
  yildizlar.frustumCulled = false;

  const grup = new THREE.Group();
  grup.add(kubbe, yildizlar);

  return {
    grup,
    acilisAyarla(p) {
      const k = Math.max(0, Math.min(1, p));
      kubbe.visible = k > 0.001;
      yildizlar.visible = k > 0.05;
      kubbeUniforms.uAcilis.value = yildizUniforms.uAcilis.value = k;
    },
    temaGuncelle(yeniTema) {
      const p = temaPaleti(yeniTema);
      kubbeUniforms.uTepe.value.copy(p.tepe);
      kubbeUniforms.uUfuk.value.copy(p.ufuk);
      kubbeUniforms.uZemin.value.set(yeniTema.zemin);
      kubbeUniforms.uAyParilti.value.copy(p.ayParilti);
      yildizUniforms.uRenk.value.copy(renkKaristir('#d8e8ff', yeniTema.murekkep, 0.35));
    },
    dprAyarla(dpr) { yildizUniforms.uDpr.value = Math.max(1, dpr); },
    ayYonAyarla(yon) { kubbeUniforms.uAyYon.value.copy(yon); },
    guncelle(zaman) { yildizUniforms.uZaman.value = zaman; },
    temizle() { kubbeGeo.dispose(); kubbeMat.dispose(); yildizGeo.dispose(); yildizMat.dispose(); }
  };
}

function adaGeometrisiOlustur(kalite) {
  const seg = kalite === 'yuksek' ? 80 : 48;
  const geo = new THREE.PlaneGeometry(HARITA_BOYUT, HARITA_BOYUT, seg, seg);
  geo.rotateX(-Math.PI / 2);
  const pos = geo.getAttribute('position');
  for (let i = 0; i < pos.count; i++) pos.setY(i, heightAt(pos.getX(i), pos.getZ(i)));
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
    const x = pos.getX(i), y = pos.getY(i), z = pos.getZ(i);
    const dVolkan = Math.hypot(x - VOLKAN_X, z - VOLKAN_Z);
    if (dVolkan < 2.0 && y > 2.6) gecici.copy(kor).lerp(bazalt, yumusakAdim(0.95, 2.0, dVolkan));
    else if (dVolkan < 5.8 && y > 1.9) gecici.copy(bazalt).lerp(kaya, yumusakAdim(3.0, 5.8, dVolkan) * 0.45);
    else if (y < 0.52) gecici.copy(kum);
    else if (norm.getY(i) < 0.8 || y > 4.6) gecici.copy(kaya);
    else gecici.copy(cimen);
    gecici.offsetHSL(0, 0, (hash2(x * 1.7 + i * 0.03, z * 1.7) - 0.5) * 0.06);
    col.setXYZ(i, gecici.r, gecici.g, gecici.b);
  }
  col.needsUpdate = true;
}

function dogaNoktalariUret(kalite, limanX, limanZ, karakterYerleri = []) {
  let tohum = 918273;
  const rast = () => { tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0; return tohum / 4294967296; };
  const yuksek = kalite === 'yuksek';
  const hedefAgac = yuksek ? 60 : 30;
  const hedefKumeAgac = Math.round(hedefAgac * 0.78);
  const hedefCali = yuksek ? 62 : 31;
  const hedefKaya = yuksek ? 44 : 22;
  const hedefCakil = yuksek ? 26 : 13;

  const noktalar = [];
  const agacYerleri = [];
  const caliYerleri = [];

  const egimHesapla = (x, z) => Math.hypot(
    (heightAt(x + 0.35, z) - heightAt(x - 0.35, z)) / 0.7,
    (heightAt(x, z + 0.35) - heightAt(x, z - 0.35)) / 0.7
  );

  // Yapi ayak izi yaricaplari: agaclar icin +1.8 pay, cali/kaya icin dar pay
  const yapiDisinda = (x, z, pay = 0) => {
    if (
      Math.hypot(x - KALE_X, z - KALE_Z) <= 2.8 + pay ||
      Math.hypot(x - VOLKAN_X, z - VOLKAN_Z) <= 3.2 + pay ||
      Math.hypot(x - KAMP_X, z - KAMP_Z) <= 2.6 + pay ||
      Math.hypot(x - FENER_X, z - FENER_Z) <= 1.8 + pay ||
      Math.hypot(x - limanX, z - limanZ) <= 2.2 + pay
    ) return false;
    for (let i = 0; i < karakterYerleri.length; i++) {
      const k = karakterYerleri[i];
      if (Math.hypot(x - k.x, z - k.z) <= 1.05 + pay * 0.55) return false;
    }
    return true;
  };

  const koridorAcik = (x, z, cx, cz, ox, oz, yariGen, maksUzak = 99) => {
    const vx = cx - ox, vz = cz - oz, len = Math.hypot(vx, vz) || 1;
    const ux = vx / len, uz = vz / len, dx = x - ox, dz = z - oz;
    const ileri = dx * ux + dz * uz;
    if (ileri <= 0 || ileri >= Math.min(len, maksUzak)) return true;
    return Math.abs(-dx * uz + dz * ux) >= yariGen;
  };

  const [cHero, cKamp, cVolk, cKale] = KAMERA_POZ;
  const agacKoridorAcik = (x, z) =>
    koridorAcik(x, z, cHero[0], cHero[2], KALE_X, KALE_Z, 2.5, 11.0) &&
    koridorAcik(x, z, cHero[0], cHero[2], FENER_X, FENER_Z, 2.5) &&
    koridorAcik(x, z, cHero[0], cHero[2], limanX, limanZ, 2.5) &&
    koridorAcik(x, z, cKamp[0], cKamp[2], KAMP_X, KAMP_Z, 2.5) &&
    koridorAcik(x, z, cVolk[0], cVolk[2], VOLKAN_X, VOLKAN_Z, 2.5) &&
    koridorAcik(x, z, cKale[0], cKale[2], KALE_X, KALE_Z, 2.6);

  const onCepheAcik = (x, z) =>
    koridorAcik(x, z, cHero[0], cHero[2], KALE_X, KALE_Z, 2.0, 5.5) &&
    koridorAcik(x, z, cKale[0], cKale[2], KALE_X, KALE_Z, 2.0, 5.5) &&
    koridorAcik(x, z, cHero[0], cHero[2], FENER_X, FENER_Z, 1.6, 4.2) &&
    koridorAcik(x, z, cHero[0], cHero[2], limanX, limanZ, 1.8, 4.5) &&
    koridorAcik(x, z, cKamp[0], cKamp[2], KAMP_X, KAMP_Z, 1.8, 5.0) &&
    koridorAcik(x, z, cVolk[0], cVolk[2], VOLKAN_X, VOLKAN_Z, 1.8, 5.0);

  const uzakMi = (liste, x, z, minD) => {
    const m2 = minD * minD;
    for (let i = 0; i < liste.length; i += 2) {
      const dx = liste[i] - x, dz = liste[i + 1] - z;
      if (dx * dx + dz * dz < m2) return false;
    }
    return true;
  };

  const agacEkle = (x, z, minD) => {
    const y = heightAt(x, z);
    if (y < 0.72 || y > 4.15 || !yapiDisinda(x, z, 1.8) || !agacKoridorAcik(x, z) || egimHesapla(x, z) > 0.62 || !uzakMi(agacYerleri, x, z, minD)) return false;
    agacYerleri.push(x, z);
    const p = rast(), tur = p < 0.48 ? 'cam' : (p < 0.88 ? 'koknar' : 'yaprakli');
    const olcek = tur === 'cam' ? 0.17 + rast() * 0.07 : (tur === 'koknar' ? 0.165 + rast() * 0.07 : 0.20 + rast() * 0.07);
    noktalar.push({ tur, x, y: y - 0.03, z, olcek, donus: rast() * Math.PI * 2 });
    return true;
  };

  const kumeler = [
    { x: 1.2, z: 0.8, r: 3.3 },
    { x: 0.2, z: -9.2, r: 3.0 },
    { x: 10.6, z: -0.8, r: 2.8 },
    { x: 1.4, z: 8.6, r: 3.0 },
    { x: -10.4, z: 0.4, r: 2.6 }
  ];
  for (let i = 0; i < 2400 && agacYerleri.length / 2 < hedefKumeAgac; i++) {
    const k = kumeler[Math.floor(rast() * kumeler.length)];
    const a = rast() * Math.PI * 2, r = (rast() + rast()) * 0.5 * k.r;
    agacEkle(k.x + Math.cos(a) * r, k.z + Math.sin(a) * r, 0.75);
  }
  for (let i = 0; i < 1600 && agacYerleri.length / 2 < hedefAgac; i++) {
    const a = rast() * Math.PI * 2, r = Math.sqrt(rast()) * 14.5;
    agacEkle(Math.cos(a) * r, Math.sin(a) * r, 1.45);
  }
  for (let i = 0; i < 1800 && caliYerleri.length / 2 < hedefCali; i++) {
    const a = rast() * Math.PI * 2, r = Math.sqrt(rast()) * 14.8, x = Math.cos(a) * r, z = Math.sin(a) * r, y = heightAt(x, z);
    if (y < 0.58 || y > 3.6 || !yapiDisinda(x, z, 0.35) || !onCepheAcik(x, z) || egimHesapla(x, z) > 0.72 || !uzakMi(caliYerleri, x, z, 0.7)) continue;
    caliYerleri.push(x, z);
    noktalar.push({ tur: 'cali', x, y: y - 0.03, z, olcek: 0.44 + rast() * 0.28, donus: rast() * Math.PI * 2 });
  }
  let kayaSay = 0;
  for (let i = 0; i < 2000 && kayaSay < hedefKaya; i++) {
    const a = rast() * Math.PI * 2, r = Math.sqrt(rast()) * 16.0, x = Math.cos(a) * r, z = Math.sin(a) * r, y = heightAt(x, z);
    if (y < 0.12 || y > 5.3 || !yapiDisinda(x, z, 0.25) || !onCepheAcik(x, z)) continue;
    if (egimHesapla(x, z) < 0.40 && y > 0.65 && rast() > 0.28) continue;
    kayaSay++;
    noktalar.push({ tur: 'kaya', x, y: y - 0.03, z, olcek: 0.45 + rast() * 0.40, donus: rast() * Math.PI * 2 });
  }
  let cakilSay = 0;
  for (let i = 0; i < 1600 && cakilSay < hedefCakil; i++) {
    const a = rast() * Math.PI * 2, r = 9.0 + rast() * 7.5, x = Math.cos(a) * r, z = Math.sin(a) * r, y = heightAt(x, z);
    if (y < 0.06 || y > 0.64 || Math.hypot(x - limanX, z - limanZ) < 2.5) continue;
    cakilSay++;
    noktalar.push({ tur: 'cakil', x, y: y - 0.02, z, olcek: 0.65 + rast() * 0.50, donus: rast() * Math.PI * 2 });
  }
  return noktalar;
}

function suIciNoktaBul(x, z, dx, dz, hedefDerin = -0.3) {
  let px = x, pz = z;
  for (let i = 0; i < 36; i++) {
    if (heightAt(px, pz) < hedefDerin) break;
    px += dx * 0.25;
    pz += dz * 0.25;
  }
  return new THREE.Vector3(px, 0, pz);
}

const DENIZ_HALKA_ADET = 16;
const DENIZ_HALKA_ACIKLIK = 6.0;
const DENIZ_YON_HISTEREZIS = 12.0;

function denizRotaHalkasiOlustur(adet = DENIZ_HALKA_ADET) {
  const noktalar = [];
  for (let i = 0; i < adet; i++) {
    const a = (i / adet) * Math.PI * 2;
    const dx = Math.cos(a), dz = Math.sin(a);
    let rKiyi = 14.2;
    for (let r = 9.0; r <= 23.0; r += 0.25) {
      if (heightAt(r * dx, r * dz) <= 0.0) { rKiyi = r; break; }
    }
    let r = rKiyi + DENIZ_HALKA_ACIKLIK;
    while (r < 27.5 && heightAt(r * dx, r * dz) >= -0.6) r += 0.4;
    noktalar.push({ x: r * dx, z: r * dz });
  }
  const kenarlar = noktalar.map((p, i) => {
    const q = noktalar[(i + 1) % adet];
    return Math.hypot(q.x - p.x, q.z - p.z);
  });
  return { noktalar, kenarlar };
}

function dogruKaradanGecerMi(x0, z0, x1, z1, esik = -0.3) {
  const dx = x1 - x0, dz = z1 - z0;
  const dist = Math.hypot(dx, dz);
  if (dist < 1.0) return false;
  const adimSayi = Math.max(2, Math.ceil(dist));
  for (let i = 1; i < adimSayi; i++) {
    const t = i / adimSayi;
    if (heightAt(x0 + dx * t, z0 + dz * t) > esik) return true;
  }
  return false;
}

function enYakinHalkaIndeks(x, z, noktalar, gorusKontrol = false) {
  let enGorunen = -1, enGorunenD = Infinity;
  let enGenel = 0, enGenelD = Infinity;
  for (let i = 0; i < noktalar.length; i++) {
    const p = noktalar[i];
    const d = Math.hypot(p.x - x, p.z - z);
    if (d < enGenelD) { enGenelD = d; enGenel = i; }
    if (gorusKontrol && d < enGorunenD && !dogruKaradanGecerMi(x, z, p.x, p.z, -0.3)) {
      enGorunenD = d;
      enGorunen = i;
    }
  }
  return enGorunen >= 0 ? enGorunen : enGenel;
}

function halkaRotaMesafe(kenarlar, basIdx, hedefIdx, yon) {
  const n = kenarlar.length;
  let toplam = 0, idx = basIdx;
  for (let s = 0; s < n && idx !== hedefIdx; s++) {
    const sonraki = (idx + yon + n) % n;
    toplam += yon > 0 ? kenarlar[idx] : kenarlar[sonraki];
    idx = sonraki;
  }
  return toplam;
}

function iskeleleriKur(liman, tema) {
  const grup = new THREE.Group();
  liman.grup.updateMatrixWorld(true);
  const limanUc = new THREE.Vector3(-0.37, 0.32, 2.05).applyMatrix4(liman.grup.matrixWorld);
  const limanDis = new THREE.Vector3(0, 0, 1).applyQuaternion(liman.grup.quaternion);
  const limanYanasmaHam = new THREE.Vector3(-0.37, 0, 3.25).applyMatrix4(liman.grup.matrixWorld);
  const noktalar = {
    basvuru: {
      yanasma: suIciNoktaBul(limanYanasmaHam.x, limanYanasmaHam.z, limanDis.x, limanDis.z, -0.3),
      sutun: new THREE.Vector3(limanUc.x, 0.35, limanUc.z),
      dis: limanDis,
      yariEn: 0.65, boy: 3.85
    }
  };

  const tanimlar = [
    { id: 'kamp', x: KAMP_X, z: KAMP_Z },
    { id: 'jam', x: VOLKAN_X, z: VOLKAN_Z },
    { id: 'odul', x: KALE_X, z: KALE_Z }
  ];

  // 3 kucuk ahsap iskele: 1 InstancedMesh tahta/kiris + 1 InstancedMesh kazik/baba = 2 draw call
  const tahtaGeo = new THREE.BoxGeometry(1, 1, 1);
  const kazikGeo = new THREE.CylinderGeometry(0.065, 0.075, 1, 7);
  const ahsapMat = new THREE.MeshStandardMaterial({ color: '#ffffff', roughness: 0.91, metalness: 0.02 });
  const tahtaInst = new THREE.InstancedMesh(tahtaGeo, ahsapMat, tanimlar.length * 3);
  const kazikInst = new THREE.InstancedMesh(kazikGeo, ahsapMat, tanimlar.length * 5);
  const gecici = new THREE.Object3D();
  const renk = new THREE.Color();
  let tIdx = 0, kIdx = 0;

  for (const t of tanimlar) {
    const l = Math.hypot(t.x, t.z) || 1;
    const dx = t.x / l, dz = t.z / l;
    let rKiyi = 14.0;
    for (let r = 8.0; r <= 21.0; r += 0.15) {
      if (heightAt(r * dx, r * dz) <= 0.10) { rKiyi = r; break; }
    }
    const rMerkez = rKiyi + 0.95;
    const ix = dx * rMerkez, iz = dz * rMerkez;
    const rotY = Math.atan2(dx, dz);
    const c = Math.cos(rotY), s = Math.sin(rotY);
    const yer = (lx, ly, lz) => [ix + c * lx + s * lz, ly, iz - s * lx + c * lz];

    // Ana guverte + 2 yan kiris
    gecici.position.set(...yer(0, 0.30, 0));
    gecici.rotation.set(0, rotY, 0);
    gecici.scale.set(1.22, 0.10, 2.75);
    gecici.updateMatrix();
    tahtaInst.setMatrixAt(tIdx, gecici.matrix);
    tahtaInst.setColorAt(tIdx++, renk.set('#837562'));

    for (const yan of [-0.56, 0.56]) {
      gecici.position.set(...yer(yan, 0.24, 0));
      gecici.rotation.set(0, rotY, 0);
      gecici.scale.set(0.11, 0.14, 2.78);
      gecici.updateMatrix();
      tahtaInst.setMatrixAt(tIdx, gecici.matrix);
      tahtaInst.setColorAt(tIdx++, renk.set('#6e6657'));
    }

    // 4 kose kazigi + 1 uc baglama babasi
    for (const [kx, kz] of [[-0.50, -1.05], [0.50, -1.05], [-0.50, 1.15], [0.50, 1.15]]) {
      gecici.position.set(...yer(kx, -0.18, kz));
      gecici.rotation.set(0, 0, 0);
      gecici.scale.set(1, 1.12, 1);
      gecici.updateMatrix();
      kazikInst.setMatrixAt(kIdx, gecici.matrix);
      kazikInst.setColorAt(kIdx++, renk.set('#756650'));
    }
    gecici.position.set(...yer(0.48, 0.44, 1.22));
    gecici.rotation.set(0, 0, 0);
    gecici.scale.set(0.85, 0.38, 0.85);
    gecici.updateMatrix();
    kazikInst.setMatrixAt(kIdx, gecici.matrix);
    kazikInst.setColorAt(kIdx++, renk.set('#91826d'));

    const uc = yer(0, 0.35, 1.28);
    const yanasmaHam = yer(0, 0, 2.35);
    noktalar[t.id] = {
      yanasma: suIciNoktaBul(yanasmaHam[0], yanasmaHam[2], dx, dz, -0.3),
      sutun: new THREE.Vector3(uc[0], uc[1], uc[2]),
      dis: { x: dx, z: dz },
      yariEn: 0.61, boy: 2.75
    };
  }
  tahtaInst.instanceMatrix.needsUpdate = true;
  if (tahtaInst.instanceColor) tahtaInst.instanceColor.needsUpdate = true;
  kazikInst.instanceMatrix.needsUpdate = true;
  if (kazikInst.instanceColor) kazikInst.instanceColor.needsUpdate = true;
  grup.add(tahtaInst, kazikInst);

  // Hedef isik sutunu (additive, ince, yukseklik ~6.2, nabiz)
  const sutunGeo = new THREE.CylinderGeometry(0.18, 0.42, 6.2, 12, 1, true);
  sutunGeo.translate(0, 3.1, 0);
  const sutunUniforms = {
    uZaman: { value: 0 },
    uRenk: { value: new THREE.Color(tema.vurgu2) }
  };
  const sutunMat = new THREE.ShaderMaterial({
    uniforms: sutunUniforms,
    transparent: true,
    depthWrite: false,
    fog: false,
    side: THREE.DoubleSide,
    blending: THREE.AdditiveBlending,
    vertexShader: `varying vec2 vUv;varying vec3 vN,vV;
void main(){vUv=uv;vN=normalize(normalMatrix*normal);vec4 mv=modelViewMatrix*vec4(position,1.0);vV=normalize(-mv.xyz);gl_Position=projectionMatrix*mv;}`,
    fragmentShader: `uniform float uZaman;uniform vec3 uRenk;varying vec2 vUv;varying vec3 vN,vV;
void main(){
float dik=smoothstep(0.0,0.08,vUv.y)*pow(1.0-vUv.y,1.65);
float kenar=pow(abs(dot(normalize(vN),normalize(vV))),1.35);
float nabiz=0.68+0.32*sin(uZaman*2.8-vUv.y*3.2);
float alfa=dik*kenar*nabiz*0.36;
gl_FragColor=vec4(uRenk*1.5,alfa);
}`
  });
  const sutunMesh = new THREE.Mesh(sutunGeo, sutunMat);
  sutunMesh.visible = false;
  sutunMesh.renderOrder = 3;
  grup.add(sutunMesh);

  return {
    grup,
    noktalar,
    hedefAyarla(id) {
      const n = noktalar[id] || noktalar.basvuru;
      if (n) sutunMesh.position.copy(n.sutun);
    },
    sutunGorunur(acik) { sutunMesh.visible = Boolean(acik); },
    guncelle(zaman) { sutunUniforms.uZaman.value = zaman; },
    temaGuncelle(t) { sutunUniforms.uRenk.value.set(t.vurgu2); },
    temizle() {
      tahtaInst.dispose(); kazikInst.dispose();
      tahtaGeo.dispose(); kazikGeo.dispose(); ahsapMat.dispose();
      sutunGeo.dispose(); sutunMat.dispose();
    }
  };
}

function adaKur(tema, kalite, suYuksekligi, sisUniformlari, baslangicOyun = false) {
  const grup = new THREE.Group();
  const geometriler = [], malzemeler = [], opakMalzemeler = [], dokular = [], yuzeyNoktalari = [];
  const golgeAcik = kalite === 'yuksek';

  const geoKaydet = (g) => { geometriler.push(g); return g; };
  const matKaydet = (m, opak = true) => { malzemeler.push(m); if (opak) opakMalzemeler.push(m); return m; };
  const opakTopla = (nesne) => {
    nesne.traverse((o) => {
      if (!o.isMesh || !o.material) return;
      const ms = Array.isArray(o.material) ? o.material : [o.material];
      for (const m of ms) {
        if (m && !m.transparent && !m.isShaderMaterial && !opakMalzemeler.includes(m)) opakMalzemeler.push(m);
      }
    });
  };

  const araziMat = matKaydet(new THREE.MeshStandardMaterial({ vertexColors: true, flatShading: true, roughness: 0.88, metalness: 0.04 }));
  const adaGeo = geoKaydet(adaGeometrisiOlustur(kalite));
  araziRenkleriniBoya(adaGeo, tema);
  const adaMesh = new THREE.Mesh(adaGeo, araziMat);
  adaMesh.receiveShadow = adaMesh.castShadow = golgeAcik;
  grup.add(adaMesh);

  const posAttr = adaGeo.getAttribute('position');
  for (let i = 0; i < posAttr.count; i++) {
    const py = posAttr.getY(i);
    if (py > -0.05) {
      yuzeyNoktalari.push(posAttr.getX(i), py, posAttr.getZ(i));
      if (py > 2.0) {
        yuzeyNoktalari.push(
          posAttr.getX(i) + (hash2(i, 1.3) - 0.5) * 0.5,
          py + 0.18,
          posAttr.getZ(i) + (hash2(i, 7.1) - 0.5) * 0.5
        );
      }
    }
  }

  function hedefEkle(x, y, z, tekrar = 10, dagilim = 0.6) {
    for (let i = 0; i < tekrar; i++) {
      yuzeyNoktalari.push(
        x + (hash2(x + i * 3.1, z) - 0.5) * dagilim,
        y + (hash2(y + i * 5.7, x) - 0.5) * dagilim,
        z + (hash2(z + i * 2.3, y) - 0.5) * dagilim
      );
    }
  }

  // 1. Liman (koy kiyisindan denize uzanir, yerel y=0 su seviyesi, kara -z)
  const koyMes = Math.hypot(KOY_X, KOY_Z) || 1;
  const koyDx = KOY_X / koyMes, koyDz = KOY_Z / koyMes;
  let kiyiUzak = 10.2;
  for (let r = 6.0; r <= 14.0; r += 0.15) {
    if (heightAt(r * koyDx, r * koyDz) <= 0.05) { kiyiUzak = r; break; }
  }
  const limanR = kiyiUzak + 1.55;
  const limanX = koyDx * limanR, limanZ = koyDz * limanR;
  const liman = limanOlustur(THREE, { kalite, golge: false, tema });
  liman.grup.position.set(limanX, 0, limanZ);
  liman.grup.rotation.y = Math.atan2(koyDx, koyDz);
  grup.add(liman.grup);
  opakTopla(liman.grup);

  // 2. Fener (kayalik burun)
  const fenerY = heightAt(FENER_X, FENER_Z);
  const fener = fenerOlustur(THREE, { kalite, golge: golgeAcik, tema });
  fener.grup.position.set(FENER_X, fenerY - 0.14, FENER_Z);
  fener.grup.rotation.y = 0.55;
  grup.add(fener.grup);
  opakTopla(fener.grup);

  // 3. Kamp (duzluk >= 2.6 yaricap)
  const kampY = heightAt(KAMP_X, KAMP_Z);
  const kamp = kampOlustur(THREE, { kalite, golge: golgeAcik, tema });
  kamp.grup.position.set(KAMP_X, kampY - 0.02, KAMP_Z);
  kamp.grup.rotation.y = -0.35;
  grup.add(kamp.grup);
  opakTopla(kamp.grup);

  // 4. Volkan (krater dudagi yuksekligi ve gercek yamac egimi)
  let dudakTop = 0, disTop = 0;
  for (let i = 0; i < 12; i++) {
    const a = (i / 12) * Math.PI * 2;
    dudakTop += heightAt(VOLKAN_X + Math.cos(a) * VOLKAN_KRATER_R, VOLKAN_Z + Math.sin(a) * VOLKAN_KRATER_R);
    disTop += heightAt(VOLKAN_X + Math.cos(a) * (VOLKAN_KRATER_R + 1.1), VOLKAN_Z + Math.sin(a) * (VOLKAN_KRATER_R + 1.1));
  }
  const volkanDudakY = dudakTop / 12;
  const volkanEgim = Math.max(0.45, Math.min(1.6, (volkanDudakY - disTop / 12) / 1.1));
  const volkan = volkanOlustur(THREE, { kalite, golge: false, tema, kraterYaricap: VOLKAN_KRATER_R, egim: volkanEgim });
  volkan.grup.position.set(VOLKAN_X, volkanDudakY + 0.06, VOLKAN_Z);
  grup.add(volkan.grup);
  opakTopla(volkan.grup);

  // 5. Kale (plato >= 2.6 yaricap)
  const kaleY = heightAt(KALE_X, KALE_Z);
  const kale = kaleOlustur(THREE, { kalite, golge: golgeAcik, tema });
  kale.grup.position.set(KALE_X, kaleY - 0.06, KALE_Z);
  grup.add(kale.grup);
  opakTopla(kale.grup);

  // 6. Karakterler (zemine oturtulur, agac koruma listesi uretilir)
  liman.grup.updateMatrixWorld(true);
  fener.grup.updateMatrixWorld(true);
  kale.grup.updateMatrixWorld(true);
  const limanRotY = liman.grup.rotation.y;
  const defterdarHam = new THREE.Vector3(0.65, 0, -1.85).applyMatrix4(liman.grup.matrixWorld);
  // Defterdarin iskele basi yaninda acik karada kalmasi icin gerekirse iceri cek
  let defX = defterdarHam.x, defZ = defterdarHam.z;
  for (let i = 0; i < 16 && heightAt(defX, defZ) < 0.25; i++) {
    defX -= koyDx * 0.25;
    defZ -= koyDz * 0.25;
  }
  const karakterKonumTanim = {
    bekci: { x: FENER_X + 0.95, z: FENER_Z + 1.35, rotY: 0.55 },
    defterdar: { x: defX, z: defZ, rotY: limanRotY },
    mentor: { x: KAMP_X - 0.95, z: KAMP_Z + 1.55, rotY: 0.75 },
    gozcu: { x: VOLKAN_X + 2.35, z: VOLKAN_Z - 2.25, rotY: 2.35 },
    kahya: { x: KALE_X - 0.15, z: KALE_Z + 2.15, rotY: 0.05 }
  };
  const karakterYerleri = Object.values(karakterKonumTanim);
  const karakterler = karakterlerOlustur(THREE, { kalite, golge: golgeAcik, tema });
  const karakterDunya = {};
  for (const [tur, k] of Object.entries(karakterKonumTanim)) {
    const kn = karakterler.karakterler[tur];
    if (!kn) continue;
    const ky = Math.max(0.15, heightAt(k.x, k.z));
    kn.position.set(k.x, ky - 0.02, k.z);
    kn.rotation.y = k.rotY;
    karakterDunya[tur] = new THREE.Vector3(k.x, ky, k.z);
  }
  grup.add(karakterler.grup);
  opakTopla(karakterler.grup);

  // 6b. Iskeleler + hedef isik sutunu
  const iskeleler = iskeleleriKur(liman, tema);
  grup.add(iskeleler.grup);
  opakTopla(iskeleler.grup);

  // 7. Doga (dunya koordinatli; agaclar golge atar, cali/kaya/cakil atmaz)
  const dogaNoktalari = dogaNoktalariUret(kalite, limanX, limanZ, karakterYerleri);
  const kiyiKayalari = dogaNoktalari.filter((n) => n.tur === 'kaya' && n.y < 0.8);
  const kiyiOrnekleri = Array.from({ length: 8 }, (_, i) => {
    const aci = i * Math.PI / 4;
    const r = GEMI_TEMAS_YARICAPI / Math.cos(Math.PI / 8);
    return { x: Math.cos(aci) * r, z: Math.sin(aci) * r };
  });
  const iskeleTemaslari = Object.values(iskeleler.noktalar);
  function engelDerinligi(x, z) {
    // Dönüş sırasında da teknenin tüm su hattı için aynı boşluğu koru.
    let derinlik = heightAt(x, z) + 0.3;
    for (const p of kiyiOrnekleri) {
      derinlik = Math.max(derinlik, heightAt(x + p.x, z + p.z) + 0.3);
    }
    for (const { sutun, dis, yariEn, boy } of iskeleTemaslari) {
      const dx = x - sutun.x, dz = z - sutun.z;
      const en = Math.abs(dx * dis.z - dz * dis.x) - yariEn;
      const uzun = Math.abs(dx * dis.x + dz * dis.z + boy / 2) - boy / 2;
      const uzaklik = Math.hypot(Math.max(0, en), Math.max(0, uzun)) + Math.min(0, Math.max(en, uzun));
      derinlik = Math.max(derinlik, GEMI_TEMAS_YARICAPI - uzaklik);
    }
    for (const kaya of kiyiKayalari) {
      derinlik = Math.max(derinlik, GEMI_TEMAS_YARICAPI + kaya.olcek - Math.hypot(x - kaya.x, z - kaya.z));
    }
    return derinlik;
  }
  const doga = dogaOlustur(THREE, { kalite, golge: golgeAcik, tema, noktalar: dogaNoktalari });
  doga.grup.traverse((o) => {
    if (o.isMesh && /^(cali|kaya|cakil)\b/.test(o.name)) o.castShadow = false;
  });
  grup.add(doga.grup);
  opakTopla(doga.grup);

  // 8. Gemi ve Kuslar (dunya koordinatli)
  const gemiOlusturSecenek = (oyunModu) => ({
    kalite, golge: false, tema,
    rota: oyunModu ? GEMI_OYUN_ROTA : GEMI_ROTA,
    suYuksekligi,
    engelDerinligi,
    sinirYaricap: 36
  });
  let gemi = gemiOlustur(THREE, gemiOlusturSecenek(baslangicOyun));
  const kuslar = kuslarOlustur(THREE, {
    kalite, golge: false, tema,
    merkez: new THREE.Vector3(12.0, 10.5, -9.0),
    yaricap: 14
  });

  // 8b. Derlenme gorunumu kayitlari (modulleri degistirmeden sahne tarafindan)
  const derlenmeEmissive = { basvuru: [], kamp: [], jam: [], odul: [] };
  const KOYU_PENCERE = new THREE.Color('#141922');
  let fenerHuzmeMesh = null;
  let fenerPencereMat = null;
  let kampAlevMesh = null;
  let kampKivilcimPoints = null;
  let volkanLavMat = null;
  let volkanDumanMesh = null;

  const emissiveKaydet = (kokGrup, bolgeId) => {
    kokGrup.traverse((o) => {
      if (!o.material) return;
      const ms = Array.isArray(o.material) ? o.material : [o.material];
      for (const m of ms) {
        if (!m) continue;
        if (m.isMeshStandardMaterial && (m.emissiveIntensity > 0 || (bolgeId === 'odul' && o.name === 'isik'))) {
          if (m.userData._ozgunEmissive === undefined) {
            m.userData._ozgunEmissive = m.emissiveIntensity > 0 ? m.emissiveIntensity : 1.34;
          }
          const dinamik = bolgeId === 'odul' && o.name === 'isik';
          if (!derlenmeEmissive[bolgeId].some((k) => k.mat === m)) {
            derlenmeEmissive[bolgeId].push({ mat: m, dinamik });
          }
        }
      }
    });
  };
  emissiveKaydet(fener.grup, 'basvuru');
  emissiveKaydet(liman.grup, 'basvuru');
  emissiveKaydet(kale.grup, 'odul');

  fener.grup.traverse((o) => {
    if (!o.isMesh || !o.material) return;
    if (o.material.isShaderMaterial && o.material.blending === THREE.AdditiveBlending) fenerHuzmeMesh = o;
    else if (o.material.isMeshBasicMaterial && !o.material.transparent) {
      fenerPencereMat = o.material;
      fenerPencereMat.userData._ozgunRenk = fenerPencereMat.color.clone();
    }
  });
  kamp.grup.traverse((o) => {
    if (o.isPoints) kampKivilcimPoints = o;
    else if (o.isMesh && o.material?.isShaderMaterial) kampAlevMesh = o;
  });
  volkan.grup.traverse((o) => {
    if (!o.isMesh || !o.material?.isShaderMaterial) return;
    if (o.material.uniforms?.kor) {
      volkanLavMat = o.material;
      volkanLavMat.userData._ozgunKor = volkanLavMat.uniforms.kor.value.clone();
      volkanLavMat.userData._ozgunCekirdek = volkanLavMat.uniforms.cekirdek.value.clone();
    } else if (o.material.transparent) {
      volkanDumanMesh = o;
    }
  });
  const derlenmeDeger = { basvuru: 1, kamp: 1, jam: 1, odul: 1 };
  const bolgeIsikCarpan = (id) => {
    const c = derlenmeDeger[id] ?? 1;
    if (id === 'kamp') return 0.25 + 0.75 * c;
    if (id === 'jam') return 0.20 + 0.80 * c;
    return c;
  };

  // Bolge raycast hedefleri (saydam/additive huzme ve parcaciklar haric)
  const bolgeHedefleri = [];
  const bolgeHedefEkle = (kokGrup, bolgeId) => {
    kokGrup.traverse((o) => {
      if (!o.isMesh || !o.material) return;
      const mat = Array.isArray(o.material) ? o.material[0] : o.material;
      if (mat && (mat.blending === THREE.AdditiveBlending || (mat.transparent && !mat.depthWrite))) return;
      o.userData.bolgeId = bolgeId;
      bolgeHedefleri.push(o);
    });
  };
  bolgeHedefEkle(fener.grup, 'basvuru');
  bolgeHedefEkle(liman.grup, 'basvuru');
  bolgeHedefEkle(kamp.grup, 'kamp');
  bolgeHedefEkle(volkan.grup, 'jam');
  bolgeHedefEkle(kale.grup, 'odul');

  // Dunya odak konumlari ve parcacik hedefleri
  grup.updateMatrixWorld(true);
  const dunyaKonum = (mod, v) => v.clone().applyMatrix4(mod.grup.matrixWorld);
  const fenerOdakDunya = dunyaKonum(fener, fener.odakKonumu || new THREE.Vector3(0, 1.6, 0));
  const limanOdakDunya = dunyaKonum(liman, liman.odakKonumu || new THREE.Vector3(0, 0.3, 0));
  const iskeleUcuDunya = dunyaKonum(liman, new THREE.Vector3(-0.2, 0.35, 1.85));
  const kampOdakDunya = dunyaKonum(kamp, kamp.odakKonumu || new THREE.Vector3(0, 0.4, 0));
  const volkanOdakDunya = dunyaKonum(volkan, volkan.odakKonumu || new THREE.Vector3(0, 0, 0));
  const kupaDunya = dunyaKonum(kale, kale.kupaKonumu || new THREE.Vector3(0, 3.1, 0));
  const kaleOdakDunya = dunyaKonum(kale, kale.odakKonumu || new THREE.Vector3(0, 1.2, 0));

  hedefEkle(fenerOdakDunya.x, fenerOdakDunya.y, fenerOdakDunya.z, 30, 1.5);
  hedefEkle(limanOdakDunya.x, limanOdakDunya.y + 0.3, limanOdakDunya.z, 18, 1.6);
  hedefEkle(kampOdakDunya.x, kampOdakDunya.y + 0.5, kampOdakDunya.z, 28, 2.0);
  hedefEkle(volkanOdakDunya.x, volkanOdakDunya.y + 0.3, volkanOdakDunya.z, 34, 2.2);
  hedefEkle(kaleOdakDunya.x, kaleOdakDunya.y + 0.4, kaleOdakDunya.z, 36, 2.2);
  hedefEkle(kupaDunya.x, kupaDunya.y, kupaDunya.z, 14, 0.8);

  // Isiklar (oncelik: kamp, volkan, fener, kupa, gemi; yuksekte 5+1 fisek=6, dusukte max 3)
  const maksIsik = kalite === 'yuksek' ? 5 : 3;
  const isikAdaylari = [
    { tip: 'kamp', bolgeId: 'kamp', kaynak: kamp.isiklar?.[0], ebeveyn: kamp.grup, varsayilanRenk: tema.vurgu1, bazGuc: 12.0, menzil: 13.0, dinamik: true },
    { tip: 'volkan', bolgeId: 'jam', kaynak: volkan.isiklar?.[0], ebeveyn: volkan.grup, varsayilanRenk: tema.vurgu1, bazGuc: 10.0, menzil: 12.0, dinamik: true },
    { tip: 'fener', bolgeId: 'basvuru', kaynak: fener.isiklar?.[0], ebeveyn: fener.grup, varsayilanRenk: tema.vurgu2, bazGuc: 10.5, menzil: 14.0 },
    { tip: 'kupa', bolgeId: 'odul', kaynak: { konum: kale.kupaKonumu || new THREE.Vector3(0, 3.1, 0), renk: tema.vurgu2, guc: 9.0, menzil: 12.0 }, ebeveyn: kale.grup, varsayilanRenk: tema.vurgu2, bazGuc: 9.0, menzil: 12.0 },
    { tip: 'gemi', bolgeId: null, kaynak: gemi.isiklar?.[0], ebeveyn: null, varsayilanRenk: tema.vurgu2, bazGuc: 4.5, menzil: 9.0, dunyaTakip: true },
    { tip: 'liman', bolgeId: 'basvuru', kaynak: liman.isiklar?.[0], ebeveyn: liman.grup, varsayilanRenk: tema.vurgu2, bazGuc: 2.4, menzil: 6.5 }
  ];

  const aktifIsiklar = [];
  const dunyaIsiklari = [];
  for (const aday of isikAdaylari) {
    if (aktifIsiklar.length >= maksIsik) break;
    if (!aday.kaynak) continue;
    const isik = new THREE.PointLight(aday.kaynak.renk || aday.varsayilanRenk, 0, aday.menzil, 2);
    isik.castShadow = false;
    if (aday.kaynak.konum) isik.position.copy(aday.kaynak.konum);
    if (aday.ebeveyn) aday.ebeveyn.add(isik);
    else dunyaIsiklari.push(isik);
    aktifIsiklar.push({ ...aday, isik });
  }

  // Atmosfer parcaciklari (ates bocekleri + kamp kivilcimlari + volkan korlari)
  const atmSayi = kalite === 'yuksek' ? 160 : 64;
  const atmPos = new Float32Array(atmSayi * 3);
  const atmTohum = new Float32Array(atmSayi * 3);
  for (let i = 0; i < atmSayi; i++) {
    const oran = i / atmSayi;
    let tip = 0, px, py, pz;
    if (oran < 0.48) {
      const aci = hash2(i * 2.1, 7.3) * Math.PI * 2, r = 2.0 + hash2(i * 4.7, 1.9) * 11.5;
      px = Math.cos(aci) * r; pz = Math.sin(aci) * r;
      py = Math.max(0.5, heightAt(px, pz)) + 0.75 + hash2(i, 12.4) * 2.8;
    } else if (oran < 0.74) {
      tip = 1; px = KAMP_X; py = kampY + 0.45; pz = KAMP_Z;
    } else {
      tip = 2; px = VOLKAN_X; py = volkanDudakY - 0.15; pz = VOLKAN_Z;
    }
    atmPos[i * 3] = px; atmPos[i * 3 + 1] = py; atmPos[i * 3 + 2] = pz;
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
    uKampCarpan: { value: 1 },
    uVolkanCarpan: { value: 1 },
    uVurgu1: { value: new THREE.Color(tema.vurgu1) },
    uVurgu2: { value: new THREE.Color(tema.vurgu2) }
  };

  const atmMat = matKaydet(new THREE.ShaderMaterial({
    transparent: true,
    depthWrite: false,
    fog: false,
    blending: THREE.AdditiveBlending,
    uniforms: atmUniforms,
    vertexShader: `attribute vec3 aTohum;uniform float uZaman,uDpr,uKampCarpan,uVolkanCarpan;varying float vTip,vAlfa;
void main(){
vec3 p=position;float f=aTohum.x,tip=aTohum.y,h=aTohum.z;vTip=tip;
if(tip<0.5){float t=uZaman*0.55*h+f*6.2831;p+=vec3(sin(t)*0.95,sin(t*1.4+f*3.0)*0.5,cos(t*0.85)*0.95);vAlfa=0.45+0.55*sin(uZaman*2.4*h+f*12.0);}
else if(tip<1.5){float t=fract(uZaman*0.36*h+f),a=f*6.2831+uZaman*1.2,r=0.1+t*0.55;p+=vec3(cos(a)*r,t*2.6,sin(a)*r);vAlfa=sin(t*3.14159)*uKampCarpan;}
else{float t=fract(uZaman*0.28*h+f),a=f*6.2831-uZaman*0.9,r=0.22+t*1.1;p+=vec3(cos(a)*r,t*4.2,sin(a)*r);vAlfa=sin(t*3.14159)*uVolkanCarpan;}
vec4 mv=modelViewMatrix*vec4(p,1.0);gl_Position=projectionMatrix*mv;
gl_PointSize=clamp(((tip<0.5?125.0:105.0)*h/max(4.0,-mv.z))*uDpr,2.0,14.0);}`,
    fragmentShader: `uniform vec3 uVurgu1,uVurgu2;uniform float uSiddet;varying float vTip,vAlfa;
void main(){
float d=length(gl_PointCoord-0.5);if(d>0.5)discard;
vec3 col=vTip<0.5?uVurgu2:mix(uVurgu1,uVurgu2,0.25);
gl_FragColor=vec4(col*1.35,pow(1.0-d*2.0,2.1)*vAlfa*uSiddet*0.9);}`
  }), false);

  const atmPoints = new THREE.Points(atmGeo, atmMat);
  atmPoints.frustumCulled = false;
  grup.add(atmPoints);

  // Dusuk kalite icin 3 hafif hale sprite'i
  const haleler = [];
  if (kalite === 'dusuk') {
    const haleTex = haleDokusuOlustur();
    dokular.push(haleTex);
    const fenerLambaDunya = dunyaKonum(fener, fener.isiklar?.[0]?.konum || new THREE.Vector3(-0.32, 2.97, -0.25));
    const kampAtesDunya = dunyaKonum(kamp, kamp.isiklar?.[0]?.konum || new THREE.Vector3(0, 0.43, 0));
    [
      { renk: tema.vurgu2, pos: fenerLambaDunya, olcek: 2.4, tip: 2, bolgeId: 'basvuru' },
      { renk: tema.vurgu1, pos: kampAtesDunya, olcek: 2.2, tip: 1, bolgeId: 'kamp' },
      { renk: tema.vurgu2, pos: kupaDunya, olcek: 2.0, tip: 2, bolgeId: 'odul' }
    ].forEach((hv) => {
      const sm = matKaydet(new THREE.SpriteMaterial({
        map: haleTex, color: hv.renk, transparent: true, opacity: 0, depthWrite: false, fog: false, blending: THREE.AdditiveBlending
      }), false);
      const sp = new THREE.Sprite(sm);
      sp.position.copy(hv.pos);
      sp.scale.setScalar(hv.olcek);
      grup.add(sp);
      haleler.push({ mat: sm, tip: hv.tip, bolgeId: hv.bolgeId });
    });
  }

  const moduller = [kale, fener, liman, kamp, volkan, doga, karakterler, kuslar];
  const vurguDeger = { basvuru: 0, kamp: 0, jam: 0, odul: 0 };
  let vurguBolge = null;
  let sonOpak = -1;
  const karakterIsikGecici = new THREE.Vector3();

  function derlenmeMalzemeleriniUygula() {
    for (const id of BOLGE_IDLERI) {
      const c = derlenmeDeger[id];
      for (const k of derlenmeEmissive[id]) {
        if (k.dinamik) k.mat.emissiveIntensity *= c;
        else k.mat.emissiveIntensity = k.mat.userData._ozgunEmissive * c;
      }
    }
    const cBas = derlenmeDeger.basvuru;
    if (fenerHuzmeMesh) fenerHuzmeMesh.visible = cBas > 0.08;
    if (fenerPencereMat && fenerPencereMat.userData._ozgunRenk) {
      fenerPencereMat.color.copy(KOYU_PENCERE).lerp(fenerPencereMat.userData._ozgunRenk, cBas);
    }
    const cKamp = derlenmeDeger.kamp;
    if (kampAlevMesh) kampAlevMesh.scale.setScalar(0.35 + 0.65 * cKamp);
    if (kampKivilcimPoints) kampKivilcimPoints.visible = cKamp > 0.35;
    atmUniforms.uKampCarpan.value = cKamp;
    const cJam = derlenmeDeger.jam;
    if (volkanLavMat && volkanLavMat.userData._ozgunKor) {
      const vI = 0.20 + 0.80 * cJam;
      volkanLavMat.uniforms.kor.value.copy(volkanLavMat.userData._ozgunKor).multiplyScalar(vI);
      volkanLavMat.uniforms.cekirdek.value.copy(volkanLavMat.userData._ozgunCekirdek).multiplyScalar(vI);
    }
    if (volkanDumanMesh) volkanDumanMesh.visible = cJam > 0.25;
    atmUniforms.uVolkanCarpan.value = cJam;
  }

  return {
    grup,
    get gemi() { return gemi; },
    kuslar,
    karakterler,
    karakterDunya,
    iskeleler,
    dunyaIsiklari,
    bolgeHedefleri,
    yuzeyNoktalari,
    fenerOdakDunya,
    limanOdakDunya,
    kampOdakDunya,
    volkanOdakDunya,
    kaleOdakDunya,
    kupaDunya,
    iskeleUcuDunya,
    engelDerinligi,
    gemiYenile(oyunModu, ustSahne) {
      const gorunur = gemi.grup.visible;
      gemi.yokEt();
      gemi = gemiOlustur(THREE, gemiOlusturSecenek(oyunModu));
      if (sisUniformlari) sisUniformBagla(gemi.grup, sisUniformlari);
      gemi.grup.visible = gorunur;
      if (ustSahne) ustSahne.add(gemi.grup);
      for (const a of aktifIsiklar) {
        if (a.tip === 'gemi') a.kaynak = gemi.isiklar?.[0];
      }
      return gemi;
    },
    derlenmeAyarla(yeniDegerler) {
      for (const id of BOLGE_IDLERI) {
        if (typeof yeniDegerler[id] === 'number') derlenmeDeger[id] = Math.max(0, Math.min(1, yeniDegerler[id]));
      }
      derlenmeMalzemeleriniUygula();
    },
    karakterIsigiBul(bolgeId) {
      const idx = bolgeId === 'basvuru' ? 0 : (bolgeId === 'jam' ? 1 : -1);
      const kay = idx >= 0 ? karakterler.isiklar[idx] : null;
      if (!kay) return null;
      karakterler.grup.updateMatrixWorld(true);
      karakterIsikGecici.copy(kay.konum).applyMatrix4(karakterler.grup.matrixWorld);
      return { konum: karakterIsikGecici, renk: kay.renk, guc: kay.guc, menzil: kay.menzil };
    },
    vurguAyarla(id) { vurguBolge = id || null; },
    sonIsikGizle(gizle) {
      if (kalite === 'dusuk' && aktifIsiklar.length > 0) {
        aktifIsiklar[aktifIsiklar.length - 1].isik.visible = !gizle;
      }
    },
    gorunurlukAyarla(p) {
      const k = Math.max(0, Math.min(1, p));
      grup.scale.setScalar(0.9 + 0.1 * k);
      grup.position.y = -0.65 * (1 - k);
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
    },
    isikSiddetiAyarla(p) {
      const k = Math.max(0, Math.min(1, p));
      for (const a of aktifIsiklar) {
        const guc = a.dinamik && a.kaynak && Number.isFinite(a.kaynak.guc) ? a.kaynak.guc : a.bazGuc;
        const vCarpan = a.bolgeId ? 1 + 0.35 * vurguDeger[a.bolgeId] : 1;
        const dCarpan = a.bolgeId ? bolgeIsikCarpan(a.bolgeId) : 1;
        a.isik.intensity = guc * k * vCarpan * dCarpan;
      }
      atmUniforms.uSiddet.value = k;
      for (const h of haleler) {
        h.mat.opacity = 0.55 * k * (1 + 0.35 * (vurguDeger[h.bolgeId] || 0)) * bolgeIsikCarpan(h.bolgeId);
      }
    },
    temaGuncelle(t) {
      araziRenkleriniBoya(adaGeo, t);
      for (const m of moduller) {
        if (typeof m.temaUygula === 'function') m.temaUygula(t);
      }
      gemi.temaUygula(t);
      iskeleler.temaGuncelle(t);
      if (fenerPencereMat) fenerPencereMat.userData._ozgunRenk = fenerPencereMat.color.clone();
      if (volkanLavMat && volkanLavMat.uniforms?.kor) {
        volkanLavMat.userData._ozgunKor = volkanLavMat.uniforms.kor.value.clone();
        volkanLavMat.userData._ozgunCekirdek = volkanLavMat.uniforms.cekirdek.value.clone();
      }
      derlenmeMalzemeleriniUygula();
      atmUniforms.uVurgu1.value.set(t.vurgu1);
      atmUniforms.uVurgu2.value.set(t.vurgu2);
      for (const a of aktifIsiklar) {
        if (a.tip === 'kupa') a.isik.color.set(t.vurgu2);
        else if (a.kaynak && a.kaynak.renk) a.isik.color.set(a.kaynak.renk);
      }
      for (const h of haleler) h.mat.color.set(h.tip === 1 ? t.vurgu1 : t.vurgu2);
    },
    dprAyarla(dpr) { atmUniforms.uDpr.value = Math.max(1, dpr); },
    guncelle(zaman, isikCarpan, dt = 0.016) {
      for (const m of moduller) {
        if (typeof m.guncelle === 'function') m.guncelle(zaman);
      }
      gemi.guncelle(zaman);
      iskeleler.guncelle(zaman);
      derlenmeMalzemeleriniUygula();
      const vAdim = 1 - Math.exp(-8 * dt);
      for (const id of BOLGE_IDLERI) {
        const h = vurguBolge === id ? 1 : 0;
        vurguDeger[id] += (h - vurguDeger[id]) * vAdim;
        if (Math.abs(h - vurguDeger[id]) < 0.001) vurguDeger[id] = h;
      }
      for (const a of aktifIsiklar) {
        const guc = a.dinamik && a.kaynak && Number.isFinite(a.kaynak.guc) ? a.kaynak.guc : a.bazGuc;
        const vCarpan = a.bolgeId ? 1 + 0.35 * vurguDeger[a.bolgeId] : 1;
        const dCarpan = a.bolgeId ? bolgeIsikCarpan(a.bolgeId) : 1;
        a.isik.intensity = guc * isikCarpan * vCarpan * dCarpan;
        if (a.dunyaTakip && a.kaynak && a.kaynak.konum) {
          a.isik.position.copy(a.kaynak.konum);
        }
      }
      for (const h of haleler) {
        h.mat.opacity = 0.55 * isikCarpan * (1 + 0.35 * (vurguDeger[h.bolgeId] || 0)) * bolgeIsikCarpan(h.bolgeId);
      }
      atmUniforms.uZaman.value = zaman;
    },
    temizle() {
      for (const m of moduller) {
        if (typeof m.yokEt === 'function') m.yokEt();
      }
      gemi.yokEt();
      iskeleler.temizle();
      for (const g of geometriler) g.dispose();
      for (const m of malzemeler) m.dispose();
      for (const t of dokular) t.dispose();
    }
  };
}

function kameraYoluKur(odaklar) {
  const pozisyonEgrisi = new THREE.CatmullRomCurve3(
    KAMERA_POZ.map(([x, y, z]) => new THREE.Vector3(x, y, z)),
    false, 'catmullrom', 0.5
  );

  const hedefEgrisi = new THREE.CatmullRomCurve3(
    KAMERA_HEDEF.map(([x, y, z]) => new THREE.Vector3(x, y, z)),
    false, 'catmullrom', 0.5
  );

  const odakEgrisi = new THREE.CatmullRomCurve3([
    new THREE.Vector3(0.0, 2.0, 0.0),
    odaklar.kamp ? odaklar.kamp.clone() : new THREE.Vector3(KAMP_X, 2.2, KAMP_Z),
    odaklar.volkan ? odaklar.volkan.clone() : new THREE.Vector3(VOLKAN_X, 5.6, VOLKAN_Z),
    odaklar.kale ? odaklar.kale.clone() : new THREE.Vector3(KALE_X, 6.5, KALE_Z)
  ], false, 'catmullrom', 0.5);

  return { pozisyonEgrisi, hedefEgrisi, odakEgrisi };
}

function radyalSuGeometrisiOlustur(kalite) {
  const aciDilim = kalite === 'yuksek' ? 96 : 56;
  const halkaSayi = kalite === 'yuksek' ? 76 : 40;
  const maxR = 280.0;
  const pos = new Float32Array((halkaSayi + 1) * (aciDilim + 1) * 3);
  const idx = [];

  let p = 0;
  for (let ir = 0; ir <= halkaSayi; ir++) {
    const t = ir / halkaSayi;
    const r = maxR * (0.12 * t + 0.88 * Math.pow(t, 3.2));
    for (let ia = 0; ia <= aciDilim; ia++) {
      const a = (ia / aciDilim) * Math.PI * 2;
      pos[p++] = Math.cos(a) * r;
      pos[p++] = 0;
      pos[p++] = Math.sin(a) * r;
    }
  }
  const sira = aciDilim + 1;
  for (let ir = 0; ir < halkaSayi; ir++) {
    for (let ia = 0; ia < aciDilim; ia++) {
      const a = ir * sira + ia, b = a + 1, c = a + sira, d = c + 1;
      idx.push(a, b, c, b, d, c);
    }
  }
  const geo = new THREE.BufferGeometry();
  geo.setAttribute('position', new THREE.BufferAttribute(pos, 3));
  geo.setIndex(idx);
  geo.computeBoundingSphere();
  return geo;
}

function suKur(tema, kalite, yukseklikDokusu, sisUniformlari, aktifDalgalar) {
  const HALKA_SAYISI = 8;
  const DALGA_SAYISI = aktifDalgalar.length;
  const yuksek = kalite === 'yuksek';
  const geo = radyalSuGeometrisiOlustur(kalite);

  const halkalar = Array.from({ length: HALKA_SAYISI }, () => new THREE.Vector4(999, 999, -99, 0));
  let halkaIndeks = 0;
  const palet = temaPaleti(tema);

  const uniforms = {
    ...THREE.UniformsUtils.clone(THREE.UniformsLib.fog),
    ...sisUniformlari,
    uZaman: { value: 0 },
    uDerinRenk: { value: palet.derinSu.clone() },
    uSigRenk: { value: palet.sigSu.clone() },
    uKopukRenk: { value: palet.kopuk.clone() },
    uTepeRenk: { value: palet.tepe.clone() },
    uUfukRenk: { value: palet.ufuk.clone() },
    uAyParilti: { value: palet.ayParilti.clone() },
    uAyYon: { value: AY_YON.clone() },
    uYukseklikHarita: { value: yukseklikDokusu },
    uHaritaBoyut: { value: HARITA_BOYUT },
    uHalkalar: { value: halkalar },
    uDalgalar: { value: aktifDalgalar.map((w) => new THREE.Vector4(w.dx, w.dz, w.diklik, w.boy)) },
    uDalgaHiz: { value: aktifDalgalar.map((w) => w.hiz) },
    uGemiKonum: { value: new THREE.Vector3(999, 0, 999) },
    uGemiYon: { value: new THREE.Vector2(1, 0) }
  };

  const mat = new THREE.ShaderMaterial({
    uniforms,
    transparent: true,
    depthWrite: true,
    fog: true,
    vertexShader: `uniform float uZaman,uHaritaBoyut;
uniform sampler2D uYukseklikHarita;
uniform vec4 uDalgalar[${DALGA_SAYISI}];
uniform float uDalgaHiz[${DALGA_SAYISI}];
uniform vec4 uHalkalar[${HALKA_SAYISI}];
varying vec3 vDunyaPos,vDalgaN;
varying float vTepeKopuk,vHalkaParlak;
#include <fog_pars_vertex>
vec3 gerstner(vec4 w,float hiz,vec3 p,float sonum,inout vec3 tanV,inout vec3 binV,inout float kopuk){
float q=w.z*sonum;
float k=6.2831853/w.w;
float c=sqrt(9.8/k)*hiz;
vec2 d=w.xy;
float f=k*(dot(d,p.xz)-c*uZaman);
float a=q/k;
float sf=sin(f),cf=cos(f);
tanV+=vec3(-d.x*d.x*(q*sf),d.x*(q*cf),-d.x*d.y*(q*sf));
binV+=vec3(-d.x*d.y*(q*sf),d.y*(q*cf),-d.y*d.y*(q*sf));
kopuk+=q*max(0.0,sf);
return vec3(d.x*(a*cf),a*sf,d.y*(a*cf));
}
void main(){
vec3 p=position;
vec2 huv=(p.xz/uHaritaBoyut)+0.5;
float ah=(huv.x>0.0&&huv.x<1.0&&huv.y>0.0&&huv.y<1.0)?(texture2D(uYukseklikHarita,huv).r*${HARITA_ARALIK.toFixed(1)}${HARITA_ALT.toFixed(1)}):${HARITA_ALT.toFixed(1)};
float der=max(0.0,-ah);
float sonum=smoothstep(0.0,2.2,der);
vec3 tanV=vec3(1.0,0.0,0.0),binV=vec3(0.0,0.0,1.0),ofset=vec3(0.0);
float kopuk=0.0;
for(int i=0;i<${DALGA_SAYISI};i++){
ofset+=gerstner(uDalgalar[i],uDalgaHiz[i],p,sonum,tanV,binV,kopuk);
}
float hp=0.0;
#if ${yuksek ? 1 : 0}
for(int i=0;i<${HALKA_SAYISI};i++){
vec4 h=uHalkalar[i];
if(h.w>0.5){float yas=uZaman-h.z;if(yas>0.0&&yas<3.2){
float f=length(p.xz-h.xy)-yas*3.2;float z=exp(-f*f*0.85)*exp(-yas*1.15);float t=sin(f*4.2);
ofset.y+=t*z*0.2;hp+=max(0.0,t)*z;}}}
#endif
p+=ofset;
vDalgaN=normalize(cross(binV,tanV));
vTepeKopuk=kopuk;
vHalkaParlak=min(1.0,hp);
vec4 wp=modelMatrix*vec4(p,1.0);vDunyaPos=wp.xyz;
vec4 mvPosition=viewMatrix*wp;gl_Position=projectionMatrix*mvPosition;
#include <fog_vertex>
}`,
    fragmentShader: `uniform float uZaman,uHaritaBoyut;
uniform vec3 uDerinRenk,uSigRenk,uKopukRenk,uTepeRenk,uUfukRenk,uAyYon,uAyParilti,uGemiKonum;
uniform vec2 uGemiYon;
uniform sampler2D uYukseklikHarita;
varying vec3 vDunyaPos,vDalgaN;
varying float vTepeKopuk,vHalkaParlak;
#include <fog_pars_fragment>
${GOK_GRADYAN_GLSL}
float suHash(vec2 p){return fract(sin(dot(p,vec2(127.1,311.7)))*43758.5453);}
vec3 suG(vec2 p){
vec2 i=floor(p),f=fract(p),u=f*f*(3.0-2.0*f),du=6.0*f*(1.0-f);
float a=suHash(i),b=suHash(i+vec2(1.0,0.0)),c=suHash(i+vec2(0.0,1.0)),d=suHash(i+vec2(1.0,1.0));
return vec3(a+(b-a)*u.x+(c-a)*u.y+(a-b-c+d)*u.x*u.y,du*(vec2(b-a,c-a)+(a-b-c+d)*u.yx));
}
void main(){
vec2 uv=(vDunyaPos.xz/uHaritaBoyut)+0.5;
float ah=(uv.x>0.0&&uv.x<1.0&&uv.y>0.0&&uv.y<1.0)?(texture2D(uYukseklikHarita,uv).r*${HARITA_ARALIK.toFixed(1)}${HARITA_ALT.toFixed(1)}):${HARITA_ALT.toFixed(1)};
float der=max(0.0,-ah);
float mesafe=length(cameraPosition-vDunyaPos);
float detay=1.0-smoothstep(34.0,145.0,mesafe);
float uzakSonum=1.0-smoothstep(70.0,220.0,mesafe);
vec2 wp=vDunyaPos.xz;
mat2 r1=mat2(0.8,-0.6,0.6,0.8),r1t=mat2(0.8,0.6,-0.6,0.8);
vec3 g1=suG(wp*0.26+vec2(uZaman*0.28,-uZaman*0.19));
vec2 g=g1.yz*0.075;
g+=r1t*suG(r1*wp*0.62+vec2(-uZaman*0.42,uZaman*0.32)).yz*0.095;
#if ${yuksek ? 1 : 0}
mat2 r2=mat2(0.6,0.8,-0.8,0.6),r2t=mat2(0.6,-0.8,0.8,0.6);
g+=r2t*suG(r2*wp*1.45+vec2(uZaman*0.68,uZaman*0.5)).yz*0.095*detay;
g+=r1t*suG(r1*wp*3.1+vec2(-uZaman*0.95,-uZaman*0.75)).yz*0.085*detay;
#endif
vec3 dalgaN=normalize(vDalgaN);
vec3 N=normalize(dalgaN+vec3(-g.x,0.0,-g.y)*uzakSonum);
vec3 V=normalize(cameraPosition-vDunyaPos);
float yakin=smoothstep(10.0,30.0,mesafe);
vec3 suRenk=mix(uSigRenk,uDerinRenk,1.0-exp(-der*0.78));
vec3 R=reflect(-V,N);R.y=max(R.y,0.01);
vec3 yansima=gokRengi(normalize(R),uTepeRenk,uUfukRenk,uAyYon,uAyParilti);
float fresnel=0.02+0.98*pow(1.0-max(dot(N,V),0.0),5.0);
vec3 col=mix(suRenk,yansima,clamp(fresnel*(0.45+0.55*yakin),0.0,0.92));
float kd=sin(der*22.0-uZaman*2.4+wp.x*0.6+wp.y*0.6)*0.5+0.5;
float kiyi=smoothstep(0.15,0.01,der);
float bant=smoothstep(0.30,0.04,der)*smoothstep(0.55,0.82,kd);
float kopukMask=clamp(max(kiyi*0.52,bant*0.36),0.0,0.52);
float tepeE=vTepeKopuk+(1.0-dalgaN.y)*0.55;
float tepeG=${yuksek ? 'suG(wp*0.95+vec2(uZaman*0.2,-uZaman*0.15)).x' : 'g1.x'};
float tepeKopuk=smoothstep(0.15,0.32,tepeE)*smoothstep(0.42,0.74,tepeG)*detay*0.42;
kopukMask=max(kopukMask,tepeKopuk);
vec2 rel=wp-uGemiKonum.xz;
float arka=-dot(rel,uGemiYon);
float yan=abs(rel.x*uGemiYon.y-rel.y*uGemiYon.x);
float izMask=smoothstep(0.25,1.1,arka)*(1.0-smoothstep(2.2,6.8,arka));
float vKol=exp(-pow((yan-(0.30+arka*0.344))*3.3,2.0));
float ortaIz=exp(-yan*yan*4.4)*0.42*(1.0-smoothstep(1.2,5.0,arka));
float izG=${yuksek ? '(0.45+0.55*suG(wp*1.5-uGemiYon*uZaman*0.9).x)' : '0.78'};
float gemiIz=izMask*(vKol+ortaIz)*izG*0.60;
kopukMask=max(kopukMask,gemiIz);
col=mix(col,uKopukRenk,clamp(kopukMask,0.0,0.68));
vec3 H=normalize(uAyYon+V);
vec3 T=normalize(cross(vec3(0.0,1.0,0.0),V+vec3(0.0001)));
vec3 B=normalize(cross(N,T));
float ax=0.045,ay=0.24;
float th=dot(T,H)/ax,bh=dot(B,H)/ay,nh=max(dot(N,H),0.002);
float aniso=exp(-(th*th+bh*bh)/(nh*nh))/(3.14159*ax*ay*nh*nh*nh*nh);
float parilti=min(aniso*0.022,1.85)*yakin*smoothstep(0.0,0.12,dot(N,uAyYon));
float genisYol=pow(nh,32.0)*0.20*yakin;
col+=uAyParilti*(parilti+genisYol);
col=mix(col,uKopukRenk,vHalkaParlak*0.32);
gl_FragColor=vec4(col,mix(0.86,1.0,smoothstep(0.0,0.55,der)));
#include <fog_fragment>
}`
  });

  const mesh = new THREE.Mesh(geo, mat);
  mesh.position.y = -3.2;

  return {
    mesh,
    yukseklikAyarla(y) { mesh.position.y = y; },
    temaGuncelle(yeniTema) {
      const p = temaPaleti(yeniTema);
      uniforms.uDerinRenk.value.copy(p.derinSu);
      uniforms.uSigRenk.value.copy(p.sigSu);
      uniforms.uKopukRenk.value.copy(p.kopuk);
      uniforms.uTepeRenk.value.copy(p.tepe);
      uniforms.uUfukRenk.value.copy(p.ufuk);
      uniforms.uAyParilti.value.copy(p.ayParilti);
    },
    dalgaEkle(x, z, zaman) {
      if (!yuksek) return;
      halkalar[halkaIndeks].set(x, z, zaman, 1);
      halkaIndeks = (halkaIndeks + 1) % HALKA_SAYISI;
    },
    gemiIziGuncelle(iz) {
      if (!iz) return;
      if (iz.konum) uniforms.uGemiKonum.value.copy(iz.konum);
      if (iz.yon) uniforms.uGemiYon.value.copy(iz.yon);
    },
    ayYonAyarla(yon) { uniforms.uAyYon.value.copy(yon); },
    guncelle(zaman) { uniforms.uZaman.value = zaman; },
    temizle() { geo.dispose(); mat.dispose(); }
  };
}

function metindenPikselOrnekle(kodSatirlari, kodFontu, kutu, ekranW, ekranH, maksSayi) {
  const m = /(\d+(?:\.\d+)?)px/.exec(kodFontu);
  const fontBoyutu = m ? parseFloat(m[1]) : 15;
  const gecerli = kutu && Number.isFinite(kutu.width) && Number.isFinite(kutu.height) && kutu.width > 10 && kutu.height > 10;
  const varsayilanSatir = fontBoyutu * 1.55;
  const kutuW = gecerli ? kutu.width : Math.min(520, ekranW * 0.72);
  const kutuH = gecerli ? kutu.height : Math.max(120, kodSatirlari.length * varsayilanSatir + 16);
  const kutuLeft = gecerli ? kutu.left : (ekranW - kutuW) * 0.5;
  const kutuTop = gecerli ? kutu.top : (ekranH - kutuH) * 0.42;

  const padY = Math.ceil(fontBoyutu * 0.25);
  const olcek = Math.max(2, Math.min(3, Math.floor(2048 / Math.max(kutuW, kutuH + padY * 2, 1))));
  const cw = Math.max(32, Math.min(2048, Math.ceil(kutuW * olcek)));
  const ch = Math.max(32, Math.min(2048, Math.ceil((kutuH + padY * 2) * olcek)));
  const c2d = document.createElement('canvas');
  c2d.width = cw;
  c2d.height = ch;
  const ctx = c2d.getContext('2d', { willReadFrequently: true });
  if (!ctx) return [];

  ctx.font = kodFontu;
  const sarilmis = [];
  const maksGen = Math.max(20, kutuW + 0.5);
  for (let i = 0; i < kodSatirlari.length; i++) {
    const satir = String(kodSatirlari[i] ?? '');
    if (satir.length === 0) { sarilmis.push(''); continue; }
    let parca = '';
    for (let j = 0; j < satir.length; j++) {
      const aday = parca + satir[j];
      if (parca.length > 0 && ctx.measureText(aday).width > maksGen) {
        const sonBosluk = parca.lastIndexOf(' ');
        if (sonBosluk > 0 && satir[j] !== ' ') {
          sarilmis.push(parca.slice(0, sonBosluk + 1));
          parca = parca.slice(sonBosluk + 1) + satir[j];
        } else {
          sarilmis.push(parca);
          parca = satir[j];
        }
      } else {
        parca = aday;
      }
    }
    sarilmis.push(parca);
  }

  const satirYuk = gecerli && sarilmis.length > 0
    ? Math.min(fontBoyutu * 1.85, Math.max(fontBoyutu * 1.15, kutuH / sarilmis.length))
    : varsayilanSatir;

  ctx.clearRect(0, 0, cw, ch);
  ctx.save();
  ctx.scale(olcek, olcek);
  ctx.font = kodFontu;
  ctx.fillStyle = '#ffffff';
  ctx.textBaseline = 'top';
  for (let i = 0; i < sarilmis.length; i++) ctx.fillText(sarilmis[i], 0, padY + i * satirYuk);
  ctx.restore();

  const veri = ctx.getImageData(0, 0, cw, ch).data;
  const ham = [];
  for (let y = 0; y < ch; y++) {
    const so = y * cw * 4;
    for (let x = 0; x < cw; x++) {
      if (veri[so + x * 4 + 3] > 28) ham.push(kutuLeft + x / olcek, kutuTop + y / olcek - padY);
    }
  }
  const toplam = ham.length / 2;
  if (toplam === 0) return [];
  if (toplam <= maksSayi) return ham;

  let tohum = 1337;
  const rast = () => { tohum = (tohum * 1664525 + 1013904223) >>> 0; return tohum / 4294967296; };
  const secilen = new Array(maksSayi * 2);
  for (let i = 0; i < maksSayi; i++) {
    const j = i + Math.floor(rast() * (toplam - i));
    const px = ham[j * 2], py = ham[j * 2 + 1];
    ham[j * 2] = ham[i * 2]; ham[j * 2 + 1] = ham[i * 2 + 1];
    secilen[i * 2] = px; secilen[i * 2 + 1] = py;
  }
  return secilen;
}

function parcacikSistemiKur(ayarlar, adaYuzeyNoktalari) {
  const { tema, kalite, kodSatirlari, kodFontu } = ayarlar;
  const maksSayi = kalite === 'yuksek' ? 11500 : 2800;
  let geo = new THREE.BufferGeometry();
  let tutunuyor = true;

  const uniforms = {
    uGecen: { value: 0 },
    uDpr: { value: 1 },
    uBaslangicMat: { value: new THREE.Matrix4() },
    uRenk: { value: new THREE.Color(tema.murekkep) },
    uVurguRenk: { value: new THREE.Color(tema.vurgu2) }
  };

  const mat = new THREE.ShaderMaterial({
    uniforms,
    transparent: true,
    depthWrite: false,
    fog: false,
    vertexShader: `attribute vec3 aHedef,aTohum;uniform mat4 uBaslangicMat;uniform float uGecen,uDpr;
varying float vAlfa,vGirdap;
void main(){
float bas=${TUTUNMA_SURESI.toFixed(2)}+aTohum.x*0.24;
float t=clamp((uGecen-bas)/1.48,0.0,1.0);
float e=t<0.5?4.0*t*t*t:1.0-pow(-2.0*t+2.0,3.0)*0.5;
vec3 basD=(uBaslangicMat*vec4(position,1.0)).xyz;
vec3 pos=mix(basD,aHedef,e);
float zarf=sin(e*3.14159265);
float aci=zarf*(2.0+aTohum.y*1.4);
float cs=cos(aci),sn=sin(aci);
vec3 m=vec3(0.0,2.0,0.0),g=pos-m;
pos=m+vec3(g.x*cs-g.z*sn,g.y+zarf*aTohum.z*0.9,g.x*sn+g.z*cs)+normalize(g+vec3(0.001))*(zarf*aTohum.z*0.7);
float st=clamp((uGecen-1.7)/0.48,0.0,1.0);
vAlfa=1.0-(1.0-pow(1.0-st,3.0));
vGirdap=zarf;
vec4 mv=modelViewMatrix*vec4(pos,1.0);
gl_Position=projectionMatrix*mv;
float metinPx=${kalite === 'yuksek' ? '1.9' : '2.2'}*uDpr;
float ucusPx=${kalite === 'yuksek' ? '2.5' : '2.9'}*uDpr*clamp(32.0/max(5.0,-mv.z),0.75,1.45);
gl_PointSize=mix(metinPx,ucusPx,smoothstep(0.0,0.2,e));}`,
    fragmentShader: `uniform vec3 uRenk,uVurguRenk;varying float vAlfa,vGirdap;
void main(){
float d=length(gl_PointCoord-0.5);if(d>0.5)discard;
vec3 col=mix(uRenk,uVurguRenk,vGirdap*0.22);
gl_FragColor=vec4(col,smoothstep(0.5,0.16,d)*vAlfa);
}`
  });

  const points = new THREE.Points(geo, mat);
  points.visible = false;
  points.frustumCulled = false;

  return {
    points,
    hazirla(kutu, kamera, tuvalKutu) {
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
      const duzlemMesafe = 5.0;
      const yariH = duzlemMesafe * Math.tan(THREE.MathUtils.degToRad(kamera.fov * 0.5));
      const yariW = yariH * kamera.aspect;
      const hedefSayisi = Math.max(1, Math.floor(adaYuzeyNoktalari.length / 3));

      for (let i = 0; i < adet; i++) {
        baslangic[i * 3] = (((pikseller[i * 2] - tLeft) / w) * 2 - 1) * yariW;
        baslangic[i * 3 + 1] = (-((pikseller[i * 2 + 1] - tTop) / h) * 2 + 1) * yariH;
        baslangic[i * 3 + 2] = -duzlemMesafe;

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
      kamera.updateMatrixWorld();
      uniforms.uBaslangicMat.value.copy(kamera.matrixWorld);
      uniforms.uGecen.value = 0;
      tutunuyor = true;
      points.visible = true;
    },
    ilerlemeAyarla(gecenSn, kamera) {
      uniforms.uGecen.value = gecenSn;
      if (tutunuyor && kamera) {
        kamera.updateMatrixWorld();
        uniforms.uBaslangicMat.value.copy(kamera.matrixWorld);
        if (gecenSn > TUTUNMA_SURESI) tutunuyor = false;
      }
    },
    gizle() { points.visible = false; },
    temaGuncelle(t) {
      uniforms.uRenk.value.set(t.murekkep);
      uniforms.uVurguRenk.value.set(t.vurgu2);
    },
    dprAyarla(dpr) { uniforms.uDpr.value = Math.max(1, dpr); },
    temizle() { geo.dispose(); mat.dispose(); }
  };
}

export async function sahneyiKur(canvas, ayarlar = {}) {
  if (!canvas || typeof canvas.getContext !== 'function') throw new Error('webgl-yok');
  const kalite = ayarlar.kalite === 'dusuk' ? 'dusuk' : 'yuksek';
  const gl2 = canvas.getContext('webgl2', { antialias: kalite === 'yuksek', alpha: false, depth: true, powerPreference: 'high-performance' });
  if (!gl2) throw new Error('webgl-yok');

  const derleDondur = typeof location !== 'undefined' && new URLSearchParams(location.search).has('derle-dondur');
  let tema = { ...VARSAYILAN_TEMA, ...(ayarlar.tema || {}) };
  const kodSatirlari = Array.isArray(ayarlar.kodSatirlari) && ayarlar.kodSatirlari.length > 0
    ? ayarlar.kodSatirlari
    : ['const dunya = new Ada();', 'dunya.derle();'];
  const kodFontu = ayarlar.kodFontu || '500 15px "JetBrains Mono", monospace';

  const renderer = new THREE.WebGLRenderer({ canvas, context: gl2, antialias: kalite === 'yuksek', alpha: false, powerPreference: 'high-performance' });
  renderer.outputColorSpace = THREE.SRGBColorSpace;
  renderer.toneMapping = THREE.AgXToneMapping;
  renderer.toneMappingExposure = 1.18;
  renderer.shadowMap.enabled = kalite === 'yuksek';
  renderer.shadowMap.type = THREE.PCFShadowMap;

  sisChunklariniOzellestir();
  const palet = temaPaleti(tema);
  const sisUniformlari = {
    uSisAyYon: { value: AY_YON.clone() },
    uSisParilti: { value: palet.ayParilti.clone() },
    uSisZaman: { value: 0 },
    uSisGurultu: { value: kalite === 'yuksek' ? 1.0 : 0.0 }
  };

  const sahne = new THREE.Scene();
  sahne.background = new THREE.Color(tema.zemin);
  sahne.fog = new THREE.FogExp2(palet.ufuk.getHex(), 0.0085);

  const kamera = new THREE.PerspectiveCamera(45, 1, 0.2, 720);
  const geciciPoz = new THREE.Vector3(), geciciHedef = new THREE.Vector3(), geciciOdak = new THREE.Vector3();
  const geciciSag = new THREE.Vector3(), geciciYukari = new THREE.Vector3();

  const ortamIsigi = new THREE.HemisphereLight(palet.ortamUst, palet.ortamAlt, 0.88);
  const ayIsigi = new THREE.DirectionalLight('#c6deff', 2.2);
  ayIsigi.position.copy(AY_ISIK_YON).multiplyScalar(60);
  if (kalite === 'yuksek') {
    ayIsigi.castShadow = true;
    ayIsigi.shadow.mapSize.set(1024, 1024);
    ayIsigi.shadow.radius = 3;
    ayIsigi.shadow.bias = -0.0006;
    ayIsigi.shadow.normalBias = 0.03;
    Object.assign(ayIsigi.shadow.camera, { left: -24, right: 24, top: 24, bottom: -24, near: 14, far: 120 });
  }
  sahne.add(ortamIsigi, ayIsigi);

  const gokyuzu = gokyuzuKur(tema, kalite);
  sahne.add(gokyuzu.grup);

  const aktifDalgalar = GERSTNER_DALGALAR.slice(0, kalite === 'yuksek' ? 6 : 3);
  const suYuksekligi = suYuksekligiOlustur(aktifDalgalar);

  const yukseklikDokusu = yukseklikDokusuOlustur();
  let mod = ayarlar.mod === 'oyun' ? 'oyun' : 'sade';
  let oyunBaslatildi = mod === 'oyun';
  const derlenenSet = new Set(
    Array.isArray(ayarlar.derlenenler)
      ? ayarlar.derlenenler.filter((id) => BOLGE_IDLERI.includes(id))
      : []
  );
  const toplananSiseListesi = Array.isArray(ayarlar.toplananSiseler) ? ayarlar.toplananSiseler : [];
  let hedefBolgeId = BOLGE_IDLERI.find((id) => !derlenenSet.has(id)) || 'basvuru';

  const ada = adaKur(tema, kalite, suYuksekligi, sisUniformlari, mod === 'oyun');
  sisUniformBagla(ada.grup, sisUniformlari);
  sisUniformBagla(ada.gemi.grup, sisUniformlari);
  sisUniformBagla(ada.kuslar.grup, sisUniformlari);
  ada.grup.visible = false;
  ada.gemi.grup.visible = false;
  ada.kuslar.grup.visible = false;
  sahne.add(ada.grup, ada.gemi.grup, ada.kuslar.grup);
  for (const isik of ada.dunyaIsiklari) sahne.add(isik);

  const { pozisyonEgrisi, hedefEgrisi, odakEgrisi } = kameraYoluKur({
    kamp: ada.kampOdakDunya,
    volkan: ada.volkanOdakDunya,
    kale: ada.kaleOdakDunya
  });

  const su = suKur(tema, kalite, yukseklikDokusu, sisUniformlari, aktifDalgalar);
  su.mesh.visible = false;
  sahne.add(su.mesh);

  const parcaciklar = parcacikSistemiKur({ tema, kalite, kodSatirlari, kodFontu }, ada.yuzeyNoktalari);
  sahne.add(parcaciklar.points);

  // v2 modulleri: bug avi, havai fisek, samandira yarisi
  const dinleyiciler = new Map();
  function yay(ad, veri) {
    const kume = dinleyiciler.get(ad);
    if (!kume) return;
    kume.forEach((fn) => { try { fn(veri); } catch {} });
  }
  function olayDinle(ad, fn) {
    if (typeof fn !== 'function') return () => {};
    if (!dinleyiciler.has(ad)) dinleyiciler.set(ad, new Set());
    dinleyiciler.get(ad).add(fn);
    return () => { const k = dinleyiciler.get(ad); if (k) k.delete(fn); };
  }

  const bulunanBugListesi = Array.isArray(ayarlar.bulunanBuglar) ? ayarlar.bulunanBuglar : [];
  const yakalananBuglar = new Set(bulunanBugListesi);
  const bugNoktalari = [
    { id: 'fener', konum: new THREE.Vector3(-10.5, heightAt(-10.5, 6.8), 6.8) },
    { id: 'iskele', konum: ada.iskeleUcuDunya.clone() },
    { id: 'kamp', konum: new THREE.Vector3(8.9, heightAt(8.9, 6.4), 6.4) },
    { id: 'krater', konum: new THREE.Vector3(7.2, heightAt(7.2, -7.55), -7.55) },
    { id: 'kale', konum: new THREE.Vector3(-7.4, heightAt(-7.4, -6.8), -6.8) },
    { id: 'sahil', konum: new THREE.Vector3(1.8, Math.max(0.22, heightAt(1.8, 12.2)), 12.2) },
    { id: 'orman', konum: new THREE.Vector3(9.8, heightAt(9.8, 0.8), 0.8) }
  ];
  const buglar = buglarOlustur(THREE, { kalite, golge: false, tema, noktalar: bugNoktalari, bulunanlar: bulunanBugListesi });
  sisUniformBagla(buglar.grup, sisUniformlari);
  buglar.grup.visible = false;
  sahne.add(buglar.grup);

  const bugKureGrup = new THREE.Group();
  const bugKureGeo = new THREE.SphereGeometry(0.85, 8, 6);
  const bugKureMat = new THREE.MeshBasicMaterial({ visible: false });
  const bugKureMap = new Map();
  const bugKureleri = [];
  for (const b of bugNoktalari) {
    if (yakalananBuglar.has(b.id)) continue;
    const kure = new THREE.Mesh(bugKureGeo, bugKureMat);
    kure.position.set(b.konum.x, b.konum.y + 0.3, b.konum.z);
    kure.userData.bugId = b.id;
    bugKureMap.set(b.id, kure);
    bugKureleri.push(kure);
    bugKureGrup.add(kure);
  }
  bugKureGrup.visible = false;
  sahne.add(bugKureGrup);

  const fisek = havaiFisekOlustur(THREE, { kalite, tema });
  sahne.add(fisek.grup);
  const fisekIsik = new THREE.PointLight('#ffffff', 0, 14, 2);
  fisekIsik.castShadow = false;
  if (kalite === 'dusuk') fisekIsik.visible = false;
  sahne.add(fisekIsik);
  let sonFisekAktif = false;

  const yarisKapilari = YARIS_KAPI_ACILARI.map((aci) => ({
    konum: new THREE.Vector3(Math.cos(aci) * YARIS_KAPI_R, 0, Math.sin(aci) * YARIS_KAPI_R),
    yon: -aci
  }));
  const yaris = yarisOlustur(THREE, { kalite, golge: false, tema, kapilar: yarisKapilari, suYuksekligi });
  sisUniformBagla(yaris.grup, sisUniformlari);
  sahne.add(yaris.grup);

  // v3 modulu: mesaj siseleri (oyun modunda denizde, sade modda gizli)
  const siseNoktalari = SISE_ADAYLARI.map((s) => {
    const l = Math.hypot(s.x, s.z) || 1;
    return { id: s.id, konum: suIciNoktaBul(s.x, s.z, s.x / l, s.z / l, -0.6) };
  });
  const siseler = siselerOlustur(THREE, {
    kalite, golge: false, tema,
    noktalar: siseNoktalari,
    toplananlar: toplananSiseListesi,
    suYuksekligi
  });
  sisUniformBagla(siseler.grup, sisUniformlari);
  siseler.grup.visible = false;
  sahne.add(siseler.grup);

  const aktifAyYon = AY_YON.clone();
  const composer = new EffectComposer(renderer);
  const renderPass = new RenderPass(sahne, kamera);
  const bloomPass = kalite === 'yuksek' ? new UnrealBloomPass(new THREE.Vector2(1, 1), 0.5, 0.45, 1.02) : null;
  const outputPass = new OutputPass();
  composer.addPass(renderPass);
  if (bloomPass) composer.addPass(bloomPass);
  composer.addPass(outputPass);

  let durum = 'bekliyor', hedefOran = 0, mevcutOran = 0, derleBaslangic = -1;
  let derleSozu = null, derleCoz = null, duraklatildi = false, yokEdildi = false;
  let rafId = null, sonZaman = 0, toplamSure = 0;

  const isin = new THREE.Raycaster(), fareNdc = new THREE.Vector2();
  const suDuzlemi = new THREE.Plane(new THREE.Vector3(0, 1, 0), 0);
  const kesisimNoktasi = new THREE.Vector3(), sonDalgaKonum = new THREE.Vector2(9999, 9999);
  let sonDalgaZamani = -1, hedefParalaksX = 0, hedefParalaksY = 0, mevcutParalaksX = 0, mevcutParalaksY = 0;
  let ustundeBolge = null, sonRaycastMs = 0;
  let dumenAcik = false, yarisBasladi = false, yarisBitti = false;
  // Tek kamera durum makinesi: 'sade-kaydirma' | 'dumen' | 'oyun-deniz' | 'oyun-kara' | 'gecis'
  let kameraDurum = 'sade-kaydirma';
  let kameraGecis = null;
  let karaDurum = 'denizde', karaBolgeId = null, yakinIskeleId = null, sonPusulaMs = 0;
  const denizRota = denizRotaHalkasiOlustur(DENIZ_HALKA_ADET);
  const pusulaRotaDurum = { hedefId: null, yon: 0, aktifIdx: -1 };
  let ayrilisKonumu = null, bugIpucuVerildi = false;
  const bugEkranKonumu = new THREE.Vector3();
  const haritaArazi = { heightAt, yaricap: 36 };
  const haritaIskeleleri = BOLGE_IDLERI.map((id) => ({ id, ...ada.iskeleler.noktalar[id].sutun }));
  const derlenmeAnlik = { basvuru: 1, kamp: 1, jam: 1, odul: 1 };
  const derlenmeAnim = {};

  const dumenHedefPoz = new THREE.Vector3(), dumenBakis = new THREE.Vector3();
  const gecisHedefPoz = new THREE.Vector3(), gecisHedefBakis = new THREE.Vector3();
  const gecisHedefQuat = new THREE.Quaternion(), gecisMat = new THREE.Matrix4();
  const karaPozGecici = new THREE.Vector3(), karaHedefGecici = new THREE.Vector3();
  const karaIleri = new THREE.Vector3(), karaSag = new THREE.Vector3(), DUNYA_YUKARI = new THREE.Vector3(0, 1, 0);

  const hareketAzaltAcikMi = () =>
    typeof window !== 'undefined' &&
    Boolean(window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches);

  function derlenmeDurumunuSenkronla(anlik = true) {
    for (const id of BOLGE_IDLERI) {
      if (anlik) delete derlenmeAnim[id];
      derlenmeAnlik[id] = mod === 'sade' || derlenenSet.has(id) ? 1 : 0;
    }
    ada.derlenmeAyarla(derlenmeAnlik);
  }
  derlenmeDurumunuSenkronla(true);

  function derlenmeAnimGuncelle(dt) {
    let degisti = false;
    for (const id of Object.keys(derlenmeAnim)) {
      const a = derlenmeAnim[id];
      a.gecen += dt;
      const t = Math.min(1, a.gecen / a.sure);
      let v;
      if (a.fenerMi && t < 0.34) {
        // Fener once 2-3 kez titreyip yanar
        const f = t / 0.34;
        v = f < 0.25 ? 0.55 * (f / 0.25)
          : f < 0.45 ? 0.12
          : f < 0.72 ? 0.82
          : f < 0.86 ? 0.24
          : 0.24 + 0.56 * ((f - 0.86) / 0.14);
      } else {
        const u = a.fenerMi ? (t - 0.34) / 0.66 : t;
        const s = u * u * (3 - 2 * u);
        v = a.fenerMi ? 0.8 + 0.2 * s : s;
      }
      derlenmeAnlik[id] = t >= 1 ? 1 : v;
      if (t >= 1) delete derlenmeAnim[id];
      degisti = true;
    }
    if (degisti) ada.derlenmeAyarla(derlenmeAnlik);
  }

  function arayuzUstundeMi(e) {
    if (typeof document !== 'undefined' && document.querySelector('dialog[open]')) return true;
    const t = e && e.target;
    if (!t || t === canvas || t === document.body || t === document.documentElement) return false;
    if (typeof t.closest === 'function' && t.closest(ARAYUZ_SECICI)) return true;
    return true;
  }

  function ustundeBolgeAyarla(id) {
    if (id === ustundeBolge) return;
    ustundeBolge = id;
    ada.vurguAyarla(id);
    yay('bolge-ustunde', { id });
  }

  function fisekGuncelle(zaman) {
    fisek.guncelle(zaman);
    const fi = fisek.isiklar[0];
    const aktif = Boolean(fi && fi.guc > 0.01);
    if (aktif) {
      fisekIsik.position.copy(fi.konum);
      fisekIsik.color.set(fi.renk);
      fisekIsik.distance = 14;
      fisekIsik.intensity = fi.guc;
    } else if (kalite === 'yuksek' && mod === 'oyun' && karaBolgeId) {
      // Fisek yokken bos PointLight yuvasini karakter isigina (bekci/gozcu) paylas: butce <= 6
      const ki = ada.karakterIsigiBul(karaBolgeId);
      if (ki) {
        fisekIsik.position.copy(ki.konum);
        fisekIsik.color.set(ki.renk);
        fisekIsik.distance = ki.menzil + 2.0;
        fisekIsik.intensity = ki.guc * 2.2;
      } else {
        fisekIsik.intensity = 0;
      }
    } else {
      fisekIsik.intensity = 0;
    }
    if (kalite === 'dusuk' && aktif !== sonFisekAktif) {
      sonFisekAktif = aktif;
      fisekIsik.visible = aktif;
      ada.sonIsikGizle(aktif);
    }
  }

  function gemiTakipHedefHesapla(pozOut, bakisOut) {
    const aspect = Math.max(0.3, kamera.aspect || 1);
    const dikey = aspect >= 1 ? 0 : 1 - aralik(aspect, 0.45, 1.0);
    const yon = ada.gemi.yon;
    const dx = Math.sin(yon), dz = Math.cos(yon);
    ada.gemi.grup.getWorldPosition(bakisOut);
    const geri = 9.0 + dikey * 5.0;
    const yukari = 4.5 + dikey * 2.4;
    pozOut.set(bakisOut.x - dx * geri, bakisOut.y + yukari, bakisOut.z - dz * geri);
    bakisOut.x += dx * (aspect >= 1 ? 2.0 : 2.5);
    bakisOut.y += aspect >= 1 ? 0.9 : 1.0;
    bakisOut.z += dz * (aspect >= 1 ? 2.0 : 2.5);
  }

  function dumenKamerasiGuncelle(dt) {
    const aspect = Math.max(0.3, kamera.aspect || 1);
    if (aspect >= 1) {
      ada.gemi.takipKamerasi(kamera, dt);
      kamera.updateMatrixWorld();
      return;
    }
    gemiTakipHedefHesapla(dumenHedefPoz, dumenBakis);
    kamera.position.lerp(dumenHedefPoz, 1 - Math.exp(-5 * Math.min(dt, 0.05)));
    kamera.lookAt(dumenBakis);
    kamera.updateMatrixWorld();
  }

  function karaKamerasiHesapla(id, pozOut, hedefOut, nefes = false) {
    const tur = BOLGE_KARAKTER[id] || 'defterdar';
    const kp = ada.karakterDunya[tur] || ada.limanOdakDunya;
    const aspect = Math.max(0.3, kamera.aspect || 1);
    const dikey = aspect < 1 ? 1 - aralik(aspect, 0.55, 1.0) : 0;

    let ox = 0, oy = 1.85, oz = 4.4, yapi = ada.limanOdakDunya;
    if (id === 'basvuru') {
      // Guneydogu-dogudan bati-kuzeybatiya bakis: Defterdar solda, iskele + kulube + fener kadrajda
      ox = 3.5; oy = 1.65; oz = 2.55;
      yapi = ada.fenerOdakDunya;
    } else if (id === 'kamp') {
      ox = 1.25; oy = 1.85; oz = 4.35;
      yapi = ada.kampOdakDunya;
    } else if (id === 'jam') {
      ox = 3.2; oy = 2.05; oz = -3.1;
      yapi = ada.volkanOdakDunya;
    } else if (id === 'odul') {
      ox = -1.15; oy = 1.85; oz = 4.35;
      yapi = ada.kaleOdakDunya;
    }

    const mesafeCarpan = aspect < 1 ? Math.max(1.12, 0.72 / aspect) : 1.0;
    pozOut.set(kp.x + ox * mesafeCarpan, kp.y + oy * (1 + dikey * 0.18), kp.z + oz * mesafeCarpan);
    if (id === 'basvuru') {
      pozOut.y = Math.max(pozOut.y, heightAt(pozOut.x, pozOut.z) + 1.2);
    }
    // Karakter + yapi kadrajda
    hedefOut.set(kp.x, kp.y + 1.05, kp.z).lerp(yapi, id === 'basvuru' ? 0.24 : 0.28);

    // Masaustunde sagda bilgi paneli acilir: bakisi hafif saga cevirerek karakteri sol-orta ucte bire al
    karaIleri.subVectors(hedefOut, pozOut).normalize();
    karaSag.crossVectors(karaIleri, DUNYA_YUKARI).normalize();
    if (aspect >= 1) {
      hedefOut.addScaledVector(karaSag, id === 'basvuru' ? 1.15 : 0.95);
    } else {
      // Telefonda alt yari panel: bakisi asagi al, karakter ve yapi ust yarida kalsin
      hedefOut.y -= 0.95 * dikey;
    }
    if (nefes) {
      pozOut.y += Math.sin(toplamSure * 0.75) * 0.05;
    }
  }

  function gecisBaslat({ sure, hedefPozFn, hedefBakisFn, hedefDurum, bittiginde }) {
    const gercekSure = hareketAzaltAcikMi() ? 0 : sure;
    if (gercekSure <= 0) {
      hedefPozFn(gecisHedefPoz);
      hedefBakisFn(gecisHedefBakis);
      kamera.position.copy(gecisHedefPoz);
      kamera.lookAt(gecisHedefBakis);
      kamera.updateMatrixWorld();
      kameraDurum = hedefDurum;
      kameraGecis = null;
      if (bittiginde) bittiginde();
      return;
    }
    kameraDurum = 'gecis';
    kameraGecis = {
      gecen: 0,
      sure: gercekSure,
      basPoz: kamera.position.clone(),
      basQuat: kamera.quaternion.clone(),
      hedefPozFn,
      hedefBakisFn,
      hedefDurum,
      bittiginde
    };
  }

  function sadeKameraPozVeBakis(oran, pozOut, hedefOut) {
    const t = Math.max(0, Math.min(1, oran));
    const aspect = Math.max(0.3, kamera.aspect || 1);
    const mesafeCarpan = mesafeCarpaniHesapla(aspect, t);
    const dikeyKarisim = 1 - aralik(aspect, 0.72, 1.0);
    pozisyonEgrisi.getPointAt(t, pozOut);
    hedefEgrisi.getPointAt(t, hedefOut);
    odakEgrisi.getPointAt(t, geciciOdak);
    pozOut.sub(geciciOdak).multiplyScalar(mesafeCarpan).add(geciciOdak);
    hedefOut.lerp(geciciOdak, dikeyKarisim);
    if (dikeyKarisim > 0.001) {
      const heroAgirlik = 1 - yumusakAdim(0, 0.3, t);
      hedefOut.y += dikeyKarisim * (heroAgirlik * 13.5 + (1 - heroAgirlik) * -6.5);
    }
  }

  function mesafeCarpaniHesapla(aspect, oran) {
    if (aspect >= 1) return Math.max(1, 1.25 / aspect);
    const dikeyHero = Math.max(1.15, 0.76 / aspect);
    const dikeyBolge = Math.max(1.2, 0.86 / aspect);
    const g = aralik(oran, 0, 0.3);
    return dikeyHero * (1 - g) + dikeyBolge * g;
  }

  function kameraKonumla(oran, canliEfekt = false) {
    sadeKameraPozVeBakis(oran, geciciPoz, geciciHedef);
    kamera.position.copy(geciciPoz);
    kamera.lookAt(geciciHedef);
    if (canliEfekt) {
      kamera.updateMatrixWorld();
      geciciSag.setFromMatrixColumn(kamera.matrixWorld, 0).normalize();
      geciciYukari.setFromMatrixColumn(kamera.matrixWorld, 1).normalize();
      kamera.position.addScaledVector(geciciSag, mevcutParalaksX * 0.35);
      kamera.position.addScaledVector(geciciYukari, Math.sin(toplamSure * 0.75) * 0.12 + mevcutParalaksY * 0.18);
      kamera.lookAt(geciciHedef);
    }
    kamera.updateMatrixWorld();
  }

  const sahneyiCiz = () => (composer && durum !== 'bekliyor' ? composer.render() : renderer.render(sahne, kamera));

  function boyutGuncelle() {
    if (yokEdildi) return;
    const w = Math.max(1, window.innerWidth || canvas.clientWidth || 1);
    const h = Math.max(1, window.innerHeight || canvas.clientHeight || 1);
    let dpr = Math.min(window.devicePixelRatio || 1, kalite === 'yuksek' ? 1.5 : 1);
    if (w * h * dpr * dpr > MAKS_PIKSEL) dpr = Math.sqrt(MAKS_PIKSEL / (w * h));

    renderer.setPixelRatio(dpr);
    renderer.setSize(w, h, false);
    composer.setPixelRatio(dpr);
    composer.setSize(w, h);
    if (bloomPass) bloomPass.setSize(w, h);
    parcaciklar.dprAyarla(dpr);
    gokyuzu.dprAyarla(dpr);
    ada.dprAyarla(dpr);

    kamera.aspect = w / h;
    kamera.updateProjectionMatrix();

    const aspect = Math.max(0.3, kamera.aspect);
    const mesafeCarpan = mesafeCarpaniHesapla(aspect, mevcutOran);
    sahne.fog.density = 0.0085 / Math.max(1, mesafeCarpan * 0.92);

    const dikeyKarisim = 1 - aralik(aspect, 0.72, 1.0);
    aktifAyYon.copy(AY_YON).lerp(TELEFON_AY_YON, dikeyKarisim).normalize();
    sisUniformlari.uSisAyYon.value.copy(aktifAyYon);
    gokyuzu.ayYonAyarla(aktifAyYon);
    su.ayYonAyarla(aktifAyYon);

    if (durum !== 'derleniyor') {
      if (kameraDurum === 'sade-kaydirma') kameraKonumla(mevcutOran, durum === 'hazir');
      else if (kameraDurum === 'oyun-kara' && karaBolgeId) {
        karaKamerasiHesapla(karaBolgeId, karaPozGecici, karaHedefGecici, false);
        kamera.position.copy(karaPozGecici);
        kamera.lookAt(karaHedefGecici);
        kamera.updateMatrixWorld();
      }
    }
  }

  function temaUygula(yeniTema) {
    if (yokEdildi || !yeniTema) return;
    tema = { ...tema, ...yeniTema };
    const p = temaPaleti(tema);
    sahne.background.set(tema.zemin);
    sahne.fog.color.copy(p.ufuk);
    sisUniformlari.uSisParilti.value.copy(p.ayParilti);
    renderer.setClearColor(tema.zemin, 1);
    ortamIsigi.color.copy(p.ortamUst);
    ortamIsigi.groundColor.copy(p.ortamAlt);
    gokyuzu.temaGuncelle(tema);
    ada.temaGuncelle(tema);
    su.temaGuncelle(tema);
    parcaciklar.temaGuncelle(tema);
    buglar.temaUygula(tema);
    fisek.temaUygula(tema);
    yaris.temaUygula(tema);
    siseler.temaUygula(tema);
    if (durum === 'bekliyor' && !duraklatildi && !document.hidden) renderer.render(sahne, kamera);
  }

  function bitmisDurumaGec() {
    durum = 'hazir';
    mevcutOran = hedefOran;
    gokyuzu.acilisAyarla(1);
    ada.grup.visible = ada.gemi.grup.visible = ada.kuslar.grup.visible = su.mesh.visible = true;
    buglar.grup.visible = buglar.kalanSayisi() > 0;
    bugKureGrup.visible = true;
    ada.gorunurlukAyarla(1);
    ada.isikSiddetiAyarla(1);
    su.yukseklikAyarla(0);
    parcaciklar.gizle();
    sisUniformlari.uSisZaman.value = toplamSure;
    derlenmeDurumunuSenkronla(true);

    if (mod === 'oyun') {
      ada.gemi.elleKontrol(true);
      yaris.sifirla();
      yaris.goster(true);
      yarisBasladi = false;
      yarisBitti = false;
      siseler.grup.visible = true;
      ada.iskeleler.hedefAyarla(hedefBolgeId);
      ada.iskeleler.sutunGorunur(true);
      ada.guncelle(toplamSure, 1, 0.016);
      siseler.guncelle(toplamSure);
      gemiTakipHedefHesapla(dumenHedefPoz, dumenBakis);
      kamera.position.copy(dumenHedefPoz);
      kamera.lookAt(dumenBakis);
      kamera.updateMatrixWorld();
      kameraDurum = 'oyun-deniz';
      kameraGecis = null;
    } else {
      siseler.grup.visible = false;
      ada.iskeleler.sutunGorunur(false);
      kameraDurum = dumenAcik ? 'dumen' : 'sade-kaydirma';
      if (kameraDurum === 'sade-kaydirma') kameraKonumla(mevcutOran, true);
      ada.guncelle(toplamSure, 1, 0.016);
    }

    buglar.guncelle(toplamSure);
    su.gemiIziGuncelle(ada.gemi.iz);
    su.guncelle(toplamSure);
    gokyuzu.guncelle(toplamSure);
    if (derleCoz) { const coz = derleCoz; derleCoz = derleSozu = null; coz(); }
  }

  function pusulaRotasiHesapla(gemiKonum, hedefNokta) {
    const gx = gemiKonum.x, gz = gemiKonum.z;
    const hx = hedefNokta.x, hz = hedefNokta.z;
    const duzMesafe = Math.hypot(hx - gx, hz - gz);
    if (pusulaRotaDurum.hedefId !== hedefBolgeId) {
      pusulaRotaDurum.hedefId = hedefBolgeId;
      pusulaRotaDurum.yon = 0;
      pusulaRotaDurum.aktifIdx = -1;
    }

    // Histerezisli dogrudan yol kontrolu
    if (pusulaRotaDurum.aktifIdx < 0) {
      if (!dogruKaradanGecerMi(gx, gz, hx, hz, -0.3)) {
        return { x: hx, z: hz, mesafe: Math.round(duzMesafe) };
      }
    } else if (
      (duzMesafe < 7.5 && !dogruKaradanGecerMi(gx, gz, hx, hz, -0.3)) ||
      !dogruKaradanGecerMi(gx, gz, hx, hz, -0.45)
    ) {
      pusulaRotaDurum.aktifIdx = -1;
      pusulaRotaDurum.yon = 0;
      return { x: hx, z: hz, mesafe: Math.round(duzMesafe) };
    }

    const { noktalar, kenarlar } = denizRota;
    const n = noktalar.length;
    const hedefIdx = enYakinHalkaIndeks(hx, hz, noktalar, true);
    const basIdx = enYakinHalkaIndeks(gx, gz, noktalar, true);
    const hedefSonMes = Math.hypot(hx - noktalar[hedefIdx].x, hz - noktalar[hedefIdx].z);

    const yonRotaHesapla = (yon) => {
      let ilk = basIdx;
      const snr = (basIdx + yon + n) % n;
      if (basIdx !== hedefIdx && !dogruKaradanGecerMi(gx, gz, noktalar[snr].x, noktalar[snr].z, -0.35)) {
        const dBas = Math.hypot(noktalar[basIdx].x - gx, noktalar[basIdx].z - gz) + (yon > 0 ? kenarlar[basIdx] : kenarlar[snr]);
        const dSnr = Math.hypot(noktalar[snr].x - gx, noktalar[snr].z - gz);
        if (dSnr < dBas) ilk = snr;
      }
      const pIlk = noktalar[ilk];
      const top = Math.hypot(pIlk.x - gx, pIlk.z - gz) + halkaRotaMesafe(kenarlar, ilk, hedefIdx, yon) + hedefSonMes;
      return { ilk, top };
    };

    if (pusulaRotaDurum.aktifIdx < 0 || pusulaRotaDurum.yon === 0) {
      const ileriR = yonRotaHesapla(1);
      const geriR = yonRotaHesapla(-1);
      pusulaRotaDurum.yon = ileriR.top <= geriR.top ? 1 : -1;
      pusulaRotaDurum.aktifIdx = pusulaRotaDurum.yon > 0 ? ileriR.ilk : geriR.ilk;
    } else {
      // Ara-noktaya <= 3.2 birim yaklasinca siradakine gec
      for (let k = 0; k < 2 && pusulaRotaDurum.aktifIdx >= 0; k++) {
        const ap = noktalar[pusulaRotaDurum.aktifIdx];
        if (Math.hypot(ap.x - gx, ap.z - gz) <= 3.2) {
          if (pusulaRotaDurum.aktifIdx === hedefIdx) {
            pusulaRotaDurum.aktifIdx = -1;
            pusulaRotaDurum.yon = 0;
            return { x: hx, z: hz, mesafe: Math.round(duzMesafe) };
          }
          pusulaRotaDurum.aktifIdx = (pusulaRotaDurum.aktifIdx + pusulaRotaDurum.yon + n) % n;
        } else {
          break;
        }
      }
      // Elle suruste bir sonraki ara-noktaya yaklasildiysa atla
      if (pusulaRotaDurum.aktifIdx !== hedefIdx) {
        const snr = (pusulaRotaDurum.aktifIdx + pusulaRotaDurum.yon + n) % n;
        const ap = noktalar[pusulaRotaDurum.aktifIdx];
        const sp = noktalar[snr];
        const dAktif = Math.hypot(ap.x - gx, ap.z - gz);
        const dSnr = Math.hypot(sp.x - gx, sp.z - gz);
        if (dSnr < dAktif && !dogruKaradanGecerMi(gx, gz, sp.x, sp.z, -0.35)) {
          pusulaRotaDurum.aktifIdx = snr;
        }
      }
      // Histerezisli yon degisimi: ters yon belirgin bicimde daha kisaysa cevir
      const ap = noktalar[pusulaRotaDurum.aktifIdx];
      const mevcutTop = Math.hypot(ap.x - gx, ap.z - gz) + halkaRotaMesafe(kenarlar, pusulaRotaDurum.aktifIdx, hedefIdx, pusulaRotaDurum.yon) + hedefSonMes;
      const tersR = yonRotaHesapla(-pusulaRotaDurum.yon);
      if (tersR.top + DENIZ_YON_HISTEREZIS < mevcutTop) {
        pusulaRotaDurum.yon = -pusulaRotaDurum.yon;
        pusulaRotaDurum.aktifIdx = tersR.ilk;
      }
    }

    const ap = noktalar[pusulaRotaDurum.aktifIdx];
    const kalan = Math.hypot(ap.x - gx, ap.z - gz) + halkaRotaMesafe(kenarlar, pusulaRotaDurum.aktifIdx, hedefIdx, pusulaRotaDurum.yon) + hedefSonMes;
    return { x: ap.x, z: ap.z, mesafe: Math.round(kalan) };
  }

  function iskeledenAyril(id) {
    const { yanasma, dis } = ada.iskeleler.noktalar[id];
    const acikMi = (x, z, dx, dz) => {
      for (let adim = 0; adim <= 5; adim += 0.5) {
        if (ada.engelDerinligi(x + dx * adim, z + dz * adim) > -0.05) return false;
      }
      return true;
    };
    let { x, z } = yanasma;
    for (let uzaklik = 3; uzaklik <= 12; uzaklik += 0.5) {
      x = yanasma.x + dis.x * uzaklik;
      z = yanasma.z + dis.z * uzaklik;
      if (acikMi(x, z, dis.x, dis.z)) break;
    }
    ayrilisKonumu = { x, z };
    pusulaRotaDurum.hedefId = null;
    let yon = Math.atan2(dis.x, dis.z);
    if (hedefBolgeId !== id && derlenenSet.size < BOLGE_IDLERI.length) {
      const hedef = ada.iskeleler.noktalar[hedefBolgeId].yanasma;
      const rota = pusulaRotasiHesapla(ayrilisKonumu, hedef);
      const dx = rota.x - x, dz = rota.z - z, mesafe = Math.hypot(dx, dz);
      if (mesafe > 0.5 && acikMi(x, z, dx / mesafe, dz / mesafe)) yon = Math.atan2(dx, dz);
    }
    ada.gemi.konumlandir(x, z, yon, toplamSure);
  }

  function bugIpucunuKontrolEt(gemiKonum) {
    if (bugIpucuVerildi || karaDurum === 'iniyor' || karaDurum === 'donuyor') return;
    for (const { id, konum } of bugNoktalari) {
      if (yakalananBuglar.has(id)) continue;
      bugEkranKonumu.copy(konum);
      bugEkranKonumu.y += 0.5;
      bugEkranKonumu.project(kamera);
      const gorunur = kamera.position.distanceToSquared(konum) < 26 ** 2 &&
        Math.abs(bugEkranKonumu.x) < 0.9 && Math.abs(bugEkranKonumu.y) < 0.85 && Math.abs(bugEkranKonumu.z) < 1;
      const yakin = karaDurum === 'denizde' && gemiKonum.distanceToSquared(konum) < 9 ** 2;
      if (!gorunur && !yakin) continue;
      bugIpucuVerildi = true;
      yay('bug-yakin', {});
      break;
    }
  }

  function oyunGuncelle(simdiMs, dt) {
    derlenmeAnimGuncelle(dt);
    siseler.guncelle(toplamSure);
    yaris.guncelle(toplamSure);

    const gemiKonum = ada.gemi.konum;
    if (karaDurum === 'denizde') {
      // Samandira yarisi (ilk kapidan gecince baslar)
      const yarisSonuc = yaris.kontrol(gemiKonum, simdiMs);
      if (yarisSonuc) {
        if (yarisSonuc.durum === 'basladi') { yarisBasladi = true; yarisBitti = false; }
        if (yarisSonuc.durum === 'bitti') {
          yarisBitti = true;
          yarisBasladi = false;
          havaiFisek();
          yaris.sifirla();
        }
        yay('yaris', yarisSonuc);
      }

      // Sise toplama
      const siseId = siseler.kontrol(gemiKonum);
      if (siseId) {
        siseler.topla(siseId);
        yay('sise', { id: siseId, kalan: siseler.kalanSayisi(), toplam: siseler.toplam });
      }

      if (ayrilisKonumu && Math.hypot(gemiKonum.x - ayrilisKonumu.x, gemiKonum.z - ayrilisKonumu.z) >= 1.5) {
        ayrilisKonumu = null;
      }
      let enYakin = null, enKisa = 6.0;
      for (const id of ayrilisKonumu ? [] : BOLGE_IDLERI) {
        const y = ada.iskeleler.noktalar[id]?.yanasma;
        if (!y) continue;
        const d = Math.hypot(gemiKonum.x - y.x, gemiKonum.z - y.z);
        if (d <= enKisa) { enKisa = d; enYakin = id; }
      }
      if (enYakin !== yakinIskeleId) {
        yakinIskeleId = enYakin;
        yay('iskele-yakin', { id: yakinIskeleId });
      }
    }

    // Pusula (~10 Hz, deniz rotasi halka ara-noktalariyla)
    if (simdiMs - sonPusulaMs >= 100) {
      sonPusulaMs = simdiMs;
      bugIpucunuKontrolEt(gemiKonum);
      if (karaDurum === 'denizde') {
        yay('harita', { arazi: haritaArazi, iskeleler: haritaIskeleleri, konum: gemiKonum, yon: ada.gemi.yon, hedef: hedefBolgeId });
      }
      const hedefNokta = ada.iskeleler.noktalar[hedefBolgeId]?.yanasma || ada.iskeleler.noktalar.basvuru.yanasma;
      const rota = pusulaRotasiHesapla(gemiKonum, hedefNokta);
      const dx = rota.x - gemiKonum.x;
      const dz = rota.z - gemiKonum.z;
      const yon = ada.gemi.yon;
      const ileriB = dx * Math.sin(yon) + dz * Math.cos(yon);
      const sagB = -dx * Math.cos(yon) + dz * Math.sin(yon);
      yay('pusula', { hedef: hedefBolgeId, aci: Math.atan2(sagB, ileriB), mesafe: rota.mesafe });
    }
  }

  function kameraDurumGuncelle(dt) {
    if (kameraDurum === 'sade-kaydirma') {
      const yumusak = 1 - Math.exp(-5.0 * dt);
      mevcutOran += (hedefOran - mevcutOran) * yumusak;
      if (Math.abs(hedefOran - mevcutOran) < 0.0001) mevcutOran = hedefOran;
      const py = 1 - Math.exp(-4.0 * dt);
      mevcutParalaksX += (hedefParalaksX - mevcutParalaksX) * py;
      mevcutParalaksY += (hedefParalaksY - mevcutParalaksY) * py;
      kameraKonumla(mevcutOran, true);
    } else if (kameraDurum === 'dumen' || kameraDurum === 'oyun-deniz') {
      dumenKamerasiGuncelle(dt);
    } else if (kameraDurum === 'oyun-kara' && karaBolgeId) {
      karaKamerasiHesapla(karaBolgeId, karaPozGecici, karaHedefGecici, true);
      kamera.position.copy(karaPozGecici);
      kamera.lookAt(karaHedefGecici);
      kamera.updateMatrixWorld();
    } else if (kameraDurum === 'gecis' && kameraGecis) {
      const g = kameraGecis;
      g.gecen += dt;
      const t = Math.min(1, g.gecen / g.sure);
      const s = t * t * (3 - 2 * t);
      g.hedefPozFn(gecisHedefPoz);
      g.hedefBakisFn(gecisHedefBakis);
      gecisMat.lookAt(gecisHedefPoz, gecisHedefBakis, kamera.up);
      gecisHedefQuat.setFromRotationMatrix(gecisMat);
      kamera.position.lerpVectors(g.basPoz, gecisHedefPoz, s);
      kamera.quaternion.slerpQuaternions(g.basQuat, gecisHedefQuat, s);
      kamera.updateMatrixWorld();
      if (t >= 1) {
        kameraDurum = g.hedefDurum;
        kameraGecis = null;
        if (g.bittiginde) g.bittiginde();
      }
    }
  }

  function kareCiz(simdiMs) {
    rafId = null;
    if (yokEdildi || duraklatildi || document.hidden) return;
    const dt = sonZaman > 0 ? Math.min(0.05, (simdiMs - sonZaman) * 0.001) : 0.016;
    sonZaman = simdiMs;
    toplamSure += dt;
    sisUniformlari.uSisZaman.value = toplamSure;

    if (durum === 'bekliyor') {
      renderer.render(sahne, kamera);
      return;
    }

    if (durum === 'derleniyor') {
      if (derleBaslangic < 0) derleBaslangic = simdiMs;
      const gecen = derleDondur ? 0 : Math.max(0, (simdiMs - derleBaslangic) * 0.001);
      parcaciklar.ilerlemeAyarla(gecen, kamera);

      if (!derleDondur) {
        const gokP = easeOutExpoYumusak(aralik(gecen, 0.75, 1.95));
        gokyuzu.acilisAyarla(gokP);
        gokyuzu.guncelle(toplamSure);

        const adaP = easeOutExpoYumusak(aralik(gecen, 1.2, 1.95));
        ada.grup.visible = adaP > 0.001;
        ada.gorunurlukAyarla(adaP);

        const suP = easeOutExpoYumusak(aralik(gecen, 1.4, 2.15));
        su.mesh.visible = suP > 0.001;
        su.yukseklikAyarla(-3.2 * (1 - suP));
        ada.gemi.grup.visible = suP > 0.55;
        ada.kuslar.grup.visible = gokP > 0.55;

        const isikP = easeOutExpoYumusak(aralik(gecen, 1.8, 2.2));
        ada.isikSiddetiAyarla(isikP);
        ada.guncelle(toplamSure, isikP, dt);
        su.gemiIziGuncelle(ada.gemi.iz);
        su.guncelle(toplamSure);

        if (gecen >= DERLE_SURESI) bitmisDurumaGec();
      }
    } else if (durum === 'hazir') {
      ada.guncelle(toplamSure, 1, dt);
      if (mod === 'oyun') {
        oyunGuncelle(simdiMs, dt);
      } else if (dumenAcik) {
        yaris.guncelle(toplamSure);
        const yarisSonuc = yaris.kontrol(ada.gemi.konum, simdiMs);
        if (yarisSonuc) {
          if (yarisSonuc.durum === 'basladi') yarisBasladi = true;
          if (yarisSonuc.durum === 'bitti') {
            yarisBitti = true;
            havaiFisek();
          }
          yay('yaris', yarisSonuc);
        }
      }
      kameraDurumGuncelle(dt);
      buglar.guncelle(toplamSure);
      fisekGuncelle(toplamSure);
      su.gemiIziGuncelle(ada.gemi.iz);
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
    if (mod === 'oyun' || dumenAcik) {
      ustundeBolgeAyarla(null);
      return;
    }
    const nx = (e.clientX / (window.innerWidth || 1)) * 2 - 1;
    const ny = -(e.clientY / (window.innerHeight || 1)) * 2 + 1;
    hedefParalaksX = nx;
    hedefParalaksY = ny;

    const arayuzde = arayuzUstundeMi(e);
    if (arayuzde) {
      ustundeBolgeAyarla(null);
      return;
    }

    fareNdc.set(nx, ny);
    isin.setFromCamera(fareNdc, kamera);

    const simdiMs = performance.now();
    if (simdiMs - sonRaycastMs >= 66) {
      sonRaycastMs = simdiMs;
      const vurus = isin.intersectObjects(ada.bolgeHedefleri, false);
      const yeniId = vurus.length > 0 ? (vurus[0].object.userData.bolgeId || null) : null;
      ustundeBolgeAyarla(yeniId);
    }

    if (kalite !== 'yuksek') return;
    if (isin.ray.intersectPlane(suDuzlemi, kesisimNoktasi)) {
      if (Math.hypot(kesisimNoktasi.x, kesisimNoktasi.z) > 85) return;
      if (Math.hypot(kesisimNoktasi.x - sonDalgaKonum.x, kesisimNoktasi.z - sonDalgaKonum.y) >= 0.8 && toplamSure - sonDalgaZamani >= 0.09) {
        su.dalgaEkle(kesisimNoktasi.x, kesisimNoktasi.z, toplamSure);
        sonDalgaKonum.set(kesisimNoktasi.x, kesisimNoktasi.z);
        sonDalgaZamani = toplamSure;
      }
    }
  }

  function tiklamaIsle(e) {
    if (yokEdildi || durum !== 'hazir' || duraklatildi || arayuzUstundeMi(e)) return;
    if (mod === 'sade' && dumenAcik) return;
    if (mod === 'oyun' && (karaDurum === 'iniyor' || karaDurum === 'donuyor')) return;
    const nx = (e.clientX / (window.innerWidth || 1)) * 2 - 1;
    const ny = -(e.clientY / (window.innerHeight || 1)) * 2 + 1;
    fareNdc.set(nx, ny);
    isin.setFromCamera(fareNdc, kamera);

    // 1. Once bug'lar (gercek InstancedMesh + biraz buyuk gorunmez kure)
    let bugId = null;
    if (buglar.tiklanabilirler.length > 0) {
      const bv = isin.intersectObjects(buglar.tiklanabilirler, false);
      for (const h of bv) {
        const id = buglar.idBul(h);
        if (id) { bugId = id; break; }
      }
    }
    if (!bugId && bugKureleri.length > 0) {
      const kv = isin.intersectObjects(bugKureleri, false);
      for (const h of kv) {
        const id = h.object.userData.bugId;
        if (id && !yakalananBuglar.has(id)) { bugId = id; break; }
      }
    }
    if (bugId && !yakalananBuglar.has(bugId)) {
      yakalananBuglar.add(bugId);
      const kure = bugKureMap.get(bugId);
      if (kure) kure.visible = false;
      buglar.yakala(bugId);
      const kalan = buglar.kalanSayisi();
      yay('bug-yakalandi', { id: bugId, kalan, toplam: buglar.toplam });
      if (kalan === 0) {
        havaiFisek();
        yay('tum-buglar', {});
      }
      return;
    }

    if (mod === 'oyun' && karaDurum !== 'denizde') return;
    // 2. Bolge yapilari (sade: bolge-tikla, oyun: hedefSec)
    const rv = isin.intersectObjects(ada.bolgeHedefleri, false);
    if (rv.length > 0) {
      const id = rv[0].object.userData.bolgeId;
      if (id) {
        if (mod === 'oyun') hedefSec(id);
        else yay('bolge-tikla', { id });
      }
    }
  }

  function gorunurlukDegisti() {
    if (document.hidden) donguyuDurdur();
    else if (!duraklatildi && !yokEdildi && durum !== 'bekliyor') donguyuBaslat();
  }

  window.addEventListener('resize', boyutGuncelle, { passive: true });
  window.addEventListener('visibilitychange', gorunurlukDegisti);
  window.addEventListener('pointermove', fareHareketi, { passive: true });
  window.addEventListener('click', tiklamaIsle);

  boyutGuncelle();
  kameraKonumla(0, false);
  renderer.setClearColor(tema.zemin, 1);
  renderer.render(sahne, kamera);

  function derle({ kutu } = {}) {
    if (yokEdildi || durum === 'hazir') return Promise.resolve();
    if (durum === 'derleniyor' && derleSozu) return derleSozu;

    derleSozu = new Promise((resolve) => { derleCoz = resolve; });
    durum = 'derleniyor';
    mevcutOran = hedefOran;
    boyutGuncelle();
    kameraKonumla(mevcutOran, false);
    const tuvalKutu = typeof canvas.getBoundingClientRect === 'function' ? canvas.getBoundingClientRect() : null;
    parcaciklar.hazirla(kutu, kamera, tuvalKutu);
    derleBaslangic = -1;
    if (!duraklatildi && !document.hidden) sahneyiCiz();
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
    if (Number.isFinite(temiz)) hedefOran = Math.max(0, Math.min(1, temiz));
  }

  function duraklat() { duraklatildi = true; donguyuDurdur(); }

  function devamEt() {
    if (yokEdildi) return;
    duraklatildi = false;
    if (!document.hidden && durum !== 'bekliyor') donguyuBaslat();
  }

  function havaiFisek() {
    if (yokEdildi) return;
    const merkez = ada.kupaDunya.clone();
    merkez.y += 3.0;
    fisek.patlat(merkez, 6);
  }

  function dumenAc() {
    if (yokEdildi || dumenAcik || mod === 'oyun') return;
    if (durum !== 'hazir') bitmisDurumaGec();
    dumenAcik = true;
    kameraDurum = 'dumen';
    kameraGecis = null;
    ustundeBolgeAyarla(null);
    ada.gemi.elleKontrol(true);
    yaris.sifirla();
    yaris.goster(true);
    yarisBasladi = false;
    yarisBitti = false;
    yay('dumen', { acik: true });
  }

  function dumenKapat() {
    if (yokEdildi || !dumenAcik || mod === 'oyun') return;
    dumenAcik = false;
    ada.gemi.girdi({ ileri: 0, donus: 0 });
    ada.gemi.elleKontrol(false);
    yaris.goster(false);
    if (!yarisBitti && yarisBasladi) {
      yay('yaris', { durum: 'iptal', kapi: 0, toplam: yarisKapilari.length, sureMs: 0 });
    }
    gecisBaslat({
      sure: 1.2,
      hedefPozFn: (out) => sadeKameraPozVeBakis(mevcutOran, out, geciciHedef),
      hedefBakisFn: (out) => sadeKameraPozVeBakis(mevcutOran, geciciPoz, out),
      hedefDurum: 'sade-kaydirma'
    });
    yay('dumen', { acik: false });
  }

  function dumenGirdisi(g) {
    if (yokEdildi || !g) return;
    if (mod === 'oyun' ? karaDurum !== 'denizde' : !dumenAcik) return;
    ada.gemi.girdi({ ileri: Number(g.ileri) || 0, donus: Number(g.donus) || 0 });
  }

  function modDegistir(yeniMod) {
    if (yokEdildi) return;
    const hedefMod = yeniMod === 'oyun' ? 'oyun' : 'sade';
    if (hedefMod === mod) return;
    mod = hedefMod;
    ayrilisKonumu = null;

    if (durum !== 'hazir') {
      if (mod === 'oyun' && !oyunBaslatildi) {
        oyunBaslatildi = true;
        ada.gemiYenile(true, sahne);
      }
      derlenmeDurumunuSenkronla(true);
      return;
    }

    if (mod === 'oyun') {
      if (dumenAcik) {
        dumenAcik = false;
        yay('dumen', { acik: false });
      }
      ustundeBolgeAyarla(null);
      if (!oyunBaslatildi) {
        oyunBaslatildi = true;
        ada.gemiYenile(true, sahne);
        ada.gemi.elleKontrol(true);
        ada.gemi.guncelle(toplamSure);
      } else {
        ada.gemi.elleKontrol(true);
      }
      yaris.sifirla();
      yaris.goster(true);
      yarisBasladi = false;
      yarisBitti = false;
      siseler.grup.visible = true;
      ada.iskeleler.hedefAyarla(hedefBolgeId);
      ada.iskeleler.sutunGorunur(true);
      karaDurum = 'denizde';
      karaBolgeId = null;
      yakinIskeleId = null;
      sonPusulaMs = 0;
      derlenmeDurumunuSenkronla(true);
      gecisBaslat({
        sure: 1.2,
        hedefPozFn: (out) => gemiTakipHedefHesapla(out, dumenBakis),
        hedefBakisFn: (out) => gemiTakipHedefHesapla(dumenHedefPoz, out),
        hedefDurum: 'oyun-deniz'
      });
    } else {
      if (karaBolgeId) {
        const tur = BOLGE_KARAKTER[karaBolgeId];
        ada.karakterler.konus(tur, false);
        ada.karakterler.bak(tur, null);
      }
      karaDurum = 'denizde';
      karaBolgeId = null;
      if (yakinIskeleId !== null) {
        yakinIskeleId = null;
        yay('iskele-yakin', { id: null });
      }
      ada.gemi.girdi({ ileri: 0, donus: 0 });
      ada.gemi.elleKontrol(false);
      yaris.goster(false);
      if (!yarisBitti && yarisBasladi) {
        yay('yaris', { durum: 'iptal', kapi: 0, toplam: yarisKapilari.length, sureMs: 0 });
      }
      yarisBasladi = false;
      siseler.grup.visible = false;
      ada.iskeleler.sutunGorunur(false);
      derlenmeDurumunuSenkronla(true);
      gecisBaslat({
        sure: 1.2,
        hedefPozFn: (out) => sadeKameraPozVeBakis(mevcutOran, out, geciciHedef),
        hedefBakisFn: (out) => sadeKameraPozVeBakis(mevcutOran, geciciPoz, out),
        hedefDurum: 'sade-kaydirma'
      });
    }
  }

  function karayaCik(id) {
    if (yokEdildi || mod !== 'oyun' || !BOLGE_IDLERI.includes(id) || karaDurum !== 'denizde') return;
    if (durum !== 'hazir') bitmisDurumaGec();
    const { konum, yon } = ada.gemi;
    ada.gemi.konumlandir(konum.x, konum.z, yon, toplamSure);
    karaBolgeId = id;
    karaDurum = 'iniyor';
    if (yakinIskeleId !== null) {
      yakinIskeleId = null;
      yay('iskele-yakin', { id: null });
    }
    const tur = BOLGE_KARAKTER[id];
    karaKamerasiHesapla(id, karaPozGecici, karaHedefGecici, false);
    ada.karakterler.bak(tur, karaPozGecici);
    yay('kara', { id, durum: 'iniyor' });

    gecisBaslat({
      sure: 1.5,
      hedefPozFn: (out) => karaKamerasiHesapla(id, out, karaHedefGecici, false),
      hedefBakisFn: (out) => karaKamerasiHesapla(id, karaPozGecici, out, false),
      hedefDurum: 'oyun-kara',
      bittiginde: () => {
        if (yokEdildi || mod !== 'oyun' || karaBolgeId !== id) return;
        karaDurum = 'indi';
        ada.karakterler.konus(tur, true);
        yay('kara', { id, durum: 'indi' });
      }
    });
  }

  function denizeDon() {
    if (yokEdildi || mod !== 'oyun' || karaDurum === 'denizde' || karaDurum === 'donuyor') return;
    const eskiId = karaBolgeId;
    if (eskiId) {
      const tur = BOLGE_KARAKTER[eskiId];
      ada.karakterler.konus(tur, false);
      ada.karakterler.bak(tur, null);
      iskeledenAyril(eskiId);
    }
    karaDurum = 'donuyor';
    yay('kara', { id: eskiId, durum: 'donuyor' });

    gecisBaslat({
      sure: 1.2,
      hedefPozFn: (out) => gemiTakipHedefHesapla(out, dumenBakis),
      hedefBakisFn: (out) => gemiTakipHedefHesapla(dumenHedefPoz, out),
      hedefDurum: 'oyun-deniz',
      bittiginde: () => {
        if (yokEdildi || mod !== 'oyun') return;
        karaDurum = 'denizde';
        karaBolgeId = null;
        yay('kara', { id: null, durum: 'denizde' });
      }
    });
  }

  function bolgeDerle(id) {
    if (yokEdildi || !BOLGE_IDLERI.includes(id) || derlenenSet.has(id)) return;
    derlenenSet.add(id);
    if (mod === 'oyun' && !hareketAzaltAcikMi()) {
      derlenmeAnim[id] = { gecen: 0, sure: 2.0, fenerMi: id === 'basvuru' };
    } else {
      derlenmeAnlik[id] = 1;
      ada.derlenmeAyarla(derlenmeAnlik);
    }
    yay('derlendi', { id, toplam: derlenenSet.size });
    if (derlenenSet.size >= BOLGE_IDLERI.length) {
      havaiFisek();
      yay('ada-derlendi', {});
    }
  }

  function hedefSec(id) {
    if (yokEdildi || !BOLGE_IDLERI.includes(id)) return;
    hedefBolgeId = id;
    pusulaRotaDurum.hedefId = null;
    pusulaRotaDurum.yon = 0;
    pusulaRotaDurum.aktifIdx = -1;
    ada.iskeleler.hedefAyarla(id);
    sonPusulaMs = 0;
  }

  function yokEt() {
    if (yokEdildi) return;
    yokEdildi = true;
    donguyuDurdur();
    window.removeEventListener('resize', boyutGuncelle);
    window.removeEventListener('visibilitychange', gorunurlukDegisti);
    window.removeEventListener('pointermove', fareHareketi);
    window.removeEventListener('click', tiklamaIsle);
    dinleyiciler.clear();
    if (derleCoz) { const coz = derleCoz; derleCoz = derleSozu = null; coz(); }
    buglar.yokEt();
    bugKureGrup.removeFromParent();
    bugKureGeo.dispose();
    bugKureMat.dispose();
    fisek.yokEt();
    sahne.remove(fisekIsik);
    yaris.yokEt();
    siseler.yokEt();
    gokyuzu.temizle(); ada.temizle(); su.temizle(); parcaciklar.temizle(); yukseklikDokusu.dispose();
    bloomPass?.dispose?.(); outputPass.dispose?.(); renderPass.dispose?.(); composer.dispose?.(); renderer.dispose();
  }

  // Shader isinmasi (2026-12-10): ada/su/gemi/kuslar acilista gizli; ilk gorundukleri karede isik sayisi
  // degistigi icin tum malzemeler ayni anda derleniyor, ~2 sn donma oluyordu. Kurulumda (statik ada
  // gorunurken) gizlileri acip kirpmasiz 64x64 hedefe bir kez ciz, sonra geri al. compileAsync yetmedi:
  // golge shader'lari, geometri ve doku yuklemeleri kaliyordu (olcum: 2094 ms -> 143 ms).
  // Isiklarin kendi gorunurlugune dokunma (dusuk kalitede bilerek kapali olanlar var).
  (function shaderIsit() {
    const gizliler = [], kesilenler = [];
    sahne.traverse((o) => {
      if (!o.visible && !o.isLight) { gizliler.push(o); o.visible = true; }
      if (o.frustumCulled) { kesilenler.push(o); o.frustumCulled = false; }
    });
    // Gercek bir cizim: programlar + golge haritasi shader'lari + geometri ve doku yuklemeleri simdi olur
    const isinmaHedefi = new THREE.WebGLRenderTarget(64, 64);
    const oncekiHedef = renderer.getRenderTarget();
    try {
      renderer.setRenderTarget(isinmaHedefi);
      renderer.render(sahne, kamera);
    } catch (_) { /* isinma basarisizsa ilk gorunuste derlenir */ }
    renderer.setRenderTarget(oncekiHedef);
    isinmaHedefi.dispose();
    for (const o of gizliler) o.visible = false;
    for (const o of kesilenler) o.frustumCulled = true;
  })();

  return {
    bolgeler: BOLGELER.map((b) => ({ ...b })),
    derle, atla, ilerle, temaUygula, duraklat, devamEt, yokEt,
    olayDinle, dumenAc, dumenKapat, dumenGirdisi, havaiFisek,
    modDegistir, karayaCik, denizeDon, bolgeDerle, hedefSec
  };
}
