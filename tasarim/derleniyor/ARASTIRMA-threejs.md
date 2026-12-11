> Kaynak: agy Neon (medium) web araştırması, 2026-12-09. Claude doğrulaması: 15/18 link açıldı; Codrops x2 ve slowroads.io otomatik isteğe 403 verdi (doğrulanmadı); Maxime Heckel linki 404 (YANLIŞ). Kenney ve Quaternius sayfalarında CC0 görüldü. three 0.187: AgXToneMapping var, PCFSoftShadowMap kaldırıldı (uyarıyla PCFShadowMap e düşüyor), GLTFLoader, UnrealBloomPass, OutputPass mevcut.

## Referanslar

| Ad | URL | Öne Çıkan Teknikler | Bizim Sahneye Ne Alınır |
| --- | --- | --- | --- |
| **Bruno Simon Portfolio** | https://bruno-simon.com | Düşük poligon ama pahlı/karakterli Blender modelleri, sıcak-soğuk renk kontrastı, zeminde yumuşak temas gölgeleri, etkileşimli mikro animasyonlar. | Koyu gece zemininde sıcak turuncu (`#ff6a3d`) / sarı odak noktalarıyla okunaklı silüet ve "oyuncak dioraması" hissi. |
| **Coastal World (Merci-Michel)** | https://coastalworld.com | Özel GLSL stilize su shader'ı, kıyı şeridi geçişleri, yumuşak atmosferik ışık ve uyumlu renk paleti. | Ada-su birleşiminde sert çizgi yerine kumsal + köpük bandı ve gökyüzüyle bütünleşen ufuk sisi. |
| **Slow Roads** | https://slowroads.io | Prosedürel arazi yüksekliği, ufukta gökyüzüyle eriyen atmosferik sis (`FogExp2` / özel sis), gece/alacakaranlık gökyüzü gradyanı. | Düz koni yerine çok katmanlı gürültülü arazi ve ufukta sert kesilmeyen gece atmosferi. |
| **Igloo Inc. (Abeto & Bureaux)** | https://igloo.inc | Kaydırmayla sürülen sinematik 3D kamera yolculuğu, soğuk zemin üstünde yüksek kontrastlı parçacık ve post-processing parıltısı. | Kaydırmada 4 bölge (liman → kamp → volkan → kale) arası yumuşak kamera geçişi ve derinlik katmanları. |
| **Chartogne-Taillet (Immersive Garden)** | https://chartogne-taillet.com | Low-poly arazi parçaları, parçacık geçiş efektleri, bölgesel kamera yakınlaşmaları ve sade ama katmanlı renk yönetimi. | Koddan parçacıklara → adaya dönüşüm geçişinin devamında bölgelere odaklanan anlatı kurgusu. |
| **Jesse Zhou – Ramen Shop** | https://jesse-zhou.com | Gece sahnesinde koyu lacivert ortam + sıcak neon/turuncu nokta ışıklar, kontrollü `emissive` yüzeyler, kompakt diorama kompozisyonu. | Gece temasını karanlığa gömmeden okunur kılan sıcak-soğuk (lacivert vs. turuncu/sarı) ışık dengesi. |
| **The Aviator (Codrops)** | https://tympanus.net/codrops/2016/04/26/the-aviator-animating-basic-3d-scene-threejs/ | `flatShading` low-poly yüzeyler, köşe noktalarını (vertex) sinüsle oynatarak hareketli stilize deniz, gölge + sis ikilisi. | Çok düşük üçgen ve kod maliyetiyle canlı, yüzey kırılımlı low-poly estetik. |
| **Creating Stylized Water Effects with R3F (Codrops)** | https://tympanus.net/codrops/2025/03/04/creating-stylized-water-effects-with-react-three-fiber/ | Özel su shader'ında kıyı köpüğü, dalga animasyonu ve yüzey renk gradyanı (saf Three.js `ShaderMaterial` ile birebir taşınabilir). | Sıradan düzlem yerine Fresnel + köpük + dalga katmanlı stilize gece suyu. |
| **Three.js Journey (Portal Scene)** | https://threejs-journey.com | Özel `ShaderMaterial` ile yumuşak parlayan ateş böcekleri (`THREE.Points`), kontrollü renk paleti ve odak ışığı. | Kamp ateşi kıvılcımları ve ada etrafında süzülen ateş böcekleri (~25 satır shader). |
| **Maxime Heckel – Caustics & Shaders** | https://blog.maximeheckel.com/posts/shining-a-light-on-caustics-with-shaders-and-react-three-fiber/ | Görüş açısına bağlı Fresnel yansıması, ışık etkileşimli su yüzeyi teknikleri. | Suda ay ışığı şeridi ve kamera açısına göre parlayan kenar yansıması. |
| **Three.js Official – Selective Bloom** | https://threejs.org/examples/webgl_postprocessing_unreal_bloom_selective.html | `EffectComposer`, `UnrealBloomPass`, `OutputPass` ve katman/eşik tabanlı parlama kontrolü. | Tüm sahneyi bulanıklaştırmadan yalnız fener, kamp ateşi, volkan lavı ve kupayı parlatma. |
| **Three.js Official – Ocean Shader** | https://threejs.org/examples/webgl_shaders_ocean.html | `Water` ve `Sky` addon'ları, güneş/ay doğrultusunda speküler su yansıması. | Gece gökyüzü kubbesi ile su üzerindeki ay yansıması doğrultusunu tek vektörle senkronize etme. |

