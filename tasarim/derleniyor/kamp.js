export function kampOlustur(THREE, secenekler = {}) {
  const yuksek = secenekler.kalite !== 'dusuk';
  const boyut = yuksek ? 512 : 256;
  const grup = new THREE.Group();
  const isiklar = [
    { konum: new THREE.Vector3(0, .43, 0), renk: '#ff6a3d', guc: 12, menzil: 6 },
    { konum: new THREE.Vector3(-1.32, .31, -.87), renk: '#ffd166', guc: 1.35, menzil: 2.15 }
  ];
  const odakKonumu = new THREE.Vector3(0, .36, 0);
  const dokular = [];
  let tohum = 59023;
  const rast = () => ((tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0) / 4294967296);
  const aralik = (a, b) => a + (b - a) * rast();
  const tur = Math.PI * 2;

  function doku(ciz, kabartma) {
    const alan = document.createElement('canvas');
    alan.width = alan.height = boyut;
    const ctx = alan.getContext('2d');
    const renk = ctx.createImageData(boyut, boyut);
    const yukseklik = new Float32Array(boyut * boyut);
    for (let y = 0; y < boyut; y++) for (let x = 0; x < boyut; x++) {
      const i = y * boyut + x;
      const h = ciz(x / boyut, y / boyut, rast() - .5, x, y);
      yukseklik[i] = h;
      const ton = 190 + h * 59;
      renk.data.set([ton * .98, ton, ton * 1.025, 255], i * 4);
    }
    ctx.putImageData(renk, 0, 0);
    const sonuc = { map: sar(alan, THREE.SRGBColorSpace) };
    if (yuksek) {
      const normal = document.createElement('canvas');
      normal.width = normal.height = boyut;
      const nctx = normal.getContext('2d');
      const veri = nctx.createImageData(boyut, boyut);
      const h = (x, y) => yukseklik[((y + boyut) % boyut) * boyut + (x + boyut) % boyut];
      for (let y = 0; y < boyut; y++) for (let x = 0; x < boyut; x++) {
        const a = (h(x - 1, y) - h(x + 1, y)) * kabartma;
        const b = (h(x, y + 1) - h(x, y - 1)) * kabartma;
        const k = 127 / Math.hypot(a, b, 1);
        veri.data.set([128 + a * k, 128 + b * k, 128 + k, 255], (y * boyut + x) * 4);
      }
      nctx.putImageData(veri, 0, 0);
      sonuc.normalMap = sar(normal, THREE.NoColorSpace);
    }
    return sonuc;
  }

  function sar(alan, renkUzayi) {
    const d = new THREE.CanvasTexture(alan);
    d.colorSpace = renkUzayi;
    d.wrapS = d.wrapT = THREE.RepeatWrapping;
    dokular.push(d);
    return d;
  }

  const dalga = (u, v, a, b) => Math.sin(tur * (a * u + b * v));
  const tasDoku = doku((u, v, n) => .42 * dalga(u, v, 5, 3) * dalga(u, v, 3, -7)
    + .22 * dalga(u, v, 19, -11) + .14 * dalga(u, v, 43, 29) + .63 * n, .58);
  const kumasDoku = doku((u, v, n, x, y) => .26 * dalga(u, v, 3, -2) * dalga(u, v, 4, 3)
    + .18 * dalga(u, v, 7, 5) + .2 * n + ((x + 2 * y) % 4 < 2 ? .19 : -.17)
    + (y % 4 < 2 ? .14 : -.12), .5);
  const ahsapDoku = doku((u, v, n) => {
    if (v < .49) {
      const oluk = dalga(u, v, 19, 0) + .5 * dalga(u, v, 33, 1) + .27 * dalga(u, v, 7, 2);
      return .38 * oluk + .17 * dalga(u, v, 73, -3) + .32 * n;
    }
    const x = (u - .5) * 2;
    const y = (v - .745) * 4.35;
    const r = Math.hypot(x + .055, y * 1.05 - .025);
    return .46 + .38 * Math.sin(83 * r + 2.7 * x * y + .75 * Math.sin(14 * y)) + .17 * n;
  }, .7);

  const tas = new THREE.MeshStandardMaterial({ ...tasDoku, roughness: .93, vertexColors: true });
  const kumas = new THREE.MeshStandardMaterial({
    ...kumasDoku, roughness: .94, vertexColors: true, side: THREE.DoubleSide
  });
  const ahsap = new THREE.MeshStandardMaterial({ ...ahsapDoku, roughness: .91, vertexColors: true });
  const donanim = new THREE.MeshStandardMaterial({ roughness: .87, vertexColors: true });
  const sicak = new THREE.MeshBasicMaterial({ vertexColors: true, side: THREE.DoubleSide });
  const partiler = new Map();
  const matris = new THREE.Matrix4();
  const vektor = new THREE.Vector3();
  const renk = new THREE.Color();

  function ekle(malzeme, geo, ton, konum, olcek, donus, isikCarpani = 1) {
    if (konum) {
      matris.compose(new THREE.Vector3(...konum),
        new THREE.Quaternion().setFromEuler(new THREE.Euler(...(donus || [0, 0, 0]))),
        new THREE.Vector3(...(olcek || [1, 1, 1])));
      geo.applyMatrix4(matris);
    }
    const parti = partiler.get(malzeme) || { p: [], n: [], uv: [], c: [] };
    partiler.set(malzeme, parti);
    const { position, normal, uv } = geo.attributes;
    renk.set(ton).multiplyScalar(isikCarpani);
    const sayi = geo.index ? geo.index.count : position.count;
    for (let i = 0; i < sayi; i++) {
      const j = geo.index ? geo.index.getX(i) : i;
      parti.p.push(position.getX(j), position.getY(j), position.getZ(j));
      parti.n.push(normal.getX(j), normal.getY(j), normal.getZ(j));
      parti.uv.push(uv.getX(j), uv.getY(j));
      parti.c.push(renk.r, renk.g, renk.b);
    }
    geo.dispose();
  }

  function tasYap(x, y, z, sx, sy, sz, ton) {
    const geo = new THREE.IcosahedronGeometry(1, yuksek ? 1 : 0);
    const { position: p, uv } = geo.attributes;
    for (let i = 0; i < p.count; i++) {
      vektor.fromBufferAttribute(p, i);
      const q = 1 + .16 * Math.sin(5 * vektor.x + 4 * vektor.y)
        * Math.cos(7 * vektor.z - 3 * vektor.y) + .09 * Math.sin(13 * vektor.x + 9 * vektor.z);
      p.setXYZ(i, vektor.x * q, vektor.y * q, vektor.z * q);
      uv.setXY(i, uv.getX(i) * (sx + sz) * 4, uv.getY(i) * sy * 8);
    }
    geo.computeVertexNormals();
    ekle(tas, geo, ton, [x, y, z], [sx, sy, sz], [aralik(-.4, .4), aralik(0, tur), aralik(-.35, .35)]);
  }

  function boru(a, b, r1, r2, malzeme, ton, dilim = 5) {
    const bas = new THREE.Vector3(...a);
    const yon = new THREE.Vector3(...b).sub(bas);
    const boy = yon.length();
    const geo = new THREE.CylinderGeometry(r2, r1, boy, dilim, 1, malzeme !== ahsap);
    const { position: p, normal: n, uv } = geo.attributes;
    if (malzeme === ahsap) for (let i = 0; i < p.count; i++) {
      if (Math.abs(n.getY(i)) > .5) {
        const r = p.getY(i) > 0 ? r2 : r1;
        uv.setXY(i, .5 + .43 * p.getX(i) / r, .255 + .195 * p.getZ(i) / r);
      } else {
        uv.setXY(i, uv.getX(i) * Math.max(1, Math.round(Math.PI * (r1 + r2) / .44)),
          .53 + .45 * (p.getY(i) / 1.1 + .5));
      }
    }
    geo.applyQuaternion(new THREE.Quaternion().setFromUnitVectors(new THREE.Vector3(0, 1, 0), yon.normalize()));
    geo.translate(...bas.addScaledVector(yon, boy * .5).toArray());
    ekle(malzeme, geo, ton);
  }

  tohum = 81857;
  const halka = yuksek ? 15 : 11;
  for (let i = 0; i < halka; i++) {
    const a = tur * i / halka + aralik(-.055, .055);
    const r = aralik(.382, .425);
    tasYap(r * Math.cos(a), aralik(.047, .084), r * Math.sin(a),
      aralik(.098, .136), aralik(.066, .108), aralik(.083, .125),
      ['#536171', '#68737d', '#424d5c', '#797b7e'][i % 4]);
  }
  for (let i = 0; i < 5; i++) {
    const a = i * 2.39;
    const x = Math.cos(a), z = Math.sin(a);
    boru([-.27 * x, .056 + i * .015, -.27 * z], [.26 * x, .090 + i * .014, .26 * z],
      .040, .027, ahsap, i % 2 ? '#29282a' : '#352923', yuksek ? 8 : 6);
  }
  const korTonu = new THREE.Color();
  const korBas = [];
  for (let i = 0; i < (yuksek ? 24 : 15); i++) {
    const a = aralik(0, tur), r = aralik(.025, .285), s = aralik(.016, .036);
    const sira = aralik(.25, 1);
    korBas.push(sira);
    ekle(sicak, new THREE.IcosahedronGeometry(1, 0), '#ff6a3d',
      [Math.cos(a) * r, aralik(.032, .081), Math.sin(a) * r], [s * 1.4, s * .52, s], [0, a, 0], sira);
  }
  const korVeriSayisi = partiler.get(sicak).c.length / 3;

  function yuzey(malzeme, ton, en, boy, nokta, uvOlcek, parlaklik = 1) {
    const p = [], uv = [], indeks = [];
    for (let j = 0; j <= boy; j++) for (let i = 0; i <= en; i++) {
      p.push(...nokta(i / en, j / boy));
      uv.push(i / en * uvOlcek[0], j / boy * uvOlcek[1]);
      if (i < en && j < boy) {
        const k = j * (en + 1) + i;
        indeks.push(k, k + 1, k + en + 1, k + 1, k + en + 2, k + en + 1);
      }
    }
    const geo = new THREE.BufferGeometry();
    geo.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
    geo.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
    geo.setIndex(indeks);
    geo.computeVertexNormals();
    ekle(malzeme, geo, ton, null, null, null, parlaklik);
  }

  function cadir(x, z, w, l, h, ton, kenar, aydinlik) {
    const aci = Math.atan2(-x, -z);
    const c = Math.cos(aci), s = Math.sin(aci);
    const yer = (a, b, d) => [x + c * a + s * d, b, z - s * a + c * d];
    const cati = (a, b, yon) => yer(w * b * yon, .044 + h * (1 - b)
      - Math.sin(Math.PI * a) * (.044 * (1 - b) + .068 * Math.sin(Math.PI * b))
      + .007 * Math.sin(a * 8 * Math.PI + b * 2) * Math.sin(Math.PI * b),
    l * (2 * a - 1) - .024 * Math.sin(Math.PI * a) * b);
    const bolum = yuksek ? 12 : 7;
    for (const yon of [-1, 1]) {
      yuzey(kumas, ton, bolum, yuksek ? 7 : 4,
        (u, v) => cati(yon < 0 ? 1 - u : u, v, yon), [2 * l / .34, Math.hypot(w, h) / .34]);
      yuzey(kumas, kenar, bolum, 1, (u, v) => {
        const p = cati(u, .96 + .04 * v, yon);
        p[1] += .005;
        return p;
      }, [2 * l / .34, .09]);
    }
    yuzey(kumas, kenar, bolum, 2, (u, v) => {
      const t = cati(u, Math.abs(v - .5) * .05, v < .5 ? -1 : 1);
      t[1] += .008;
      return t;
    }, [2 * l / .34, .1]);
    yuzey(kumas, ton, bolum, 5, (u, v) => yer((2 * u - 1) * w * v,
      .044 + h * (1 - v), -l + .046 * Math.sin(Math.PI * u) * Math.sin(Math.PI * v)), [2 * w / .34, h / .34]);
    const kapi = (v, yon) => v * w * (yon < 0 ? -.43 : .26) + .058 * Math.sin(Math.PI * v);
    for (const yon of [-1, 1]) {
      yuzey(kumas, ton, yuksek ? 7 : 4, 6, (u, v) => {
        const a = kapi(v, yon) * (1 - u) + yon * w * v * u;
        const d = l + .058 * Math.sin(v * Math.PI) * (1 - u)
          + .013 * Math.sin(5 * Math.PI * u) * Math.sin(Math.PI * v);
        return yer(a, .044 + h * (1 - v), d);
      }, [w / .34, h / .34]);
      yuzey(kumas, kenar, 1, 6, (u, v) => yer(kapi(v, yon) + yon * u * .019 * v,
        .044 + h * (1 - v), l + .006 + .058 * Math.sin(v * Math.PI)), [.06, h / .34]);
    }
    yuzey(aydinlik ? sicak : kumas, aydinlik ? '#ffbf73' : '#373732', 6, 4,
      (u, v) => yer((2 * u - 1) * w * .79 * v,
        .047 + h * .81 * (1 - v), aydinlik ? -.06 + .14 * u + .04 * v : -l + .10),
      [1, 1], aydinlik ? .64 : 1);
    yuzey(kumas, '#403e37', 1, 1, (u, v) => yer((2 * u - 1) * w * .94, .04, (2 * v - 1) * l), [3, 3]);
    for (const yon of [-1, 1]) {
      const bag = yer(0, h + .054, yon * l);
      const kazik = yer(.14 * yon, .04, yon * (l + .32));
      boru(yer(.027, .025, yon * (l - .025)), bag, .015, .011, donanim, '#4a4038');
      boru(bag, kazik, .0055, .0055, donanim, '#9a866b', 4);
      boru([kazik[0] - .027, .007, kazik[2]], [kazik[0], .079, kazik[2]],
        .011, .008, donanim, '#70695d');
      const yan = yer(yon * (w + .18), .037, -.15 * yon);
      boru(yer(w * .91 * yon, .12, -.15 * yon), yan, .005, .005, donanim, '#9a866b', 4);
      boru([yan[0], .008, yan[2] + .023], [yan[0], .072, yan[2]],
        .010, .008, donanim, '#70695d');
    }
  }

  cadir(-1.27, -.95, .54, .61, .83, '#7b8063', '#545b4b', true);
  cadir(1.31, -.93, .51, .59, .78, '#b7ac91', '#837762', false);
  cadir(.95, 1.32, .46, .56, .73, '#a36445', '#724633', false);

  const oturaklar = [
    [[-1.63, .135, .45], [-.97, .143, .85]],
    [[-.58, .148, 1.30], [.02, .139, 1.22]],
    [[.90, .128, -.06], [1.36, .136, .23]]
  ];
  oturaklar.slice(0, yuksek ? 3 : 2).forEach(([a, b], i) => {
    boru(a, b, .135, .121, ahsap, i === 1 ? '#81624d' : '#78594a', yuksek ? 13 : 9);
    const x = a[0] * .63 + b[0] * .37, z = a[2] * .63 + b[2] * .37;
    boru([x, .137, z], [x - .08, .192, z - .075], .050, .038, ahsap, '#715546', 7);
  });

  const fx = -.56, fz = -.37;
  const lambaBas = partiler.get(sicak).c.length / 3;
  function lamba(geo, malzeme, ton, y, carp = 1) {
    ekle(malzeme, geo, ton, [fx, y, fz], null, null, carp);
  }
  lamba(new THREE.CylinderGeometry(.082, .098, .058, 10), donanim, '#3f4141', .031);
  lamba(new THREE.CylinderGeometry(.053, .067, .108, 10), sicak, '#ffc974', .117, 2.2);
  lamba(new THREE.CylinderGeometry(.045, .082, .055, 10), donanim, '#434742', .195);
  for (let i = 0; i < 4; i++) {
    const a = i * tur / 4 + .4, x = Math.cos(a), z = Math.sin(a);
    boru([fx + x * .077, .042, fz + z * .077], [fx + x * .068, .18, fz + z * .068],
      .009, .008, donanim, '#515650');
  }
  for (let i = 0; i < 7; i++) {
    const p = a => [fx + .064 * Math.cos(a), .207 + .074 * Math.sin(a), fz];
    boru(p(i * Math.PI / 7), p((i + 1) * Math.PI / 7), .006, .006, donanim, '#626762', 4);
  }
  ekle(kumas, new THREE.SphereGeometry(1, 10, 7), '#656e59',
    [-.67, .133, -1.21], [.139, .137, .111], [.22, .39, -.24]);
  ekle(kumas, new THREE.SphereGeometry(1, 10, 7), '#555245',
    [-.65, .165, -1.11], [.107, .079, .048], [.12, .27, -.24]);
  for (const x of [-.72, -.60]) {
    boru([x, .073, -1.08], [x - .033, .231, -1.19], .011, .011, donanim, '#a18a69', 4);
    ekle(donanim, new THREE.BoxGeometry(.029, .019, .012), '#6e7874', [x - .01, .142, -1.076]);
  }

  let sicakRenk;
  for (const [malzeme, veri] of partiler) {
    const geo = new THREE.BufferGeometry();
    for (const [ad, dizi, boy] of [
      ['position', veri.p, 3], ['normal', veri.n, 3], ['uv', veri.uv, 2], ['color', veri.c, 3]
    ]) geo.setAttribute(ad, new THREE.Float32BufferAttribute(dizi, boy));
    const nesne = new THREE.Mesh(geo, malzeme);
    nesne.castShadow = !!secenekler.golge && malzeme !== sicak;
    nesne.receiveShadow = !!secenekler.golge && malzeme !== sicak;
    grup.add(nesne);
    if (malzeme === sicak) {
      sicakRenk = geo.attributes.color;
      sicakRenk.setUsage(THREE.DynamicDrawUsage);
    }
  }
  partiler.clear();

  const alevGeo = new THREE.BufferGeometry();
  const as = [], au = [], ap = [], ai = [];
  const katmanlar = yuksek ? [[-.095, .07, .36, .49, .9], [.071, -.012, .30, .57, 3.1], [0, .092, .27, .40, 5.6]]
    : [[-.067, .02, .36, .52, .9], [.063, .08, .29, .42, 3.1]];
  katmanlar.forEach(([x, z, w, h, faz], k) => {
    for (const [u, v] of [[0, 0], [1, 0], [0, 1], [1, 1]]) {
      ap.push(x, .075, z);
      au.push(u, v);
      as.push(w, h, faz);
    }
    ai.push(k * 4, k * 4 + 1, k * 4 + 2, k * 4 + 1, k * 4 + 3, k * 4 + 2);
  });
  alevGeo.setAttribute('position', new THREE.Float32BufferAttribute(ap, 3));
  alevGeo.setAttribute('uv', new THREE.Float32BufferAttribute(au, 2));
  alevGeo.setAttribute('boyFaz', new THREE.Float32BufferAttribute(as, 3));
  alevGeo.setIndex(ai);
  const alev = new THREE.ShaderMaterial({
    uniforms: { t: { value: 0 }, disRenk: { value: new THREE.Color() }, icRenk: { value: new THREE.Color() } },
    transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, toneMapped: false,
    vertexShader: `
      attribute vec3 boyFaz;
      uniform float t;
      varying vec2 vUv;
      varying float faz;
      void main() {
        vUv = uv;
        faz = boyFaz.z;
        vec4 mv = modelViewMatrix * vec4(position, 1.);
        mv.x += (uv.x - .5) * boyFaz.x * length(modelViewMatrix[0].xyz);
        mv.y += uv.y * boyFaz.y * (.94 + .08 * sin(t * 9. + faz)) * length(modelViewMatrix[1].xyz);
        gl_Position = projectionMatrix * mv;
      }`,
    fragmentShader: `
      uniform float t;
      uniform vec3 disRenk, icRenk;
      varying vec2 vUv;
      varying float faz;
      float hash(vec2 p) {
        return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453);
      }
      float noise(vec2 p) {
        vec2 i = floor(p), f = fract(p);
        f = f * f * (3. - 2. * f);
        return mix(mix(hash(i), hash(i + vec2(1,0)), f.x),
                   mix(hash(i + vec2(0,1)), hash(i + vec2(1,1)), f.x), f.y);
      }
      void main() {
        float y = vUv.y;
        vec2 q = vec2(vUv.x * 4. + faz, y * 6. - t * 5.1);
        float n = .72 * noise(q) + .28 * noise(q * 2.35);
        float orta = .5 + (noise(vec2(y * 5. - t * 3.7, faz)) - .5) * (.16 + y * .27);
        float en = .37 * pow(max(1. - y, 0.), .73) * (.7 + .55 * n);
        float uzak = abs(vUv.x - orta);
        float maske = (1. - smoothstep(en * .45, en + .035, uzak))
                    * smoothstep(.0, .09, y) * (1. - smoothstep(.69, .99, y + (n - .45) * .19));
        float ic = (1. - smoothstep(.0, .24, uzak + y * .19)) * (.55 + .45 * n);
        gl_FragColor = vec4(mix(disRenk, icRenk, ic) * (1.5 + 1.6 * ic), maske * (.31 + .33 * n));
        #include <colorspace_fragment>
      }`
  });
  const alevMesh = new THREE.Mesh(alevGeo, alev);
  alevMesh.frustumCulled = false;
  grup.add(alevMesh);

  const sayi = yuksek ? 52 : 28;
  const parcacikGeo = new THREE.BufferGeometry();
  const konum = new THREE.BufferAttribute(new Float32Array(sayi * 3), 3).setUsage(THREE.DynamicDrawUsage);
  const alfa = new THREE.BufferAttribute(new Float32Array(sayi), 1).setUsage(THREE.DynamicDrawUsage);
  parcacikGeo.setAttribute('position', konum);
  parcacikGeo.setAttribute('alfa', alfa);
  const kivilcimlar = Array.from({ length: sayi }, () =>
    [aralik(0, tur), rast(), aralik(.87, 2.9), aralik(.025, .19), aralik(.65, 1.16)]);
  const kivilcim = new THREE.ShaderMaterial({
    uniforms: { renk: { value: new THREE.Color() } },
    transparent: true, depthWrite: false, blending: THREE.AdditiveBlending, toneMapped: false,
    vertexShader: `
      attribute float alfa;
      varying float guc;
      void main() {
        vec4 mv = modelViewMatrix * vec4(position, 1.);
        gl_Position = projectionMatrix * mv;
        guc = alfa;
        gl_PointSize = clamp(16. * (.55 + .45 * alfa) / -mv.z, 1., 4.5);
      }`,
    fragmentShader: `
      uniform vec3 renk;
      varying float guc;
      void main() {
        float a = 1. - smoothstep(.07, .49, length(gl_PointCoord - .5));
        gl_FragColor = vec4(renk * 2.3, a * guc);
        #include <colorspace_fragment>
      }`
  });
  const noktalar = new THREE.Points(parcacikGeo, kivilcim);
  noktalar.frustumCulled = false;
  grup.add(noktalar);

  function temaUygula(tema = {}) {
    isiklar[0].renk = tema.vurgu1 || '#ff6a3d';
    isiklar[1].renk = tema.vurgu2 || '#ffd166';
    alev.uniforms.disRenk.value.set(isiklar[0].renk);
    alev.uniforms.icRenk.value.set(isiklar[1].renk);
    kivilcim.uniforms.renk.value.set(isiklar[1].renk).lerp(alev.uniforms.disRenk.value, .35);
    korTonu.set(isiklar[0].renk);
    renk.set(isiklar[1].renk);
    for (let i = korVeriSayisi; i < sicakRenk.count; i++) {
      const carpan = i < lambaBas ? .64 : 2.2;
      sicakRenk.setXYZ(i, renk.r * carpan, renk.g * carpan, renk.b * carpan);
    }
    guncelle(alev.uniforms.t.value);
  }

  function guncelle(zamanSn) {
    alev.uniforms.t.value = zamanSn;
    isiklar[0].guc = 12 + 1.36 * Math.sin(zamanSn * 8.7) + .81 * Math.sin(zamanSn * 14.3 + 1.7)
      + .69 * Math.sin(zamanSn * 3.5);
    const parca = korVeriSayisi / korBas.length;
    for (let k = 0; k < korBas.length; k++) {
      const a = korBas[k] * (1.42 + .63 * Math.sin(zamanSn * 6.7 + k * 2.13));
      for (let i = k * parca; i < (k + 1) * parca; i++) {
        sicakRenk.setXYZ(i, korTonu.r * a, korTonu.g * a, korTonu.b * a);
      }
    }
    sicakRenk.needsUpdate = true;
    for (let i = 0; i < sayi; i++) {
      const [a, ofset, omur, r, h] = kivilcimlar[i];
      const q = zamanSn / omur + ofset;
      const omurOrani = q - Math.floor(q);
      const aci = a + .58 * omurOrani;
      konum.setXYZ(i, Math.cos(aci) * (r + .19 * omurOrani), .14 + h * omurOrani,
        Math.sin(aci) * (r + .19 * omurOrani));
      alfa.setX(i, Math.min(1, 12 * omurOrani) * Math.pow(1 - omurOrani, 1.45));
    }
    konum.needsUpdate = alfa.needsUpdate = true;
  }

  function yokEt() {
    grup.removeFromParent();
    for (const nesne of nesneler) {
      nesne.geometry.dispose();
      nesne.material.dispose();
    }
    dokular.forEach(d => d.dispose());
    grup.clear();
  }

  const nesneler = grup.children.slice();
  temaUygula(secenekler.tema);
  return { grup, isiklar, odakKonumu, guncelle, temaUygula, yokEt };
}
