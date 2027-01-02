"""Uçtan uca tarayıcı akışları. Doğrudan değil, sunucu_test.go tarafından çalıştırılır."""

import email
import os
import re
import sys
import time
import traceback
from datetime import datetime, timedelta
from pathlib import Path

from playwright.sync_api import expect, sync_playwright

ADRES = os.environ["E2E_ADRES"]
PAROLA = os.environ["DEMO_PAROLA"]
CIKTI = Path(os.environ["E2E_CIKTI"])
POSTA = Path(os.environ["E2E_POSTA"])
EKRAN = CIKTI / "ekran"

# Test şeması boş başladığı için demo etkinliklerinin kimlikleri tohumlama sırasıdır.
A, B, C = "baun-game-jam-3", "baun-game-jam-2", "baun-game-jam-1"
YONETIM = "/yonetim/etkinlikler"

expect.set_options(timeout=8000)
hatalar = []  # (akış, sayfa, ileti): tarayıcının gördüğü her hata
baglamlar = []
suren = ""


def yeni_sayfa(tarayici, hesap=None):
    baglam = tarayici.new_context(base_url=ADRES, locale="tr-TR", viewport={"width": 1440, "height": 900})
    baglamlar.append(baglam)
    baglam.set_default_timeout(10000)
    sayfa = baglam.new_page()

    def kaydet(ileti):
        hatalar.append((suren, sayfa.url.replace(ADRES, ""), ileti))

    sayfa.on("pageerror", lambda h: kaydet(f"pageerror: {h}"))
    sayfa.on("console", lambda m: kaydet(f"konsol: {m.text}") if m.type == "error" or "Content Security Policy" in m.text else None)
    sayfa.on("response", lambda r: kaydet(f"HTTP {r.status}: {r.url.replace(ADRES, '')}") if r.status >= 500 else None)
    if hesap:
        giris(sayfa, hesap)
    return sayfa


def git(sayfa, yol):
    yanit = sayfa.goto(yol)
    sayfa.wait_for_load_state("networkidle")
    return yanit


def giris(sayfa, hesap, parola=PAROLA):
    git(sayfa, "/giris")
    sayfa.get_by_label("E-posta").fill(f"{hesap}@ornek.edu.tr")
    sayfa.get_by_label("Parola").fill(parola)
    sayfa.get_by_role("button", name="Giriş yap").click()
    if parola == PAROLA:
        expect(sayfa).not_to_have_url(re.compile(r"/giris$"))
        sayfa.wait_for_load_state("networkidle")


def akis_giris_cikis(t):
    s = yeni_sayfa(t)
    giris(s, "katilimci01", "yanlis-parola-123")
    expect(s.get_by_role("alert")).to_contain_text("E-posta veya parola hatalı")
    giris(s, "katilimci01")
    s.get_by_role("button", name="Arda Yıldız").click()
    s.get_by_role("button", name="Çıkış yap").click()
    expect(s.get_by_role("link", name="Giriş yap")).to_be_visible()
    git(s, "/profil")
    expect(s).to_have_url(re.compile(r"/giris"))


def akis_profil(t):
    s = yeni_sayfa(t, "katilimci02")
    git(s, "/profil")
    izin = s.get_by_label("Etkinlik arşivlerinde adım görünsün.")
    yeni_izin = not izin.is_checked()
    s.get_by_label("Telefon").fill("5551234567")
    s.get_by_label("GitHub profili").fill("https://github.com/e2e-deneme")
    izin.set_checked(yeni_izin)
    with s.expect_response(lambda r: r.url.endswith("/profil") and r.request.method == "PUT"):
        s.get_by_role("button", name="Kaydet").click()
    s.wait_for_load_state("networkidle")
    s.reload()
    expect(s.get_by_label("Telefon")).to_have_value("5551234567")
    expect(s.get_by_label("GitHub profili")).to_have_value("https://github.com/e2e-deneme")
    expect(s.get_by_label("Etkinlik arşivlerinde adım görünsün.")).to_be_checked(checked=yeni_izin)


