package services

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/signintech/gopdf"
	"github.com/xuri/excelize/v2"
)

const (
	BicimCSV  = "csv"
	BicimXLSX = "xlsx"
	BicimPDF  = "pdf"
)

// RaporTablosu dışa aktarılan tek bir tablodur. Sayısal sütunlar Excel'de sayı olarak
// yazılır; tutarlar ondalık metinden gelir, kayan noktaya hiç çevrilmez.
type RaporTablosu struct {
	Baslik    string
	Basliklar []string
	Sayisal   []bool
	Satirlar  [][]string
}

type Rapor struct {
	Baslik   string
	Alt      string
	Uretim   time.Time
	Tablolar []RaporTablosu
}

type DisaAktarim struct {
	DosyaAdi    string
	ContentType string
	Icerik      []byte
}

var (
	ondalikSayi      = regexp.MustCompile(`^-?[0-9]{1,15}(\.[0-9]{1,4})?$`)
	sayfaAdiTemizle  = regexp.MustCompile(`[\[\]:*?/\\]`)
	gecersizBicimErr = eventInput("bicim", "Dışa aktarma biçimi csv, xlsx veya pdf olmalıdır.")
)

func gecerliBicim(bicim string) error {
	switch bicim {
	case BicimCSV, BicimXLSX, BicimPDF:
		return nil
	}
	return gecersizBicimErr
}

// raporuYaz raporu istenen biçime çevirir. Kullanıcı girdisi taşıyabilen her metin hücresi
// formül enjeksiyonuna karşı (=, +, -, @ ile başlayan) kaçışlanır.
func raporuYaz(r Rapor, bicim, dosyaKoku string) (DisaAktarim, error) {
	switch bicim {
	case BicimCSV:
		data, err := raporCSV(r)
		return DisaAktarim{DosyaAdi: dosyaKoku + ".csv", ContentType: "text/csv; charset=utf-8", Icerik: data}, err
	case BicimXLSX:
		data, err := raporXLSX(r)
		return DisaAktarim{DosyaAdi: dosyaKoku + ".xlsx",
			ContentType: "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", Icerik: data}, err
	case BicimPDF:
		data, err := raporPDF(r)
		return DisaAktarim{DosyaAdi: dosyaKoku + ".pdf", ContentType: "application/pdf", Icerik: data}, err
	}
	return DisaAktarim{}, gecersizBicimErr
}

func raporCSV(r Rapor) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("\xEF\xBB\xBF")
	w := csv.NewWriter(&buf)
	w.Comma = ';'
	_ = w.Write([]string{sanitizeCSVCell(r.Baslik)})
	if r.Alt != "" {
		_ = w.Write([]string{sanitizeCSVCell(r.Alt)})
	}
	for _, t := range r.Tablolar {
		_ = w.Write([]string{})
		_ = w.Write([]string{sanitizeCSVCell(t.Baslik)})
		_ = w.Write(sanitizeRow(t.Basliklar))
		for _, row := range t.Satirlar {
			_ = w.Write(sanitizeRow(row))
		}
	}
	w.Flush()
	return buf.Bytes(), w.Error()
}

func sanitizeRow(row []string) []string {
	out := make([]string, len(row))
	for i, cell := range row {
		out[i] = sanitizeCSVCell(cell)
	}
	return out
}