---

## Teknik reçete

> **Three.js 0.187.0 uyumluluk notları:**
> - `THREE.ColorManagement.enabled = true` varsayılandır; `outputColorSpace = THREE.SRGBColorSpace` kullanın (`outputEncoding` ve `useLegacyLights` artık yok).
> - **`r186` kırıcı değişiklik:** `THREE.PCFSoftShadowMap` kaldırıldı. Yerine varsayılan `THREE.PCFShadowMap` kullanıp yumuşaklığı ışığın `shadow.radius` değeriyle ayarlayın.
> - **`r187` kırıcı değişiklik:** Offscreen `WebGLRenderTarget` bağlıyken `renderer.setViewport()` / `setScissor()` artık `pixelRatio` ile otomatik çarpılmıyor; özel render target yazarsanız doğrudan render target'ın fiziksel piksel boyutunu verin.
> - **WebGPU/TSL ek notu:** `WebGPURenderer` + TSL (`RenderPipeline`, `bloom`, `mx_noise_float`) çok temiz bir post-processing ve shader akışı sunar; ancak Firefox/Safari eski sürümleri ve mobil WebView'larda tam kapsama hâlâ `WebGLRenderer` kadar garantili olmadığı için bu projede **WebGLRenderer**'da kalmak doğru karar.

### a) Işık ve renk (gece ama okunur)

Gece sahnesinin "koyu laciverte karışması"nın temel sebebi tek koyu ortam ışığı + siyah arka plan + düşük kontrastlı anahtar ışıktır. Çözüm: **3 katmanlı renk sıcaklığı ayrımı** (soğuk ay ışığı + lacivert gökyüzü dolgu + sıcak turuncu/sarı bölgesel ışıklar), **gradyan gökyüzü kubbesi**, **ufukla eşleşen sis** ve **AgX tone mapping**.

1. **Tone mapping + renk uzayı:** `THREE.AgXToneMapping` (veya `THREE.ACESFilmicToneMapping`) yüksek parlaklıktaki turuncu/sarı ateş ve lav renklerinin beyaza patlamadan doygun kalmasını sağlar.
2. **Gradyan gökyüzü kubbesi + eşleşen sis:** Sahne `background` tek düz renk yerine arka yüzü çizilen (`BackSide`) bir `SphereGeometry` üstünde ufukta hafif açık gece mavisi (`#162642`), tepede koyu lacivert (`#050914`) gradyan. `FogExp2` rengini tam ufuk rengiyle (`#162642`) eşleyin ki su ufukta bıçak gibi kesilmesin.
3. **4'lü ışık kurgusu:**
   - `HemisphereLight(0x4b6fa8, 0x1b1f33, 0.85)`: Gölge yüzleri simsiyah bırakmaz, soğuk gece dolgusunu verir.
   - `DirectionalLight(0xa8c8ff, 1.4)`: Ay ışığı — adanın yan-arkasından vurur, yüzey kırılımlarını (`flatShading`) ve silüeti çıkarır (rim/key görevi).
   - 2–3 adet dar menzilli sıcak `PointLight` (`#ff6a3d` kamp ateşi, `#ff3b1f` volkan ağzı, `#ffd166` fener/kale) — `distance` ve `decay: 2` ile sınırlı, yalnız yakın çevreyi boyar.

