package services

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"errors"
	"os"
	"strings"
	"testing"
)

func zlibCompress(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zlib.NewWriter(&buf)
	if _, err := zw.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func makeTestZIP(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertEventInputField(t *testing.T, err error, field, wantSubstr string) {
	t.Helper()
	if err == nil {
		t.Fatalf("alan %q için hata bekleniyordu, nil döndü", field)
	}
	var inputErr *EventInputError
	if !errors.As(err, &inputErr) {
		t.Fatalf("EventInputError bekleniyordu, gelen: %T (%v)", err, err)
	}
	if inputErr.Field != field {
		t.Fatalf("hata alanı %q bekleniyordu, gelen %q (%s)", field, inputErr.Field, inputErr.Message)
	}
	if wantSubstr != "" && !strings.Contains(inputErr.Message, wantSubstr) {
		t.Fatalf("hata iletisi %q içermeliydi, gelen: %q", wantSubstr, inputErr.Message)
	}
}

func TestInspectPDF(t *testing.T) {
	cleanPDF := []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%EOF\n")
	if err := inspectPDF(cleanPDF, true, "receipt"); err != nil {
		t.Fatalf("temiz PDF reddedildi: %v", err)
	}

	// /JS ve /J#53 reddedilir.
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /JS (alert(1)) >>\n%%EOF"), true, "receipt"), "receipt", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /J#53 (alert(1)) >>\n%%EOF"), true, "transcript"), "transcript", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /JavaScript (x) >>\n%%EOF"), false, "file"), "file", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /Launch << /F (cmd.exe) >> >>\n%%EOF"), false, "file"), "file", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /EmbeddedFiles 1 0 R >>\n%%EOF"), false, "file"), "file", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /RichMedia 1 0 R >>\n%%EOF"), false, "file"), "file", "")
	assertEventInputField(t, inspectPDF([]byte("%PDF-1.4\n<< /XFA 1 0 R >>\n%%EOF"), false, "file"), "file", "")

	// Ad sınırı: /JSx temizdir.
	if err := inspectPDF([]byte("%PDF-1.4\n<< /JSx 1 /JS_other 2 >>\n%%EOF"), true, "receipt"); err != nil {
		t.Fatalf("/JSx yanlışlıkla reddedildi: %v", err)
	}

	// Yalın /OpenAction temizdir.
	if err := inspectPDF([]byte("%PDF-1.4\n<< /Type /Catalog /OpenAction [3 0 R /Fit] >>\n%%EOF"), true, "receipt"); err != nil {
		t.Fatalf("yalın /OpenAction reddedildi: %v", err)
	}

	// Akış gövdesinde rastgele "/JS " temizdir.
	streamNoise := []byte("%PDF-1.4\n2 0 obj\n<< /Length 12 >>\nstream\nxx /JS (ok)\nendstream\nendobj\n%%EOF\n")
	if err := inspectPDF(streamNoise, true, "receipt"); err != nil {
		t.Fatalf("akış gövdesindeki rastgele /JS reddedildi: %v", err)
	}

	// Sıkıştırılmış /ObjStm içinde /JavaScript reddedilir.
	compressedBad := zlibCompress(t, []byte("10 0\n<< /S /JavaScript /JS (app.alert(1)) >>"))
	var objStmBad bytes.Buffer
	objStmBad.WriteString("%PDF-1.5\n5 0 obj\n<< /Type /ObjStm /N 1 /First 5 /Filter /FlateDecode >>\nstream\n")
	objStmBad.Write(compressedBad)
	objStmBad.WriteString("\nendstream\nendobj\n%%EOF\n")
	assertEventInputField(t, inspectPDF(objStmBad.Bytes(), true, "transcript"), "transcript", "")

	// Temiz /ObjStm kabul edilir.
	compressedClean := zlibCompress(t, []byte("10 0\n<< /Type /Page /MediaBox [0 0 612 792] >>"))
	var objStmClean bytes.Buffer
	objStmClean.WriteString("%PDF-1.5\n5 0 obj\n<< /Type /ObjStm /N 1 /First 5 /Filter /FlateDecode >>\nstream\n")
	objStmClean.Write(compressedClean)
	objStmClean.WriteString("\nendstream\nendobj\n%%EOF\n")
	if err := inspectPDF(objStmClean.Bytes(), true, "transcript"); err != nil {
		t.Fatalf("temiz ObjStm reddedildi: %v", err)
	}

	// İç içe sözlük taşıyan /ObjStm de açılıp denetlenir.
	nested := bytes.Replace(objStmBad.Bytes(), []byte("/Filter /FlateDecode"),
		[]byte("/Filter /FlateDecode /DecodeParms << /Columns 1 >>"), 1)
	assertEventInputField(t, inspectPDF(nested, true, "transcript"), "transcript", "etkin içerik")

	// Yorum satırındaki sahte "stream" etkin içeriği gizleyemez.
	fakeStream := []byte("%PDF-1.4\n5 0 obj\n<< /Type /Action % stream\n/S /JavaScript /JS (app.alert(1)) % endstream\n>>\nendobj\n%%EOF\n")
	assertEventInputField(t, inspectPDF(fakeStream, true, "receipt"), "receipt", "etkin içerik")

	// Bozuk /ObjStm "denetlenemedi" ile reddedilir.
	corruptObjStm := []byte("%PDF-1.5\n5 0 obj\n<< /Type /ObjStm /Filter /FlateDecode >>\nstream\nbozuk-zlib-verisi\nendstream\nendobj\n%%EOF\n")
	assertEventInputField(t, inspectPDF(corruptObjStm, false, "file"), "file", "denetlenemedi")

	// /Encrypt özel mesajla reddedilir.
	encrypted := []byte("%PDF-1.4\ntrailer\n<< /Root 1 0 R /Encrypt 2 0 R >>\n%%EOF\n")
	assertEventInputField(t, inspectPDF(encrypted, false, "transcript"), "transcript", "Parolalı PDF kabul edilmiyor")

	// EICAR PDF içinde reddedilir.
	eicarPDF := append([]byte("%PDF-1.4\n% "), eicarSignature...)
	eicarPDF = append(eicarPDF, []byte("\n%%EOF\n")...)
	assertEventInputField(t, inspectPDF(eicarPDF, true, "receipt"), "receipt", "zararlı")

	// %%EOF makbuzda zorunlu, transkriptte zorunlu değil.
	noEOF := []byte("%PDF-1.4\n<< /Type /Catalog >>\n")
	assertEventInputField(t, inspectPDF(noEOF, true, "receipt"), "receipt", "")
	if err := inspectPDF(noEOF, false, "transcript"); err != nil {
		t.Fatalf("transkriptte %%EOF zorunlu olmamalı: %v", err)
	}

	// Açılan ObjStm boyut sınırı aşılınca "denetlenemedi" ile reddedilir.
	bigInflated := zlibCompress(t, bytes.Repeat([]byte("a"), 2048))
	var objStmBig bytes.Buffer
	objStmBig.WriteString("%PDF-1.5\n5 0 obj\n<< /Type /ObjStm /Filter /FlateDecode >>\nstream\n")
	objStmBig.Write(bigInflated)
	objStmBig.WriteString("\nendstream\nendobj\n%%EOF\n")
	assertEventInputField(t, inspectPDFWithLimits(objStmBig.Bytes(), false, "file", pdfInspectLimits{
		maxExpandedBytes: 1024,
		maxStreams:       10,
	}), "file", "denetlenemedi")
}

