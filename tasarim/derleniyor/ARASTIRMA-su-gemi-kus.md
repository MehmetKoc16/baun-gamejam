> Kaynak: agy Neon (medium) web araştırması, 2026-12-09. Claude doğrulaması: 11 linkin 8'i açıldı; threejs.org/examples/webgl_water.html 404 (YANLIŞ); kenney.nl ve Codrops otomatik isteğe 403 (kenney CC0 önceki araştırmada doğrulandı). jbouny/fft-ocean MIT, 353 yıldız, son güncelleme 2015; squall01337/abyssal-ocean MIT, 61 yıldız.

## Su (teknikler tablosu + kod iskeletleri)

Mevcut yapın (tek `ShaderMaterial`, arazi yüksekliği `DataTexture`, Schlick Fresnel, gökyüzü gradyan yansıması, kıyı köpüğü, ay parıltı yolu, 8 noktalı fare halkası) zaten güçlü bir temel. Bunun üstüne **etki/maliyet** sırasıyla (en yüksek kazançtan en pahalıya) uygulanabilir teknikler:

| Sıra | Teknik | Ne kazandırır? | Three.js / GLSL yaklaşımı | Yaklaşık maliyet | Telefonda (`dusuk`) |
|---|---|---|---|---|---|
| 1 | **Gerstner (trochoidal) dalgalar (4–8 dalga)** | Düzlem statik görünümünü kırar; kıyı çizgisi ve ufuk silüeti gerçekten kabarır, analitik türevle doğru dalga eğimi (normal) verir. | Vertex shader'da 4–6 yönlü Gerstner toplamı + analitik `tangent`/`binormal` → `cross` ile normal; fragment gürültüsü bunun üstüne mikro detay olarak eklenir. | Çok düşük (vertex başına ~30–50 ALU, 0 ek draw call) | **Açık** (mobilde 3–4 dalga, masaüstünde 6–8 dalga) |
| 2 | **Anizotropik ay ışığı parıltısı (glitter path)** | Gece sahnesinin en belirgin su imzası: ayın suya vuran yansıması kameraya doğru uzun, kırık ışık sütunu oluşturur; `bloom` (eşik 1.0) ile parlar. | Fragment'ta GGX / anizotropik specular (görüş düzleminde uzatılmış roughness: `ax ≠ ay`) + mikro normal sapması. | Çok düşük (~10–15 ALU/piksel) | **Açık** (bloom kapalıyken de net okunur) |
| 3 | **Uzaklıkta detay azaltma (radyal LOD + normal sönümleme)** | Yakında (ada kıyısı) yoğun vertex, ufukta seyrek mesh; uzakta gürültü kaynaklı pırıldama (specular aliasing) biter, ufuk sisine temiz kaynaşır. | Radyal/logaritmik dağıtılmış özel `BufferGeometry` (merkezde sık, dışta seyrek) + fragment'ta `mix(microNormal, up, smoothstep(d0, d1, dist))`. | Maliyeti **düşürür** (aynı vertex bütçesiyle kıyıda 4× detay) | **Açık** |
| 4 | **Dalga tepelerinde köpük (Jacobian / eğim tabanlı)** | Gerstner dalgalarının sivrilen tepelerinde ince beyaz köpük kırılması; hareket hissini ciddi artırır. | Gerstner türevinden Jacobian yakınsaması (`1.0 - steepness * sin(f)`) veya `1.0 - N.y` eğim eşiği × gürültü maskesi. | Çok düşük (Gerstner zaten hesaplandığı için neredeyse bedava) | **Açık** |
| 5 | **Kırılma / derinlik renk ayrışması (Beer-Lambert)** | Kıyıya yaklaştıkça sığ suyun turkuaz/yeşilimsi, derinin koyu laciverte geçişi; gece fener/kamp ateşi ışığının sığda daha iyi seçilmesi. | Mevcut arazi `DataTexture`'ından `depth = waterY - terrainH` ile üstel soğurma `exp(-depth * vec3(0.45, 0.18, 0.08))` + UV kaydırmalı sahte kırılma. | Çok düşük (mevcut `DataTexture` okumasını kullanır) | **Açık** |
| 6 | **Düşük çözünürlüklü planar yansıma** | Ada, kale, fener ışığı ve volkan parıltısının suda gerçek yansıması — tek başına "gerçekçi su" algısını en çok sıçratan görsel özellik. | `three/addons/objects/Reflector.js` mantığı veya özel `WebGLRenderTarget` (`256×256` / `512×512`) ile aynalanmış kamera geçişi; su shader'ında `normal.xz` ile UV bozularak örneklenir. | **Orta-Yüksek** (+1 sahne render geçişi; yalnız adayı/feneri içeren katman (`layers`) çizilerek yarıya indirilebilir) | **Kapalı** (yalnız `yuksek` kalitede açık) |
| 7 | **`Water.js` / `Water2.js` addon'ları** | Hazır planar yansıma + kayan normal map (`Water.js`) veya kırılma + flow map (`Water2.js`). Normal map dokusu **kodla `CanvasTexture` / `DataTexture` olarak üretilebilir** (FBM yükseklik → Sobel/sonlu fark ile RGB normal). | `import { Water } from 'three/addons/objects/Water.js'` veya `Water2.js`. **Sakınca:** Mevcut kıyı köpüğü, arazi derinliği ve fare halkalarını içine taşımak için dahili shader'ı yamalamak (`onBeforeCompile` / fork) gerekir; özel shader'ını geliştirmek daha temizdir. | Orta-Yüksek (`Water.js`: +1 geçiş; `Water2.js`: +2 geçiş — yansıma + kırılma) | **Kapalı** |
| 8 | **Ekran uzayı yansıma (SSR — `SSRPass`)** | Sadece ekranda görünen nesneleri yansıtır; ekstra sahne geçişi yok ama kamera kenarlarında ve su arkasında kalan nesnelerde kesilme/boşluk olur. | `import { SSRPass } from 'three/addons/postprocessing/SSRPass.js'`. | Yüksek (piksel başı raymarch, tam ekran geçişi, AgX + bloom zincirine ekstra yük) | **Kapalı** (bu sahne için planar yansıma daha temiz ve öngörülebilir) |
| 9 | **FFT okyanus (Tessendorf)** | Açık denizde fiziksel spektrumlu (Phillips/JONSWAP) en gerçekçi dalga hareketi. | WebGL2'de ping-pong FBO'larla (butterfly FFT geçişleri) yapılabilir, ancak en az 4–8 render target + çoklu geçiş gerekir. *Ek not:* WebGPU + TSL (compute shader) ile çok daha temiz ve ucuzdur, fakat mevcut `WebGLRenderer` + 20 KB modül bütçesi için fazla ağır. | Çok yüksek (karmaşıklık + GPU bellek/bant genişliği) | **Kapalı** (önerilmez) |