# Metin rengi ile gerçek arka planın (üst öğelerin katmanları üst üste bindirilerek) WCAG karşıtlık oranı.
KARSITLIK = """el => {
    const c = document.createElement('canvas').getContext('2d', {willReadFrequently: true});
    const boya = renk => { c.fillStyle = renk; c.fillRect(0, 0, 1, 1); };
    const oku = () => [...c.getImageData(0, 0, 1, 1).data].slice(0, 3)
        .map(v => v / 255).map(v => v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4)
        .reduce((t, v, i) => t + v * [0.2126, 0.7152, 0.0722][i], 0);
    const zincir = [];
    for (let n = el; n; n = n.parentElement) zincir.unshift(getComputedStyle(n).backgroundColor);
    boya('#fff');
    zincir.forEach(boya);
    const zemin = oku();
    boya(getComputedStyle(el).color);
    const metin = oku();
    return (Math.max(zemin, metin) + 0.05) / (Math.min(zemin, metin) + 0.05);
}"""


def akis_etkinlik_sayfasi(t):
    misafir = yeni_sayfa(t)
    git(misafir, f"/etkinlikler/{A}")
    expect(misafir.get_by_role("heading", name="Sık sorulan sorular")).to_be_visible()
    expect(misafir.get_by_text("Katılım ücretli mi?")).to_be_visible()

    yonetici = yeni_sayfa(t, "yonetici")
    git(yonetici, f"{YONETIM}/yeni")
    yonetici.locator("input[name=slug]").fill("e2e-taslak")
    yonetici.locator("input[name=event_year]").fill("2027")
    yonetici.locator("input[name=name]").fill("E2E Taslak Etkinliği")
    yonetici.locator("select[name=visibility]").select_option("public")
    alanlar = yonetici.locator("input[type=datetime-local]")
    expect(alanlar).to_have_count(7)
    for i in range(7):
        alanlar.nth(i).fill((datetime.now() + timedelta(days=10 * (i + 1))).strftime("%Y-%m-%dT10:00"))
    yonetici.locator("form:has(input[name=slug]) button[type=submit]").click()
    expect(yonetici).to_have_url(re.compile(rf"{YONETIM}/\d+"))
    kimlik = re.search(rf"{YONETIM}/(\d+)", yonetici.url).group(1)

    assert git(misafir, "/etkinlikler/e2e-taslak").status == 404, "misafir taslak etkinliği görebiliyor"
    git(misafir, "/etkinlikler")
    expect(misafir.get_by_text("E2E Taslak Etkinliği")).to_have_count(0)
    assert git(yonetici, f"{YONETIM}/{kimlik}/onizleme").status == 200
    expect(yonetici.get_by_role("heading", name="E2E Taslak Etkinliği").first).to_be_visible()

    soluk = []
    for tema in ("koyu", "acik"):
        misafir.evaluate("t => localStorage.setItem('panel-tema', t)", tema)
        git(misafir, f"/etkinlikler/{A}")
        oran = misafir.locator("summary", has_text="Katılım ücretli mi?").evaluate(KARSITLIK)
        if oran < 4.5:
            soluk.append(f"{tema} temada SSS sorusu okunmuyor, karşıtlık {oran:.2f}:1")
    assert not soluk, "; ".join(soluk)


def dogrulama_baglantisi(oncekiler):
    for _ in range(100):
        for dosya in set(POSTA.glob("*.eml")) - oncekiler:
            ileti = email.message_from_bytes(dosya.read_bytes())
            metin = "".join(p.get_payload(decode=True).decode("utf-8") for p in ileti.walk() if p.get_content_type() == "text/plain")
            bulunan = re.search(r"https?://\S+/basvuru/dogrula#[A-Za-z0-9_-]+", metin)
            if bulunan:
                return bulunan.group(0)
        time.sleep(0.2)
    raise AssertionError("doğrulama postası 20 saniyede yazılmadı")


