export function buglarOlustur(THREE, secenekler = {}) {
  const { golge, tema, noktalar = [], bulunanlar = [] } = secenekler;
  const yuksek = secenekler.kalite !== 'dusuk';
  const grup = new THREE.Group();
  const gizli = new Set(bulunanlar);
  const durumlar = new Map();
  const aktif = [];
  const odakKonumu = new THREE.Vector3();
  for (const { id, konum } of noktalar) {
    if (durumlar.has(id)) continue;
    const durum = { id, konum: konum.clone(), indeks: aktif.length };
    durumlar.set(id, durum);
    odakKonumu.add(konum);
    if (!gizli.has(id)) aktif.push(durum);
  }
  const toplam = durumlar.size;
  if (toplam) odakKonumu.divideScalar(toplam);
  let kalan = aktif.length, zaman = 0, kapali = false;

  const govdeGeometri = { p: [], n: [], c: [], i: [] };
  function elipsoid(x, y, z, a, b, c, en, boy, renk, kenar) {
    const kure = new THREE.SphereGeometry(1, en, boy);
    const { position: p } = kure.attributes;
    const taban = govdeGeometri.p.length / 3;
    const ton = renk.clone();
    for (let k = 0; k < p.count; k++) {
      ton.copy(renk).lerp(kenar, .62 * (1 - Math.max(0, p.getY(k))));
      govdeGeometri.c.push(ton.r, ton.g, ton.b);
    }
    kure.scale(a, b, c).translate(x, y, z);
    govdeGeometri.p.push(...p.array);
    govdeGeometri.n.push(...kure.attributes.normal.array);
    for (const i of kure.index.array) govdeGeometri.i.push(taban + i);
    kure.dispose();
  }
  const renk = kod => new THREE.Color(kod);
  elipsoid(0, .015, -.035, .083, .065, .108, yuksek ? 10 : 8, yuksek ? 6 : 4,
    renk('#6f9fa8'), renk('#2a4c5e'));
  elipsoid(0, .012, .075, .052, .046, .058, yuksek ? 8 : 6, yuksek ? 5 : 4,
    renk('#608b97'), renk('#2c4459'));
  for (const yon of [-1, 1]) {
    elipsoid(yon * .035, .029, .111, .014, .016, .014, 5, 3,
      renk('#d8fff0'), renk('#44757c'));
  }

  const uzuv = { p: [], i: [] };
  function eklemli(noktalar, yaricaplar) {
    const kesit = yuksek ? 4 : 3;
    const taban = uzuv.p.length / 3;
    const yol = noktalar.map(p => new THREE.Vector3(...p));
    const teget = new THREE.Vector3(), yan = new THREE.Vector3();
    const dik = new THREE.Vector3(), yukari = new THREE.Vector3(0, 1, 0);
    yol.forEach((p, j) => {
      teget.subVectors(yol[Math.min(j + 1, 2)], yol[Math.max(j - 1, 0)]).normalize();
      yan.crossVectors(yukari, teget).normalize();
      dik.crossVectors(teget, yan);
      for (let k = 0; k < kesit; k++) {
        const aci = k * 2 * Math.PI / kesit;
        const u = Math.cos(aci) * yaricaplar[j], v = Math.sin(aci) * yaricaplar[j];
        uzuv.p.push(p.x + u * yan.x + v * dik.x, p.y + u * yan.y + v * dik.y,
          p.z + u * yan.z + v * dik.z);
        if (j === 2) continue;
        const a = taban + j * kesit + k;
        const b = taban + j * kesit + (k + 1) % kesit;
        uzuv.i.push(a, b, a + kesit, b, b + kesit, a + kesit);
      }
    });
  }
  for (const yon of [-1, 1]) {
    for (let j = -1; j <= 1; j++) {
      const z = j * .049;
      eklemli([[yon * .044, -.004, z], [yon * .101, -.014, z + j * .028],
        [yon * (.143 - .013 * j * j), -.054, z + j * .051]], [.009, .006, .002]);
    }
    eklemli([[yon * .021, .035, .109], [yon * .039, .054, .145],
      [yon * .061, .056, .182]], [.006, .0035, .0017]);
  }

  const desen = { p: [], i: [] };
  for (const yon of [-1, 1]) {
    for (let j = 0; j < 3; j++) {
      const taban = desen.p.length / 3;
      for (let k = 0; k <= 3; k++) {
        const u = k / 3;
        const z = -.010 - j * .029 - .022 * u + .007 * Math.sin(u * Math.PI);
        const x = yon * (.017 + (.053 - j * .004) * u);
        const yari = .0016 + .0034 * Math.sin(u * Math.PI);
        for (const yanal of [-yari, yari]) {
          const px = x + yanal;
          const egim = 1 - (px / .083) ** 2 - ((z + .035) / .108) ** 2;
          desen.p.push(px, .017 + .065 * Math.sqrt(egim), z);
        }
        if (k === 3) continue;
        const a = taban + k * 2;
        desen.i.push(a, a + 1, a + 2, a + 1, a + 3, a + 2);
      }
    }
  }

  function geometri({ p, i, n, c }) {
    const g = new THREE.BufferGeometry();
    const ekle = (ad, veri) => g.setAttribute(ad, new THREE.Float32BufferAttribute(veri, 3));
    ekle('position', p).setIndex(i);
    if (n) ekle('normal', n);
    else g.computeVertexNormals();
    if (c) ekle('color', c);
    return g;
  }
  function ornekler(veri, malzeme, golgeli) {
    const mesh = new THREE.InstancedMesh(geometri(veri), malzeme, aktif.length);
    mesh.instanceMatrix.setUsage(THREE.DynamicDrawUsage);
    mesh.castShadow = mesh.receiveShadow = !!(golge && golgeli);
    mesh.frustumCulled = false;
    grup.add(mesh);
    return mesh;
  }
  const kabuk = new THREE.MeshStandardMaterial({ vertexColors: true, roughness: .88 });
  const bacagin = new THREE.MeshStandardMaterial({ roughness: .9 });
  const parilti = new THREE.MeshStandardMaterial({
    color: '#46f0bc', emissive: '#58ffca', emissiveIntensity: 3.4,
  });
  const saat = { value: 0 };
  bacagin.onBeforeCompile = shader => {
    shader.uniforms.bugZamani = saat;
    shader.vertexShader = 'uniform float bugZamani;\n' + shader.vertexShader.replace(
      '#include <begin_vertex>', `#include <begin_vertex>
      float uc = smoothstep(0.04, 0.15, max(abs(position.x), position.z));
      transformed.y += .008 * uc * sin(bugZamani * 9. + position.z * 80. + position.x * 32.);`
    );
  };
  parilti.onBeforeCompile = shader => {
    shader.fragmentShader = shader.fragmentShader.replace('#include <emissivemap_fragment>',
      '#include <emissivemap_fragment>\n totalEmissiveRadiance *= vColor.r;');
  };
  const govde = ornekler(govdeGeometri, kabuk, true);
  const bacak = ornekler(uzuv, bacagin, true);
  const iz = ornekler(desen, parilti, false);

  const adet = 24;
  const konumlar = new Float32Array(aktif.length * adet * 3);
  const renkler = new Float32Array(aktif.length * adet * 4).fill(1);
  for (let k = 3; k < renkler.length; k += 4) renkler[k] = 0;
  const konum = new THREE.BufferAttribute(konumlar, 3).setUsage(THREE.DynamicDrawUsage);
  const tozRenk = new THREE.BufferAttribute(renkler, 4);
  const tozGeometri = new THREE.BufferGeometry().setAttribute('position', konum).setAttribute('color', tozRenk);
  const tozMalzeme = new THREE.PointsMaterial({
    color: renk('#73ffd0').multiplyScalar(2.6), size: .11, vertexColors: true,
    transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, alphaTest: .003,
  });
  tozMalzeme.onBeforeCompile = shader => {
    shader.fragmentShader = shader.fragmentShader.replace('#include <alphatest_fragment>', `
      diffuseColor.a *= 1. - smoothstep(.1, .5, length(gl_PointCoord - .5));
      #include <alphatest_fragment>`);
  };
  const toz = new THREE.Points(tozGeometri, tozMalzeme);
  toz.frustumCulled = toz.visible = false;
  grup.add(toz);

  const BUG_OLCEK = 3.0;
  const taslak = new THREE.Object3D();
  const nabizRengi = new THREE.Color();
  const katmanlar = [govde, bacak, iz];
  let avSayisi = 0;
  function guncelle(zamanSn) {
    if (kapali || !grup.visible) return;
    zaman = saat.value = zamanSn;
    for (const durum of aktif) {
      const { indeks } = durum;
      const av = durum.av;
      if (av && !av.bitir) continue;
      const u = av ? THREE.MathUtils.clamp((zaman - av.baslangic) / .6, 0, 1) : 0;
      const t = av?.baslangic ?? zaman, faz = indeks * 2.39996;
      taslak.position.copy(durum.konum);
      taslak.position.y += (.092 + .017 * Math.sin(t * 2.25 + faz)) * BUG_OLCEK;
      taslak.rotation.y = faz + .22 * Math.sin(t * 1.4 + faz);
      taslak.scale.setScalar(BUG_OLCEK * (1 - u * u * (3 - 2 * u)));
      taslak.updateMatrix();
      for (const mesh of katmanlar) mesh.setMatrixAt(indeks, taslak.matrix);
      const evre = (zaman + indeks * 2.13) % (8 + indeks % 4);
      nabizRengi.setScalar(1 + .65 * Math.sin(Math.PI * Math.min(1, evre / 1.6)) ** 2);
      iz.setColorAt(indeks, nabizRengi);
      if (!av) continue;
      for (let j = 0; j < adet; j++) {
        const k = indeks * adet + j;
        const aci = 2.39996 * j + indeks;
        const uzaklik = (.044 + .31 * u) * (.6 + (j % 5) * .1) * BUG_OLCEK;
        konumlar[k * 3] = taslak.position.x + Math.cos(aci) * uzaklik;
        konumlar[k * 3 + 1] = taslak.position.y + ((j % 7) - 3) * (.008 + .034 * u) * BUG_OLCEK;
        konumlar[k * 3 + 2] = taslak.position.z + Math.sin(aci) * uzaklik;
        renkler[k * 4 + 3] = Math.min(1, u * 9) * (1 - u) ** 1.45;
      }
      konum.needsUpdate = tozRenk.needsUpdate = true;
      if (u === 1) {
        avSayisi--;
        av.bitir();
        av.bitir = null;
      }
    }
    for (const mesh of katmanlar) mesh.instanceMatrix.needsUpdate = true;
    iz.instanceColor.needsUpdate = true;
    toz.visible = avSayisi > 0;
    grup.visible = kalan > 0 || toz.visible;
  }

  function idBul(intersect) {
    const durum = aktif[intersect?.instanceId];
    if (!kapali && intersect?.object === govde && !durum?.av) return durum?.id;
  }
  function yakala(id) {
    const durum = durumlar.get(id);
    if (kapali || !durum || gizli.has(id)) return Promise.resolve();
    if (durum.av) return durum.av.soz;
    kalan--;
    const av = { baslangic: zaman };
    av.soz = new Promise(resolve => { av.bitir = resolve; });
    durum.av = av;
    avSayisi++;
    return av.soz;
  }
  function temaUygula({ vurgu1 = '#ff6a3d', vurgu2 = '#ffd166' } = {}) {
    kabuk.color.set(0xffffff).lerp(renk(vurgu2), .14);
    bacagin.color.set('#6d858c').lerp(renk(vurgu1), .12);
  }
  function yokEt() {
    if (kapali) return;
    kapali = true;
    for (const { av } of aktif) av?.bitir?.();
    for (const mesh of grup.children) {
      mesh.geometry.dispose();
      mesh.material.dispose();
      mesh.dispose?.();
    }
    grup.removeFromParent();
    grup.clear();
  }
  temaUygula(tema);
  grup.visible = kalan > 0;
  guncelle(0);
  govde.computeBoundingSphere();
  govde.boundingSphere.radius += .1 * BUG_OLCEK;
  return { grup, odakKonumu, guncelle, temaUygula, yokEt, isiklar: [],
    tiklanabilirler: kalan ? [govde] : [], idBul, yakala, kalanSayisi: () => kalan, toplam };
}