### Kısa Kod İskeletleri (Su)

**1) Gerstner Dalga + Analitik Normal + Tepe Köpüğü (GLSL — Vertex & Fragment):**
```glsl
// Vertex shader: tek Gerstner dalgası (4–6 kez döngüyle çağrılır)
vec3 gerstnerWave(vec4 wave, vec3 p, inout vec3 tangent, inout vec3 binormal, inout float foamAcc) {
  float steepness = wave.z;       // 0.05 – 0.25 arası (toplam < 1.0 olmalı)
  float wavelength = wave.w;
  float k = 6.2831853 / wavelength;
  float c = sqrt(9.8 / k);
  vec2 d = normalize(wave.xy);
  float f = k * (dot(d, p.xz) - c * uTime);
  float a = steepness / k;

  tangent  += vec3(-d.x * d.x * (steepness * sin(f)),  d.x * (steepness * cos(f)), -d.x * d.y * (steepness * sin(f)));
  binormal += vec3(-d.x * d.y * (steepness * sin(f)),  d.y * (steepness * cos(f)), -d.y * d.y * (steepness * sin(f)));
  foamAcc  += steepness * max(0.0, sin(f)); // dalga tepesinde sıkışma/eğim birikimi

  return vec3(d.x * (a * cos(f)), a * sin(f), d.y * (a * cos(f)));
}
// Not: kıyıya yaklaştıkça (depth < 2.0) dalga genliğini smoothstep(0.0, 2.0, depth) ile sönümle.
```

