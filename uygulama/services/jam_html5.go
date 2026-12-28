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

	type unpackedFile struct {
		relPath string
		data    []byte
	}
	files := make([]unpackedFile, 0, len(zr.File))
	seen := make(map[string]bool)
	hasRootIndex := false
	var totalBytes int64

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

		rc, err := f.Open()
		if err != nil {
			return "", nil, 0, eventInput("file", "HTML5 paketi içeriği okunamadı.")
		}
		remaining := int64(models.MaxHTML5UnpackedBytes) - totalBytes
		data, readErr := io.ReadAll(io.LimitReader(rc, remaining+1))
		_ = rc.Close()
		if readErr != nil {
			return "", nil, 0, eventInput("file", "HTML5 paketi içeriği okunamadı.")
		}
		totalBytes += int64(len(data))
		if totalBytes > models.MaxHTML5UnpackedBytes {
			return "", nil, 0, eventInput("file", "HTML5 paketinin açılmış toplam boyutu en fazla 60 MB olabilir.")
		}

		if cleanPath == "index.html" {
			hasRootIndex = true
		}
		files = append(files, unpackedFile{relPath: cleanPath, data: data})
	}

	if !hasRootIndex {
		return "", nil, 0, eventInput("file", "HTML5 paketinin kök dizininde index.html bulunmalıdır.")
	}

	key, err := randomBundleKey()
	if err != nil {
		return "", nil, 0, err
	}

	disk := storage.From(ctx)
	written := make([]string, 0, len(files))
	for _, uf := range files {
		sk := HTML5BundleStorageKey(key, uf.relPath)
		if err := disk.Put(ctx, sk, uf.data); err != nil {
			for _, k := range written {
				_ = disk.Delete(ctx, k)
			}
			return "", nil, 0, err
		}
		written = append(written, sk)
	}
	return key, written, totalBytes, nil
}
