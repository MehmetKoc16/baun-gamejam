export function volkanOlustur(THREE, secenekler = {}) {
  const yuksek = secenekler.kalite !== 'dusuk';
  const sinirla = (deger, varsayilan, alt, ust) => Number.isFinite(deger)
    ? Math.max(alt, Math.min(ust, deger)) : varsayilan;
  const yaricap = sinirla(secenekler.kraterYaricap, 1.3, .48, 2.18);
  const egim = sinirla(secenekler.egim, .9, 0, 3);
  const derinlik = yaricap * .64;
  const tur = 2 * Math.PI;
  const grup = new THREE.Group();
  grup.name = 'Volkan';
  const odakKonumu = new THREE.Vector3(0, -.12, 0);
  const isiklar = [
    { konum: new THREE.Vector3(0, -derinlik + .29, 0), renk: '#c34c27', guc: 10, menzil: 7 }
  ];
  let tohum = 40261;
  const rast = () => ((tohum = (Math.imul(tohum, 1664525) + 1013904223) >>> 0) / 4294967296);
  const aralik = (a, b) => a + (b - a) * rast();

  const boyut = yuksek ? 512 : 256;
  const alan = document.createElement('canvas');
  alan.width = alan.height = boyut;
  const ctx = alan.getContext('2d');
  const veri = ctx.createImageData(boyut, boyut);
  const yuk = new Float32Array(boyut * boyut);
  const dalga = (a, b, u, v) => Math.sin(tur * (a * u + b * v));
  for (let y = 0; y < boyut; y++) for (let x = 0; x < boyut; x++) {
    const u = x / boyut, v = y / boyut, i = y * boyut + x;
    const kat = Math.abs(dalga(4, 8, u, v) + .22 * dalga(13, -3, u, v));
    const damar = Math.pow(Math.max(0, 1 - kat * 2.3), 3);
    const golge = .33 * dalga(7, -2, u, v) * dalga(3, 5, u, v)
      + .21 * dalga(22, -17, u, v) + .125 * dalga(47, 29, u, v);
    yuk[i] = golge - .46 * damar + (rast() - .5) * .54;
    const ton = 162 + 73 * yuk[i];
    veri.data.set([ton * .88, ton * .94, ton, 255], i * 4);
  }
  ctx.putImageData(veri, 0, 0);

  function doku(canvas, renkUzayi) {
    const d = new THREE.CanvasTexture(canvas);
    d.colorSpace = renkUzayi;
    d.wrapS = d.wrapT = THREE.RepeatWrapping;
    return d;
  }

  const bazalt = new THREE.MeshStandardMaterial({
    map: doku(alan, THREE.SRGBColorSpace), vertexColors: true, roughness: .94
  });
  if (yuksek) {
    const normal = document.createElement('canvas');
    normal.width = normal.height = boyut;
    const nctx = normal.getContext('2d');
    const resim = nctx.createImageData(boyut, boyut);
    const h = (x, y) => yuk[((y + boyut) % boyut) * boyut + (x + boyut) % boyut];
    for (let y = 0; y < boyut; y++) for (let x = 0; x < boyut; x++) {
      const a = (h(x - 1, y) - h(x + 1, y)) * .85;
      const b = (h(x, y + 1) - h(x, y - 1)) * .85;
      const k = 127 / Math.hypot(a, b, 1);
      resim.data.set([128 + a * k, 128 + b * k, 128 + k, 255], (y * boyut + x) * 4);
    }
    nctx.putImageData(resim, 0, 0);
    bazalt.normalMap = doku(normal, THREE.NoColorSpace);
  }

  function izgaralar() {
    const p = [], uv = [], renk = [], soguk = [], idx = [];
    return {
      ekle(en, boy, nokta) {
        const bas = p.length / 3;
        for (let j = 0; j <= boy; j++) for (let i = 0; i <= en; i++) {
          const [x, y, z, u, v, s, r] = nokta(i / en, j / boy);
          p.push(x, y, z);
          uv.push(u, v);
          soguk.push(s);
          renk.push(r * .94, r * .97, r);
          if (i < en && j < boy) {
            const k = bas + j * (en + 1) + i;
            idx.push(k, k + 1, k + en + 1, k + 1, k + en + 2, k + en + 1);
          }
        }
      },
      geometri() {
        const g = new THREE.BufferGeometry();
        g.setAttribute('position', new THREE.Float32BufferAttribute(p, 3));
        g.setAttribute('uv', new THREE.Float32BufferAttribute(uv, 2));
        g.setAttribute('color', new THREE.Float32BufferAttribute(renk, 3));
        g.setAttribute('soguk', new THREE.Float32BufferAttribute(soguk, 1));
        g.setIndex(idx);
        g.computeVertexNormals();
        return g;
      }
    };
  }

  function mesh(geo, malzeme, golge) {
    const nesne = new THREE.Mesh(geo, malzeme);
    nesne.castShadow = nesne.receiveShadow = !!secenekler.golge && golge;
    grup.add(nesne);
    return nesne;
  }

  const golOrani = .57;
  const aciDilim = yuksek ? 80 : 48;
  const golKenari = a => golOrani + .017 * Math.sin(5 * a) + .012 * Math.cos(9 * a + .6);
  const canak = izgaralar();
  canak.ekle(aciDilim, yuksek ? 11 : 7, (u, v) => {
    const a = tur * u;
    const desen = .09 * Math.sin(8 * a + 3 * v) + .045 * Math.cos(23 * a - 9 * v);
    const teras = .037 * Math.sin(v * 23 + Math.sin(a * 6)) + desen;
    const r = yaricap * (THREE.MathUtils.lerp(golKenari(a) - .025, 1, v)
      + .069 * Math.sin(Math.PI * v) * Math.sin(4 * a + 4 * v));
    const y = -derinlik * (1 - Math.pow(v, 1.15))
      + yaricap * teras * Math.sin(Math.PI * v) - .025 * (1 - v);
    const ton = (.62 + desen) * (.75 + .20 * v + .08 * Math.sin(v * 31 + 4 * a));
    return [r * Math.cos(a), y, r * Math.sin(a), u * Math.ceil(yaricap * 13),
      v * derinlik / .36, 0, ton];
  });
  mesh(canak.geometri(), bazalt, true);

  const yuzeyler = izgaralar();
  const akintiSayisi = yuksek ? 3 : 2;
  const acilar = [1.16, 3.78, 5.66];
  yuzeyler.ekle(aciDilim, 3, (u, v) => {
    const a = tur * u, r = yaricap * (golKenari(a) + .008) * Math.max(.001, v);
    const x = Math.cos(a) * r, z = Math.sin(a) * r;
    const soguma = .23 * Math.pow(v, 5) * (.65 + .35 * Math.sin(15 * a));
    return [x, -derinlik, z, x, z, soguma, 1];
  });

  function akinti(kanal, u, v) {
    const a = acilar[kanal] + .13 * Math.sin(v * 4.8 + kanal) * v
      + .045 * Math.sin(v * 12.7 + kanal) * v + (kanal - 1) * v * .04;
    const cikis = 2.78 - kanal * .12 - yaricap;
    const r = yaricap - .035 + v * cikis;
    const genislik = (.072 + .025 * Math.sin(v * 11 + kanal)) * Math.pow(1 - .89 * v, .57)
      + .019 * Math.sin(v * Math.PI);
    const s = (2 * u - 1) * genislik;
    const x = r * Math.cos(a) - s * Math.sin(a);
    const z = r * Math.sin(a) + s * Math.cos(a);
    return [x, z, Math.hypot(x, z) - yaricap];
  }

  for (let i = 0; i < akintiSayisi; i++) {
    yuzeyler.ekle(4, yuksek ? 36 : 24, (u, v) => {
      const [x, z, r] = akinti(i, u, v);
      const soguma = Math.min(1, v * v * .98 + .63 * Math.pow(Math.abs(2 * u - 1), 3));
      return [x, -egim * Math.max(0, r) + .014 + .026 * Math.sin(Math.PI * u),
        z, (u - .5) * .22 + i * 2.17, -v * (2.78 - yaricap), soguma, 1];
    });
  }

  const lav = new THREE.ShaderMaterial({
    fog: true,
    uniforms: THREE.UniformsUtils.merge([THREE.UniformsLib.fog, {
      t: { value: 0 }, kor: { value: new THREE.Color() }, cekirdek: { value: new THREE.Color() }
    }]),
    vertexShader: `
      #include <fog_pars_vertex>
      attribute float soguk;
      varying vec2 desen;
      varying float soguma;
      void main() {
        desen = uv;
        soguma = soguk;
        vec4 mvPosition = modelViewMatrix * vec4(position, 1.);
        gl_Position = projectionMatrix * mvPosition;
        #include <fog_vertex>
      }`,
    fragmentShader: `
      #include <fog_pars_fragment>
      uniform float t;
      uniform vec3 kor, cekirdek;
      varying float soguma;
      varying vec2 desen;
      vec2 hash(vec2 p) {
        vec2 h = vec2(dot(p, vec2(127.1, 311.7)), dot(p, vec2(269.5, 183.3)));
        return fract(sin(h) * 43758.5453);
      }
      float noise(vec2 p) {
        vec2 i = floor(p), f = fract(p);
        f = f * f * (3. - 2. * f);
        return mix(mix(hash(i).x, hash(i + vec2(1,0)).x, f.x),
                   mix(hash(i + vec2(0,1)).x, hash(i + vec2(1,1)).x, f.x), f.y);
      }
      float catlak(vec2 p) {
        vec2 i = floor(p), f = fract(p);
        float enYakin = 8., ikinci = 8.;
        for (int y = -1; y <= 1; ++y) for (int x = -1; x <= 1; ++x) {
          vec2 g = vec2(float(x), float(y));
          vec2 d = g + .17 + .66 * hash(i + g) - f;
          float uzak = dot(d, d);
          ikinci = min(ikinci, max(enYakin, uzak));
          enYakin = min(enYakin, uzak);
        }
        return ikinci - enYakin;
      }
      void main() {
        vec2 p = desen * 6.8 + vec2(.065, .16) * t;
        float tane = noise(p * 8.);
        p += .43 * vec2(noise(p * 1.7), noise(p * 1.4 + 17.));
        float d = catlak(p);
        float sicaklik = (1. - smoothstep(.37, .98, soguma)) * (.69 + .31 * noise(p * 2.2 - .12 * t));
        float cizgi = 1. - smoothstep(.017, .078 + .027 * tane, d);
        float cevre = 1. - smoothstep(.06, .28, d);
        float parlama = cizgi * sicaklik * (3.6 + 2.2 * tane + .48 * sin(.95 * t + p.y));
        vec3 kabuk = vec3(.033, .029, .033) * (.47 + .68 * tane + .54 * noise(p * 4.6));
        vec3 renk = kabuk + kor * cevre * sicaklik * .48
                  + mix(kor, cekirdek, smoothstep(.22, .88, tane) * .7) * parlama;
        gl_FragColor = vec4(renk, 1.);
        #include <tonemapping_fragment>
        #include <colorspace_fragment>
        #include <fog_fragment>
      }`
  });
  mesh(yuzeyler.geometri(), lav, false);

  const kaya = new THREE.IcosahedronGeometry(1, yuksek ? 1 : 0);
  const p = kaya.attributes.position, uv = kaya.attributes.uv;
  const renkler = [];
  for (let i = 0; i < p.count; i++) {
    const x = p.getX(i), y = p.getY(i), z = p.getZ(i);
    const s = 1 + .15 * Math.sin(8 * x - 3 * z) * Math.cos(7 * y + 2 * x)
      + .086 * Math.sin(13 * y - 11 * z);
    p.setXYZ(i, x * s + .12 * y, Math.max(-.78, Math.min(.84, y * s)), z * s);
    uv.setXY(i, uv.getX(i) * 2, uv.getY(i) * 1.1);
    const ton = .69 + .16 * y + .12 * Math.sin(9 * y + z);
    renkler.push(ton * .93, ton * .97, ton);
  }
  kaya.setAttribute('color', new THREE.Float32BufferAttribute(renkler, 3));
  kaya.computeVertexNormals();
  tohum = 93281;
  const kayalar = yuksek ? 20 : 12;
  const dudak = Math.round(yaricap * (yuksek ? 25 : 19));
  const kumeler = new THREE.InstancedMesh(kaya, bazalt, kayalar + dudak);
  const parca = new THREE.Object3D();
  const ton = new THREE.Color();

  function kayaYerlestir(i, a, r, y, s, basik) {
    parca.position.set(r * Math.cos(a), y, r * Math.sin(a));
    parca.scale.set(s * aralik(.77, 1.06), s * basik, s * aralik(.74, 1.15));
    parca.rotation.set(aralik(-.47, .47), aralik(0, tur), aralik(-.46, .46));
    parca.updateMatrix();
    kumeler.setMatrixAt(i, parca.matrix);
    ton.set('#94a0b0').multiplyScalar(aralik(.56, 1.14));
    kumeler.setColorAt(i, ton);
  }

  for (let i = 0; i < dudak; i++) {
    const a = tur * (i + aralik(-.28, .28)) / dudak;
    const yarik = acilar.slice(0, akintiSayisi).some(ac => Math.abs(a - ac) < .13 / yaricap);
    kayaYerlestir(i, a, yaricap + aralik(-.055, .04), -.026 + aralik(-.047, .057),
      aralik(.12, .228) * (yarik ? .45 : 1), aralik(.49, .94));
  }
  for (let i = 0; i < kayalar; i++) {
    const a = i * 2.39996 + aralik(-.23, .23);
    const r = aralik(yaricap + .16, 2.65);
    kayaYerlestir(i + dudak, a, r, -egim * (r - yaricap), aralik(.091, .216), aralik(.65, 1.08));
  }
  kumeler.instanceMatrix.needsUpdate = true;
  kumeler.instanceColor.needsUpdate = true;
  kumeler.castShadow = kumeler.receiveShadow = !!secenekler.golge;
  grup.add(kumeler);

  const dumanSayi = yuksek ? 10 : 6;
  const dp = [], duv = [], df = [], di = [];
  for (let i = 0; i < dumanSayi; i++) {
    const a = aralik(0, tur), r = yaricap * aralik(.04, .28);
    const yildiz = [aralik(.7, 1.15), (i + .15) / dumanSayi, aralik(4.4, 7.5)];
    for (const [u, v] of [[0, 0], [1, 0], [0, 1], [1, 1]]) {
      dp.push(Math.cos(a) * r, -derinlik + .18, Math.sin(a) * r);
      duv.push(u, v);
      df.push(...yildiz);
    }
    const k = i * 4;
    di.push(k, k + 1, k + 2, k + 1, k + 3, k + 2);
  }
  const dumanGeo = new THREE.BufferGeometry();
  dumanGeo.setAttribute('position', new THREE.Float32BufferAttribute(dp, 3));
  dumanGeo.setAttribute('uv', new THREE.Float32BufferAttribute(duv, 2));
  dumanGeo.setAttribute('fazBoy', new THREE.Float32BufferAttribute(df, 3));
  dumanGeo.setIndex(di);
  const duman = new THREE.ShaderMaterial({
    transparent: true, depthWrite: false, fog: true,
    uniforms: THREE.UniformsUtils.merge([THREE.UniformsLib.fog, { t: { value: 0 } }]),
    vertexShader: `
      #include <fog_pars_vertex>
      attribute vec3 fazBoy;
      uniform float t;
      varying vec2 sekil;
      varying float alfa, faz;
      void main() {
        float yas = fract(t / fazBoy.z + fazBoy.y);
        vec3 merkez = position + vec3(yas * .55 + yas * .14 * sin(fazBoy.y * 21. + yas * 6.),
          yas * 1.79, yas * .42 + yas * .16 * cos(fazBoy.y * 17. + yas * 5.));
        sekil = uv * 2. - 1.;
        faz = fazBoy.y;
        alfa = smoothstep(0., .19, yas) * (1. - smoothstep(.33, 1., yas));
        vec4 mvPosition = modelViewMatrix * vec4(merkez, 1.);
        float s = mix(.18, .56, yas) * fazBoy.x * length(modelViewMatrix[0].xyz);
        mvPosition.xy += sekil * vec2(s, s * 1.12);
        gl_Position = projectionMatrix * mvPosition;
        #include <fog_vertex>
      }`,
    fragmentShader: `
      #include <fog_pars_fragment>
      varying vec2 sekil;
      varying float alfa, faz;
      void main() {
        float n = sin(sekil.x * 7. + sekil.y * 3. + faz * 15.)
                * cos(sekil.y * 6. - sekil.x * 4. + faz * 8.);
        float d = length(sekil) + .125 * n;
        vec3 renk = mix(vec3(.065, .057, .081), vec3(.205, .169, .209),
                        clamp(.5 - .32 * sekil.y + .14 * n, 0., 1.));
        gl_FragColor = vec4(renk, alfa * (.31 + .08 * n) * (1. - smoothstep(.03, .94, d)));
        #include <tonemapping_fragment>
        #include <colorspace_fragment>
        #include <fog_fragment>
      }`
  });
  mesh(dumanGeo, duman, false).frustumCulled = false;

  function temaUygula(tema = {}) {
    lav.uniforms.kor.value.set(tema.vurgu1 || '#ff6a3d');
    lav.uniforms.cekirdek.value.set(tema.vurgu2 || '#ffd166');
    ton.set(tema.vurgu1 || '#ff6a3d').multiplyScalar(.58);
    isiklar[0].renk = '#' + ton.getHexString();
  }

  function guncelle(zamanSn) {
    lav.uniforms.t.value = duman.uniforms.t.value = zamanSn;
    isiklar[0].guc = 10 + 1.1 * Math.sin(zamanSn * 2.1) + .48 * Math.sin(zamanSn * 5.3 + .4);
  }

  function yokEt() {
    grup.removeFromParent();
    kumeler.dispose();
    nesneler.forEach(nesne => nesne.geometry.dispose());
    bazalt.map.dispose();
    bazalt.normalMap?.dispose();
    bazalt.dispose();
    lav.dispose();
    duman.dispose();
    grup.clear();
  }

  const nesneler = grup.children.slice();
  temaUygula(secenekler.tema);
  guncelle(0);
  return { grup, isiklar, odakKonumu, guncelle, temaUygula, yokEt };
}