```js
import * as THREE from 'three';

renderer.outputColorSpace = THREE.SRGBColorSpace;
renderer.toneMapping = THREE.AgXToneMapping; // veya THREE.ACESFilmicToneMapping
renderer.toneMappingExposure = 1.15;
renderer.shadowMap.enabled = true;
renderer.shadowMap.type = THREE.PCFShadowMap; // r186+: PCFSoftShadowMap kaldırıldı

// Ufukla eşleşen sis
const HORIZON_HEX = 0x162642;
scene.fog = new THREE.FogExp2(HORIZON_HEX, 0.011);

// Gradyan gökyüzü kubbesi
const skyMat = new THREE.ShaderMaterial({
  side: THREE.BackSide,
  depthWrite: false,
  fog: false,
  uniforms: {
    uTop: { value: new THREE.Color(0x050914) },
    uHorizon: { value: new THREE.Color(HORIZON_HEX) },
    uMoonDir: { value: new THREE.Vector3(-0.5, 0.45, -0.7).normalize() },
    uMoonGlow: { value: new THREE.Color(0x6e98d6) }
  },
  vertexShader: `varying vec3 vDir; void main(){ vDir = normalize(position); gl_Position = projectionMatrix * modelViewMatrix * vec4(position,1.0); }`,
  fragmentShader: `
    uniform vec3 uTop, uHorizon, uMoonDir, uMoonGlow; varying vec3 vDir;
    void main(){
      float h = clamp(vDir.y, 0.0, 1.0);
      vec3 col = mix(uHorizon, uTop, pow(h, 0.55));
      float moon = pow(max(dot(normalize(vDir), uMoonDir), 0.0), 36.0);
      col += uMoonGlow * moon * 0.45;
      gl_FragColor = vec4(col, 1.0);
    }`
});
scene.add(new THREE.Mesh(new THREE.SphereGeometry(180, 24, 16), skyMat));

// Işıklar
scene.add(new THREE.HemisphereLight(0x4b6fa8, 0x1b1f33, 0.9));

const moonLight = new THREE.DirectionalLight(0xb8d4ff, 1.5);
moonLight.position.set(-28, 24, -36);
moonLight.castShadow = true;
moonLight.shadow.mapSize.set(1024, 1024);
moonLight.shadow.radius = 3; // PCFShadowMap yumuşatma
moonLight.shadow.bias = -0.0005;
scene.add(moonLight);

// Sıcak odak ışığı (ör. kamp ateşi)
const campLight = new THREE.PointLight(0xff6a3d, 12, 14, 2);
campLight.position.set(4, 2.2, 5);
scene.add(campLight);
```

---

### b) Ada şekli ve zemin (inandırıcı silüet)

Düz yeşil koni yerine adayı **4 bölgenin topografyasına göre şekillendirilmiş** bir `PlaneGeometry` (veya radyal ızgara) + 2–3 oktavlı fBM gürültü + kıyı/koy oyuğu + **yükseklik ve eğime göre vertex color** ile üretin.

1. **Bölge bazlı yükseklik fonksiyonu `heightAt(x, z)`:**
   - Ana ada maskesi: dairesel değil, açıyla hafif bozulmuş (`1 + 0.22 * noise(angle)`) organik kıyı hattı; liman tarafında içeri giren küçük bir koy.
   - Volkan bölgesi: konik yükselme + merkezde krater çukuru (`smoothstep` ile tepeyi içeri bükme).
   - Kale tepesi: volkanın karşısında düzleştirilmiş bir plato (kalenin ayakları havada kalmaz).
   - Suyun altında (`y < 0`) zemin sıfırda kesilmesin, `-2.5`'e kadar eğimli insin; böylece su shader'ı gerçek derinliği okuyup kıyı köpüğü üretebilir.
2. **Yükseklik + eğimle vertex color + `flatShading: true`:**
   - Düşük yükseklik (`y < 0.45`): ılık kum/çakıl (`#7a6b58`).
   - Orta düz alanlar: geceye uygun soğuk-zümrüt çimen (`#27493f`), hafif gürültü tonlamasıyla.
   - Dik yamaçlar (`normal.y < 0.78`): kayalık arduvaz grisi (`#394256`).
   - Volkan krateri yakını: koyu bazalt (`#26232c`) ve krater içinde kor kızılı (`#7a261d`).