func raporXLSX(r Rapor) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	_ = f.SetDocProps(&excelize.DocProperties{Title: r.Baslik, Creator: "BAÜN Game Jam", Created: r.Uretim.UTC().Format(time.RFC3339)})
	bold, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for i, t := range r.Tablolar {
		name := sayfaAdi(t.Baslik, used)
		if i == 0 {
			if err := f.SetSheetName("Sheet1", name); err != nil {
				return nil, err
			}
		} else if _, err := f.NewSheet(name); err != nil {
			return nil, err
		}
		if err := f.SetCellStr(name, "A1", sanitizeCSVCell(r.Baslik+" — "+t.Baslik)); err != nil {
			return nil, err
		}
		if r.Alt != "" {
			_ = f.SetCellStr(name, "A2", sanitizeCSVCell(r.Alt))
		}
		for col, h := range t.Basliklar {
			cell, _ := excelize.CoordinatesToCellName(col+1, 4)
			if err := f.SetCellStr(name, cell, sanitizeCSVCell(h)); err != nil {
				return nil, err
			}
			_ = f.SetCellStyle(name, cell, cell, bold)
			colName, _ := excelize.ColumnNumberToName(col + 1)
			_ = f.SetColWidth(name, colName, colName, 22)
		}
		for rowIdx, row := range t.Satirlar {
			for col, value := range row {
				cell, _ := excelize.CoordinatesToCellName(col+1, rowIdx+5)
				numeric := col < len(t.Sayisal) && t.Sayisal[col] && ondalikSayi.MatchString(value)
				if numeric {
					err = f.SetCellDefault(name, cell, value)
				} else {
					err = f.SetCellStr(name, cell, sanitizeCSVCell(value))
				}
				if err != nil {
					return nil, err
				}
			}
		}
	}
	if len(r.Tablolar) == 0 {
		_ = f.SetCellStr("Sheet1", "A1", sanitizeCSVCell(r.Baslik))
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func sayfaAdi(baslik string, used map[string]bool) string {
	name := strings.TrimSpace(sayfaAdiTemizle.ReplaceAllString(baslik, " "))
	name = strings.Trim(name, "'")
	if runes := []rune(name); len(runes) > 28 {
		name = string(runes[:28])
	}
	if name == "" {
		name = "Tablo"
	}
	base := name
	for n := 2; used[strings.ToLower(name)]; n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	used[strings.ToLower(name)] = true
	return name
}

// raporPDF raporu A4 yatay, gömülü DejaVu yazı tipiyle tablolar halinde basar.
func raporPDF(r Rapor) ([]byte, error) {
	fonts, err := loadCertificateFonts()
	if err != nil {
		return nil, errors.New("rapor yazı tipi yüklenemedi")
	}
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4Landscape})
	pdf.SetInfo(gopdf.PdfInfo{Title: r.Baslik, Creator: "BAÜN Game Jam", CreationDate: r.Uretim})
	for style, data := range fonts {
		opt := gopdf.TtfOption{Style: gopdf.Regular}
		if style == "B" {
			opt.Style = gopdf.Bold
		}
		if err := pdf.AddTTFFontDataWithOption("dejavu", data, opt); err != nil {
			return nil, errors.New("rapor yazı tipi eklenemedi")
		}
	}
	const pageW, pageH, margin, rowH = 842.0, 595.0, 36.0, 16.0
	width := pageW - 2*margin
	y := margin
	newPage := func() {
		pdf.AddPage()
		y = margin
	}
	text := func(x, w float64, style string, size float64, value string, align int) error {
		if err := pdf.SetFont("dejavu", style, size); err != nil {
			return err
		}
		pdf.SetXY(x, y)
		return pdf.CellWithOption(&gopdf.Rect{W: w, H: rowH}, fitText(pdf, value, w-4), gopdf.CellOption{Align: align | gopdf.Middle})
	}
	newPage()
	if err := text(margin, width, "B", 16, r.Baslik, gopdf.Left); err != nil {
		return nil, err
	}
	y += 22
	if r.Alt != "" {
		if err := text(margin, width, "", 10, r.Alt, gopdf.Left); err != nil {
			return nil, err
		}
		y += rowH
	}
	for _, t := range r.Tablolar {
		if y > pageH-margin-4*rowH {
			newPage()
		}
		y += 8
		if err := text(margin, width, "B", 12, t.Baslik, gopdf.Left); err != nil {
			return nil, err
		}
		y += rowH + 2
		cols := max(1, len(t.Basliklar))
		colW := width / float64(cols)
		header := func() error {
			pdf.SetFillColor(226, 232, 240)
			pdf.RectFromUpperLeftWithStyle(margin, y, width, rowH, "F")
			for i, h := range t.Basliklar {
				if err := text(margin+float64(i)*colW+2, colW, "B", 9, h, gopdf.Left); err != nil {
					return err
				}
			}
			y += rowH
			return nil
		}
		if err := header(); err != nil {
			return nil, err
		}
		for _, row := range t.Satirlar {
			if y > pageH-margin-rowH {
				newPage()
				if err := header(); err != nil {
					return nil, err
				}
			}
			for i, value := range row {
				align := gopdf.Left
				if i < len(t.Sayisal) && t.Sayisal[i] {
					align = gopdf.Right
				}
				if err := text(margin+float64(i)*colW+2, colW-4, "", 9, value, align); err != nil {
					return nil, err
				}
			}
			pdf.SetStrokeColor(203, 213, 225)
			pdf.SetLineWidth(0.4)
			pdf.Line(margin, y+rowH, margin+width, y+rowH)
			y += rowH
		}
	}
	return pdf.GetBytesPdfReturnErr()
}

func fitText(pdf *gopdf.GoPdf, value string, width float64) string {
	value = strings.ReplaceAll(strings.ReplaceAll(value, "\r", " "), "\n", " ")
	if w, err := pdf.MeasureTextWidth(value); err != nil || w <= width {
		return value
	}
	runes := []rune(value)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		if w, err := pdf.MeasureTextWidth(string(runes) + "…"); err == nil && w <= width {
			break
		}
	}
	return string(runes) + "…"
}
