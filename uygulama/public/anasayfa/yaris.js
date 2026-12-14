const YARI_ACIKLIK = 1.5;
const GOVDE_PROFILI = [
  [0, -.48], [.18, -.47], [.35, -.32], [.42, -.12], [.43, .01],
  [.40, .19], [.295, .34], [.235, .36], [.222, .415], [.137, .43],
  [.112, .62], [.126, .649], [.142, .67], [0, .708]
];
const OPTIK_PROFILI = [[.129, .474], [.137, .497], [.124, .602], [.119, .635]];
const ALT = GOVDE_PROFILI[0][1];
const UST = GOVDE_PROFILI.at(-1)[1];

function profilGeometrisi(THREE, profil, dilim) {
  const noktalar = profil.map(([r, y]) => new THREE.Vector2(r, y));
  const geometri = new THREE.LatheGeometry(noktalar, dilim);
  const { uv, position } = geometri.attributes;
  for (let i = 0; i < uv.count; i++) {
    uv.setY(i, (position.getY(i) - ALT) / (UST - ALT));
  }
  return geometri;
}

function boyaDokulari(THREE, yuksek) {
  const boyut = yuksek ? 512 : 256;
  function katman() {
    const tuval = document.createElement('canvas');
    tuval.width = tuval.height = boyut;
    const ctx = tuval.getContext('2d');
    const resim = ctx.createImageData(boyut, boyut);
    function dokuOlustur(renk) {
      ctx.putImageData(resim, 0, 0);
      const doku = new THREE.CanvasTexture(tuval);
      doku.wrapS = doku.wrapT = THREE.RepeatWrapping;
      if (renk) doku.colorSpace = THREE.SRGBColorSpace;
      return doku;
    }
    return { veri: resim.data, dokuOlustur };
  }

  const boya = katman();
  const kabarti = yuksek ? new Float32Array(boyut * boyut) : null;
  let tohum = 137;
  for (let satir = 0; satir < boyut; satir++) {
    const y = UST - (satir + .5) / boyut * (UST - ALT);
    const metal = y > .35 || y < -.30;
    const kirli = Math.max(0, 1 - Math.abs(y + .06) * 8);
    const derz = Math.max(0, 1 - Math.abs(y - .011) * 230)
      + Math.max(0, 1 - Math.abs(y - .396) * 320);
    const kirmizi = y > .23 || (y > -.08 && y < .075) || y < -.235;
    const ana = metal ? [78, 92, 108] : kirmizi ? [178, 38, 41] : [208, 211, 199];
    for (let sutun = 0; sutun < boyut; sutun++) {
      const u = (sutun + .5) / boyut;
      const aci = u * Math.PI * 2;
      tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0;
      const tane = tohum / 4294967296;
      const leke = Math.sin(aci * 11 + Math.sin(y * 34)) * Math.cos(aci * 7 - y * 42);
      const iz = Math.max(0, Math.sin(aci * 34 + Math.sin(aci * 15) * 1.8)) ** 20
        * Math.max(0, Math.cos(y * 35 + aci * 3));
      const vidaU = ((u * 8) % 1) - .5;
      const vida = Math.max(0, 1 - Math.hypot(vidaU * 12, (y - .382) * 175));
      const asinma = tane > .975 ? 1 : iz * .65;
      const ton = (tane - .5) * 17 + leke * 8 - derz * 40 - kirli * (15 + leke * 8);
      const piksel = satir * boyut + sutun;
      for (let c = 0; c < 3; c++) {
        const yuzey = metal ? ana[c] : ana[c] * (1 - asinma * .4) + 48 * asinma * .4;
        boya.veri[piksel * 4 + c] = yuzey + ton + vida * 65;
      }
      boya.veri[piksel * 4 + 3] = 255;
      if (kabarti) kabarti[piksel] = tane * .034 + leke * .08 - asinma * .045
        - derz * .24 + vida * .5;
    }
  }

  const map = boya.dokuOlustur(true);
  if (!kabarti) return { map };
  const normal = katman();
  const yukseklik = (x, y) => kabarti[(y + boyut) % boyut * boyut + (x + boyut) % boyut];
  for (let y = 0; y < boyut; y++) {
    for (let x = 0; x < boyut; x++) {
      const nx = yukseklik(x - 1, y) - yukseklik(x + 1, y);
      const ny = yukseklik(x, y + 1) - yukseklik(x, y - 1);
      const olcek = 127.5 / Math.hypot(nx, ny, 1);
      const i = (y * boyut + x) * 4;
      normal.veri[i] = 127.5 + nx * olcek;
      normal.veri[i + 1] = 127.5 + ny * olcek;
      normal.veri[i + 2] = 127.5 + olcek;
      normal.veri[i + 3] = 255;
    }
  }
  return { map, normalMap: normal.dokuOlustur(false) };
}