def akis_basvuru(t):
    s = yeni_sayfa(t)
    git(s, f"/etkinlikler/{A}/basvuru")
    oncekiler = set(POSTA.glob("*.eml"))
    s.get_by_label("E-posta").fill("yeni.aday@ornek.edu.tr")
    s.get_by_role("button", name="Doğrulama bağlantısı gönder").click()
    git(s, dogrulama_baglantisi(oncekiler))
    s.get_by_role("button", name="Başvuru sayfama devam et").click()
    expect(s).to_have_url(re.compile("/basvurum$"))

    s.get_by_label("Ad soyad").fill("Yeni Aday")
    s.get_by_label("Öğrenci numarası").fill("2026000999")
    s.get_by_label("Telefon").fill("5550000999")
    s.get_by_label("Fakülte / Yüksekokul").select_option(index=1)
    s.get_by_label("Bölüm").select_option(index=1)
    s.get_by_label("Genel not ortalaması").fill("3.10")
    s.locator("label:has(> span:text-is('Kategori')) select").select_option("programci")
    s.get_by_label("Tercih edilen oyun motoru").select_option("Godot")
    s.get_by_label("Önceki oyun geliştirme deneyimi").fill("Bir prototip yaptım.")
    s.get_by_label("Katılım motivasyonu").fill("Takımla üretmek istiyorum.")

    pdf = b"%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n" + b"% dolgu satiri\n" * 100000 + b"trailer\n<< /Root 1 0 R >>\n%%EOF\n"
    s.get_by_label("Transkript (PDF").set_input_files({"name": "transkript.pdf", "mimeType": "application/pdf", "buffer": pdf})
    # Yerelde yükleme anlık biter; yüzde göstergesinin görülebilmesi için yükleme hızı kısılır.
    cdp = s.context.new_cdp_session(s)
    cdp.send("Network.enable")
    cdp.send("Network.emulateNetworkConditions", {"offline": False, "latency": 20, "downloadThroughput": -1, "uploadThroughput": 300 * 1024})
    s.get_by_role("button", name="Başvuruyu gönder").click()
    expect(s.get_by_role("progressbar", name="Dosya yükleme ilerlemesi")).to_be_visible()
    expect(s.get_by_text(re.compile(r"%\d+ yüklendi"))).to_be_visible()
    expect(s.get_by_text("Gönderildi", exact=True)).to_be_visible(timeout=30000)
    cdp.send("Network.emulateNetworkConditions", {"offline": False, "latency": 0, "downloadThroughput": -1, "uploadThroughput": -1})
    s.reload()
    expect(s.get_by_label("Ad soyad")).to_have_value("Yeni Aday")
    expect(s.get_by_role("link", name="Transkriptimi indir")).to_be_visible()

    kotu = b"%PDF-1.4\n1 0 obj\n<< /S /JavaScript /JS (app.alert(1)) >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n"
    s.get_by_label("Transkript (PDF").set_input_files({"name": "kotu.pdf", "mimeType": "application/pdf", "buffer": kotu})
    s.get_by_role("button", name="Başvuruyu güncelle").click()
    expect(s.get_by_role("alert").first).to_contain_text("izin verilmeyen etkin içerik")


def akis_basvuru_masasi(t):
    s = yeni_sayfa(t, "org.mali")
    git(s, f"{YONETIM}/1/basvurular")
    ara = s.get_by_label("Ad ya da öğrenci no ara")
    ara.fill("Beren")
    ara.press("Enter")
    expect(s.get_by_role("heading", name="1 sonuç")).to_be_visible()
    expect(s.get_by_role("link", name=re.compile("Beren Koç"))).to_be_visible()

    s.get_by_role("link", name=re.compile("Beren Koç")).click()
    puan = s.locator("fieldset:has(#aday-degerlendirme) input[inputmode=decimal]").first
    expect(puan).to_have_value(re.compile(r"\d"))
    # Kesik görünen puan sona ertelenir ki arama, sıralama ve sayfalama da sınansın.
    kesik = puan.evaluate("e => e.scrollWidth - e.clientWidth")

    git(s, f"{YONETIM}/1/basvurular")
    ara.fill("Ek Aday")
    ara.press("Enter")
    expect(s.get_by_role("heading", name="30 sonuç")).to_be_visible()
    sirala = s.get_by_label("Sırala")
    expect(sirala).to_be_visible()
    degerler = sirala.locator("option").evaluate_all("o => o.map(x => x.value)")
    ad = next((d for d in degerler if d == "ad"), degerler[1])
    sirala.select_option(ad)
    expect(s).to_have_url(re.compile(f"sirala={ad}"))
    adlar = s.locator("main ul li a span.block.font-semibold")
    expect(adlar.first).to_be_visible()
    if ad == "ad":
        # Türkçe harf sırası sunucuya bırakılır; burada yalnız yön değişince ilk kaydın değiştiği sınanır.
        ilk = adlar.first.inner_text()
        s.locator("label:has(> span:text-is('Yön')) select").select_option("azalan")
        expect(adlar.first).not_to_have_text(ilk)

    expect(s.get_by_text("Sayfa 1 / 2")).to_be_visible()
    ilk_sayfa = adlar.all_inner_texts()
    s.get_by_role("link", name="Sonraki").click()
    expect(s.get_by_text("Sayfa 2 / 2")).to_be_visible()
    ikinci_sayfa = adlar.all_inner_texts()
    assert ikinci_sayfa and not set(ilk_sayfa) & set(ikinci_sayfa), f"iki sayfada aynı aday var: {len(ilk_sayfa)} + {len(ikinci_sayfa)} kayıt, ortak {sorted(set(ilk_sayfa) & set(ikinci_sayfa))}"

    isim = ikinci_sayfa[0]
    adlar.first.click()
    expect(s).to_have_url(re.compile(r"/basvurular/\d+"))
    expect(s.get_by_role("heading", name=isim)).to_be_visible()
    s.get_by_text("İletişim bilgileri ve karar geçmişi").click()
    expect(s.get_by_role("heading", name="Karar geçmişi")).to_be_visible()
    assert kesik <= 0, f"aday dosyasında puan kutusundaki değer {kesik}px kesiliyor"


