# Sözleşme: 3D sahne katmanı ↔ üst katman (konsept "Derleniyor")

Sayfa iki katmandan oluşur ve iki ayrı ajan yazar:
- **Sahne katmanı** (`sahne.js`): tam ekran, sabit (position: fixed) tek bir `<canvas>` üzerinde WebGL/Three.js.
- **Üst katman** (`index.html`, `styles.css`, `arayuz.js`): canvas'ın üstündeki gerçek HTML: kod yazımı,
  başlık, metinler, düğmeler, kaydırma, telefon/hareket-azaltma sürümü.
İki katman YALNIZ aşağıdaki arayüzle konuşur. Başka global değişken, başka DOM erişimi yok.
(Sahne yalnız kendisine verilen canvas'a çizer ve pencerenin pointermove/resize/visibilitychange olaylarını dinler.)

## Hikâye (her iki katman bunu bilir)
1. Siyah ekran. Üst katman monospace fontla 6-8 satır "kod" yazar (oyunu kuran kod). Süre ≈ 2,5 sn.
2. Son satır "derleniyor..." olur; üst katman `sahne.derle({ kutu })` çağırır ve aynı karede DOM'daki kod metnini gizler.
3. Sahne, kod metnini aynı ekran konumunda parçacık olarak çizer; parçacıklar dağılır, havada döner ve
   suyun ortasında low-poly bir ADA olarak birleşir (≈ 2,2 sn). Su yüzeyi belirir. `derle()` çözülür (resolve).
4. Üst katman başlığı (h1) ve "Başvur" düğmesini getirir. Fare suyun üstünde gezdikçe su halka halka dalgalanır.
5. Kullanıcı aşağı kaydırınca kamera adanın 4 bölgesini sırayla gezer; üst katman her bölgede o aşamanın metnini gösterir.

## Ada ve bölgeler
| sıra | id | bölge (3D) | etkinlik aşaması | oran |
|---|---|---|---|---|
| 1 | `basvuru` | küçük liman, iskele ve fener | Başvuru (10-28 Şubat 2027) | 0.00 |
| 2 | `kamp` | çadırlar ve kamp ateşi | Eğitim kampı (8-26 Mart 2027) | 0.33 |
| 3 | `jam` | sönmüş, içi kızıl ışıklı küçük volkan | Game Jam (2-4 Nisan 2027, 48 saat) | 0.66 |
| 4 | `odul` | tepedeki küçük kale ve kupa | Sonuçlar ve ödül (9 Nisan 2027) | 1.00 |

## API: `sahne.js` (ES modülü)

```js
export async function sahneyiKur(canvas, ayarlar) // → Promise<Sahne>; WebGL2 yoksa reject eder (Error('webgl-yok'))

ayarlar = {
  tema: {               // CSS değişkenlerinden okunur; hepsi '#rrggbb'
    zemin, murekkep, vurgu1, vurgu2, su, kara
  },
  kalite: 'yuksek' | 'dusuk',   // 'dusuk': telefon / zayıf cihaz → daha az parçacık, dalga yok, DPR 1
  kodSatirlari: string[],        // üst katmanın yazdığı kod; parçacıklar bu metinden doğar
  kodFontu: '500 15px "JetBrains Mono", monospace'  // canvas 2D font dizesi; DOM'daki kodla aynı
}

Sahne = {
  bolgeler: [{ id: 'basvuru', oran: 0 }, { id: 'kamp', oran: 0.33 }, { id: 'jam', oran: 0.66 }, { id: 'odul', oran: 1 }],
  derle({ kutu }): Promise<void>, // kutu = DOM'daki kod bloğunun getBoundingClientRect(); parçacıklar orada doğar
  atla(): void,                   // her şeyi anında bitmiş duruma getirir: ada kurulu, kamera oran 0'da; bekleyen derle() hemen çözülür
  ilerle(oran: number): void,     // 0..1; kamera bölgeler arasında yumuşak yol (CatmullRom) boyunca; aynı karede çok çağrılabilir
  temaUygula(tema): void,
  duraklat(): void,
  devamEt(): void,
  yokEt(): void
}
```

Kurallar:
- `derle()` çağrılmadan önce canvas yalnız `tema.zemin` rengindedir (siyah ekran).
- `derle()` iki kez çağrılırsa ikincisi ilkinin sözünü döndürür. `derle()` sürerken `atla()` gelirse hemen bitir.
- `ilerle()` `derle()` bitmeden çağrılırsa yalnız değeri saklar; ada kurulunca o orandan başlar.
- Fare dalgaları yalnız `kalite: 'yuksek'` ve fare (pointerType 'mouse') ile; dokunmatikte yok.
- Sahne kendi animasyon döngüsünü yönetir; `document.hidden` iken ve `duraklat()` sonrası çizmez.

## Üst katman açısından
- `arayuz.js` sahneyi `import('./sahne.js')` ile yükler. URL'de `?taklit` varsa ya da gerçek sahne yüklenemezse
  `./sahne-taklit.js` kullanır (aynı API, basit 2D çizim). Hareket azaltma açıksa veya `sahneyiKur` reject ederse
  sahne HİÇ yüklenmez; statik sürüm gösterilir.
- Tema renkleri `styles.css` başındaki `:root` değişkenlerinden okunup `sahneyiKur`'a verilir
  (`--renk-zemin`, `--renk-murekkep`, `--renk-vurgu-1`, `--renk-vurgu-2`, `--renk-su`, `--renk-kara`).
