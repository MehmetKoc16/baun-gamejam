package services

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/signintech/gopdf"
	qrcode "github.com/skip2/go-qrcode"

	"app/resources"
)

// CertificateDocument, PDF'e basılan ve sertifika satırında dondurulmuş içeriktir;
// şablon sonradan değişse de aynı numaralı belge aynı metinle yeniden üretilir.
type CertificateDocument struct {
	Number        string
	KindLabel     string
	Title         string
	RecipientName string
	Body          string
	Achievement   string
	EventName     string
	EventYear     int
	SignerName    string
	SignerTitle   string
	IssuedAt      time.Time
	VerifyURL     string
}

var (
	certificateFontOnce sync.Once
	certificateFonts    map[string][]byte
	certificateFontErr  error
)

func loadCertificateFonts() (map[string][]byte, error) {
	certificateFontOnce.Do(func() {
		certificateFonts = map[string][]byte{}
		for style, name := range map[string]string{"": "fonts/DejaVuSans.ttf", "B": "fonts/DejaVuSans-Bold.ttf"} {
			data, err := resources.Fonts.ReadFile(name)
			if err != nil {
				certificateFontErr = err
				return
			}
			certificateFonts[style] = data
		}
	})
	return certificateFonts, certificateFontErr
}

// RenderCertificatePDF saf Go ile (cgo yok) A4 yatay sertifika üretir. Gömülü yazı
// tipinde karşılığı olmayan bir karakter sessizce düşmesin diye üretim hata verir.
func RenderCertificatePDF(doc CertificateDocument) ([]byte, error) {
	fonts, err := loadCertificateFonts()
	if err != nil {
		return nil, errors.New("sertifika yazı tipi yüklenemedi")
	}
	var missing []rune
	option := gopdf.TtfOption{OnGlyphNotFound: func(r rune) { missing = append(missing, r) }}

	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4Landscape})
	pdf.SetInfo(gopdf.PdfInfo{Title: doc.Title + " — " + doc.Number, Creator: "BAÜN Game Jam", CreationDate: doc.IssuedAt})
	for style, data := range fonts {
		opt := option
		opt.Style = gopdf.Regular
		if style == "B" {
			opt.Style = gopdf.Bold
		}
		if err := pdf.AddTTFFontDataWithOption("dejavu", data, opt); err != nil {
			return nil, errors.New("sertifika yazı tipi eklenemedi")
		}
	}
	pdf.AddPage()

	const pageW, pageH = 842.0, 595.0
	pdf.SetStrokeColor(30, 41, 59)
	pdf.SetLineWidth(3)
	pdf.RectFromUpperLeftWithStyle(24, 24, pageW-48, pageH-48, "D")
	pdf.SetLineWidth(0.8)
	pdf.RectFromUpperLeftWithStyle(34, 34, pageW-68, pageH-68, "D")

	write := func(y float64, style string, size float64, text string) error {
		if err := pdf.SetFont("dejavu", style, size); err != nil {
			return err
		}
		if err := checkCertificateWidth(pdf, text, pageW-160); err != nil {
			return err
		}
		pdf.SetXY(80, y)
		return pdf.CellWithOption(&gopdf.Rect{W: pageW - 160, H: size * 1.3}, text, gopdf.CellOption{Align: gopdf.Center | gopdf.Middle})
	}

	pdf.SetTextColor(30, 41, 59)
	steps := []struct {
		y     float64
		style string
		size  float64
		text  string
	}{
		{70, "", 13, fmt.Sprintf("%s · %d", doc.EventName, doc.EventYear)},
		{100, "B", 30, doc.Title},
		{150, "", 12, doc.KindLabel},
		{190, "B", 24, doc.RecipientName},
	}
	for _, s := range steps {
		if err := write(s.y, s.style, s.size, s.text); err != nil {
			return nil, err
		}
	}

	if err := pdf.SetFont("dejavu", "", 13); err != nil {
		return nil, err
	}
	y := 240.0
	for _, paragraph := range strings.Split(doc.Body, "\n") {
		for _, line := range wrapWords(pdf, paragraph, pageW-200) {
			if y > 380 {
				return nil, errors.New("sertifika gövdesi sayfaya sığmıyor")
			}
			if err := checkCertificateWidth(pdf, line, pageW-200); err != nil {
				return nil, err
			}
			pdf.SetXY(100, y)
			if err := pdf.CellWithOption(&gopdf.Rect{W: pageW - 200, H: 18}, line, gopdf.CellOption{Align: gopdf.Center | gopdf.Middle}); err != nil {
				return nil, err
			}
			y += 19
		}
	}
	if doc.Achievement != "" {
		if err := write(max(y+8, 330), "B", 14, doc.Achievement); err != nil {
			return nil, err
		}
	}

	if err := pdf.SetFont("dejavu", "B", 12); err != nil {
		return nil, err
	}
	if err := checkCertificateWidth(pdf, doc.SignerName, 360); err != nil {
		return nil, err
	}
	pdf.SetXY(80, 455)
	if err := pdf.Cell(nil, doc.SignerName); err != nil {
		return nil, err
	}
	pdf.Line(80, 452, 300, 452)
	if err := pdf.SetFont("dejavu", "", 10); err != nil {
		return nil, err
	}
	if err := checkCertificateWidth(pdf, doc.SignerTitle, 360); err != nil {
		return nil, err
	}
	pdf.SetXY(80, 472)
	if err := pdf.Cell(nil, doc.SignerTitle); err != nil {
		return nil, err
	}
	pdf.SetXY(80, 500)
	if err := pdf.Cell(nil, "Düzenlenme tarihi: "+doc.IssuedAt.Format("02.01.2006")); err != nil {
		return nil, err
	}

	qr, err := qrcode.New(doc.VerifyURL, qrcode.Medium)
	if err != nil {
		return nil, errors.New("doğrulama karekodu üretilemedi")
	}
	qr.DisableBorder = true
	bitmap := qr.Bitmap()
	const qrSize, qrX, qrY = 96.0, pageW - 80 - 96, 400.0
	cell := qrSize / float64(len(bitmap))
	pdf.SetFillColor(0, 0, 0)
	for row, cells := range bitmap {
		for col, dark := range cells {
			if dark {
				pdf.RectFromUpperLeftWithStyle(qrX+float64(col)*cell, qrY+float64(row)*cell, cell+0.05, cell+0.05, "F")
			}
		}
	}
	if err := pdf.SetFont("dejavu", "", 8); err != nil {
		return nil, err
	}
	pdf.SetXY(qrX-140, qrY+qrSize+8)
	if err := pdf.CellWithOption(&gopdf.Rect{W: qrSize + 140, H: 10}, "Belge no: "+doc.Number, gopdf.CellOption{Align: gopdf.Right}); err != nil {
		return nil, err
	}
	pdf.SetXY(qrX-240, qrY+qrSize+20)
	if err := pdf.CellWithOption(&gopdf.Rect{W: qrSize + 240, H: 10}, "Doğrulama: "+doc.VerifyURL, gopdf.CellOption{Align: gopdf.Right}); err != nil {
		return nil, err
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("sertifika metninde yazı tipinde bulunmayan karakter var: %q", string(missing))
	}
	return pdf.GetBytesPdfReturnErr()
}

func checkCertificateWidth(pdf *gopdf.GoPdf, text string, limit float64) error {
	if strings.ContainsAny(text, "\r\n") {
		return errors.New("sertifika alanı birden çok satır içeriyor")
	}
	width, err := pdf.MeasureTextWidth(text)
	if err != nil {
		return err
	}
	if width > limit {
		return errors.New("sertifika satırı ayrılan alana sığmıyor")
	}
	return nil
}

// wrapWords satırı sözcük sınırından böler; gopdf'in SplitText'i sözcük ortasından kırar.
func wrapWords(pdf *gopdf.GoPdf, paragraph string, width float64) []string {
	var lines []string
	line := ""
	for _, word := range strings.Fields(paragraph) {
		candidate := strings.TrimSpace(line + " " + word)
		if w, err := pdf.MeasureTextWidth(candidate); err == nil && w > width && line != "" {
			lines = append(lines, line)
			candidate = word
		}
		line = candidate
	}
	return append(lines, line)
}
