package services

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"

	"app/models"
)

type islenmisGorsel struct {
	Tam       []byte
	Kucuk     []byte
	Genislik  int
	Yukseklik int
}

// Aynı piksel sayısı biçime göre çok farklı bellek tutar (16 bit PNG, aşamalı JPEG); bu yüzden
// piksel sınırına ek olarak çözerken gereken bellek de sınırlanır.
const enFazlaCozmeBellegi = 128 << 20

// cozmeBellegi görseli çözmek için gereken belleğin üst tahminidir. data, DecodeConfig'den geçmiş olmalıdır.
func cozmeBellegi(data []byte, cfg image.Config) int64 {
	perPixel := int64(4)
	if bytes.HasPrefix(data, pngMagicHeader) {
		// IHDR: 24. bayt bit derinliği, 28. bayt satır aralama (interlace).
		if data[24] == 16 {
			perPixel = 8
		}
		if data[28] != 0 {
			perPixel *= 2
		}
	} else if jpegAsamali(data) {
		// Aşamalı JPEG'de her katsayı 4 baytla ayrıca saklanır.
		perPixel += 12
		if cfg.ColorModel == color.CMYKModel {
			perPixel += 4
		}
	}
	return int64(cfg.Width) * int64(cfg.Height) * perPixel
}

// jpegAsamali çerçeve başlığının (SOF) türünü image/jpeg'in okuduğu sırayla arar; bulamazsa
// güvenli tarafta kalıp true döner.
func jpegAsamali(data []byte) bool {
	i := 2
	for i+1 < len(data) {
		if data[i] != 0xFF {
			i++
			continue
		}
		marker := data[i+1]
		if marker == 0xFF {
			i++
			continue
		}
		i += 2
		switch {
		case marker == 0xC0 || marker == 0xC1:
			return false
		case marker == 0xC2:
			return true
		case marker == 0x00 || (marker >= 0xD0 && marker <= 0xD7):
			continue
		}
		if i+2 > len(data) {
			return true
		}
		i += int(binary.BigEndian.Uint16(data[i : i+2]))
	}
	return true
}

func gorselHatasi(message string) error {
	return eventInput("file", message)
}