def kaydir(saat, dakika):
    return (datetime.fromisoformat(saat) + timedelta(minutes=dakika)).strftime("%Y-%m-%dT%H:%M")


def akis_lojistik(t):
    s = yeni_sayfa(t, "org.mali")
    git(s, f"{YONETIM}/2/lojistik")

    yemek = s.locator("form:has(input[name=served_at])").first
    yemek.locator("input[name=served_at]").fill((datetime.now() + timedelta(days=1)).strftime("%Y-%m-%dT15:15"))
    yemek.locator("input[name=headcount]").fill("17")
    yemek.locator("textarea[name=note]").fill("E2E ikramı")
    yemek.get_by_role("button", name="Ekle").click()
    expect(s.locator("p.whitespace-pre-wrap", has_text="E2E ikramı")).to_be_visible()

    alan = s.locator("form:has(input[name=capacity])").first
    alan.locator("input[name=name]").fill("E2E Odası")
    alan.locator("input[name=capacity]").fill("5")
    alan.get_by_role("button", name="Ekle").click()
    expect(s.get_by_role("heading", name="E2E Odası")).to_be_visible()

    dolu = s.locator("form:has(input[name=starts_at])").filter(has=s.get_by_role("button", name="Kaydet", include_hidden=True)).first
    baslangic = dolu.locator("input[name=starts_at]").input_value()
    bitis = dolu.locator("input[name=ends_at]").input_value()
    takim = dolu.locator("select[name=team_id]").input_value()
    oda = dolu.locator("select[name=workspace_id]").input_value()

    s.get_by_text("Tahsis ekle").first.click()
    ekle = s.locator("form:has(input[name=starts_at]):visible").first
    takimlar = ekle.locator("select[name=team_id] option").evaluate_all("o => o.map(x => x.value).filter(Boolean)")
    ekle.locator("select[name=workspace_id]").select_option(oda)
    ekle.locator("select[name=team_id]").select_option(next(x for x in takimlar if x != takim))
    ekle.locator("input[name=starts_at]").fill(kaydir(baslangic, 30))
    ekle.locator("input[name=ends_at]").fill(kaydir(bitis, 30))
    ekle.get_by_role("button", name="Ekle").click()
    expect(s.get_by_role("alert").first).to_contain_text(re.compile("çakış|dolu|başka", re.I))


def ayar_formu(s, anahtar):
    return s.locator(f"form:has(input[name=key][value={anahtar}])")