**2) Gece Ay Işığı Anizotropik Parıltı + Uzaklıkta Normal Sönümleme (GLSL — Fragment):**
```glsl
// Uzaklıkta yüksek frekanslı normali düzleştir (aliasing önler)
float dist = length(cameraPosition - vWorldPos);
float detailFade = 1.0 - smoothstep(40.0, 220.0, dist);
vec3 N = normalize(mix(vWaveNormal, normalize(vWaveNormal + microNormal * 0.45), detailFade));

// Anizotropik ay parıltı yolu (ax dar, ay görüş doğrultusunda uzun)
vec3 V = normalize(cameraPosition - vWorldPos);
vec3 L = normalize(uMoonDir);
vec3 H = normalize(V + L);
vec3 T = normalize(cross(vec3(0.0, 1.0, 0.0), V));
vec3 B = cross(N, T);
float ax = 0.04, ay = 0.22; // ay > ax => kameraya doğru uzanan ışık sütunu
float th = dot(T, H) / ax, bh = dot(B, H) / ay, nh = max(dot(N, H), 0.001);
float aniso = exp(-(th*th + bh*bh) / (nh*nh)) / (3.14159 * ax * ay * nh * nh * nh * nh);
vec3 moonGlitter = uMoonColor * min(aniso * 0.08, 2.5); // >1.0 değerler bloom'u tetikler
```

**3) Kodla Normal Map Üretimi (eğer `Water.js` veya normal map dokusu kullanılacaksa):**
```js
// 256x256 tileable yükseklikten DataTexture normal map (harici PNG gerekmez)
function createWaterNormalTexture(size = 256) {
  const h = new Float32Array(size * size);
  for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) {
    const u = (x / size) * Math.PI * 2, v = (y / size) * Math.PI * 2;
    h[y * size + x] = Math.sin(u * 2 + Math.cos(v * 3)) * 0.5 + Math.cos(v * 4 - u * 2) * 0.25;
  }
  const data = new Uint8Array(size * size * 4);
  for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) {
    const dx = h[y * size + ((x + 1) % size)] - h[y * size + ((x - 1 + size) % size)];
    const dy = h[((y + 1) % size) * size + x] - h[((y - 1 + size) % size) * size + x];
    const len = Math.hypot(-dx * 2.5, -dy * 2.5, 1.0);
    const i = (y * size + x) * 4;
    data[i] = ((-dx * 2.5 / len) * 0.5 + 0.5) * 255;
    data[i + 1] = ((-dy * 2.5 / len) * 0.5 + 0.5) * 255;
    data[i + 2] = ((1.0 / len) * 0.5 + 0.5) * 255;
    data[i + 3] = 255;
  }
  const tex = new THREE.DataTexture(data, size, size);
  tex.wrapS = tex.wrapT = THREE.RepeatWrapping;
  tex.needsUpdate = true;
  return tex;
}
```

---

## Gemi (seçenekler, öneri, kod iskeleti)

### Seçeneklerin Karşılaştırması

