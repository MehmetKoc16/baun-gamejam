export function siselerOlustur(THREE, secenekler = {}) {
  const { noktalar = [], toplananlar = [], suYuksekligi = () => 0,
    kalite, golge = false, tema } = secenekler;
  const grup = new THREE.Group();
  const toplam = noktalar.length;
  const toplanmis = new Set(toplananlar);
  const kayitlar = new Map(noktalar.filter(({ id }) => !toplanmis.has(id))
    .map(({ id, konum }) => [id, { id, dayanak: konum.clone(), konum: konum.clone() }]));
  const adet = kayitlar.size;
  const dusuk = kalite === 'dusuk';
  const dilim = dusuk ? 8 : 11;
  const parca = dusuk ? 6 : 10;
  let zaman = 0, kareZamani, bulundu = false, kalan = adet, kapali = false;
  let sira = 0;
  for (const kayit of kayitlar.values()) kayit.faz = ++sira * 2.399963;

  const tornala = (profil, bolum = dilim) => new THREE.LatheGeometry(
    profil.map(([r, y]) => new THREE.Vector2(r, y)), bolum);
  const cam = tornala([
    [0, -.342], [.1, -.342], [.127, -.326], [.132, -.3],
    [.125, -.276], [.125, .095], [.118, .137], [.099, .171],
    [.061, .218], [.048, .253], [.048, .308], [.06, .315],
    [.06, .337], [.052, .344], [.039, .344], [.038, .311],
  ]);
  const mantar = tornala([
    [0, .303], [.036, .303], [.041, .338], [.049, .348],
    [.048, .378], [.041, .389], [0, .389],
  ], dusuk ? 6 : 8);
  const lif = [];
  const renk = new THREE.Color();
  const mv = mantar.attributes.position;
  for (let i = 0; i < mv.count; i++) {
    const iz = Math.sin(186 * mv.getX(i) + 153 * mv.getY(i) + 91 * mv.getZ(i));
    renk.set('#b18357').multiplyScalar(.83 + .17 * iz);
    lif.push(renk.r, renk.g, renk.b);
  }
  mantar.setAttribute('color', new THREE.Float32BufferAttribute(lif, 3));

  const kagit = new THREE.BufferGeometry();
  const kose = [], yuz = [], tonlar = [];
  const sarim = dusuk ? 12 : 20;
  for (let i = 0; i <= sarim; i++) {
    const u = i / sarim, aci = u * 10.6, r = .015 + u * .053;
    for (const uc of [0, 1]) {
      const y = uc ? .103 + .009 * Math.cos(aci) : -.236 + .014 * Math.sin(aci);
      kose.push(r * Math.cos(aci) + .021, y, r * Math.sin(aci) - .01);
      renk.set('#ead8ae').multiplyScalar(.61 + u * .31 + uc * .08);
      tonlar.push(renk.r, renk.g, renk.b);
    }
    const j = i * 2;
    if (i) yuz.push(j - 2, j, j - 1, j, j + 1, j - 1);
  }
  kagit.setIndex(yuz);
  kagit.setAttribute('position', new THREE.Float32BufferAttribute(kose, 3));
  kagit.setAttribute('color', new THREE.Float32BufferAttribute(tonlar, 3));
  kagit.computeVertexNormals();

  const camMalzeme = new THREE.MeshStandardMaterial({ color: '#579878',
    emissive: '#2e8464', emissiveIntensity: .43, roughness: .22,
    metalness: .08, transparent: true, opacity: .47, depthWrite: false });
  const mantarMalzeme = new THREE.MeshStandardMaterial({ vertexColors: true, roughness: .94 });
  const kagitMalzeme = new THREE.MeshStandardMaterial({ vertexColors: true, roughness: .87,
    emissive: '#756040', emissiveIntensity: .25, side: THREE.DoubleSide });
  const govde = [[cam, camMalzeme], [mantar, mantarMalzeme], [kagit, kagitMalzeme]]
    .map(([geometri, malzeme]) => new THREE.InstancedMesh(geometri, malzeme, adet));
  for (const ag of govde) ag.castShadow = ag.receiveShadow = golge;
  govde[0].renderOrder = 1;

  const isikGeometri = new THREE.PlaneGeometry(2, 2);
  const etkiler = new THREE.InstancedBufferAttribute(new Float32Array(adet * (parca + 1) * 2), 2);
  etkiler.setUsage(THREE.DynamicDrawUsage);
  isikGeometri.setAttribute('etki', etkiler);
  const isikMalzeme = new THREE.ShaderMaterial({
    uniforms: { saat: { value: 0 }, halka: { value: new THREE.Color() },
      kipilti: { value: new THREE.Color() } },
    transparent: true, blending: THREE.AdditiveBlending, depthWrite: false, toneMapped: false,
    side: THREE.DoubleSide, forceSinglePass: true,
    vertexShader: `
      attribute vec2 etki;
      varying vec2 nokta, tip;
      void main() {
        nokta = position.xy;
        tip = etki;
        gl_Position = projectionMatrix * modelViewMatrix * instanceMatrix * vec4(position, 1.0);
      }`,
    fragmentShader: `
      uniform float saat;
      uniform vec3 halka, kipilti;
      varying vec2 nokta, tip;
      void main() {
        float r = length(nokta);
        float dalga = sin(saat * 2.15 + tip.x);
        float kenar = (r - .57 - .065 * dalga) / .105;
        float cember = exp(-kenar * kenar);
        float yumusak = exp(-r*r*4.9);
        float kes = 1.0 - smoothstep(.77, 1.0, r);
        float guc = (.49 * cember + .25 * yumusak) * kes * (.79 + .21 * dalga);
        vec3 renk = mix(halka, kipilti, .56);
        if (tip.y > 0.0) {
          guc = exp(-r*r*5.5) * kes * tip.y;
          renk = kipilti;
        }
        gl_FragColor = vec4(renk * 4.2, guc);
        #include <colorspace_fragment>
      }`,
  });
  const isik = new THREE.InstancedMesh(isikGeometri, isikMalzeme, adet * (parca + 1));
  isik.renderOrder = 2;
  for (const ag of [...govde, isik]) {
    ag.frustumCulled = false;
    ag.instanceMatrix.setUsage(THREE.DynamicDrawUsage);
    grup.add(ag);
  }

  const odakKonumu = new THREE.Vector3();
  for (const kayit of kayitlar.values()) odakKonumu.add(kayit.dayanak);
  if (adet) odakKonumu.divideScalar(adet);
  odakKonumu.y = 0;
  const poz = new THREE.Object3D();
  const yatir = new THREE.Quaternion().setFromAxisAngle(new THREE.Vector3(0, 0, 1), -Math.PI / 2);
  const dikey = new THREE.Vector3(0, 1, 0);
  function temaUygula(yeni) {
    isikMalzeme.uniforms.halka.value.set(yeni?.vurgu1 ?? '#ff6a3d');
    isikMalzeme.uniforms.kipilti.value.set(yeni?.vurgu2 ?? '#ffd166');
  }
  function guncelle(zamanSn) {
    if (kapali) return;
    if (kareZamani !== zamanSn) bulundu = false;
    kareZamani = zaman = zamanSn;
    isikMalzeme.uniforms.saat.value = zaman;
    let siseNo = 0, isikNo = 0;
    for (const k of kayitlar.values()) {
      const { x, z } = k.dayanak;
      const su = suYuksekligi(x, z, zaman), f = k.faz;
      const p = k.bitir ? Math.max(0, (zaman - k.baslangic) / .7) : 0;
      if (p >= 1) {
        kayitlar.delete(k.id);
        k.bitir();
        continue;
      }
      k.konum.set(x, su + .045 + .024 * Math.sin(2.4 * zaman + f), z);
      if (p < .8) {
        poz.position.copy(k.konum);
        poz.position.y += 1.27 * p * (2 - p);
        poz.rotation.set(.13 * Math.sin(1.9 * zaman + f), 0, .16 * Math.cos(1.5 * zaman + f));
        poz.rotateOnWorldAxis(dikey, f + .19 * zaman + p * 2);
        poz.quaternion.multiply(yatir);
        poz.scale.setScalar(1 - p / .8);
        poz.updateMatrix();
        for (const ag of govde) ag.setMatrixAt(siseNo, poz.matrix);
        siseNo++;
      }
      poz.position.set(x, su + .05, z);
      poz.rotation.set(-Math.PI / 2, 0, 0);
      poz.scale.setScalar(.74 * (1 - p));
      poz.updateMatrix();
      isik.setMatrixAt(isikNo, poz.matrix);
      etkiler.setXY(isikNo++, f, 0);
      if (p > .16) {
        const acilma = (p - .16) / .84;
        for (let i = 0; i < parca; i++) {
          const aci = f + i * 2.399963 + acilma * 1.4;
          const r = acilma * (.57 + .13 * (i % 5));
          poz.position.set(x + r * Math.cos(aci), su + .43 + acilma * (.6 + .2 * (i % 4)),
            z + r * Math.sin(aci));
          poz.rotation.set(.6 * (i % 3), aci, 0);
          poz.scale.setScalar((.075 + .014 * (i % 4)) * (1 - acilma));
          poz.updateMatrix();
          isik.setMatrixAt(isikNo, poz.matrix);
          etkiler.setXY(isikNo++, f, (1 - acilma) * Math.min(1, acilma * 8));
        }
      }
    }
    for (const ag of govde) {
      ag.count = siseNo;
      ag.instanceMatrix.needsUpdate = true;
    }
    isik.count = isikNo;
    isik.instanceMatrix.needsUpdate = etkiler.needsUpdate = true;
  }

  function kontrol(gemiKonum) {
    if (bulundu || kapali) return null;
    let yakin = 2.5 ** 2, id = null;
    for (const k of kayitlar.values()) {
      if (k.bitir) continue;
      const d = gemiKonum.distanceToSquared(k.konum);
      if (d > yakin || (d === yakin && id !== null)) continue;
      yakin = d;
      id = k.id;
    }
    bulundu = id !== null;
    return id;
  }
  function topla(id) {
    const k = kayitlar.get(id);
    if (!k || kapali) return Promise.resolve();
    if (!k.soz) {
      k.baslangic = zaman;
      k.soz = new Promise(coz => { k.bitir = coz; });
      kalan--;
    }
    return k.soz;
  }
  function konumlar() {
    return Array.from(kayitlar.values()).filter(k => !k.bitir)
      .map(({ id, konum }) => ({ id, konum: konum.clone() }));
  }
  function yokEt() {
    if (kapali) return;
    kapali = true;
    for (const k of kayitlar.values()) k.bitir?.();
    kayitlar.clear();
    for (const ag of [...govde, isik]) {
      ag.dispose();
      ag.geometry.dispose();
      ag.material.dispose();
    }
    grup.clear();
    grup.removeFromParent();
  }

  temaUygula(tema);
  guncelle(0);
  return { grup, isiklar: [], odakKonumu, guncelle, temaUygula, yokEt,
    kontrol, topla, kalanSayisi: () => kalan, toplam, konumlar };
}