def akis_ayarlar(t):
    s = yeni_sayfa(t, "org.mali")
    git(s, f"{YONETIM}/1/ayarlar")

    def kontenjan():
        return s.locator("form:has(input[name=category][value=programci]) input[name=capacity]")

    kontenjan().fill("44")
    with s.expect_response(lambda r: r.url.endswith("/kontenjanlar") and r.request.method == "POST"):
        s.locator("form:has(input[name=category][value=programci])").get_by_role("button", name="Kapasiteyi kaydet").click()
    s.wait_for_load_state("networkidle")

    for anahtar, deger in (("kisisel_veri_saklama_gun", "200"), ("depolama_kotasi_mb", "750")):
        form = ayar_formu(s, anahtar)
        form.locator("input[type=number]").first.fill(deger)
        with s.expect_response(lambda r: r.url.endswith("/ayarlar") and r.request.method == "POST"):
            form.get_by_role("button", name="Kaydet").click()
        s.wait_for_load_state("networkidle")

    s.reload()
    expect(kontenjan()).to_have_value("44")
    saklama = ayar_formu(s, "kisisel_veri_saklama_gun").locator("input[type=number]")
    expect(saklama).to_have_value("200")
    expect(ayar_formu(s, "depolama_kotasi_mb").locator("input[type=number]").first).to_have_value("750")

    saklama.fill("0")
    ayar_formu(s, "kisisel_veri_saklama_gun").get_by_role("button", name="Kaydet").click()
    assert not saklama.evaluate("e => e.validity.valid"), "tarayıcı 0 değerini geçerli sayıyor"
    # Sunucu denetimi ayrıca sınanır: tarayıcı kısıtı kaldırılıp aynı değer gönderilir.
    saklama.evaluate("e => e.removeAttribute('min')")
    ayar_formu(s, "kisisel_veri_saklama_gun").get_by_role("button", name="Kaydet").click()
    expect(s.get_by_text("Kişisel veri saklama süresi 1 ile 3650 gün arasında").first).to_be_visible()
    s.reload()
    expect(saklama).to_have_value("200")


def akis_yoklama_takim_oyun(t):
    e = yeni_sayfa(t, "egitmen")
    git(e, f"/etkinlikler/{B}/kamp")
    e.locator("li, article, tr", has_text="Oyun Tasarımı ve Ses Atmosferi").last.get_by_role("link").first.click()
    expect(e).to_have_url(re.compile(r"/kamp/\d+$"))
    e.get_by_role("button", name=re.compile("Şimdi başlat")).click()
    e.get_by_role("button", name="Yoklama oturumu aç").click()
    expect(e).to_have_url(re.compile(r"/yoklama/\d+$"))
    expect(e.get_by_role("heading", name="Süreli QR Yoklama")).to_be_visible()
    expect(e.locator("svg:has(title:text('Yoklama QR kodu'))")).to_be_visible()

    k = yeni_sayfa(t, "katilimci01")
    assert git(k, f"/etkinlikler/{B}/takim").status == 200
    expect(k).to_have_title(re.compile("Takım Çalışma Alanı"))
    expect(k.get_by_role("heading", name="Takım görevleri")).to_be_visible()
    k.get_by_role("link", name="Oyun teslimi").first.click()
    expect(k).to_have_url(re.compile("/oyun$"))
    expect(k.get_by_text("Kum Saati Kaçışı").first.or_(k.locator("input[value='Kum Saati Kaçışı']")).first).to_be_attached()
    assert git(k, f"/etkinlikler/{B}/oyun").status == 200


def akis_juri(t):
    s = yeni_sayfa(t, "juri2")
    git(s, f"/etkinlikler/{B}/juri/oyunlar")
    expect(s.get_by_role("link", name=re.compile("^Değerlendir:"))).to_have_count(2)
    s.get_by_role("link", name=re.compile("^Değerlendir:")).first.click()
    expect(s).to_have_url(re.compile(r"/juri/oyunlar/\d+$"))
    expect(s.get_by_label(re.compile(r"^Puan")).first).to_be_editable()


def akis_yetki(t):
    s = yeni_sayfa(t, "katilimci01")
    acik = []
    for yol in (f"{YONETIM}/1", f"{YONETIM}/1/basvurular", f"{YONETIM}/1/basvurular/1", f"{YONETIM}/1/basvurular/disa-aktar",
                f"{YONETIM}/2/lojistik", f"{YONETIM}/3/butce", f"{YONETIM}/yeni", "/yonetim/kullanicilar", "/yonetim/denetim"):
        durum = s.request.get(yol, max_redirects=0).status
        if durum not in (403, 404):
            acik.append(f"{yol}: {durum}")
    assert not acik, "; ".join(acik)


