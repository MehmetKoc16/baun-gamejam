const ARALIK = 0.25;
const YUVA = 8;
const DEVIR = YUVA * ARALIK;
const IZ = 10;

const vertexShader = /* glsl */`
uniform float uZaman, uEkran;
uniform vec3 uRenk[4];
attribute vec3 aHiz, aStil;
attribute vec4 aOlay;
varying vec3 vRenk;
varying float vAlfa, vIsilti;

void main() {
  gl_Position = vec4(2.0, 2.0, 2.0, 1.0);
  gl_PointSize = 1.0;
  vAlfa = 0.0;
  float gecen = uZaman - aOlay.x;
  float devir = floor(gecen / 2.0);
  if (gecen < 0.0 || devir >= aOlay.z) return;

  bool iz = aStil.y >= 0.0;
  float yas = gecen - 2.0 * devir - max(0.0, aStil.y);
  float sure = aOlay.y;
  if (yas < 0.0 || yas >= sure) return;
  float oran = yas / sure;
  vec3 dunya = position;
  float boyut = aStil.x;
  if (iz) {
    dunya.y += aHiz.y * yas * (1.0 - 0.5 * oran);
    vAlfa = (1.0 - aStil.y * 4.1) * smoothstep(0.0, 0.06, oran)
      * (1.0 - smoothstep(0.80, 1.0, oran));
    vIsilti = 0.23;
  } else {
    float acilma = 0.54 * (1.0 - exp(-yas / 0.54));
    dunya += aHiz * acilma;
    dunya.y -= 0.54 * yas * yas;
    float titreme = max(0.0, sin(yas * (39.0 + 17.0 * aStil.z) + 23.0 * aStil.z));
    vIsilti = pow(titreme, 14.0) * smoothstep(0.33, 0.64, oran)
      * (1.0 - smoothstep(0.82, 1.0, oran));
    vAlfa = (1.0 - smoothstep(0.12, 1.0, oran)) * (0.72 + 0.28 * titreme);
    boyut *= 1.0 - 0.36 * oran + 0.27 * vIsilti;
  }

  vRenk = uRenk[int(aOlay.w)];
  vec4 gorunum = viewMatrix * vec4(dunya, 1.0);
  gl_Position = projectionMatrix * gorunum;
  gl_PointSize = clamp(boyut * uEkran * projectionMatrix[1][1]
    / max(0.2, -gorunum.z), 1.0, 44.0);
}`;

const fragmentShader = /* glsl */`
varying vec3 vRenk;
varying float vAlfa, vIsilti;

void main() {
  float r = length(gl_PointCoord * 2.0 - 1.0);
  if (r >= 1.0 || vAlfa <= 0.0) discard;
  float hale = (1.0 - smoothstep(0.14, 1.0, r)) * 0.43;
  float cekirdek = 1.0 - smoothstep(0.04, 0.48, r);
  vec3 renk = mix(vRenk, vec3(1.0), cekirdek * (0.30 + 0.44 * vIsilti));
  gl_FragColor = vec4(renk * (0.95 + cekirdek * (3.55 + 3.0 * vIsilti)),
    vAlfa * (hale + 0.57 * cekirdek));
  #include <colorspace_fragment>
}`;