| Seçenek | Kaynak / Paket | Lisans | Tahmini boyut | Artıları | Eksileri |
|---|---|---|---|---|---|
| **(a) Prosedürel Yelkenli (Kodla)** | Kendi ES modülün (`ship.js`) | Proje kodu | ~4–7 KB (JS) | Kale/fener ile **%100 görsel tutarlılık** (`CanvasTexture` ahşap + kumaş); yelkenlere doğrudan rüzgârla şişen vertex shader; sıfır ekstra HTTP isteği; fener konumları tam kontrollü. | Gövde eğrisini (`ExtrudeGeometry` veya kesit loft) dikkatli kurmak gerekir. |
| **(b) Kenney Pirate Kit** | [kenney.nl/assets/pirate-kit](https://kenney.nl/assets/pirate-kit) | **CC0** (Public Domain) | Tek `.glb` gemi tahminen ~50–250 KB *(kesin boyut indirilmeden doğrulanmadı)* | Çok temiz low-poly silüet, modüler, glTF/GLB hazır. | Düz/çizgi filmimsi Kenney tarzı, kodla üretilmiş stilize-gerçekçi adanın yanında "hazır asset" gibi sırıtabilir; yelken vertex animasyonu için mesh ayırmak gerekir. |
| **(b) Quaternius Pirate Kit** | [quaternius.com](https://quaternius.com) / [poly.pizza](https://poly.pizza) | **CC0** (Public Domain) | Tek `.glb` gemi tahminen ~100–400 KB *(kesin boyut doğrulanmadı)* | Korsan gemisi ve küçük tekne modelleri zengin. | Aynı tutarlılık riski + `GLTFLoader` bağımlılığı eklenir. |

### Öneri ve Gerekçe
**Öneri: (a) Kodla Prosedürel Yelkenli.**
Ada, kale ve fener tamamen kodla + `CanvasTexture` ile üretildiği için prosedürel bir yelkenli hem sanat yönetimine tam uyar hem ilk yük bütçesinden (< 1.5 MB) neredeyse hiç yer yemez (~5 KB), hem de yelken kumaşının rüzgârla şişmesini ve kıç/baş fenerlerinin gece bloom'da parlamasını doğrudan kontrol etmeni sağlar.

### Hareket, Yalpalama, İz (Wake) ve Fenerler
1. **Rota (Spline):** Adanın etrafında kapalı `THREE.CatmullRomCurve3(points, true)` eğrisi. `t = (time * speed) % 1` ile `getPointAt(t)` konum, `getTangentAt(t)` yön verir.
2. **Dalgaya Göre Yalpalama/Yunuslama:** Gerstner yükseklik fonksiyonunun birebir aynısını JS'de yaz. Geminin 4 köşesinde (pruva, kıç, iskele, sancak) su yüksekliğini örnekle:
   - `heave` (düşey konum) = 4 noktanın ortalaması
   - `pitch` (yunuslama) = `atan2(hBow - hStern, length)`
   - `roll` (yalpalama) = `atan2(hStarboard - hPort, beam)`
3. **İz (Wake) Köpüğü:** Su shader'ına `uniform vec3 uShipPos; uniform vec2 uShipDir;` gönder (veya son 8 konumu küçük bir `vec3[8]` uniform dizisiyle ver — mevcut fare halkası dizisiyle aynı mimari!). Gemi arkasındaki yerel koordinatta (`localX` enine, `localZ` arkaya doğru) V-şeklinde Kelvin izi (`abs(localX) ≈ 0.35 * localZ`) çizilip gürültüyle kırılır.
4. **Gece Fenerleri:** Kıç ve pruvada 2–3 küçük fener mesh'i (`emissive: 0xffaa44`, `emissiveIntensity: 2.2` — bloom eşiği 1.0'ı geçip yumuşak hale yapar). Yalnız `yuksek` kalitede 1 adet kısa menzilli sıcak `PointLight` (gövdeyi ve yakındaki suyu aydınlatır); mobilde kapalı.

### Kısa Kod İskeleti (Gemi)
```js
// 1) Spline + CPU Gerstner yalpalama (ship.js)
const curve = new THREE.CatmullRomCurve3([
  new THREE.Vector3(38, 0, 0), new THREE.Vector3(26, 0, 32),
  new THREE.Vector3(-34, 0, 24), new THREE.Vector3(-38, 0, -22),
  new THREE.Vector3(18, 0, -36)
], true);

function updateShip(ship, time, sampleWaveY) {
  const t = (time * 0.015) % 1;
  const pos = curve.getPointAt(t);
  const fwd = curve.getTangentAt(t).normalize();
  const right = new THREE.Vector3(-fwd.z, 0, fwd.x);

  const halfL = 2.6, halfW = 0.9;
  const hBow   = sampleWaveY(pos.x + fwd.x * halfL,   pos.z + fwd.z * halfL,   time);
  const hStern = sampleWaveY(pos.x - fwd.x * halfL,   pos.z - fwd.z * halfL,   time);
  const hPort  = sampleWaveY(pos.x - right.x * halfW, pos.z - right.z * halfW, time);
  const hStbd  = sampleWaveY(pos.x + right.x * halfW, pos.z + right.z * halfW, time);

  ship.position.set(pos.x, (hBow + hStern + hPort + hStbd) * 0.25 - 0.15, pos.z);
  ship.rotation.order = 'YXZ';
  ship.rotation.y = Math.atan2(fwd.x, fwd.z);
  ship.rotation.x = Math.atan2(hStern - hBow, halfL * 2) * 0.7;
  ship.rotation.z = Math.atan2(hPort - hStbd, halfW * 2) * 0.7;
}
```

```glsl
// 2) Rüzgârla şişen yelken (vertex shader parçası)
float edgePin = sin(uv.x * 3.14159) * sin(uv.y * 3.14159); // kenarlar direğe/serene sabit
float ripple  = sin(uTime * 3.2 + uv.y * 6.0) * 0.06;
transformed.z += (0.45 + ripple) * edgePin;

// 3) Su fragment shader'ında V-şeklinde gemi izi
vec2 rel = vWorldPos.xz - uShipPos.xz;
float back = -dot(rel, uShipDir);                // gemi arkasında pozitif
float side = abs(rel.x * uShipDir.y - rel.y * uShipDir.x);
float wakeMask = smoothstep(0.0, 2.0, back) * (1.0 - smoothstep(4.0, 26.0, back));
float vBand = exp(-pow((side - (0.6 + back * 0.28)) * 1.4, 2.0));
float centerWash = exp(-side * side * 1.8) * 0.5;
float shipWake = wakeMask * (vBand + centerWash) * foamNoise;
```

---

## Kuşlar (seçenekler, öneri, kod iskeleti)

### Seçeneklerin Karşılaştırması

| Seçenek | Yaklaşım | Maliyet | Telefonda (`dusuk`) |
|---|---|---|---|
| **Resmi `webgl_gpgpu_birds`** ([threejs.org/examples/webgl_gpgpu_birds.html](https://threejs.org/examples/webgl_gpgpu_birds.html)) | `GPUComputationRenderer` + 2 ping-pong FBO (`position`, `velocity`). Varsayılan `WIDTH = 32` → 1024 kuş. Mobilde `THREE.HalfFloatType` gerekir; bazı eski mobil GPU'larda float/half-float FBO yazma sorunları çıkabilir. | Orta (2 ekstra FBO geçişi + GPU bellek) — **30–80 kuş için gereksiz ağır**. | Riskli / gereksiz |
| **`InstancedMesh` + Vertex Kanat Çırpma + CPU Boids/Süzülme** | Tek `THREE.InstancedMesh` (1 draw call), `InstancedBufferAttribute` ile kuş başına faz (`aPhase`) ve hız; kanat çırpma vertex shader'da; 30–60 kuş için basit boids (veya fener/ada etrafında dairesel termal süzülme) CPU'da. | **Çok düşük** (50 kuş için $O(N^2)$ boids ≈ 2500 basit işlem = < 0.08 ms/kare, 1 draw call). | **Açık** (mobilde 20–25 kuş, masaüstünde 50–60 kuş) |

### Gece Sahnesinde Tür ve Geometri Seçimi
- **Kuş türü:** Açık deniz + fener + kale atmosferinde **ay önünden geçen kıyı kuşu silüetleri (martı / karabatak / yelkovan)** en inandırıcı seçimdir. Yarasa yalnızca kale/volkan etrafında çok yakın ve düzensiz uçuşta anlamlı olur; açık deniz ve ay silüetinde eğreti durur.
- **Geometri:** Gece gökyüzünde kuşlar uzaktan **silüet** olarak okunacağı için **kodla 6–8 üçgenlik prosedürel geometri** (ince gövde + iki kanat, merkezden kanat ucuna doğru `abs(position.x)` ile bükülen) fazlasıyla yeterlidir; CC0 kuş modeli yüklemeye gerek yoktur.

### Kısa Kod İskeleti (Kuşlar)
```js
// 6 üçgenli prosedürel kuş geometrisi + InstancedMesh (birds.js)
const pos = new Float32Array([
  // Gövde (2 üçgen)
   0, 0,  0.45,  -0.08, 0, -0.35,   0.08, 0, -0.35,
   0, 0.06, 0.2, -0.08, 0, -0.35,   0.08, 0, -0.35,
  // Sol kanat (iç + dış)
  -0.06, 0, 0.15, -0.55, 0, -0.05, -0.06, 0, -0.20,
  -0.55, 0, -0.05, -1.05, 0, -0.22, -0.35, 0, -0.18,
  // Sağ kanat (iç + dış)
   0.06, 0, 0.15,  0.06, 0, -0.20,  0.55, 0, -0.05,
   0.55, 0, -0.05,  0.35, 0, -0.18,  1.05, 0, -0.22,
]);
const geo = new THREE.BufferGeometry();
geo.setAttribute('position', new THREE.BufferAttribute(pos, 3));
geo.computeVertexNormals();

const count = isLowQuality ? 24 : 56;
const phases = Float32Array.from({ length: count }, () => Math.random() * Math.PI * 2);
geo.setAttribute('aPhase', new THREE.InstancedBufferAttribute(phases, 1));

const mat = new THREE.ShaderMaterial({
  side: THREE.DoubleSide,
  uniforms: { uTime: { value: 0 }, uMoonDir: { value: moonDir } },
  vertexShader: `
    attribute float aPhase;
    uniform float uTime;
    varying float vRim;
    void main() {
      vec3 p = position;
      float span = abs(p.x);
      // Kanat çırpma + dış kanatta hafif gecikme (daha doğal süzülme)
      float flap = sin(uTime * 6.5 + aPhase - span * 1.4);
      p.y += flap * span * 0.42;
      vec4 wp = modelMatrix * instanceMatrix * vec4(p, 1.0);
      vRim = smoothstep(0.2, 1.0, span);
      gl_Position = projectionMatrix * viewMatrix * wp;
    }`,
  fragmentShader: `
    varying float vRim;
    void main() {
      // Koyu gece silüeti + kanat kenarında çok hafif ay yansıması
      vec3 col = mix(vec3(0.03, 0.04, 0.07), vec3(0.14, 0.18, 0.28), vRim * 0.4);
      gl_FragColor = vec4(col, 1.0);
    }`
});
const birds = new THREE.InstancedMesh(geo, mat, count);
// CPU'da her kare: separation + alignment + cohesion + ada/ay ekseni etrafında hedef çekimi -> dummy.lookAt(vel) -> setMatrixAt
```

---

## Referanslar (ad | URL | ne öğretir)

| Ad | URL | Ne öğretir? |
|---|---|---|
| Three.js – WebGL Shaders Ocean | https://threejs.org/examples/webgl_shaders_ocean.html | `three/addons/objects/Water.js` kullanımı, `textureWidth`/`textureHeight` planar yansıma ve normal map kaydırma |
| Three.js – WebGL Water | https://threejs.org/examples/webgl_water.html | `Water2.js` ile kırılma, flow map ve düzlem yansıma kurulumu |
| Three.js – WebGL GPGPU Birds | https://threejs.org/examples/webgl_gpgpu_birds.html | `GPUComputationRenderer` ile boids simülasyonu ve `HalfFloatType` kullanımı |
| NVIDIA GPU Gems – Chapter 1 | https://developer.nvidia.com/gpugems/gpugems/part-i-natural-effects/chapter-1-effective-water-simulation-physical-models | Gerstner (trochoidal) dalga denklemleri, analitik normal/binormal ve bump map birleştirme |
| Catlike Coding – Flow: Waves | https://catlikecoding.com/unity/tutorials/flow/waves/ | Çoklu Gerstner dalgasının adım adım matematiği (HLSL → GLSL birebir taşınır) |
| Codrops – Water-like Distortion (Three.js) | https://tympanus.net/codrops/2019/10/08/creating-a-water-like-distortion-effect-with-three-js/ | Fare/dokunma etkileşimli su dalgası ve shader bozulma tekniği |
| GitHub – `jbouny/fft-ocean` | https://github.com/jbouny/fft-ocean | Three.js + WebGL'de Tessendorf FFT okyanus mimarisi ve maliyeti |
| GitHub – `squall01337/abyssal-ocean` | https://github.com/squall01337/abyssal-ocean | WebGL2 + Three.js tek dosyada JONSWAP FFT, negatif Jacobian köpüğü ve su altı sisi |
| Kenney – Pirate Kit (CC0) | https://kenney.nl/assets/pirate-kit | CC0 lisanslı low-poly korsan gemisi ve denizcilik modelleri (alternatif varlık) |
| Quaternius / Poly Pizza (CC0) | https://quaternius.com ve https://poly.pizza | CC0 Pirate Kit ve yelkenli glTF modelleri (alternatif varlık) |

---

## Öncelik listesi (6 adım)

("En az iş, en çok görsel kazanç" sırasıyla)

1. **Gerstner dalgaları (4–6 dalga) + analitik normal + dalga tepesi köpüğü + uzaklıkta normal sönümleme**
   - Kod: ~2.5 KB (mevcut su shader'ına ek) | Etki: **Yüksek** | Telefon: **Açık** (3–4 dalga)
2. **Gece ay ışığı anizotropik parıltı yolu + Beer-Lambert derinlik renk ayrışması**
   - Kod: ~1.5 KB (mevcut su fragment shader'ına ek) | Etki: **Yüksek** | Telefon: **Açık**
3. **Prosedürel yelkenli gemi + spline rota + CPU Gerstner yalpalama + fenerler**
   - Kod: ~6 KB (yeni `ship.js` modülü) | Etki: **Yüksek** | Telefon: **Açık** (fener `PointLight` mobilde kapalı, emissive açık)
4. **Su shader'ında V-şeklinde gemi izi (wake) köpüğü**
   - Kod: ~1 KB (su shader uniform + fragment bloğu) | Etki: **Orta-Yüksek** | Telefon: **Açık**
5. **Gökyüzünde `InstancedMesh` kuş sürüsü (prosedürel silüet + vertex kanat çırpma + CPU boids)**
   - Kod: ~3.5 KB (yeni `birds.js` modülü) | Etki: **Orta-Yüksek** | Telefon: **Açık** (mobilde ~24 kuş)
6. **Düşük çözünürlüklü planar yansıma (256×256 / 512×512 render target — ada, kale, fener, gemi)**
   - Kod: ~3 KB | Etki: **Yüksek** (maliyeti de en yüksek adım olduğu için 6. sırada) | Telefon: **Kapalı** (yalnız `yuksek` kalitede)

---

## Emin olmadıklarım

- **Kenney Pirate Kit ve Quaternius Pirate Kit içindeki tekil `.glb` gemi dosya boyutları:** Arşiv indirilip açılmadığı için yukarıdaki KB aralıkları tahmindir; kesin boyutlar `[doğrulanmadı]`.
- **Quaternius Pirate Kit'in doğrudan alt sayfa URL'si:** `https://quaternius.com` ve `https://poly.pizza` doğrulandı, ancak Pirate Kit'in tam alt yol slug'ı (ör. `/packs/piratekit.html`) doğrudan doğrulanamadı `[doğrulanmadı]`.
- **Three.js 0.187 özelinde `Water.js` / `Water2.js` / `SSRPass.js` değişiklikleri:** `three/addons/objects/Water.js`, `Water2.js`, `Reflector.js`, `GPUComputationRenderer.js` ve `SSRPass.js` yolları `mrdoob/three.js` deposunda doğrulandı; ancak 0.187 sürüm notlarındaki olası küçük parametre/deprecation farkları doğrudan release diff okunmadan kesinleştirilemedi.
- **Eski mobil cihazlarda `HalfFloatType` FBO uyumluluğu:** `webgl_gpgpu_birds` için `HalfFloatType` yaygın çözüm olsa da bazı eski Android/iOS GPU'larında `EXT_color_buffer_half_float` desteği sınırlı olabilir (bu da zaten `InstancedMesh` + CPU boids önerisini güçlendiriyor).

ÖNERİLEN DERS:
- Su shader'ındaki Gerstner dalga parametrelerini (yön, diklik, dalga boyu) tek bir ortak JS veri yapısında tutup hem shader uniform'una hem geminin CPU yükseklik örnekleyicisine aynı diziden besle; aksi hâlde gemi dalgayla senkron kayar.
- Planar yansımayı (`yuksek` kalite) açarken tüm sahneyi değil, yalnızca ada + kale + fener + gemi için ayrılmış bir `THREE.Layers` katmanını düşük çözünürlükte (256×256) çiz; böylece ek geçiş maliyeti dramatik biçimde düşer.