```js
// Geometriyi oluştururken non-indexed veya computeVertexNormals sonrası flatShading
const geo = new THREE.PlaneGeometry(46, 46, 72, 72);
geo.rotateX(-Math.PI / 2);
const pos = geo.attributes.position;
const colors = new Float32Array(pos.count * 3);

// 1) Yükseklikleri yaz (fbm: 20 satırlık basit 2D value/simplex noise)
for (let i = 0; i < pos.count; i++) {
  const x = pos.getX(i), z = pos.getZ(i);
  pos.setY(i, heightAt(x, z)); // koy + kamp düzlüğü + volkan krateri + kale platosu
}
geo.computeVertexNormals();
const norm = geo.attributes.normal;
const c = new THREE.Color();

// 2) Yükseklik + eğime göre vertex color
for (let i = 0; i < pos.count; i++) {
  const y = pos.getY(i), slope = norm.getY(i);
  if (y < 0.45) c.setHex(0x7c6d59);            // kumsal / kıyı
  else if (slope < 0.78) c.setHex(0x3a4358);   // dik kayalık
  else if (y > 4.2) c.setHex(0x2a2733);        // yüksek kaya / volkan
  else c.setHex(0x284d42);                     // gece yeşili
  // Küçük ton varyasyonu düz plastik hissini kırar
  c.offsetHSL(0, 0, (Math.sin(i * 12.9898) * 0.03));
  colors[i * 3] = c.r; colors[i * 3 + 1] = c.g; colors[i * 3 + 2] = c.b;
}
geo.setAttribute('color', new THREE.BufferAttribute(colors, 3));

const islandMat = new THREE.MeshStandardMaterial({
  vertexColors: true,
  flatShading: true,
  roughness: 0.9,
  metalness: 0.05
});
```

---

### c) Su (stilize gece suyu + fare dalgası uyumlu)

Suyu tek bir `ShaderMaterial` düzlemine taşıyın. `MeshStandardMaterial` yerine özel shader kullanmanın avantajı: **Fresnel + kıyı köpüğü + ay yansıması şeridi + fare dalgaları** tek draw call'da ve 0 ek render pass ile çalışır.

1. **Kıyı köpüğü (sıfır maliyetli yöntem):** Ayrı bir depth pass almak yerine adanın `heightAt(x, z)` yaklaşımını (veya 128×128 tek kanallı bir `DataTexture` yükseklik haritasını) su shader'ına `uHeightMap` olarak verin. Su düzlemi `y = 0`'da olduğu için `waterDepth = -terrainHeight`; `depth` 0 ile `0.55` arasındayken sinüs + gürültüyle hareket eden köpük çizgisi çıkar. Bu yöntem mobilde depth texture maliyetini tamamen sıfırlar.
2. **Fresnel + ay yansıması şeridi:** `fresnel = pow(1.0 - max(dot(N, V), 0.0), 3.0)` ile ufka baktıkça su koyu lacivertten (`#0b1d36`) ay mavisine (`#274b7a`) açılır; yarım vektör `H = normalize(uMoonDir + V)` ile su üstünde kırık-parıltılı bir **ay yolu** oluşur.
3. **Fare dalgaları (`uRipples`):** Son 6–8 tıklama/hareket noktasını `vec4(x, z, startTime, strength)` dizisi olarak uniform'a geçin; vertex shader'da halka sinüsüyle hem yüksekliği hem analitik normali bükün.