export function havaiFisekOlustur(THREE, secenekler = {}) {
  const dusuk = secenekler.kalite === 'dusuk';
  const [az, cok] = dusuk ? [40, 70] : [80, 140];
  const blok = cok + IZ;
  const kapasite = blok * YUVA;
  const grup = new THREE.Group();
  grup.name = 'Havai fişek';
  const odakKonumu = new THREE.Vector3(0, 2.8, 0);
  const isik = { konum: new THREE.Vector3(), renk: '#ffffff', guc: 0, menzil: 9 };
  const renkler = ['#ff6a3d', '#ffd166', '#ffffff', '#68e9ff'];
  const palet = renkler.map(renk => new THREE.Color(renk));
  const yuvalar = Array.from({ length: YUVA }, () => ({
    tepe: new THREE.Vector3(), dogus: 0, bitis: 0, tekrar: 0, renk: 2
  }));
  const geometri = new THREE.BufferGeometry();
  const tampon = (ad, boyut) => {
    const alan = new THREE.BufferAttribute(new Float32Array(kapasite * boyut), boyut);
    alan.setUsage(THREE.DynamicDrawUsage);
    geometri.setAttribute(ad, alan);
    return alan;
  };
  const konum = tampon('position', 3);
  const hiz = tampon('aHiz', 3);
  const stil = tampon('aStil', 3);
  const olay = tampon('aOlay', 4);
  const uniforms = {
    uZaman: { value: 0 }, uRenk: { value: palet }, uEkran: { value: 350 }
  };
  const malzeme = new THREE.ShaderMaterial({
    uniforms, vertexShader, fragmentShader, blending: THREE.AdditiveBlending,
    transparent: true, depthWrite: false, toneMapped: false
  });
  const noktalar = new THREE.Points(geometri, malzeme);
  noktalar.frustumCulled = false;
  noktalar.visible = false;
  const goruntu = new THREE.Vector4();
  noktalar.onBeforeRender = renderer => {
    uniforms.uEkran.value = renderer.getCurrentViewport(goruntu).w * 0.5;
  };
  grup.add(noktalar);

  let baslangic, zaman = 0, siradaki = 0, seri = 0, isikRengi = 2;
  let silindi = false;
  const rastgele = Math.random;

  function temaUygula(tema = {}) {
    renkler[0] = tema.vurgu1 ?? '#ff6a3d';
    renkler[1] = tema.vurgu2 ?? '#ffd166';
    palet[0].set(renkler[0]);
    palet[1].set(renkler[1]);
    isik.renk = renkler[isikRengi];
  }

  function patlat(merkez, adet = 6) {
    if (silindi || !Number.isFinite(adet) || adet < 1) return;
    adet = Math.floor(adet);
    odakKonumu.copy(merkez);
    odakKonumu.y += 2.8;
    let yazilan = 0;
    for (let i = 0; i < Math.min(adet, YUVA); i++) {
      let aday = -1;
      for (let j = 0; j < YUVA; j++) {
        const s = (siradaki + j) % YUVA;
        if (yazilan & (1 << s)) continue;
        if (aday === -1) aday = s;
        if (yuvalar[s].bitis <= zaman) {
          aday = s;
          break;
        }
      }
      yazilan |= 1 << aday;
      siradaki = (aday + 1) % YUVA;
      const yuva = yuvalar[aday];
      const ilk = aday * blok;
      const bicim = seri % 3;
      const renk = seri++ % 4;
      const yukseklik = 2 + rastgele() * 2;
      const ucus = 0.61 + rastgele() * 0.13;
      const kalkis = zaman + i * ARALIK;
      const tekrar = 1 + Math.floor((adet - 1 - i) / YUVA);
      const sayi = az + Math.floor(rastgele() * (cok - az + 1));
      const egim = 0.40 + rastgele() * 0.85;
      const yon = rastgele() * Math.PI * 2;
      const yonX = Math.cos(yon), yonZ = Math.sin(yon);
      const egimY = Math.sin(egim), egimZ = Math.cos(egim);
      const x = merkez.x + (rastgele() - 0.5) * 0.56;
      const z = merkez.z + (rastgele() - 0.5) * 0.56;
      yuva.tepe.set(x, merkez.y + yukseklik, z);
      yuva.dogus = Math.fround(kalkis + ucus);
      yuva.bitis = yuva.dogus + (tekrar - 1) * DEVIR + 1.25;
      yuva.tekrar = tekrar;
      yuva.renk = renk;

      for (let j = 0; j < IZ; j++) {
        const p = ilk + j;
        konum.setXYZ(p, x, merkez.y, z);
        hiz.setXYZ(p, 0, 2 * yukseklik / ucus, 0);
        stil.setXYZ(p, 0.14 - 0.009 * j, 0.021 * j, 0);
        olay.setXYZW(p, kalkis, ucus, tekrar, j === 0 ? 2 : renk);
      }

      for (let j = 0; j < cok; j++) {
        const p = ilk + IZ + j;
        if (j >= sayi) {
          olay.setXYZW(p, 0, 0, 0, 0);
          continue;
        }
        let aci = rastgele() * Math.PI * 2;
        let dikey = rastgele() * 2 - 1;
        let surat = 2.3 + 1.7 * rastgele();
        let sure = 0.76 + rastgele() * 0.44;
        if (bicim === 2) {
          aci = yon + (j % 9) * Math.PI * 2 / 9 + dikey * 0.12;
          dikey = 0.15 + rastgele() * 0.64;
          surat += 0.48;
          sure += 0.05;
        }
        const yatay = Math.sqrt(1 - dikey * dikey) * surat;
        konum.setXYZ(p, x, yuva.tepe.y, z);
        if (bicim === 1) {
          aci = (j + rastgele() * 0.8) * Math.PI * 2 / sayi;
          surat = 3.35 + rastgele() * 0.43;
          const u = Math.cos(aci) * surat;
          const v = Math.sin(aci) * surat;
          hiz.setXYZ(p, u * yonX - v * egimZ * yonZ, v * egimY + dikey * 0.16,
            u * yonZ + v * egimZ * yonX);
        } else {
          hiz.setXYZ(p, Math.cos(aci) * yatay, dikey * surat, Math.sin(aci) * yatay);
        }
        stil.setXYZ(p, 0.07 + rastgele() * 0.085, -1, rastgele());
        const ton = rastgele();
        olay.setXYZW(p, yuva.dogus, sure, tekrar, ton < 0.12 ? 2 : ton < 0.20 ? 3 : renk);
      }
    }
    for (const alan of [konum, hiz, stil, olay]) alan.needsUpdate = true;
    noktalar.visible = true;
  }

  function guncelle(zamanSn) {
    if (silindi || !Number.isFinite(zamanSn)) return;
    baslangic ??= zamanSn;
    zaman = uniforms.uZaman.value = Math.fround(zamanSn - baslangic);
    isik.guc = 0;
    for (const yuva of yuvalar) {
      const gecen = zaman - yuva.dogus;
      const tur = Math.floor(gecen / DEVIR);
      if (tur < 0 || tur >= yuva.tekrar) continue;
      const yas = gecen - tur * DEVIR;
      if (yas >= 0.31) continue;
      const guc = 8 * (1 - yas / 0.31) ** 3;
      if (guc <= isik.guc) continue;
      isik.guc = guc;
      isik.konum.copy(yuva.tepe);
      isikRengi = yuva.renk;
      isik.renk = renkler[isikRengi];
    }
  }

  function yokEt() {
    if (silindi) return;
    silindi = true;
    isik.guc = 0;
    grup.removeFromParent();
    grup.remove(noktalar);
    geometri.dispose();
    malzeme.dispose();
  }

  temaUygula(secenekler.tema);
  return { grup, isiklar: [isik], odakKonumu, guncelle, temaUygula, yokEt, patlat };
}
