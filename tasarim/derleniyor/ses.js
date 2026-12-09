export function sesOlustur() {
  let ctx, master, ambience, wavesGain, fireGain, windGain, crackleBuffer, cracklePending = false, suspended = true;
  let ratio = 0.5, dumen = false, destroyed = false;
  const nodes = new Set(), timers = new Set();
  const track = n => (nodes.add(n), n);
  const gain = (value = 0) => { const n = track(ctx.createGain()); n.gain.value = value; return n; };
  const connect = (a, b) => { a.connect(b); return a; };
  function noiseBuffer(seconds = 4) {
    const length = Math.floor(ctx.sampleRate * seconds), b = ctx.createBuffer(1, length, ctx.sampleRate), d = b.getChannelData(0);
    let brown = 0;
    for (let i = 0; i < length; i++) { const white = Math.random() * 2 - 1; brown = (brown + 0.018 * white) / 1.018; d[i] = (white * 0.55 + brown * 2.7) * 0.48; }
    return b;
  }
  function source(buffer, loop = false) { const s = track(ctx.createBufferSource()); s.buffer = buffer; s.loop = loop; return s; }
  function buildAmbience() {
    ambience = gain(1); connect(ambience, master);
    const buf = crackleBuffer = noiseBuffer();
    const wave = source(buf, true), lp = track(ctx.createBiquadFilter()); lp.type = 'lowpass'; lp.frequency.value = 680; lp.Q.value = 0.45;
    const lfo = track(ctx.createOscillator()), lfoGain = gain(150); lfo.frequency.value = 0.075; connect(lfo, lfoGain); connect(lfoGain, lp.frequency);
    wavesGain = gain(0.0001); const pan = track(ctx.createStereoPanner()); pan.pan.value = -0.12;
    connect(wave, lp); connect(lp, wavesGain); connect(wavesGain, pan); connect(pan, ambience); wave.start(); lfo.start();
    const swell = gain(0.65), swellOsc = track(ctx.createOscillator()), swellDepth = gain(0.3);
    swellOsc.type = 'sine'; swellOsc.frequency.value = 0.14; connect(swellOsc, swellDepth); connect(swellDepth, swell.gain);
    // Slow deterministic variation, with a small random period change each cycle.
    swell.gain.value = 0.7; connect(wavesGain, swell); // parallel gentle swell layer
    swellOsc.start();
    fireGain = gain(0.0001); connect(fireGain, ambience);
    const rumble = source(buf, true), rumbleFilter = track(ctx.createBiquadFilter()); rumbleFilter.type = 'lowpass'; rumbleFilter.frequency.value = 115;
    const rumbleGain = gain(0.018); connect(rumble, rumbleFilter); connect(rumbleFilter, rumbleGain); connect(rumbleGain, fireGain); rumble.start();
    windGain = gain(0.0001); const wind = source(buf, true), hp = track(ctx.createBiquadFilter()); hp.type = 'highpass'; hp.frequency.value = 850;
    const windFilter = track(ctx.createBiquadFilter()); windFilter.type = 'lowpass'; windFilter.frequency.value = 2400;
    connect(wind, hp); connect(hp, windFilter); connect(windFilter, windGain); connect(windGain, ambience); wind.start();
    scheduleCrackle(buf);
  }
  function scheduleCrackle(buf) {
    if (destroyed) return;
    if (ctx && !suspended && !cracklePending) {
      cracklePending = true;
      const delay = 180 + Math.random() * 820;
      const id = setTimeout(() => {
        timers.delete(id); cracklePending = false;
        if (!destroyed && !suspended && fireGain) {
          const t = ctx.currentTime, burst = source(buf), band = track(ctx.createBiquadFilter()), g = gain(0.0001);
          band.type = 'bandpass'; band.frequency.value = 1500 + Math.random() * 2500; band.Q.value = 0.8 + Math.random() * 1.2;
          connect(burst, band); connect(band, g); connect(g, fireGain);
          const amp = 0.018 + Math.random() * 0.025;
          g.gain.setValueAtTime(0.0001, t); g.gain.exponentialRampToValueAtTime(amp, t + 0.008); g.gain.exponentialRampToValueAtTime(0.0001, t + 0.07 + Math.random() * 0.12);
          burst.start(t); burst.stop(t + 0.22);
          burst.onended = () => { [burst, band, g].forEach(n => { try { n.disconnect(); } catch {} nodes.delete(n); }); };
        }
        scheduleCrackle(buf);
      }, delay);
      timers.add(id);
    }
  }
  function updateMix(time = ctx.currentTime, duration = 0.25) {
    if (!ctx || !wavesGain) return;
    const ramp = (p, v) => { p.cancelScheduledValues(time); p.setTargetAtTime(Math.max(0.0001, v), time, duration / 3); };
    const camp = Math.exp(-Math.pow((ratio - 0.33) / 0.22, 2));
    ramp(wavesGain.gain, (0.028 + ratio * 0.012) * (dumen ? 1.18 : 1));
    ramp(fireGain.gain, 0.015 + camp * 0.12);
    ramp(windGain.gain, dumen ? 0.009 : 0.0001);
  }
  function ensure() {
    if (destroyed) throw new Error('Ses modülü yok edildi.');
    if (!ctx) {
      const C = globalThis.AudioContext || globalThis.webkitAudioContext;
      if (!C) throw new Error('Bu tarayıcı Web Audio API desteklemiyor.');
      ctx = new C(); master = gain(0.0001);
      const comp = track(ctx.createDynamicsCompressor()); comp.threshold.value = -22; comp.knee.value = 18; comp.ratio.value = 4; comp.attack.value = 0.008; comp.release.value = 0.22;
      connect(master, comp); connect(comp, ctx.destination); buildAmbience(); updateMix();
    }
    return ctx;
  }
  function tone(freq, start, duration, type = 'sine', volume = 0.04, endFreq = freq, mod = false) {
    const osc = track(ctx.createOscillator()), g = gain(0.0001); osc.type = type; osc.frequency.setValueAtTime(freq, start);
    if (endFreq !== freq) osc.frequency.exponentialRampToValueAtTime(Math.max(25, endFreq), start + duration);
    connect(osc, g); connect(g, master);
    if (mod) { const fm = track(ctx.createOscillator()), depth = gain(freq * 0.025); fm.frequency.value = freq * 2.01; connect(fm, depth); connect(depth, osc.frequency); fm.start(start); fm.stop(start + duration); }
    g.gain.setValueAtTime(0.0001, start); g.gain.exponentialRampToValueAtTime(volume, start + Math.min(0.018, duration / 4)); g.gain.exponentialRampToValueAtTime(0.0001, start + duration);
    osc.start(start); osc.stop(start + duration + 0.02);
    osc.onended = () => { try { osc.disconnect(); g.disconnect(); } catch {} nodes.delete(osc); nodes.delete(g); };
  }
  function effectNoise(start, duration, volume, cutoffStart, cutoffEnd) {
    const buf = noiseBuffer(Math.max(0.2, duration)), s = source(buf), f = track(ctx.createBiquadFilter()), g = gain(0.0001);
    f.type = 'lowpass'; f.frequency.setValueAtTime(cutoffStart, start); f.frequency.exponentialRampToValueAtTime(cutoffEnd, start + duration);
    connect(s, f); connect(f, g); connect(g, master); g.gain.setValueAtTime(0.0001, start); g.gain.exponentialRampToValueAtTime(volume, start + 0.012); g.gain.exponentialRampToValueAtTime(0.0001, start + duration);
    s.start(start); s.stop(start + duration + 0.02); s.onended = () => { [s, f, g].forEach(n => { try { n.disconnect(); } catch {} nodes.delete(n); }); };
  }
  return {
    async ac() {
      const c = ensure(); await c.resume(); suspended = false; updateMix(); scheduleCrackle(crackleBuffer);
      const t = c.currentTime; master.gain.cancelScheduledValues(t); master.gain.setValueAtTime(Math.max(0.0001, master.gain.value), t); master.gain.linearRampToValueAtTime(0.35, t + 1.5);
    },
    kapat() {
      if (!ctx || suspended || destroyed) return;
      suspended = true; const t = ctx.currentTime; master.gain.cancelScheduledValues(t); master.gain.setValueAtTime(Math.max(0.0001, master.gain.value), t); master.gain.linearRampToValueAtTime(0.0001, t + 0.6);
      setTimeout(() => { if (ctx && suspended && !destroyed) ctx.suspend(); }, 650);
    },
    acikMi: () => !!ctx && !suspended && ctx.state === 'running',
    ortamAyarla({ oran: r = ratio, dumen: d = dumen } = {}) { ratio = Math.min(1, Math.max(0, Number(r) || 0)); dumen = !!d; updateMix(); },
    efekt(ad) {
      if (!ctx || suspended || destroyed || ctx.state !== 'running') return;
      const t = ctx.currentTime + 0.015, notes = (arr, dur = 0.12, type = 'sine', vol = 0.035, fm = false) => arr.forEach(([f, offset]) => tone(f, t + offset, dur, type, vol, f, fm));
      switch (ad) {
        case 'tik': tone(520, t, 0.075, 'triangle', 0.025, 260); break;
        case 'ustunde': tone(1150, t, 0.045, 'sine', 0.012, 880); break;
        case 'bug': notes([[620, 0], [830, 0.09]], 0.15, 'sine', 0.027); tone(1550, t + 0.16, 0.1, 'sine', 0.012, 2100); break;
        case 'rozet': notes([[523.25, 0], [659.25, 0.11], [783.99, 0.22]], 0.27, 'sine', 0.03, true); break;
        case 'fisek': effectNoise(t, 0.65, 0.055, 950, 180); tone(115, t + 0.12, 0.28, 'sine', 0.025, 55); break;
        case 'kapi': tone(740, t, 0.3, 'sine', 0.032, 510, true); break;
        case 'bitis': notes([[523.25, 0], [659.25, 0.13], [783.99, 0.26], [1046.5, 0.4], [1318.5, 0.54]], 0.24, 'sine', 0.032); break;
      }
    },
    yokEt() {
      if (destroyed) return; destroyed = true; timers.forEach(clearTimeout); timers.clear();
      if (ctx) { try { master.gain.cancelScheduledValues(ctx.currentTime); master.gain.setValueAtTime(0, ctx.currentTime); } catch {} nodes.forEach(n => { try { n.stop?.(); } catch {} try { n.disconnect(); } catch {} }); nodes.clear(); ctx.close(); }
    }
  };
}
