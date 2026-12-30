package services

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"strings"

	"go.laravel.com/storage"

	"app/models"
)

var allowedHTML5Extensions = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "text/javascript; charset=utf-8",
	".mjs":   "text/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".gif":   "image/gif",
	".webp":  "image/webp",
	".svg":   "image/svg+xml",
	".wav":   "audio/wav",
	".mp3":   "audio/mpeg",
	".ogg":   "audio/ogg",
	".wasm":  "application/wasm",
	".ttf":   "font/ttf",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".txt":   "text/plain; charset=utf-8",
	".data":  "application/octet-stream",
	".pck":   "application/octet-stream",
}

func HTML5ContentType(relPath string) (string, bool) {
	ext := strings.ToLower(path.Ext(relPath))
	ct, ok := allowedHTML5Extensions[ext]
	return ct, ok
}

// CleanHTML5Path kullanıcıdan veya zip içinden gelen göreli yolu doğrular;
// zip-slip (..), mutlak yol, ters bölü ve kontrol karakterlerini reddeder.
func CleanHTML5Path(raw string) (string, bool) {
	if raw == "" || strings.ContainsAny(raw, "\\:\x00") {
		return "", false
	}
	for _, r := range raw {
		if r < 32 || r == 127 {
			return "", false
		}
	}
	if strings.HasPrefix(raw, "/") {
		return "", false
	}
	parts := strings.Split(raw, "/")
	cleanParts := make([]string, 0, len(parts))
	for _, p := range parts {
		if p == "" || p == "." || p == ".." {
			return "", false
		}
		cleanParts = append(cleanParts, p)
	}
	if len(cleanParts) == 0 {
		return "", false
	}
	cleaned := strings.Join(cleanParts, "/")
	if path.Clean(cleaned) != cleaned || strings.HasPrefix(cleaned, "../") || cleaned == ".." {
		return "", false
	}
	return cleaned, true
}

func HTML5BundleStorageKey(bundleKey, relPath string) string {
	return "html5-bundles/" + bundleKey + "/" + relPath
}

func randomBundleKey() (string, error) {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

// extractHTML5Zip yüklenen HTML5 zip paketini güvenlik kurallarına göre doğrular
// ve private depolama diskinde rastgele bir sürüm klasörüne açar.
func extractHTML5Zip(ctx context.Context, zipBytes []byte) (bundleKey string, writtenKeys []string, expandedBytes int64, err error) {
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return "", nil, 0, eventInput("file", "HTML5 paketi geçerli bir ZIP arşivi olmalıdır.")
	}

	type packedFile struct {
		relPath string
		file    *zip.File
	}
	files := make([]packedFile, 0, len(zr.File))
	seen := make(map[string]bool)
	hasRootIndex := false

	for _, f := range zr.File {
		if f.Mode()&os.ModeSymlink != 0 {
			return "", nil, 0, eventInput("file", "HTML5 paketi sembolik bağ içeremez.")
		}
		rawName := f.Name
		if strings.HasSuffix(rawName, "/") {
			// Klasör girdisi: yine de zip-slip ve ters bölü açısından denetle.
			trimmed := strings.TrimSuffix(rawName, "/")
			if trimmed != "" {
				if _, ok := CleanHTML5Path(trimmed); !ok {
					return "", nil, 0, eventInput("file", "HTML5 paketi geçersiz klasör yolu içeriyor.")
				}
			}
			continue
		}

		cleanPath, ok := CleanHTML5Path(rawName)
		if !ok {
			return "", nil, 0, eventInput("file", "HTML5 paketi geçersiz dosya yolu içeriyor (mutlak yol veya .. kullanılamaz).")
		}
		if _, allowed := HTML5ContentType(cleanPath); !allowed {
			return "", nil, 0, eventInput("file", fmt.Sprintf("HTML5 paketinde izin verilmeyen dosya uzantısı: %s", cleanPath))
		}
		if seen[cleanPath] {
			return "", nil, 0, eventInput("file", "HTML5 paketinde yinelenen dosya yolu bulunuyor.")
		}
		seen[cleanPath] = true

		if len(files) >= models.MaxHTML5FileCount {
			return "", nil, 0, eventInput("file", fmt.Sprintf("HTML5 paketi en fazla %d dosya içerebilir.", models.MaxHTML5FileCount))
		}

		if cleanPath == "index.html" {
			hasRootIndex = true
		}
		files = append(files, packedFile{relPath: cleanPath, file: f})
	}

	if !hasRootIndex {
		return "", nil, 0, eventInput("file", "HTML5 paketinin kök dizininde index.html bulunmalıdır.")
	}

	key, err := randomBundleKey()
	if err != nil {
		return "", nil, 0, err
	}

	// Dosyalar belleğe alınmadan tek tek diske akıtılır; hata olursa yazılanlar geri silinir.
	disk := storage.From(ctx)
	written := make([]string, 0, len(files))
	budget := &paketButcesi{kalan: models.MaxHTML5UnpackedBytes}
	for _, pf := range files {
		sk := HTML5BundleStorageKey(key, pf.relPath)
		if err := html5DosyasiYaz(ctx, disk, sk, pf.file, budget); err != nil {
			for _, k := range written {
				_ = disk.Delete(ctx, k)
			}
			return "", nil, 0, err
		}
		written = append(written, sk)
	}
	return key, written, models.MaxHTML5UnpackedBytes - budget.kalan, nil
}

// paketButcesi paketin bütün dosyalarının paylaştığı açılmış boyut sınırıdır.
type paketButcesi struct{ kalan int64 }

// butceliOkuyucu açılan baytları bütçeden düşer. Paket kaynaklı hatayı ayrıca saklar;
// böylece disk hatasıyla karışmaz.
type butceliOkuyucu struct {
	kaynak io.Reader
	butce  *paketButcesi
	hata   error
}

func (b *butceliOkuyucu) Read(p []byte) (int, error) {
	n, err := b.kaynak.Read(p)
	b.butce.kalan -= int64(n)
	if b.butce.kalan < 0 {
		b.hata = eventInput("file", "HTML5 paketinin açılmış toplam boyutu en fazla 60 MB olabilir.")
		return 0, b.hata
	}
	if err != nil && err != io.EOF {
		b.hata = eventInput("file", "HTML5 paketi içeriği okunamadı.")
		return n, b.hata
	}
	return n, err
}

func html5DosyasiYaz(ctx context.Context, disk *storage.Disk, key string, f *zip.File, budget *paketButcesi) error {
	rc, err := f.Open()
	if err != nil {
		return eventInput("file", "HTML5 paketi içeriği okunamadı.")
	}
	defer rc.Close()
	reader := &butceliOkuyucu{kaynak: rc, butce: budget}
	if err := disk.WriteStream(ctx, key, reader); err != nil {
		if reader.hata != nil {
			return reader.hata
		}
		return err
	}
	return nil
}
