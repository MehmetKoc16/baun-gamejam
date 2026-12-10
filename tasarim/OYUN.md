# Gemiyle keşif: oyun tasarımı + sözleşme v3 (2026-12-10)

v1 ve v2 sözleşmeleri AYNEN geçerli; v3 yalnız EKLER. Hikâye ve içerik: SENARYO.md (tıkla-keşfet
taslağıydı; karakterler, bölge bilgileri, ilkeler aynen geçerli, oynanış gemiye uyarlandı).

## Akış
1. Açılış animasyonu (mevcut) biter → ada üstünde iki kart: **"Oyna: adayı gemiyle keşfet"** ve
   **"Hızlı bakış: sade sayfa"**. Seçim localStorage `derleniyor_mod` ('oyun'|'sade'). Daha önce seçildiyse kart
   gösterilmez, o mod açılır. Üst menüde her an "Sade görünüm" / "Oyuna dön" geçişi.
   Hareket azaltma / WebGL yok / dokunmatik zayıf cihaz: kart yine çıkar ama "Oyna" uyarı notu taşır; WebGL yoksa yalnız sade.
2. **Sade mod** = bugünkü kaydırmalı sayfa (bölge panelleri, kapanış, görev günlüğü); bug avı, dümen HUD'ı kalır.
3. **Oyun modu**: sayfa kaydırması kilitli, tam ekran sahne. Gemi adadan ~30 birim açıkta, adaya dönük
   başlar; kamera arkadan takip (gemi.takipKamerasi). Telsiz (Fener Bekçisi) 2 balon: hedef 4 iskele.
4. Kontrol: W/S/A/D, ok tuşları; dokunmatikte sol alt joystick (v2'deki). Gemi hep elle kontrolde.
5. Üst ortada **pusula şeridi**: seçili hedefin yönü ve mesafesi; hedef sırası Liman → Kamp → Volkan → Kale,
   oyuncu görev günlüğünden başka hedef seçebilir. Hedef iskelenin üstünde dünyada hafif ışık sütunu.
6. Gemi bir iskelenin 6 birim yakınına girince alt ortada "Karaya çık [E]" (dokunmatikte düğme).
   Basınca: gemi durur, kamera ~1.5 sn'de bölgenin yakın plan kamerasına uçar, o bölgenin karakteri konuşur
   (diyalog kutusu, SENARYO.md metinleri), "Bilgiyi göster" bilgi paneli. Kapatınca (Esc / "Denize dön")
   kamera gemiye döner. İlk ziyarette bölge **derlenir** (görsel geçiş + rozet ilerlemesi).
7. Denizde 6 **şişe** (yüzen, hafif parlayan): gemi 2.5 birim yakından geçince toplanır, mesaj kartı açılır
   (SSS maddesi). Kıyıdaki 7 bug (v2) tıklamayla yakalanmaya devam eder (oyun modunda da raycast).
8. Şamandıra yarışı (v2) oyun modunda her zaman görünür; ilk kapıdan geçince başlar.
9. 4 bölge derlenince final: kale üstünde havai fişek + "Ada derlendi · Şimdi sıra senin oyununda · Başvur" kartı.
10. "Başvur" üst menüde HER ZAMAN; oyun ilerlemesine bağlı değil.

## Başlangıç (derlenmemiş) görünüm
- Liman: fener ışığı ve huzmesi KAPALI, kulübe penceresi karanlık.
- Kamp: ateş ışığı %25, kıvılcım yok.
- Volkan: lav parıltısı %20, duman yok.
- Kale: pencere/kupa ışıkları kapalı.
Derlenince ~2 sn'de mevcut (bugünkü) parlaklığa yükselir. Sade modda her şey derlenmiş görünür.

## Sahne API eki (v3)
- `ayarlar.mod`: 'oyun'|'sade' (verilmezse 'sade' = v2 davranışı).
- `ayarlar.derlenenler`: string[] bölge kimlikleri (localStorage `derleniyor_derlenen`).
- `ayarlar.toplananSiseler`: string[] (localStorage `derleniyor_siseler`).
- `modDegistir(mod)`: 'oyun' → kaydırma kamerası askıya, gemi elle, oyun kamerası; 'sade' → v2 davranışı.
- `karayaCik(id)` / `denizeDon()`: kamera geçişleri; gemi kara modunda girdi almaz.
- `bolgeDerle(id)`: görsel geçiş (idempotent).
- `hedefSec(id)`: pusula ve ışık sütunu hedefi.
- Olaylar (olayDinle):
  - `'pusula'` `{ hedef, aci, mesafe }` ~10 Hz; aci = hedefin gemi burnuna göre açısı (radyan, + sağ).
  - `'iskele-yakin'` `{ id | null }` değişimde.
  - `'kara'` `{ id, durum: 'iniyor'|'indi'|'donuyor'|'denizde' }`.
  - `'sise'` `{ id, kalan, toplam }`.
  - `'derlendi'` `{ id, toplam: derlenenSayisi }`; 4'te `'ada-derlendi'` `{}` (sahne havai fişeği kendisi patlatır).
- Bölge kimlikleri: 'basvuru' (Liman), 'kamp', 'jam' (Volkan), 'odul' (Kale). Şişe kimlikleri: 'sise-1'..'sise-6'.

## İçerik (sahte veri; ileride Laravel prop)
`icerik.json` (üst katman yükler): bolgeler[id] = { ad, karakter, diyalog: [string, ...] (en çok 3 balon,
balon ≤ 2 cümle), panel: { baslik, bolumler: [{ baslik, metin | liste }], eylem?: { metin, hedef } } };
siseler[id] = { soru, cevap }; telsiz: { baslangic: [..], ipucu: [..], final: [..] }. Metinler SENARYO.md'den.