SAYFALAR = [  # ad, hesap, yol, sayfanın gerçekten açıldığını gösteren metin
    ("profil", "katilimci01", "/profil", "Profilim"),
    ("etkinlik-sss", None, f"/etkinlikler/{A}", "Sık sorulan sorular"),
    ("lojistik", "org.mali", f"{YONETIM}/2/lojistik", "Yemek ve ikram planı"),
    ("ayarlar", "org.mali", f"{YONETIM}/1/ayarlar", "Kontenjanlar"),
    ("basvurular", "org.mali", f"{YONETIM}/1/basvurular", "Ad ya da öğrenci no"),
    ("sss-yonetimi", "org.mali", f"{YONETIM}/1/sss", "Sık sorulan sorular"),
    ("takim", "katilimci01", f"/etkinlikler/{B}/takim", "Takım görevleri"),
    ("arsiv", None, f"/arsiv/{C}", "izin verdi"),
    ("etkinlikler", None, "/etkinlikler", "Başvurular açık"),
    ("arsiv-listesi", None, "/arsiv", "1. BAÜN Game Jam"),
    ("oyun", None, f"/etkinlikler/{C}/oyunlar/frekans-94", "Nasıl oynanır"),
    ("duvar", "katilimci01", f"/etkinlikler/{B}/duvar", "gece kodlama"),
    ("giris", None, "/giris", "Parolamı unuttum"),
    ("etkinlik-suren", None, f"/etkinlikler/{B}", "Zamanın Kıyısında"),
    ("albumler", "katilimci01", f"/etkinlikler/{B}/albumler", "Albümler"),
    ("kamp", "katilimci01", f"/etkinlikler/{B}/kamp", "Eğitim"),
    ("etkinlik-egitmen", "egitmen", f"/etkinlikler/{B}", "Eğitim kampını aç"),
    ("etkinlik-basvuran", "basvuran1", f"/etkinlikler/{A}", "Başvurumu gör"),
    ("hakedisim", "egitmen", f"/etkinlikler/{B}/kamp/hakedisim", "Toplam hakediş"),
    ("takimlar", "org.mali", f"{YONETIM}/2/takimlar", "üyenin adına tıklayın"),
    ("jam-izleme", "org.mali", f"{YONETIM}/2/izleme", "Başlamadı"),
    ("istatistik", "org.mali", f"{YONETIM}/2/istatistik", "Oyununu teslim eden takım"),
]


TEK_TEMA = {"ayarlar", "basvurular", "sss-yonetimi", "albumler", "kamp", "etkinlik-egitmen", "etkinlik-basvuran",
            "hakedisim", "takimlar", "jam-izleme", "istatistik"}


def akis_gorunum(t):
    EKRAN.mkdir(parents=True, exist_ok=True)
    sorunlar = []
    oturumlar = {}
    ilk_hata = len(hatalar)
    for ad, hesap, yol, metin in SAYFALAR:
        s = oturumlar.get(hesap) or yeni_sayfa(t, hesap)
        oturumlar[hesap] = s
        for tema in (("koyu", "acik") if ad not in TEK_TEMA else ("koyu",)):
            for genislik in (1440, 1024, 375):
                s.set_viewport_size({"width": genislik, "height": 900})
                s.evaluate("t => localStorage.setItem('panel-tema', t)", tema) if s.url.startswith(ADRES) else None
                yanit = git(s, yol)
                s.evaluate("t => localStorage.setItem('panel-tema', t)", tema)
                if s.evaluate("document.documentElement.dataset.tema || 'koyu'") != tema:
                    yanit = s.reload()
                    s.wait_for_load_state("networkidle")
                assert yanit.status == 200, f"{yol}: {yanit.status}"
                if ad == "basvurular":
                    expect(s.get_by_placeholder(re.compile(metin))).to_be_visible()
                else:
                    expect(s.locator("body")).to_contain_text(metin)
                s.evaluate("document.fonts.ready.then(() => true)")
                tasma = s.evaluate("document.documentElement.scrollWidth - document.documentElement.clientWidth")
                if tasma > 0:
                    sorunlar.append(f"{ad} {genislik}px {tema}: {tasma}px yatay taşma")
                if genislik != 1024:
                    s.screenshot(path=EKRAN / f"{ad}-{genislik}-{tema}.png", full_page=True)
    sorunlar += sorted({f"{yol}: {ileti}" for _, yol, ileti in hatalar[ilk_hata:]})
    assert not sorunlar, "\n  ".join(["", *sorunlar])


