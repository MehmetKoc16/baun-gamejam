package services

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/jpeg"
	"strings"
	"testing"
	"time"
)

// pngBasligi yalnız IHDR taşıyan bir PNG üretir: bellek sınırı piksel çözülmeden uygulanmalıdır.
func pngBasligi(w, h uint32, bitDepth, interlace byte) []byte {
	ihdr := binary.BigEndian.AppendUint32([]byte("IHDR"), w)
	ihdr = binary.BigEndian.AppendUint32(ihdr, h)
	ihdr = append(ihdr, bitDepth, 6, 0, 0, interlace)
	out := binary.BigEndian.AppendUint32([]byte("\x89PNG\r\n\x1a\n"), 13)
	out = append(out, ihdr...)
	return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(ihdr))
}

// jpegBasligi küçük bir JPEG'in çerçeve başlığındaki boyutu ve türü değiştirir.
func jpegBasligi(t *testing.T, w, h uint16, progressive bool) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	i := bytes.Index(data, []byte{0xFF, 0xC0, 0x00, 0x11})
	if i < 0 {
		t.Fatal("SOF0 bulunamadı")
	}
	if progressive {
		data[i+1] = 0xC2
	}
	binary.BigEndian.PutUint16(data[i+5:], h)
	binary.BigEndian.PutUint16(data[i+7:], w)
	return data
}

// Küçük dosya boyutu belleği korumaz: 0,2 MB'lık 16 bit PNG canlı ölçümde 400 MB'tan fazla tuttu.
func TestGorselCozmeBellegiBicimeGoreSinirlanir(t *testing.T) {
	const cokYer = "çok yer kaplıyor"
	for _, c := range []struct {
		name     string
		data     []byte
		rejected bool
	}{
		{"24 MP 8 bit PNG", pngBasligi(5656, 4242, 8, 0), false},
		{"24 MP 16 bit PNG", pngBasligi(5656, 4242, 16, 0), true},
		{"24 MP aralıklı PNG", pngBasligi(5656, 4242, 8, 1), true},
		{"24 MP normal JPEG", jpegBasligi(t, 5656, 4242, false), false},
		{"24 MP aşamalı JPEG", jpegBasligi(t, 5656, 4242, true), true},
		{"4K aşamalı JPEG", jpegBasligi(t, 3840, 2160, true), false},
	} {
		// Veri yalnız başlık olduğundan kabul edilenler de "bozuk" hatası alır; önemli olan hangi denetimde durduğudur.
		_, err := gorseliIsle(c.data)
		if err == nil {
			t.Fatalf("%s: hata bekleniyordu", c.name)
		}
		if got := strings.Contains(err.Error(), cokYer); got != c.rejected {
			t.Errorf("%s: bellek sınırına takılma = %v, beklenen %v (%v)", c.name, got, c.rejected, err)
		}
	}
	// Dolgu baytları ve öndeki bölümler türü gizleyememeli.
	padded := append([]byte{0xFF, 0xD8, 0xFF, 0xE1, 0x00, 0x04, 0xFF, 0xC0, 0x00, 0xFF, 0xFF}, 0xFF, 0xC2, 0x00, 0x11)
	if !jpegAsamali(padded) {
		t.Error("EXIF içindeki sahte SOF0 gerçek aşamalı başlığı gizledi")
	}
}

// Aynı anda tek ağır dosya işlenir; bekleyen, süre dolunca anlaşılır hata alır.
func TestAgirDosyaSirasiTekTekIslerVeBeklemeyiSinirlar(t *testing.T) {
	old := agirDosyaBekleme
	agirDosyaBekleme = 30 * time.Millisecond
	t.Cleanup(func() { agirDosyaBekleme = old })

	release, err := agirDosyaBaslat(context.Background(), "file")
	if err != nil {
		t.Fatal(err)
	}
	_, err = agirDosyaBaslat(context.Background(), "file")
	assertEventInputField(t, err, "file", "başka dosyaları işliyor")

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := agirDosyaBaslat(canceled, "file"); !errors.Is(err, context.Canceled) {
		t.Fatalf("iptal edilen istek beklemeyi bırakmalı: %v", err)
	}

	release()
	release() // İkinci çağrı başkasının sırasını bırakmamalı.
	next, err := agirDosyaBaslat(context.Background(), "file")
	if err != nil {
		t.Fatal(err)
	}
	defer next()
	if _, err := agirDosyaBaslat(context.Background(), "file"); err == nil {
		t.Fatal("aynı anda iki dosya işlenmemeli")
	}
}
