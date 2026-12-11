export function kuslarOlustur(THREE, secenekler = {}) {
  const T = THREE, kalite = secenekler.kalite === 'dusuk' ? 'dusuk' : 'yuksek';
  const merkez = secenekler.merkez ? secenekler.merkez.clone() : new T.Vector3(0, 9, -6);
  const yaricap = secenekler.yaricap ?? 14, sayi = secenekler.sayi ?? (kalite === 'dusuk' ? 22 : 48);
  const grup = new T.Group(), golge = !!secenekler.golge;
  let seed = 0x51ea9;
  const rnd = () => { seed = (seed * 1664525 + 1013904223) >>> 0; return seed / 4294967296; };
  // Local bird axes: forward +X, span +/-Z, lift +Y. Ten silhouette triangles.
  const p = [
    .48,0,0, -.28,0,0, -.48,.025,0, // slim body
    -.27,0,0, -.48,.025,0, -.57,.015,.13, // tail
    -.05,.015,0, -.12,.025,.27, .05,.02,.83, // left inner
    -.12,.025,.27, -.23,.04,.77, .05,.02,.83, // left swept tip
    -.05,.015,0, .05,.02,-.83, -.12,.025,-.27, // right inner
    -.12,.025,-.27, .05,.02,-.83, -.23,.04,-.77 // right swept tip
  ];
  const colors = [];
  for (let i=0;i<p.length;i+=3) {
    const wing = i >= 18, tip = (i >= 27 && i < 36) || i >= 45;
    const c = wing ? (tip ? [.045,.062,.092] : [.032,.046,.072]) : [.022,.032,.052];
    colors.push(...c);
  }
  const geo = new T.BufferGeometry(); geo.setAttribute('position', new T.Float32BufferAttribute(p,3));
  geo.setAttribute('color', new T.Float32BufferAttribute(colors,3)); geo.computeVertexNormals();
  const phases = new Float32Array(sayi), rates = new Float32Array(sayi), glides = new Float32Array(sayi);
  const pos = [], vel = [], matrices = new T.Object3D(), dummy = new T.Object3D();
  for (let i=0;i<sayi;i++) {
    const a = rnd()*Math.PI*2, r = Math.sqrt(rnd())*yaricap*.72;
    pos.push(new T.Vector3(merkez.x+Math.cos(a)*r, 6+rnd()*8, merkez.z+Math.sin(a)*r));
    const h = rnd()*Math.PI*2; vel.push(new T.Vector3(Math.cos(h), (rnd()-.5)*.15, Math.sin(h)).multiplyScalar(2.1+rnd()*1.0));
    phases[i] = rnd()*Math.PI*2; rates[i] = 5.0+rnd()*2.2; glides[i] = rnd()*Math.PI*2;
  }
  const phaseAttr = new T.InstancedBufferAttribute(phases,1), rateAttr = new T.InstancedBufferAttribute(rates,1), glideAttr = new T.InstancedBufferAttribute(glides,1);
  geo.setAttribute('aBirdPhase',phaseAttr); geo.setAttribute('aBirdRate',rateAttr); geo.setAttribute('aBirdGlide',glideAttr);
  const mat = new T.MeshStandardMaterial({color:0xffffff, vertexColors:true, roughness:.88, metalness:0, side:T.DoubleSide});
  mat.onBeforeCompile = shader => {
    shader.vertexShader = shader.vertexShader.replace('#include <common>', '#include <common>\nattribute float aBirdPhase; attribute float aBirdRate; attribute float aBirdGlide; uniform float uBirdTime;');
    shader.vertexShader = shader.vertexShader.replace('#include <begin_vertex>', `#include <begin_vertex>
      float glide = 0.5 + 0.5*sin(uBirdTime*0.62 + aBirdGlide);
      float flap = sin(uBirdTime*aBirdRate + aBirdPhase) * (1.0 - smoothstep(0.22,0.72,glide));
      float span = abs(transformed.z);
      transformed.y += flap * span * span * 0.48;
      transformed.x -= span*span*0.10;
    `);
    shader.uniforms.uBirdTime = {value:0}; mat.userData.shader = shader;
  };
  mat.customProgramCacheKey = () => 'seabird-flap-v1';
  const mesh = new T.InstancedMesh(geo,mat,sayi); mesh.frustumCulled = false; mesh.castShadow = golge; mesh.receiveShadow = golge; mesh.instanceMatrix.setUsage(T.DynamicDrawUsage); grup.add(mesh);
  const tmp = new T.Object3D(), up = new T.Vector3(0,1,0), forward = new T.Vector3();
  let lastTime = null, elapsed = 0;
  function guncelle(zamanSn) {
    const target = Number.isFinite(zamanSn) ? zamanSn : (lastTime ?? 0);
    const dt = lastTime === null ? 0 : Math.max(0,Math.min(.045,target-lastTime)); lastTime = target; elapsed += dt;
    const next = vel.map(v=>v.clone());
    for (let i=0;i<sayi;i++) {
      const sep=new T.Vector3(), ali=new T.Vector3(), coh=new T.Vector3(); let count=0, close=0;
      for (let j=0;j<sayi;j++) if (i!==j) { const d=pos[j].distanceTo(pos[i]); if(d<7){ali.add(vel[j]);coh.add(pos[j]);count++;} if(d<2.25&&d>.0001){sep.add(pos[i].clone().sub(pos[j]).multiplyScalar(1/(d*d)));close++;} }
      const v=next[i];
      if(count){ali.multiplyScalar(1/count).normalize().multiplyScalar(2.6).sub(vel[i]);coh.multiplyScalar(1/count).sub(pos[i]).normalize().multiplyScalar(.65);}
      v.addScaledVector(sep,.8).addScaledVector(ali,.32).addScaledVector(coh,.42);
      const dx=pos[i].x-merkez.x,dz=pos[i].z-merkez.z,rad=Math.hypot(dx,dz);
      if(rad>yaricap*.78) v.add(new T.Vector3(-dx,0,-dz).normalize().multiplyScalar((rad-yaricap*.78)*.7));
      if(pos[i].y<6) v.y+=(6-pos[i].y)*.55; if(pos[i].y>14) v.y-=(pos[i].y-14)*.55;
      const orbit=new T.Vector3(-(pos[i].z-merkez.z),0,pos[i].x-merkez.x).normalize();
      v.addScaledVector(orbit,.24).add(new T.Vector3(0,Math.sin(elapsed*.38+i*.7)*.035,0));
      const speed=v.length(); if(speed>3.8)v.setLength(3.8); else if(speed<1.4)v.setLength(1.4);
    }
    for(let i=0;i<sayi;i++){
      const old=vel[i], v=next[i]; if(dt){pos[i].addScaledVector(v,dt);old.lerp(v,Math.min(1,dt*2.4));}
      forward.copy(old).normalize(); tmp.position.copy(pos[i]); tmp.quaternion.setFromUnitVectors(new T.Vector3(1,0,0),forward);
      const turn=old.x*v.z-old.z*v.x; tmp.rotateX(THREE.MathUtils.clamp(-turn*.16,-.38,.38)); tmp.scale.setScalar(0.72+0.22*(i%5)/4); tmp.updateMatrix(); mesh.setMatrixAt(i,tmp.matrix);
    }
    mesh.instanceMatrix.needsUpdate=true; if(mat.userData.shader)mat.userData.shader.uniforms.uBirdTime.value=elapsed;
  }
  guncelle(0);
  return {grup, isiklar:[], odakKonumu:merkez.clone(), guncelle, temaUygula(){}, yokEt(){grup.remove(mesh);geo.dispose();mat.dispose();}};
}