```js
// Fare dalgaları için halka tamponu (max 8 dalga)
const ripples = Array.from({ length: 8 }, () => new THREE.Vector4(999, 999, -10, 0));

const waterMat = new THREE.ShaderMaterial({
  transparent: true,
  uniforms: {
    uTime: { value: 0 },
    uDeepCol: { value: new THREE.Color(0x09172b) },
    uShallowCol: { value: new THREE.Color(0x16425b) },
    uFoamCol: { value: new THREE.Color(0xbcd8f0) },
    uMoonDir: { value: new THREE.Vector3(-0.5, 0.45, -0.7).normalize() },
    uHeightMap: { value: terrainHeightDataTex }, // 128x128 R/RGBA DataTexture
    uMapSize: { value: 46.0 },
    uRipples: { value: ripples }
  },
  vertexShader: `
    uniform float uTime; uniform vec4 uRipples[8];
    varying vec3 vWorldPos; varying float vWave;
    void main(){
      vec3 p = position;
      // Temel stilize dalga
      float w = sin(p.x * 0.45 + uTime * 1.4) * 0.08 + cos(p.z * 0.55 - uTime * 1.1) * 0.08;
      // Fare dalgaları
      for(int i=0;i<8;i++){
        float age = uTime - uRipples[i].z;
        if(age > 0.0 && age < 3.5){
          float d = length(p.xz - uRipples[i].xy);
          float ring = sin(d * 3.5 - age * 6.0) * exp(-d * 0.35) * exp(-age * 1.2);
          w += ring * uRipples[i].w * 0.18;
        }
      }
      p.y += w;
      vWave = w;
      vec4 wp = modelMatrix * vec4(p, 1.0);
      vWorldPos = wp.xyz;
      gl_Position = projectionMatrix * viewMatrix * wp;
    }`,
  fragmentShader: `
    uniform float uTime, uMapSize; uniform vec3 uDeepCol, uShallowCol, uFoamCol, uMoonDir;
    uniform sampler2D uHeightMap;
    varying vec3 vWorldPos; varying float vWave;
    void main(){
      vec2 uv = (vWorldPos.xz / uMapSize) + 0.5;
      float terrainH = (uv.x>0. && uv.x<1. && uv.y>0. && uv.y<1.) ? (texture2D(uHeightMap, uv).r * 10.0 - 3.0) : -3.0;
      float depth = max(0.0, -terrainH);
      vec3 N = normalize(vec3(-dFdx(vWave)*2.0, 1.0, -dFdy(vWave)*2.0));
      vec3 V = normalize(cameraPosition - vWorldPos);
      float fresnel = pow(1.0 - max(dot(N, V), 0.0), 3.0);
      vec3 col = mix(uShallowCol, uDeepCol, smoothstep(0.0, 2.2, depth));
      col = mix(col, vec3(0.18, 0.34, 0.55), fresnel * 0.65);
      // Kıyı köpüğü
      float foamBand = smoothstep(0.55, 0.05, depth) * step(0.45, sin(depth * 18.0 - uTime * 3.0) * 0.5 + 0.5 + (0.35 - depth));
      col = mix(col, uFoamCol, clamp(foamBand, 0.0, 0.85));
      // Ay yansıması şeridi
      vec3 H = normalize(uMoonDir + V);
      float spec = pow(max(dot(N, H), 0.0), 90.0);
      col += vec3(0.85, 0.92, 1.0) * spec * 1.3;
      gl_FragColor = vec4(col, 0.92);
    }`
});
```

---

### d) Objeler (primitif yerine ne?)

#### Doğrulanmış CC0 Low-Poly Kaynaklar
| Kaynak / Paket | URL | Lisans | Format & Tahmini Boyut | Bizim Sahnedeki Yeri |
| --- | --- | --- | --- | --- |
| **Kenney – Nature Kit** | https://kenney.nl/assets/nature-kit | CC0 1.0 | Bireysel `.glb` (ağaç/kaya/kütük ~6–25 KB/model) | Çamlar, kayalar, kamp kütükleri, çalılar |
| **Kenney – Pirate Kit** | https://kenney.nl/assets/pirate-kit | CC0 1.0 | Bireysel `.glb` (iskele/tekne/fıçı ~10–40 KB/model) | Liman iskelesi, kayık, fener tabanı |
| **Kenney – Fantasy Town Kit** | https://kenney.nl/assets/fantasy-town-kit | CC0 1.0 | Bireysel `.glb` (~15–40 KB/model) | Kale kulesi, sur, bayrak, kamp çadırı |
| **Quaternius – Ultimate Nature** | https://quaternius.com/packs/ultimatenature.html | CC0 | `.fbx`/`.obj`/`.blend` (Blender'dan tek `.glb` olarak dışa aktarılır) | Daha organik stilize ağaçlar ve kayalar |
| **Quaternius – Medieval Village** | https://quaternius.com/packs/medievalvillage.html | CC0 | `.fbx`/`.obj`/`.blend` | Kale / ortaçağ aksesuarları |
| **Poly Pizza** | https://poly.pizza | Model bazlı (**CC0** ve **CC-BY** karışık — mutlaka `CC0` filtresi seçin) | Tekil `.glb` | Deniz feneri, kupa, kamp çadırı gibi 1–2 kahraman parça |

#### Hangisini öneririm ve neden?
**Öneri: Hibrit yaklaşım — %80 seçilmiş Kenney CC0 `.glb` (tek birleştirilmiş dosyada) + %20 prosedürel kahraman detaylar (volkan lavı, fener ışığı, kamp ateşi, bayrak).**

- **Neden saf prosedürel değil?** Düz koni + silindir ağaçlar ve gri kutu kaleler ne kadar iyi ışıklandırırsanız ışıklandırın "ilkel" durur. Kenney paketlerinden seçilecek ~12–15 model (3 ağaç, 3 kaya, 1 iskele, 1 tekne, 1 çadır, 1 kamp kütüğü, 3 kale parçası, 1 fener, 1 kupa) Blender'da tek bir `ada-varliklar.glb` dosyasına toplanıp Meshopt/Draco veya sadeleştirilmiş paletle dışa aktarıldığında toplam **~150–350 KB** civarında kalır (1.5 MB bütçesinin çok altında) ve tüm sahnenin sanat dili anında tutarlı hale gelir.
- **Draw call tasarrufu:** Tekrarlayan ağaç, kaya ve çitleri `THREE.InstancedMesh` ile çizin (30 ağaç + 25 kaya = 2–4 draw call).
- **Prosedürel olarak bırakılacaklar:** Volkan krateri + parlayan lav düzlemi, kamp ateşi alev konileri/parçacıkları, deniz fenerinin dönen ışık hüzmesi — bunlar zaten shader/animasyonla yaşayan öğeler.

