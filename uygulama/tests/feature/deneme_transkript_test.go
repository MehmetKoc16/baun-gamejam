package feature_test

import (
	"bytes"
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

func TestGecerliPdfOzelDiskeYazilir(t *testing.T) {
	// NEDEN: Yüklenen transkript saklanmalı ve tarayıcıya herkese açık bir URL verilmemeli.
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	pdf := denemePDF()
	response := client.ActingAs(&user).Upload("/deneme/transkript", nil, webtest.File{
		Field: "dosya", Name: "transkript.pdf", Content: pdf,
	}).AssertCreated()
	yol := response.JSON[map[string]string]()["yol"]
	if yol == "" {
		t.Fatal("yükleme yanıtında dosya yolu yok")
	}
	client.Disk("local").AssertExists(yol).AssertContents(yol, string(pdf))
	if _, err := storage.Use("local").URL(client.Context(), yol); err == nil {
		t.Fatal("özel disk herkese açık bir URL üretti")
	}
	client.NewBrowser().Get("/storage/" + yol).AssertNotFound()
}

func TestOnMegabaytiAsanPdfReddedilir(t *testing.T) {
	// NEDEN: PDF imzası doğru olsa bile boyut üst sınırını bir bayt aşan dosya reddedilmeli.
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	pdf := denemePDF()
	icerik := make([]byte, 10*1024*1024+1)
	copy(icerik, pdf)
	client.ActingAs(&user).WithHeader("Accept", "application/json").Upload("/deneme/transkript", nil, webtest.File{
		Field: "dosya", Name: "buyuk.pdf", Content: icerik,
	}).AssertUnprocessable().AssertInvalid("dosya")
}

func TestPdfUzantiliSahteDosyaReddedilir(t *testing.T) {
	// NEDEN: Dosyanın uzantısı gerçek PDF içeriği yerine geçmemeli.
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	client.ActingAs(&user).WithHeader("Accept", "application/json").Upload("/deneme/transkript", nil, webtest.File{
		Field: "dosya", Name: "sahte.pdf", Content: []byte("Bu bir düz metin dosyasıdır."),
	}).AssertUnprocessable().AssertInvalid("dosya")
}

func denemePDF() []byte {
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 72 72] /Resources << >> >>",
	}
	offsets := make([]int, 0, len(objects))
	for i, object := range objects {
		offsets = append(offsets, pdf.Len())
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, object)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, offset := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Root 1 0 R /Size %d >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return pdf.Bytes()
}
