export function haritayiKur(tuval) {
  const ctx = tuval?.getContext('2d');
  if (!ctx) return null;

  const boy = tuval.width;
  const orta = boy / 2;
  let sonArazi, siluet, sonEtiket, sonCizim = -Infinity;

  function adaSilueti({ heightAt, yaricap }) {
    const yol = new Path2D();
    const adim = 2 * yaricap / boy;
    for (let y = 0; y < boy; y++) {
      const z = (y + 0.5 - orta) * adim;
      let bas = -1;
      for (let x = 0; x <= boy; x++) {
        if (x < boy && heightAt((x + 0.5 - orta) * adim, z) >= 0) {
          if (bas < 0) bas = x;
        } else if (bas >= 0) {
          yol.rect(bas, y, x - bas, 1);
          bas = -1;
        }
      }
    }
    return yol;
  }

  return function ciz({ arazi, iskeleler, konum, yon }, hedef, hedefAdi, derlenenler) {
    if (document.hidden || tuval.hidden) return;
    const simdi = performance.now();
    if (simdi - sonCizim < 100) return;
    sonCizim = simdi;
    const etiket = hedef ? `Küçük harita. Sıradaki hedef: ${hedefAdi}` : 'Küçük harita. Tüm iskeleler tamamlandı.';
    if (etiket !== sonEtiket) {
      tuval.setAttribute('aria-label', etiket);
      sonEtiket = etiket;
    }
    if (arazi !== sonArazi) {
      siluet = adaSilueti(arazi);
      sonArazi = arazi;
    }

    const stil = getComputedStyle(tuval);
    const { yaricap } = arazi;
    const olcek = orta / yaricap;
    ctx.clearRect(0, 0, boy, boy);
    ctx.fillStyle = stil.getPropertyValue('--harita-kara').trim();
    ctx.fill(siluet);

    const murekkep = stil.getPropertyValue('--renk-murekkep').trim();
    const zemin = stil.getPropertyValue('--renk-zemin').trim();
    const altin = stil.getPropertyValue('--renk-vurgu-2').trim();
    const vurgu = stil.getPropertyValue('--renk-vurgu-1').trim();
    for (const iskele of iskeleler) {
      const x = orta + iskele.x * olcek, y = orta + iskele.z * olcek;
      ctx.lineWidth = 2;
      ctx.beginPath();
      if (iskele.id === hedef) {
        ctx.moveTo(x, y - 7);
        ctx.lineTo(x + 7, y);
        ctx.lineTo(x, y + 7);
        ctx.lineTo(x - 7, y);
        ctx.closePath();
        ctx.fillStyle = altin;
      } else if (derlenenler.has(iskele.id)) {
        ctx.rect(x - 4, y - 4, 8, 8);
        ctx.fillStyle = murekkep;
      } else {
        ctx.arc(x, y, 4, 0, 2 * Math.PI);
        ctx.strokeStyle = murekkep;
        ctx.stroke();
        continue;
      }
      ctx.fill();
      ctx.strokeStyle = zemin;
      ctx.stroke();
    }

    ctx.save();
    const sinirla = (p) => Math.max(9, Math.min(boy - 9, orta + p * olcek));
    ctx.translate(sinirla(konum.x), sinirla(konum.z));
    ctx.rotate(Math.PI - yon);
    ctx.beginPath();
    ctx.moveTo(0, -9);
    ctx.lineTo(6, 6);
    ctx.lineTo(0, 3);
    ctx.lineTo(-6, 6);
    ctx.closePath();
    ctx.fillStyle = vurgu;
    ctx.fill();
    ctx.strokeStyle = murekkep;
    ctx.lineWidth = 1.5;
    ctx.stroke();
    ctx.restore();

    ctx.font = 'bold 15px sans-serif';
    ctx.fillStyle = murekkep;
    ctx.fillText('K', 9, 19);
  };
}
