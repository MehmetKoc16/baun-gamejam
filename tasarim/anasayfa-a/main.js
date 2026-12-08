/* ==========================================================================
   BAÜN Oyun Geliştirme Kampı & Game Jam 2027
   Yalnız: geri sayım, harita düğümü paneli, tema düğmesi, SSS aç/kapa
   ========================================================================== */

(function () {
  "use strict";

  /* 1. TEMA DÜĞMESİ (Koyu varsayılan / Açık gündüz modu) */
  var kok = document.documentElement;
  var temaDugmesi = document.getElementById("tema-dugmesi");
  var temaEtiket = document.getElementById("tema-etiket");

  function temaUygula(tema) {
    var acikMi = tema === "acik";
    kok.setAttribute("data-tema", acikMi ? "acik" : "koyu");
    if (temaDugmesi) {
      temaDugmesi.setAttribute("aria-pressed", acikMi ? "true" : "false");
      temaDugmesi.setAttribute(
        "aria-label",
        acikMi ? "Koyu temaya geç" : "Açık temaya geç"
      );
    }
    if (temaEtiket) {
      temaEtiket.textContent = acikMi ? "GECE" : "GÜNDÜZ";
    }
  }

  try {
    var kayitliTema = localStorage.getItem("baun-jam-tema");
    if (kayitliTema === "acik" || kayitliTema === "koyu") {
      temaUygula(kayitliTema);
    }
  } catch (e) {
    // Depolama kapalıysa varsayılan koyu temada kal
  }

  if (temaDugmesi) {
    temaDugmesi.addEventListener("click", function () {
      var sonraki = kok.getAttribute("data-tema") === "acik" ? "koyu" : "acik";
      temaUygula(sonraki);
      try {
        localStorage.setItem("baun-jam-tema", sonraki);
      } catch (e) {
        // Yoksay
      }
    });
  }

  /* 2. GERİ SAYIM HUD'U */
  var hedefler = [
    {
      tarih: "2027-02-10T09:00:00+03:00",
      etiket: "BAŞVURU AÇILIŞINA KALAN SÜRE (10 ŞUBAT 2027)"
    },
    {
      tarih: "2027-03-08T09:00:00+03:00",
      etiket: "EĞİTİM KAMPINA KALAN SÜRE (8 MART 2027)"
    },
    {
      tarih: "2027-04-02T18:00:00+03:00",
      etiket: "48 SAATLİK GAME JAM BAŞLANGICINA KALAN SÜRE (2 NİSAN 2027)"
    },
    {
      tarih: "2027-04-09T14:00:00+03:00",
      etiket: "SONUÇLAR VE ÖDÜL TÖRENİNE KALAN SÜRE (9 NİSAN 2027)"
    }
  ];

  var elEtiket = document.getElementById("geri-sayim-etiket");
  var elGun = document.getElementById("gs-gun");
  var elSaat = document.getElementById("gs-saat");
  var elDakika = document.getElementById("gs-dakika");
  var elSaniye = document.getElementById("gs-saniye");

  function ikiHane(sayi) {
    return sayi < 10 ? "0" + sayi : String(sayi);
  }

  function geriSayimGuncelle() {
    if (!elGun || !elSaat || !elDakika || !elSaniye) return;
    var simdi = Date.now();
    var aktifHedef = null;

    for (var i = 0; i < hedefler.length; i++) {
      var t = Date.parse(hedefler[i].tarih);
      if (t > simdi) {
        aktifHedef = { zaman: t, etiket: hedefler[i].etiket };
        break;
      }
    }

    if (!aktifHedef) {
      if (elEtiket) elEtiket.textContent = "2027 SEZONU TAMAMLANDI";
      elGun.textContent = "00";
      elSaat.textContent = "00";
      elDakika.textContent = "00";
      elSaniye.textContent = "00";
      return;
    }

    var fark = Math.max(0, Math.floor((aktifHedef.zaman - simdi) / 1000));
    var gun = Math.floor(fark / 86400);
    var saat = Math.floor((fark % 86400) / 3600);
    var dakika = Math.floor((fark % 3600) / 60);
    var saniye = fark % 60;

    if (elEtiket) elEtiket.textContent = aktifHedef.etiket;
    elGun.textContent = ikiHane(gun);
    elSaat.textContent = ikiHane(saat);
    elDakika.textContent = ikiHane(dakika);
    elSaniye.textContent = ikiHane(saniye);
  }

  geriSayimGuncelle();
  setInterval(geriSayimGuncelle, 1000);

  /* 3. DÜNYA HARİTASI DÜĞÜM PANELİ */
  var asamaVerileri = {
    basvuru: {
      etiket: "BÖLÜM 1 · TAMAMLANDI",
      baslik: "Başvuru ve Katılımcı Seçimi",
      tarih: "10–28 Şubat 2027",
      aciklama:
        "Balıkesir Üniversitesi öğrencileri programcı veya tasarımcı rolüyle başvuru formunu doldurur. 16 programcı ve 8 tasarımcı seçilerek 8 dengeli takım oluşturulur.",
      gorevler: [
        "Kimler katılabilir: Yalnız BAÜN öğrencileri",
        "Kontenjan: 16 programcı + 8 tasarımcı (toplam 24 kişi)",
        "Takım ataması: Her takımda 2 programcı + 1 tasarımcı"
      ]
    },
    egitim: {
      etiket: "BÖLÜM 2 · AKTİF BÖLÜM",
      baslik: "Eğitim Kampı",
      tarih: "8–26 Mart 2027",
      aciklama:
        "Üç hafta boyunca Mühendislik Fakültesi laboratuvarlarında ve atölyelerde sıfırdan 2D oyun geliştirme becerileri kazanılır. Programcılar ve tasarımcılar ortak üretim pratiği yapar.",
      gorevler: [
        "Konum: BAÜN Çağış Yerleşkesi, Mühendislik Fakültesi",
        "Format: Uygulamalı 6 ana modül ve mini prototip teslimleri",
        "Koşul: Game Jam biletini açmak için devam eşiği aranır"
      ]
    },
    gamejam: {
      etiket: "BÖLÜM 3 · KİLİTLİ",
      baslik: "48 Saatlik Game Jam",
      tarih: "2–4 Nisan 2027",
      aciklama:
        "Açılışta gizli tema duyurulur ve 48 saatlik geri sayım başlar. 8 takım sıfırdan çalışan, oynanabilir ve sesli bir oyun prototipi geliştirip teslim eder.",
      gorevler: [
        "Süre: Kesintisiz 48 saat geliştirme maratonu",
        "Destek: Eğitmen ve mentor masaları gün boyu açık",
        "Teslim: Oynanabilir derleme + kısa sunum sayfası"
      ]
    },
    odul: {
      etiket: "BÖLÜM 4 · KİLİTLİ",
      baslik: "Sonuçlar ve Ödül Töreni",
      tarih: "9 Nisan 2027",
      aciklama:
        "Jüri değerlendirmesinin ardından oyunlar salonda sergilenir, kazanan takımlar açıklanır ve devam koşulunu sağlayan tüm katılımcılara doğrulanabilir belge verilir.",
      gorevler: [
        "Sergi: Tüm oyunlar kampüs vitrininde oynanır",
        "Ödüller: Jüri seçkisi, tasarım ve teknik başarı ödülleri",
        "Arşiv: Oyunlar açık arşiv sayfasında yayınlanır"
      ]
    }
  };

  var haritaDugumleri = document.querySelectorAll(".harita-dugum");
  var panelBolumNo = document.getElementById("panel-bolum-no");
  var panelBaslik = document.getElementById("panel-baslik");
  var panelTarih = document.getElementById("panel-tarih");
  var panelAciklama = document.getElementById("panel-aciklama");
  var panelGorevler = document.getElementById("panel-gorevler");

  function haritaAsamaSec(dugum) {
    var anahtar = dugum.getAttribute("data-asama");
    var veri = asamaVerileri[anahtar];
    if (!veri) return;

    for (var i = 0; i < haritaDugumleri.length; i++) {
      var d = haritaDugumleri[i];
      var seciliMi = d === dugum;
      d.classList.toggle("secili", seciliMi);
      d.setAttribute("aria-pressed", seciliMi ? "true" : "false");
    }

    if (panelBolumNo) panelBolumNo.textContent = veri.etiket;
    if (panelBaslik) panelBaslik.textContent = veri.baslik;
    if (panelTarih) panelTarih.textContent = veri.tarih;
    if (panelAciklama) panelAciklama.textContent = veri.aciklama;

    if (panelGorevler) {
      panelGorevler.innerHTML = "";
      for (var j = 0; j < veri.gorevler.length; j++) {
        var li = document.createElement("li");
        li.textContent = veri.gorevler[j];
        panelGorevler.appendChild(li);
      }
    }
  }

  for (var k = 0; k < haritaDugumleri.length; k++) {
    (function (dugum) {
      dugum.addEventListener("click", function () {
        haritaAsamaSec(dugum);
      });
      dugum.addEventListener("focus", function () {
        haritaAsamaSec(dugum);
      });
    })(haritaDugumleri[k]);
  }

  /* 4. SSS (RPG DİYALOG KUTUSU) AÇ / KAPA */
  var sssDugmeleri = document.querySelectorAll(".diyalog-soru");

  for (var m = 0; m < sssDugmeleri.length; m++) {
    (function (btn) {
      btn.addEventListener("click", function () {
        var acikMi = btn.getAttribute("aria-expanded") === "true";
        var hedefId = btn.getAttribute("aria-controls");
        var hedef = hedefId ? document.getElementById(hedefId) : null;
        var ok = btn.querySelector(".diyalog-ok");

        btn.setAttribute("aria-expanded", acikMi ? "false" : "true");
        if (hedef) {
          hedef.hidden = acikMi;
        }
        if (ok) {
          ok.textContent = acikMi ? "+" : "−";
        }
      });
    })(sssDugmeleri[m]);
  }
})();