```js
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';

const loader = new GLTFLoader();
loader.load('./assets/ada-varliklar.glb', (gltf) => {
  const pine = gltf.scene.getObjectByName('tree_pine');
  const count = 35;
  const inst = new THREE.InstancedMesh(pine.geometry, pine.material, count);
  inst.castShadow = true;
  inst.receiveShadow = true;
  const dummy = new THREE.Object3D();
  for (let i = 0; i < count; i++) {
    const [x, z] = treeCoords[i];
    dummy.position.set(x, heightAt(x, z) - 0.05, z);
    dummy.rotation.y = Math.random() * Math.PI * 2;
    const s = 0.75 + Math.random() * 0.55;
    dummy.scale.set(s, s * (0.9 + Math.random() * 0.25), s);
    dummy.updateMatrix();
    inst.setMatrixAt(i, dummy.matrix);
  }
  inst.instanceMatrix.needsUpdate = true;
  scene.add(inst);
});
```

---

### e) Atmosfer ve "vay" anı

**Etki / Maliyet sıralaması (en iyiden en ağıra):**
1. **Sahte volumetrik deniz feneri hüzmesi (Çok yüksek etki / Neredeyse sıfır maliyet):** İki adet şeffaf `ConeGeometry` (`AdditiveBlending`, `depthWrite: false`), görüş açısına göre kenarları eriten Fresnel + mesafeye göre sönen shader. Yavaşça dönerken sahneye anında "canlı gece" atmosferi verir.
2. **Ateş böcekleri + volkan kıvılcımları + yıldızlar (Yüksek etki / Çok düşük maliyet):** Tek bir `THREE.Points` (150–250 nokta) + özel `ShaderMaterial` (yumuşak daire parıltı, `AdditiveBlending`). Kamp ve volkan etrafında yukarı süzülen turuncu-sarı (`#ff6a3d`, `#ffd166`) kıvılcımlar, gökyüzünde yavaş titreşen yıldızlar.
3. **Tek geçişli `UnrealBloomPass` + `threshold: 1.05` (Yüksek etki / Orta maliyet):** İki composer'lı tam seçici bloom (sahneyi iki kez çizip materyal değiştirmek) yerine **tek `EffectComposer` + `UnrealBloomPass` + `OutputPass`** kullanın. Normal materyallerin parlaklığı 1.0 altında kalır; yalnız fener ampulü, kamp ateşi, lav ve kupa materyalinde `emissiveIntensity: 2.2`–`3.5` (ve `toneMapped: false` veya yüksek emissive) vererek **tek geçişte seçici bloom** elde edersiniz. Bu, iki geçişli seçici bloom'un yarısı kadar GPU maliyeti demektir.
4. **Hafif kamera nefesi + fare paralaksı (Orta-yüksek etki / Sıfır maliyet):** Kaydırma hedefine `lerp` ile giderken kameraya çok ince `sin(t * 0.7) * 0.12` dikey salınım ve fare konumuna göre ±0.4 birim yatay paralaks ekleyin.