def akis_ornek_oyunlar(t):
    yayinda = {"frekans-94": "Frekans 94", "son-istasyon": "Son İstasyon", "mors-kulesi": "Mors Kulesi"}
    for genislik in (1280, 375):
        s = yeni_sayfa(t)
        s.set_viewport_size({"width": genislik, "height": 800})
        hatalar = []
        s.on("console", lambda m: hatalar.append(m.text) if m.type == "error" else None)
        s.on("pageerror", lambda e: hatalar.append(str(e)))
        for slug, ad in yayinda.items():
            git(s, f"/etkinlikler/{C}/oyunlar/{slug}")
            cerceve = s.locator(f"iframe[title='{ad}']")
            cerceve.scroll_into_view_if_needed()
            oyun = cerceve.content_frame
            expect(oyun.get_by_role("heading", name=ad)).to_be_visible()
            basla = oyun.get_by_role("button", name="Başla")
            basla.click()
            expect(basla).to_be_hidden()
            s.wait_for_timeout(1500)
            s.screenshot(path=os.path.join(CIKTI, f"oyun-{slug}-{genislik}.png"))
            assert s.evaluate("document.documentElement.scrollWidth <= innerWidth"), f"{ad}: {genislik}px taşma"
        assert not hatalar, "; ".join(hatalar)


def akis_takim_uyesi(t):
    EKRAN.mkdir(parents=True, exist_ok=True)
    s = yeni_sayfa(t, "org.mali")
    git(s, f"{YONETIM}/2/takimlar")
    form = s.get_by_label("Umut Kılıç için hedef takım")
    expect(form).to_be_hidden()
    s.locator("summary", has_text="Umut Kılıç").click()
    expect(form).to_be_visible()
    s.locator("summary", has_text="Umut Kılıç").scroll_into_view_if_needed()
    s.screenshot(path=EKRAN / "takim-uyesi-acik.png")
    s.set_viewport_size({"width": 375, "height": 900})
    expect(form).to_be_visible()
    assert s.evaluate("document.documentElement.scrollWidth <= innerWidth"), "375px taşma"


AKISLAR = [
    ("1 giriş ve çıkış", akis_giris_cikis),
    ("2 profil düzenleme", akis_profil),
    ("3 etkinlik sayfası ve önizleme", akis_etkinlik_sayfasi),
    ("4 yeni başvuru ve PDF denetimi", akis_basvuru),
    ("5 başvurular masası", akis_basvuru_masasi),
    ("6 yemek ve çalışma alanı", akis_lojistik),
    ("7 etkinlik ayarları", akis_ayarlar),
    ("8 yoklama QR, takım, oyun", akis_yoklama_takim_oyun),
    ("9 jüri puan formu", akis_juri),
    ("10 yetki sınırı", akis_yetki),
    ("11 görünüm, taşma, konsol", akis_gorunum),
    ("12 örnek oyunlar", akis_ornek_oyunlar),
    ("13 takım üyesi formları", akis_takim_uyesi),
]


def main():
    global suren
    secili = [x for x in os.environ.get("E2E_AKIS", "").split(",") if x]
    sonuclar = []
    with sync_playwright() as p:
        tarayici = p.chromium.launch(channel="msedge", headless=True)
        for ad, akis in AKISLAR:
            if secili and ad.split()[0] not in secili:
                continue
            suren = ad
            basla = time.monotonic()
            try:
                akis(tarayici)
                durum = "GEÇTİ"
            except Exception:
                durum = "KALDI"
                print(f"\n--- {ad} ---\n{traceback.format_exc(limit=4)[:2500]}")
                for i, baglam in enumerate(baglamlar):
                    for sayfa in baglam.pages:
                        print(f"sayfa {i}: {sayfa.url.replace(ADRES, '')}")
                        sayfa.screenshot(path=CIKTI / f"kaldi-{ad.split()[0]}-{i}.png", full_page=True)
            sonuclar.append((durum, ad, time.monotonic() - basla))
            while baglamlar:
                baglamlar.pop().close()
        tarayici.close()

    print("\nsonuç  süre     akış")
    for durum, ad, sure in sonuclar:
        print(f"{durum}  {sure:6.1f}s  {ad}")
    if hatalar:
        print("\nTarayıcının gördüğü hata iletileri (beklenen 4xx yanıtları dahil):")
        for satir in sorted({f"  [{a}] {y}: {i[:300]}" for a, y, i in hatalar}):
            print(satir)
    sys.exit(any(d == "KALDI" for d, _, _ in sonuclar))


main()