// gorseliIsle yüklenen dosyayı yalnız piksel verisi üzerinden yeniden kodlar:
// EXIF/GPS, ICC, yorum ve sonuna eklenmiş baytlar çıktıya taşınamaz.
// Çağıran, bellek için agirDosyaBaslat sırasını tutmalıdır.
func gorseliIsle(data []byte) (islenmisGorsel, error) {
	var (
		decode       func([]byte) (image.Image, error)
		decodeConfig func([]byte) (image.Config, error)
	)
	switch {
	case len(data) >= len(jpegMagicHeader) && bytes.Equal(data[:len(jpegMagicHeader)], jpegMagicHeader):
		decode = func(b []byte) (image.Image, error) { return jpeg.Decode(bytes.NewReader(b)) }
		decodeConfig = func(b []byte) (image.Config, error) { return jpeg.DecodeConfig(bytes.NewReader(b)) }
	case len(data) >= len(pngMagicHeader) && bytes.Equal(data[:len(pngMagicHeader)], pngMagicHeader):
		decode = func(b []byte) (image.Image, error) { return png.Decode(bytes.NewReader(b)) }
		decodeConfig = func(b []byte) (image.Config, error) { return png.DecodeConfig(bytes.NewReader(b)) }
	default:
		return islenmisGorsel{}, gorselHatasi("Görsel geçerli bir JPEG veya PNG dosyası olmalıdır.")
	}

	cfg, err := decodeConfig(data)
	if err != nil {
		return islenmisGorsel{}, gorselHatasi("Görsel dosyası okunamadı veya bozuk.")
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > models.MaxMediaImageSide || cfg.Height > models.MaxMediaImageSide ||
		int64(cfg.Width)*int64(cfg.Height) > models.MaxMediaImagePixels {
		return islenmisGorsel{}, gorselHatasi("Görsel çözünürlüğü izin verilen sınırı aşıyor.")
	}

	if cozmeBellegi(data, cfg) > enFazlaCozmeBellegi {
		return islenmisGorsel{}, gorselHatasi("Görsel açılınca çok yer kaplıyor. Çözünürlüğünü küçültüp yeniden kaydedin.")
	}

	src, err := decode(data)
	if err != nil {
		return islenmisGorsel{}, gorselHatasi("Görsel dosyası okunamadı veya bozuk.")
	}
	orientation := 1
	if bytes.Equal(data[:len(jpegMagicHeader)], jpegMagicHeader) {
		orientation = jpegOrientation(data)
	}

	tam := yonlendir(kucult(src, models.MediaImageMaxSide), orientation)
	kucuk := yonlendir(kucult(src, models.MediaThumbMaxSide), orientation)
	var tamBuf, kucukBuf bytes.Buffer
	if err := jpeg.Encode(&tamBuf, tam, &jpeg.Options{Quality: 85}); err != nil {
		return islenmisGorsel{}, err
	}
	if err := jpeg.Encode(&kucukBuf, kucuk, &jpeg.Options{Quality: 80}); err != nil {
		return islenmisGorsel{}, err
	}
	return islenmisGorsel{
		Tam:       tamBuf.Bytes(),
		Kucuk:     kucukBuf.Bytes(),
		Genislik:  tam.Bounds().Dx(),
		Yukseklik: tam.Bounds().Dy(),
	}, nil
}

// kucult görseli en uzun kenarı maxSide olacak şekilde alan ortalamasıyla küçültür;
// küçük görseller büyütülmez. Saydam pikseller beyaz zemine oturtulur.
func kucult(src image.Image, maxSide int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	tw, th := w, h
	if w > maxSide || h > maxSide {
		if w >= h {
			tw, th = maxSide, max(1, h*maxSide/w)
		} else {
			tw, th = max(1, w*maxSide/h), maxSide
		}
	}
	pixel := pikselOkuyucu(src)
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	for y := range th {
		sy0, sy1 := y*h/th, max((y+1)*h/th, y*h/th+1)
		for x := range tw {
			sx0, sx1 := x*w/tw, max((x+1)*w/tw, x*w/tw+1)
			var r, g, bl, n uint64
			for sy := sy0; sy < sy1; sy++ {
				for sx := sx0; sx < sx1; sx++ {
					pr, pg, pb := pixel(b.Min.X+sx, b.Min.Y+sy)
					r, g, bl, n = r+uint64(pr), g+uint64(pg), bl+uint64(pb), n+1
				}
			}
			dst.SetRGBA(x, y, color.RGBA{R: uint8(r / n), G: uint8(g / n), B: uint8(bl / n), A: 255})
		}
	}
	return dst
}

// pikselOkuyucu yaygın biçimler için arayüz çağrısı yapmayan hızlı okuma döner.
func pikselOkuyucu(src image.Image) func(x, y int) (uint8, uint8, uint8) {
	switch img := src.(type) {
	case *image.YCbCr:
		return func(x, y int) (uint8, uint8, uint8) {
			yi, ci := img.YOffset(x, y), img.COffset(x, y)
			return color.YCbCrToRGB(img.Y[yi], img.Cb[ci], img.Cr[ci])
		}
	case *image.Gray:
		return func(x, y int) (uint8, uint8, uint8) {
			v := img.Pix[img.PixOffset(x, y)]
			return v, v, v
		}
	case *image.NRGBA:
		return func(x, y int) (uint8, uint8, uint8) {
			i := img.PixOffset(x, y)
			a := uint32(img.Pix[i+3])
			blend := func(c uint8) uint8 { return uint8((uint32(c)*a + 255*(255-a)) / 255) }
			return blend(img.Pix[i]), blend(img.Pix[i+1]), blend(img.Pix[i+2])
		}
	default:
		return func(x, y int) (uint8, uint8, uint8) {
			r, g, b, a := src.At(x, y).RGBA()
			white := 0xffff - a
			return uint8((r + white) >> 8), uint8((g + white) >> 8), uint8((b + white) >> 8)
		}
	}
}

// yonlendir EXIF yön etiketini piksellere uygular; etiket çıktıya yazılmadığı için
// görsel yine de doğru yönde görünür.
func yonlendir(src *image.RGBA, orientation int) *image.RGBA {
	if orientation < 2 || orientation > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := range h {
		for x := range w {
			var dx, dy int
			switch orientation {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.SetRGBA(dx, dy, src.RGBAAt(x, y))
		}
	}
	return dst
}

// jpegOrientation JPEG APP1 Exif bölümündeki 0x0112 etiketini okur; her ofset
// sınır denetiminden geçer, okunamazsa 1 (normal) döner.
func jpegOrientation(data []byte) int {
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		if marker == 0xD8 || (marker >= 0xD0 && marker <= 0xD7) || marker == 0x01 {
			i += 2
			continue
		}
		if marker == 0xDA || marker == 0xD9 {
			return 1
		}
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		segment := data[i+4 : i+2+size]
		if marker == 0xE1 && len(segment) > 14 && bytes.Equal(segment[:6], []byte("Exif\x00\x00")) {
			return tiffOrientation(segment[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	offset := int(order.Uint32(tiff[4:8]))
	if offset < 8 || offset+2 > len(tiff) {
		return 1
	}
	count := int(order.Uint16(tiff[offset : offset+2]))
	for n := range count {
		entry := offset + 2 + n*12
		if entry+12 > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[entry:entry+2]) == 0x0112 && order.Uint16(tiff[entry+2:entry+4]) == 3 {
			if v := int(order.Uint16(tiff[entry+8 : entry+10])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}