export function yarisOlustur(THREE, secenekler = {}) {
  const { kalite, golge, tema, kapilar = [], suYuksekligi = () => 0 } = secenekler;
  const yuksek = kalite !== 'dusuk';
  const grup = new THREE.Group();
  grup.name = 'Şamandıra yarışı';
  grup.visible = false;

  const rota = kapilar.map(({ konum, yon }) => ({
    konum: konum.clone(), nx: Math.sin(yon), nz: Math.cos(yon)
  }));
  const toplam = rota.length;
  const odakKonumu = new THREE.Vector3();
  const samandiralar = [];
  rota.forEach(({ konum, nx, nz }, kapi) => {
    odakKonumu.add(konum);
    for (const taraf of [-1, 1]) {
      samandiralar.push({
        x: konum.x + taraf * YARI_ACIKLIK * nz,
        z: konum.z - taraf * YARI_ACIKLIK * nx,
        kapi, faz: samandiralar.length * 1.71
      });
    }
  });
  if (toplam) odakKonumu.multiplyScalar(1 / toplam);

  const renk = new THREE.Color();
  const vurgu = new THREE.Color(tema?.vurgu2 ?? '#ffd166');
  const yesil = new THREE.Color('#65947e');
  const soluk = new THREE.Color('#91a5ba');
  const poz = new THREE.Object3D();
  const onceki = new THREE.Vector3();
  let oncekiVar = false;
  let sira = 0;
  let baslangicMs = 0;
  let sonKare = 0;
  let govde, fener, dokular;

  if (toplam) {
    dokular = boyaDokulari(THREE, yuksek);
    const govdeMalzemesi = new THREE.MeshStandardMaterial({
      ...dokular, roughness: .87, metalness: .16
    });
    const fenerMalzemesi = new THREE.MeshStandardMaterial({
      color: 0x192229, roughness: .36, metalness: .18, emissive: 0xffffff
    });
    // Aynı çizimde her merceğin doğrusal emissive rengini ve gücünü ayrı taşı.
    fenerMalzemesi.onBeforeCompile = (shader) => {
      shader.vertexShader = shader.vertexShader
        .replace('#include <common>', '#include <common>\nvarying vec3 yarisFeneri;')
        .replace('#include <begin_vertex>', '#include <begin_vertex>\nyarisFeneri = instanceColor;');
      shader.fragmentShader = shader.fragmentShader
        .replace('#include <common>', '#include <common>\nvarying vec3 yarisFeneri;')
        .replace('#include <emissivemap_fragment>', 'totalEmissiveRadiance *= yarisFeneri;');
    };
    const govdeDilim = yuksek ? 10 : 7;
    const fenerDilim = yuksek ? 8 : 6;
    const ucgen = 4 * toplam * ((GOVDE_PROFILI.length - 1) * govdeDilim
      + (OPTIK_PROFILI.length - 1) * fenerDilim);
    const dilim = (sayi) => Math.max(3, Math.floor(sayi * Math.min(1, 4000 / ucgen)));
    govde = new THREE.InstancedMesh(
      profilGeometrisi(THREE, GOVDE_PROFILI, dilim(govdeDilim)), govdeMalzemesi, toplam * 2
    );
    fener = new THREE.InstancedMesh(
      profilGeometrisi(THREE, OPTIK_PROFILI, dilim(fenerDilim)), fenerMalzemesi, toplam * 2
    );
    govde.castShadow = govde.receiveShadow = Boolean(golge);
    for (const parca of [govde, fener]) {
      parca.instanceMatrix.setUsage(THREE.DynamicDrawUsage);
      parca.frustumCulled = false;
      grup.add(parca);
    }
    fener.setColorAt(0, renk);
    fener.instanceColor.setUsage(THREE.DynamicDrawUsage);
  }

  function fenerleriBoya(t) {
    samandiralar.forEach(({ kapi }, i) => {
      const nabiz = .5 + .5 * Math.cos(t * Math.PI * 2 / 1.65 + kapi * .9);
      if (kapi === sira) renk.copy(vurgu).multiplyScalar(1.1 + 5.9 * nabiz ** 4);
      else if (kapi < sira) renk.copy(yesil).multiplyScalar(.19 + .09 * nabiz);
      else renk.copy(soluk).multiplyScalar(.09 + .17 * nabiz ** 3);
      fener.setColorAt(i, renk);
    });
    if (fener) fener.instanceColor.needsUpdate = true;
  }

  function guncelle(zamanSn) {
    if (!govde) return;
    sonKare = zamanSn;
    samandiralar.forEach(({ x, z, faz }, i) => {
      poz.position.set(x, suYuksekligi(x, z, zamanSn), z);
      poz.rotation.set(.075 * Math.sin(zamanSn * 1.6 + faz), faz,
        .105 * Math.sin(zamanSn * 1.25 + faz));
      poz.updateMatrix();
      govde.setMatrixAt(i, poz.matrix);
      fener.setMatrixAt(i, poz.matrix);
    });
    govde.instanceMatrix.needsUpdate = fener.instanceMatrix.needsUpdate = true;
    fenerleriBoya(zamanSn);
  }

  function goster(gorunur) {
    if (grup.visible !== Boolean(gorunur)) oncekiVar = false;
    grup.visible = Boolean(gorunur);
  }

  function sifirla() {
    sira = baslangicMs = 0;
    oncekiVar = false;
    fenerleriBoya(sonKare);
  }

  function kontrol(gemiKonum, zamanMs) {
    if (sira >= toplam) return null;
    const { konum, nx, nz } = rota[sira];
    const dx = gemiKonum.x - konum.x;
    const dz = gemiKonum.z - konum.z;
    const ox = onceki.x - konum.x;
    const oz = onceki.z - konum.z;
    const simdi = dx * nx + dz * nz;
    const once = ox * nx + oz * nz;
    const kesebilir = oncekiVar && once < 0 && simdi >= 0;
    onceki.copy(gemiKonum);
    oncekiVar = true;
    if (!kesebilir) return null;
    const pay = -once / (simdi - once);
    const enine = (ox + (dx - ox) * pay) * nz - (oz + (dz - oz) * pay) * nx;
    if (Math.abs(enine) > YARI_ACIKLIK + 1e-9) return null;

    if (sira === 0) baslangicMs = zamanMs;
    sira++;
    fenerleriBoya(sonKare);
    const durum = sira === toplam ? 'bitti' : sira === 1 ? 'basladi' : 'kapi';
    return { durum, kapi: sira, toplam, sureMs: zamanMs - baslangicMs };
  }

  function aktifKapiKonumu() {
    return rota[sira]?.konum.clone() ?? null;
  }

  function temaUygula(yeniTema) {
    if (yeniTema?.vurgu2) vurgu.set(yeniTema.vurgu2);
    fenerleriBoya(sonKare);
  }

  function yokEt() {
    grup.removeFromParent();
    for (const parca of [govde, fener].filter(Boolean)) {
      parca.dispose();
      parca.geometry.dispose();
      parca.material.dispose();
      parca.removeFromParent();
    }
    if (dokular) Object.values(dokular).forEach((doku) => doku.dispose());
    govde = fener = dokular = undefined;
    samandiralar.length = 0;
  }

  guncelle(0);
  return { grup, isiklar: [], odakKonumu, guncelle, temaUygula, yokEt,
    goster, sifirla, kontrol, aktifKapiKonumu };
}
