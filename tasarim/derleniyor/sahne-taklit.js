// Taklit sahne: sozlesme.md'deki API'nin WebGL'siz, basit 2D çizimli hâli.
// Üst katman, gerçek 3D sahne hazır olmadan bununla geliştirilir ve test edilir.
const BOLGELER = [
  { id: 'basvuru', oran: 0 },
  { id: 'kamp', oran: 0.33 },
  { id: 'jam', oran: 0.66 },
  { id: 'odul', oran: 1 },
];

export async function sahneyiKur(canvas, ayarlar) {
  const ctx = canvas.getContext('2d');
  let tema = { ...ayarlar.tema };
  let oran = 0;
  let adaKuruldu = false;
  let derleSozu = null;
  let derleBitir = null;
  let calisiyor = true;

  function boyutla() {
    canvas.width = innerWidth;
    canvas.height = innerHeight;
  }
  boyutla();
  addEventListener('resize', boyutla);

  function ciz() {
    if (!calisiyor) return;
    ctx.fillStyle = tema.zemin;
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    if (adaKuruldu) {
      const cx = canvas.width / 2;
      const cy = canvas.height * 0.62;
      ctx.fillStyle = tema.su;
      ctx.fillRect(0, cy, canvas.width, canvas.height - cy);
      ctx.fillStyle = tema.kara;
      ctx.beginPath();
      ctx.ellipse(cx, cy, 220, 60, 0, Math.PI, 0);
      ctx.fill();
      const bolge = BOLGELER.reduce((a, b) => (Math.abs(b.oran - oran) < Math.abs(a.oran - oran) ? b : a));
      ctx.fillStyle = tema.murekkep;
      ctx.font = '14px monospace';
      ctx.fillText(`[taklit] oran=${oran.toFixed(2)} bolge=${bolge.id}`, 16, 24);
    }
    requestAnimationFrame(ciz);
  }
  requestAnimationFrame(ciz);

  return {
    bolgeler: BOLGELER,
    derle() {
      if (derleSozu) return derleSozu;
      derleSozu = new Promise((resolve) => {
        derleBitir = () => {
          adaKuruldu = true;
          resolve();
        };
        setTimeout(() => derleBitir && derleBitir(), 2200);
      });
      return derleSozu;
    },
    atla() {
      if (!derleSozu) this.derle();
      derleBitir && derleBitir();
    },
    ilerle(yeni) {
      oran = Math.min(1, Math.max(0, yeni));
    },
    temaUygula(yeniTema) {
      tema = { ...tema, ...yeniTema };
    },
    duraklat() {
      calisiyor = false;
    },
    devamEt() {
      if (!calisiyor) {
        calisiyor = true;
        requestAnimationFrame(ciz);
      }
    },
    yokEt() {
      calisiyor = false;
      removeEventListener('resize', boyutla);
    },
  };
}