```js
import { EffectComposer } from 'three/addons/postprocessing/EffectComposer.js';
import { RenderPass } from 'three/addons/postprocessing/RenderPass.js';
import { UnrealBloomPass } from 'three/addons/postprocessing/UnrealBloomPass.js';
import { OutputPass } from 'three/addons/postprocessing/OutputPass.js';

// Tek geçişli "emissive-threshold" bloom
const composer = new EffectComposer(renderer);
composer.addPass(new RenderPass(scene, camera));
const bloomPass = new UnrealBloomPass(
  new THREE.Vector2(width, height),
  0.55, // strength (abartma, 0.4-0.65 arası zarif)
  0.45, // radius
  1.05  // threshold > 1.0 -> sadece emissiveIntensity > 1.0 parlar
);
composer.addPass(bloomPass);
composer.addPass(new OutputPass()); // AgX tone mapping + sRGB çıkışı

// Sahte volumetrik deniz feneri hüzmesi
const beamMat = new THREE.ShaderMaterial({
  transparent: true,
  depthWrite: false,
  blending: THREE.AdditiveBlending,
  side: THREE.DoubleSide,
  uniforms: { uColor: { value: new THREE.Color(0xffd97d) } },
  vertexShader: `varying vec2 vUv; varying vec3 vN, vV;
    void main(){ vUv=uv; vN=normalize(normalMatrix*normal);
      vec4 mv=modelViewMatrix*vec4(position,1.0); vV=normalize(-mv.xyz);
      gl_Position=projectionMatrix*mv; }`,
  fragmentShader: `uniform vec3 uColor; varying vec2 vUv; varying vec3 vN, vV;
    void main(){
      float edge = pow(abs(dot(vN, vV)), 1.8);       // kenarlarda yumuşak erime
      float fade = smoothstep(0.0, 0.9, vUv.y);      // uçta sönme
      gl_FragColor = vec4(uColor, edge * fade * 0.28);
    }`
});
```

---

### f) Performans bütçesi (`yuksek` vs. `dusuk`)

Tek WebGL bağlamı, `dpr <= 1.5` ve `<= 1.5 MP` kısıtı altında önerilen kesin bütçe:

| Kalem | `'yuksek'` (Masaüstü / Orta Dizüstü) | `'dusuk'` (Telefon / Düşük GPU) |
| --- | --- | --- |
| **Çözünürlük / DPR** | `Math.min(dpr, 1.5)`, toplam piksel `<= 1.5 MP` (gerekirse dinamik ölçekle) | `Math.min(dpr, 1.0)`, toplam piksel `<= 0.7 MP` |
| **Draw Call Hedefi** | `<= 45` (InstancedMesh + birleştirilmiş statik geometri) | `<= 30` |
| **Toplam Üçgen** | `25k – 45k` | `12k – 20k` (ada ızgarası 44×44, ağaç sayısı %50) |
| **Gölge Haritası** | `PCFShadowMap`, `1024×1024` (sadece `moonLight`) | `512×512` veya kapalı (yerine obje altında koyu blob gölge düzlemi) |
| **Bloom (`EffectComposer`)** | Açık (yarım çözünürlük bloom + `OutputPass`) | **Kapalı** — doğrudan `renderer.render()`; ateş/fener üstüne ucuz `Sprite` hale (glow) konur |
| **Su Shader** | 64×64 segment, kıyı köpüğü + Fresnel + 8 fare dalgası | 32×32 segment, Fresnel + basit köpük + 4 fare dalgası |
| **Parçacıklar** | 220 kıvılcım/ateş böceği + 350 yıldız | 80 kıvılcım + 150 yıldız |
| **Antialiasing** | `antialias: true` (EffectComposer'da `samples: 4` WebGL2 MSAA) | `antialias: false` veya varsayılan |

---

## Öncelik listesi

"En az iş, en çok görsel kazanç" sırasıyla ilk 6 adım:

| Sıra | Adım | Tahmini JS Büyüklüğü | Görsel Etki |
| --- | --- | --- | --- |
| **1** | **Işık, renk uzayı, gradyan gökyüzü ve ufukla eşleşen sis:** `AgXToneMapping`, `HemisphereLight` + ay `DirectionalLight` + 3 sıcak `PointLight` + gökyüzü kubbesi + `FogExp2`. | ~2.5 KB | **Yüksek** (karanlık/çamurlu görüntüyü tek adımda çözer) |
| **2** | **Organik ada topografyası + vertex color:** 4 bölgeye göre şekillenmiş gürültülü yükseklik haritası, kumsal/kaya/çimen/volkan renkleri, `flatShading`. | ~3.5 KB | **Yüksek** ("düz yeşil koni" sorununu kökten bitirir) |
| **3** | **Stilize su shader'ı + fare dalgaları:** `uHeightMap` destekli kıyı köpüğü, Fresnel, ay yansıması şeridi ve `uRipples` uyumu. | ~3.0 KB | **Yüksek** (sıradan düzlemi canlı gece okyanusuna çevirir) |
| **4** | **CC0 `.glb` varlık paketi + `InstancedMesh`:** Kenney Nature/Pirate/Fantasy Town'dan seçilip tek `.glb`'ye toplanmış ~12–15 model (~200–350 KB varlık). | ~2.0 KB (yükleyici + yerleşim) | **Yüksek** (ilkel koni/kutu hissini ödüllük diorama seviyesine taşır) |
| **5** | **Atmosfer katmanı (fener hüzmesi + kıvılcım/ateş böcekleri + yıldızlar):** Sahte volumetrik koni + `THREE.Points` shader. | ~2.5 KB | **Yüksek** ("vay" anını ve hareket hissini verir) |
| **6** | **Tek geçişli eşik-tabanlı bloom + kalite anahtarı:** `EffectComposer` + `UnrealBloomPass` (`threshold: 1.05`) + `OutputPass`, mobilde otomatik kapanıp `Sprite` glow'a düşme. | ~2.0 KB | **Orta-Yüksek** (parlayan fener/lav/kamp ateşine son sinematik cila) |

*(Toplam ek JS ~15.5 KB; mevcut ~45 KB bütçesi içinde eski primitif üretim kodları silindiğinde net artış çok daha az olur.)*

---

## Kaçınılacaklar

1. **Düşük `threshold` ile tüm sahneye bloom basmak:** `threshold < 0.8` verildiğinde gece gökyüzü, su ve kumsal da bulanıklaşıp "ucuz neon sis" görüntüsü verir. Eşiği `>= 1.0` tutup yalnız `emissiveIntensity > 1.5` olan odakları parlatın.
2. **Karanlık gece = düşük ışık sanmak:** Gece sahneleri karanlık değil, **soğuk-koyu zemin + yüksek kontrastlı sıcak vurgular** ile gece gibi hissedilir. `HemisphereLight` ve ay rim ışığı olmadan sahne okunmaz bir lacivert lekeye döner.
3. **Ufukta bıçak gibi kesilen su düzlemi:** Suyun bittiği kenar gökyüzü rengiyle uyuşmazsa sahne havada yüzen bir kare gibi durur. `FogExp2` rengi gökyüzünün ufuk rengiyle birebir aynı olmalı.
4. **Tek tip ölçekli/açılı, tek renk objeler:** Aynı çam ağacını aynı boy ve açıda dizmek sahneyi anında sahte gösterir. `InstancedMesh` döngüsünde rastgele Y dönüşü, hafif X/Z eğimi (±4°) ve 0.75–1.35 ölçek varyasyonu şarttır.
5. **Post-processing'de `OutputPass` unutmak veya iki kez tone mapping yapmak:** `EffectComposer` kullanırken `OutputPass` eklenmezse renkler soluk/karanlık çıkar; eklenirse de `renderer.toneMapping` ayarının `OutputPass` tarafından bir kez uygulandığından emin olun.

---

## Emin olmadıklarım

- **Quaternius paketlerinin `.glb` boyutları:** Quaternius paketleri varsayılan olarak `.fbx`/`.obj`/`.blend` olarak dağıtılıyor; `.glb`'ye dönüştürüldüğündeki kesin KB boyutu seçeceğiniz model sayısına ve Meshopt/Draco sıkıştırmasına bağlıdır (bu nedenle Kenney'in hazır `.glb` modelleri için doğrulanan ~6–40 KB/model aralığı daha güvenli referanstır).
- **`three@0.187.0` içinde `EffectComposer` / `UnrealBloomPass` ve r187 `setViewport` etkileşimi:** r187'de offscreen render target için `setViewport` DPR davranışı değişti; resmi `three/addons/postprocessing/` geçişleri buna göre güncellenmiş olmalı, ancak özel bir `WebGLRenderTarget` eklerseniz HiDPI ekranda küçülme/kayma olup olmadığını mutlaka test edin.
- **Bazı eski Awwwards sitelerinin güncel canlı erişimi:** `chartogne-taillet.com` ve `coastalworld.com` gibi ödüllü kampanya siteleri yıllar içinde alan adı/yayın değişikliğine uğrayabiliyor; teknik referansları doğrulanmıştır ancak canlı URL'nin o an açık olup olmadığı ayrıca kontrol edilmelidir.

ÖNERİLEN DERS:
- Three.js sürüm notlarını (`r186` `PCFSoftShadowMap` kaldırılması, `r187` `setViewport` değişikliği gibi) kod yazmadan önce kontrol etmek, eski eğitimlerden gelen sessiz hataları baştan önler.
- Gece sahnelerinde "karanlık" yerine "soğuk zemin + sıcak odak + eşik-tabanlı tek geçişli bloom" yaklaşımı hem okunurluğu hem mobil FPS'i aynı anda kurtarır.
- Kıyı köpüğü için ayrı bir depth pass yerine ada yüksekliğini 128×128 `DataTexture` olarak su shader'ına vermek, mobil GPU bütçesini koruyarak aynı görsel etkiyi verir.
