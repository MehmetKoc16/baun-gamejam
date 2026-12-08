/* ==========================================================================
   BAÜN Oyun Geliştirme Kampı & Game Jam 2027 — Etkileşimler
   Yalnızca: geri sayım, kaydırmaya bağlı piyon, kart çevirme, tema, SSS.
   ========================================================================== */

(function () {
  "use strict";

  const hareketAzalt = window.matchMedia("(prefers-reduced-motion: reduce)");

  /* 1. Açık / Koyu Tema Düğmesi */
  const temaDugmesi = document.getElementById("tema-dugmesi");
  const temaEtiket = document.getElementById("tema-etiket");
  const kok = document.documentElement;

  if (temaDugmesi && temaEtiket) {
    temaDugmesi.addEventListener("click", function () {
      const suAnAcik = kok.getAttribute("data-tema") === "acik";
      const yeniTema = suAnAcik ? "koyu" : "acik";
      kok.setAttribute("data-tema", yeniTema);
      temaDugmesi.setAttribute("aria-pressed", String(!suAnAcik));
      temaEtiket.textContent = yeniTema === "acik" ? "Keçe Masası" : "Gündüz Masası";
      temaDugmesi.setAttribute(
        "aria-label",
        yeniTema === "acik"
          ? "Koyu orman yeşili keçe temasına geç"
          : "Açık ahşap masa temasına geç"
      );
    });
  }

  /* 2. Geri Sayım (2 Nisan 2027 18:00) */
  const gunEl = document.getElementById("sayac-gun");
  const saatEl = document.getElementById("sayac-saat");
  const dakikaEl = document.getElementById("sayac-dakika");
  const saniyeEl = document.getElementById("sayac-saniye");
  const hedefTarih = new Date("2027-04-02T18:00:00+03:00").getTime();

  function ikiBasamak(sayi) {
    return String(Math.max(0, sayi)).padStart(2, "0");
  }

  function sayaciGuncelle() {
    if (!gunEl || !saatEl || !dakikaEl || !saniyeEl) return;
    const fark = Math.max(0, hedefTarih - Date.now());
    const gun = Math.floor(fark / (1000 * 60 * 60 * 24));
    const saat = Math.floor((fark / (1000 * 60 * 60)) % 24);
    const dakika = Math.floor((fark / (1000 * 60)) % 60);
    const saniye = Math.floor((fark / 1000) % 60);

    gunEl.textContent = String(gun).padStart(3, "0");
    saatEl.textContent = ikiBasamak(saat);
    dakikaEl.textContent = ikiBasamak(dakika);
    saniyeEl.textContent = ikiBasamak(saniye);
  }

  sayaciGuncelle();
  window.setInterval(sayaciGuncelle, 1000);

  /* 3. Kaydırmaya Bağlı Piyon Konumu */
  const tahtaAlani = document.getElementById("tahta-alani");
  const piyon = document.getElementById("oyun-piyonu");
  const kareler = Array.from(document.querySelectorAll(".tahta-kare"));
  const bolumler = Array.from(document.querySelectorAll("main > section"));

  function piyonuKareyeKoy(indeks) {
    if (!tahtaAlani || !piyon || kareler.length === 0) return;
    const guvenliIndeks = Math.max(0, Math.min(indeks, kareler.length - 1));

    kareler.forEach(function (kare, i) {
      kare.classList.toggle("aktif-kare", i === guvenliIndeks);
    });

    const hedefKare = kareler[guvenliIndeks];
    const tahtaKutu = tahtaAlani.getBoundingClientRect();
    const kareKutu = hedefKare.getBoundingClientRect();

    const sol = kareKutu.left - tahtaKutu.left + kareKutu.width - 54;
    const ust = kareKutu.top - tahtaKutu.top - 18;

    piyon.style.left = Math.max(8, sol) + "px";
    piyon.style.top = Math.max(-12, ust) + "px";
  }

  function kaydirmayaGoreAsamaBul() {
    if (hareketAzalt.matches) {
      piyonuKareyeKoy(0);
      return;
    }

    const kaydirmaOrani =
      window.scrollY /
      Math.max(1, document.documentElement.scrollHeight - window.innerHeight);

    let aktifIndeks = 0;
    if (kaydirmaOrani > 0.68 || (bolumler[6] && window.scrollY >= bolumler[6].offsetTop - 220)) {
      aktifIndeks = 3;
    } else if (kaydirmaOrani > 0.42) {
      aktifIndeks = 2;
    } else if (kaydirmaOrani > 0.18) {
      aktifIndeks = 1;
    }
    piyonuKareyeKoy(aktifIndeks);
  }

  piyonuKareyeKoy(0);
  window.addEventListener("scroll", kaydirmayaGoreAsamaBul, { passive: true });
  window.addEventListener("resize", kaydirmayaGoreAsamaBul);

  /* 4. Rol Kartı Çevirme */
  const rolKartlari = document.querySelectorAll(".oyun-karti");
  rolKartlari.forEach(function (kart) {
    kart.addEventListener("click", function () {
      const cevrili = kart.classList.toggle("cevrili");
      kart.setAttribute("aria-pressed", String(cevrili));
    });
  });

  /* 5. Kurallar Kitapçığı (SSS) Aç/Kapa */
  const kuralDugmeleri = document.querySelectorAll(".kural-dugme");
  kuralDugmeleri.forEach(function (dugme) {
    dugme.addEventListener("click", function () {
      const acik = dugme.getAttribute("aria-expanded") === "true";
      const hedefId = dugme.getAttribute("aria-controls");
      const icerik = hedefId ? document.getElementById(hedefId) : null;
      const isaret = dugme.querySelector(".kural-isaret");

      dugme.setAttribute("aria-expanded", String(!acik));
      if (icerik) {
        icerik.hidden = acik;
      }
      if (isaret) {
        isaret.textContent = acik ? "+" : "−";
      }
    });
  });
})();