func TestInspectZIP(t *testing.T) {
	// Temiz ZIP.
	clean := makeTestZIP(t, map[string][]byte{
		"src/main.gd": []byte("extends Node\nfunc _ready(): pass\n"),
		"README.md":   []byte("# Oyun\n"),
	})
	if err := inspectZIP(clean, zipPolicySource, "file"); err != nil {
		t.Fatalf("temiz ZIP reddedildi: %v", err)
	}

	// .exe kaynak kod arşivinde reddedilir.
	withExe := makeTestZIP(t, map[string][]byte{
		"bin/oyun.exe": []byte("duz metin"),
	})
	assertEventInputField(t, inspectZIP(withExe, zipPolicySource, "file"), "file", "çalıştırılabilir")

	// build politikasında .exe ve MZ imzası serbesttir.
	mzBytes := append([]byte{'M', 'Z', 0x90, 0x00}, []byte("pe-govde")...)
	buildWithExe := makeTestZIP(t, map[string][]byte{
		"oyun.exe": mzBytes,
	})
	if err := inspectZIP(buildWithExe, zipPolicyBuild, "file"); err != nil {
		t.Fatalf("build arşivinde .exe kabul edilmeliydi: %v", err)
	}

	// MZ içerikli .txt kaynak kod arşivinde reddedilir.
	mzInTxt := makeTestZIP(t, map[string][]byte{
		"not.txt": mzBytes,
	})
	assertEventInputField(t, inspectZIP(mzInTxt, zipPolicySource, "file"), "file", "çalıştırılabilir")

	// Unity eklentisi ve Gradle betiği kaynak kodda olağandır; sunumda değildir.
	project := makeTestZIP(t, map[string][]byte{
		"Assets/Plugins/eklenti.dll": mzBytes,
		"gradlew.bat":                []byte("@echo off"),
	})
	if err := inspectZIP(project, zipPolicySource, "file"); err != nil {
		t.Fatalf("proje yardımcı dosyaları reddedildi: %v", err)
	}
	assertEventInputField(t, inspectZIP(project, zipPolicySlides, "file"), "file", "çalıştırılabilir")

	// ELF içerikli dosya kaynak kod arşivinde reddedilir.
	elfInTxt := makeTestZIP(t, map[string][]byte{
		"veri.dat": {0x7f, 'E', 'L', 'F', 0x02, 0x01},
	})
	assertEventInputField(t, inspectZIP(elfInTxt, zipPolicySource, "file"), "file", "çalıştırılabilir")

	// ../x ve mutlak yol reddedilir.
	traversal := makeTestZIP(t, map[string][]byte{"../x": []byte("kotu")})
	assertEventInputField(t, inspectZIP(traversal, zipPolicyBuild, "file"), "file", "yol")

	absPath := makeTestZIP(t, map[string][]byte{"/etc/passwd": []byte("kotu")})
	assertEventInputField(t, inspectZIP(absPath, zipPolicyBuild, "file"), "file", "yol")

	// ZIP bombası: küçük arşiv, açılınca sınırı aşan sıfırlar (testte 64 KiB sınır).
	bomb := makeTestZIP(t, map[string][]byte{
		"sifirlar.bin": make([]byte, 128*1024),
	})
	assertEventInputField(t, inspectZIPWithLimits(bomb, zipPolicyBuild, "file", zipInspectLimits{
		maxEntries:    100,
		maxTotalBytes: 64 * 1024,
	}), "file", "boyutu")

	// EICAR ZIP girdisi içinde (build dahil her politikada) reddedilir.
	eicarZip := makeTestZIP(t, map[string][]byte{
		"dosya.txt": eicarSignature,
	})
	assertEventInputField(t, inspectZIP(eicarZip, zipPolicyBuild, "file"), "file", "zararlı")

	// Sunumda vbaProject.bin makrosu reddedilir.
	macroSlides := makeTestZIP(t, map[string][]byte{
		"ppt/vbaProject.bin": []byte("makro"),
	})
	assertEventInputField(t, inspectZIP(macroSlides, zipPolicySlides, "file"), "file", "Makro")

	// Sembolik bağ reddedilir.
	var symBuf bytes.Buffer
	zw := zip.NewWriter(&symBuf)
	hdr := &zip.FileHeader{Name: "link.txt", Method: zip.Deflate}
	hdr.SetMode(os.ModeSymlink | 0o777)
	w, err := zw.CreateHeader(hdr)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte("/etc/passwd"))
	_ = zw.Close()
	assertEventInputField(t, inspectZIP(symBuf.Bytes(), zipPolicyBuild, "file"), "file", "sembolik")
}
