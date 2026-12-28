package services

import (
	"archive/zip"
	"bytes"
	"compress/zlib"
	"io"
	"os"
	"path"
	"strings"
)

// EICAR test imzası parçalı kurulur; kaynak dosya antivirüs yazılımlarınca silinmesin.
var eicarSignature = bytes.Join([][]byte{
	[]byte("X5O!P%@AP[4\\PZX54"),
	[]byte("(P^)7CC)7}$EICAR-"),
	[]byte("STANDARD-ANTIVIRUS-"),
	[]byte("TEST-FILE!$H+H*"),
}, nil)

var (
	elfMagicHeader = []byte{0x7f, 'E', 'L', 'F'}
	mzMagicHeader  = []byte{'M', 'Z'}
)

var forbiddenPDFNames = map[string]bool{
	"JavaScript":    true,
	"JS":            true,
	"Launch":        true,
	"EmbeddedFile":  true,
	"EmbeddedFiles": true,
	"RichMedia":     true,
	"XFA":           true,
}

var blockedExecutableExtensions = map[string]bool{
	".exe": true,
	".dll": true,
	".msi": true,
	".scr": true,
	".com": true,
	".bat": true,
	".cmd": true,
	".ps1": true,
	".vbs": true,
	".jar": true,
	".apk": true,
}

type pdfInspectLimits struct {
	maxExpandedBytes int64
	maxStreams       int
}

var defaultPDFLimits = pdfInspectLimits{
	maxExpandedBytes: 32 << 20,
	maxStreams:       2000,
}

// Kaynak projelerinde bulunması olağan yardımcı dosyalar (Unity eklentileri, gradlew.bat, gradle-wrapper.jar).
var projectHelperExtensions = map[string]bool{".dll": true, ".jar": true, ".bat": true, ".cmd": true, ".ps1": true}

type zipPolicy struct {
	blockExecutables    bool
	allowProjectHelpers bool
	blockVBAMacro       bool
}

var (
	zipPolicySource = zipPolicy{blockExecutables: true, allowProjectHelpers: true}
	zipPolicySlides = zipPolicy{blockExecutables: true, blockVBAMacro: true}
	zipPolicyBuild  = zipPolicy{blockExecutables: false}
	zipPolicyHTML5  = zipPolicy{blockExecutables: true}
)

type zipInspectLimits struct {
	maxEntries    int
	maxTotalBytes int64
}

var defaultZIPLimits = zipInspectLimits{
	maxEntries:    5000,
	maxTotalBytes: 200 << 20,
}

func rejectEICAR(data []byte, field string) error {
	if bytes.Contains(data, eicarSignature) {
		return eventInput(field, "Dosyada zararlı içerik imzası tespit edildi.")
	}
	return nil
}

func inspectPDF(data []byte, requireEOF bool, field string) error {
	return inspectPDFWithLimits(data, requireEOF, field, defaultPDFLimits)
}

func inspectPDFWithLimits(data []byte, requireEOF bool, field string, limits pdfInspectLimits) error {
	if err := rejectEICAR(data, field); err != nil {
		return err
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		return eventInput(field, "Geçerli bir PDF dosyası değil.")
	}
	if requireEOF && !bytes.HasSuffix(bytes.TrimSpace(data), []byte("%%EOF")) {
		return eventInput(field, "PDF yapısı eksik veya bozuk.")
	}

	var totalExpanded int64
	streamCount := 0
	pos := 0
	for pos < len(data) {
		streamIdx, bodyStart, found := findNextPDFStream(data, pos)
		if !found {
			return checkPDFNames(data[pos:], field)
		}
		headerChunk := data[pos:streamIdx]
		if err := checkPDFNames(headerChunk, field); err != nil {
			return err
		}
		streamCount++
		if streamCount > limits.maxStreams {
			return eventInput(field, "PDF içeriği denetlenemedi.")
		}
		endIdx := bytes.Index(data[bodyStart:], []byte("endstream"))
		if endIdx < 0 {
			return eventInput(field, "PDF içeriği denetlenemedi.")
		}
		body := data[bodyStart : bodyStart+endIdx]
		if isObjStmHeader(headerChunk) {
			zr, err := zlib.NewReader(bytes.NewReader(body))
			if err != nil {
				return eventInput(field, "PDF içeriği denetlenemedi.")
			}
			remaining := limits.maxExpandedBytes - totalExpanded
			inflated, readErr := io.ReadAll(io.LimitReader(zr, remaining+1))
			_ = zr.Close()
			if readErr != nil {
				return eventInput(field, "PDF içeriği denetlenemedi.")
			}
			totalExpanded += int64(len(inflated))
			if totalExpanded > limits.maxExpandedBytes {
				return eventInput(field, "PDF içeriği denetlenemedi.")
			}
			if err := rejectEICAR(inflated, field); err != nil {
				return err
			}
			if err := checkPDFNames(inflated, field); err != nil {
				return err
			}
		} else if err := checkPDFStreamNames(body, field); err != nil {
			return err
		}
		pos = bodyStart + endIdx + len("endstream")
	}
	return nil
}

func isPDFWhitespace(b byte) bool {
	return b == 0x00 || b == '\t' || b == '\n' || b == '\f' || b == '\r' || b == ' '
}

func isPDFDelimiter(b byte) bool {
	if isPDFWhitespace(b) {
		return true
	}
	switch b {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	}
	return false
}

// findNextPDFStream veri içinde pos konumundan itibaren bir sonraki PDF "stream" anahtar sözcüğünü
// ve gövdesinin başlangıç konumunu bulur.
func findNextPDFStream(data []byte, pos int) (streamIdx, bodyStart int, found bool) {
	needle := []byte("stream")
	cur := pos
	for cur < len(data) {
		rel := bytes.Index(data[cur:], needle)
		if rel < 0 {
			return 0, 0, false
		}
		idx := cur + rel
		after := idx + len(needle)
		beforeOK := idx == 0 || isPDFDelimiter(data[idx-1])
		if beforeOK && after < len(data) {
			if data[after] == '\r' && after+1 < len(data) && data[after+1] == '\n' {
				return idx, after + 2, true
			}
			if data[after] == '\n' || data[after] == '\r' {
				return idx, after + 1, true
			}
		}
		cur = idx + 1
	}
	return 0, 0, false
}

func isObjStmHeader(header []byte) bool {
	if i := bytes.LastIndex(header, []byte("endobj")); i >= 0 {
		header = header[i:]
	}
	for i := 0; i < len(header); i++ {
		if header[i] != '/' {
			continue
		}
		end := i + 1
		for end < len(header) && !isPDFDelimiter(header[end]) {
			end++
		}
		if decodePDFName(header[i+1:end]) == "ObjStm" {
			return true
		}
		i = end - 1
	}
	return false
}

func checkPDFNames(chunk []byte, field string) error {
	return scanPDFNames(chunk, field, false)
}

// checkPDFStreamNames "% stream" gibi sahte bir akış başlığıyla gizlenen etkin içeriği yakalar.
// Üç dört harflik adlar sıkıştırılmış veride rastgele çıkabildiği için burada aranmaz;
// JavaScript eylemi zaten /JavaScript adını taşımak zorundadır.
func checkPDFStreamNames(body []byte, field string) error {
	return scanPDFNames(body, field, true)
}

func scanPDFNames(chunk []byte, field string, longNamesOnly bool) error {
	for i := 0; i < len(chunk); i++ {
		if chunk[i] != '/' {
			continue
		}
		end := i + 1
		for end < len(chunk) && !isPDFDelimiter(chunk[end]) {
			end++
		}
		name := decodePDFName(chunk[i+1 : end])
		if longNamesOnly && len(name) < len("Launch") {
			i = end - 1
			continue
		}
		if name == "Encrypt" && !longNamesOnly {
			return eventInput(field, "Parolalı PDF kabul edilmiyor; parolasız kaydedip yeniden yükleyin.")
		}
		if forbiddenPDFNames[name] {
			return eventInput(field, "PDF dosyası izin verilmeyen etkin içerik barındırıyor.")
		}
		i = end - 1
	}
	return nil
}

func decodePDFName(raw []byte) string {
	if bytes.IndexByte(raw, '#') < 0 {
		return string(raw)
	}
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		if raw[i] == '#' && i+2 < len(raw) {
			hi, ok1 := hexNibble(raw[i+1])
			lo, ok2 := hexNibble(raw[i+2])
			if ok1 && ok2 {
				out = append(out, hi<<4|lo)
				i += 2
				continue
			}
		}
		out = append(out, raw[i])
	}
	return string(out)
}

func hexNibble(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	default:
		return 0, false
	}
}

func inspectZIP(data []byte, policy zipPolicy, field string) error {
	return inspectZIPWithLimits(data, policy, field, defaultZIPLimits)
}

func inspectZIPWithLimits(data []byte, policy zipPolicy, field string, limits zipInspectLimits) error {
	if err := rejectEICAR(data, field); err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return eventInput(field, "Geçerli bir ZIP arşivi değil.")
	}
	if len(zr.File) > limits.maxEntries {
		return eventInput(field, "Arşiv izin verilenden fazla dosya içeriyor.")
	}

	var totalBytes int64
	buf := make([]byte, 32*1024)
	overlapLen := len(eicarSignature) - 1

	for _, f := range zr.File {
		if f.Flags&0x1 != 0 {
			return eventInput(field, "Parolalı ZIP arşivi kabul edilmiyor.")
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return eventInput(field, "Arşiv sembolik bağ içeremez.")
		}
		rawName := f.Name
		isDir := strings.HasSuffix(rawName, "/")
		checkName := strings.TrimSuffix(rawName, "/")
		if !isSafeZIPPath(checkName, isDir) {
			return eventInput(field, "Arşiv geçersiz dosya yolu içeriyor.")
		}
		if isDir {
			continue
		}

		if policy.blockVBAMacro && strings.EqualFold(path.Base(checkName), "vbaProject.bin") {
			return eventInput(field, "Makro içeren sunum dosyaları kabul edilmiyor.")
		}
		ext := strings.ToLower(path.Ext(checkName))
		blockExecutable := policy.blockExecutables && !(policy.allowProjectHelpers && projectHelperExtensions[ext])
		if blockExecutable && blockedExecutableExtensions[ext] {
			return eventInput(field, "Arşivde çalıştırılabilir dosya bulunamaz.")
		}

		rc, err := f.Open()
		if err != nil {
			return eventInput(field, "Arşiv içeriği okunamadı.")
		}
		var header [4]byte
		headerLen := 0
		var tail []byte

		for {
			n, readErr := rc.Read(buf)
			if n > 0 {
				chunk := buf[:n]
				totalBytes += int64(n)
				if totalBytes > limits.maxTotalBytes {
					_ = rc.Close()
					return eventInput(field, "Arşivin açılmış boyutu izin verilen sınırı aşıyor.")
				}
				if headerLen < len(header) {
					copied := copy(header[headerLen:], chunk)
					headerLen += copied
					if blockExecutable && hasExecutableMagic(header[:headerLen]) {
						_ = rc.Close()
						return eventInput(field, "Arşivde çalıştırılabilir dosya bulunamaz.")
					}
				}
				if containsEICARChunk(tail, chunk) {
					_ = rc.Close()
					return eventInput(field, "Dosyada zararlı içerik imzası tespit edildi.")
				}
				tail = keepTail(tail, chunk, overlapLen)
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				_ = rc.Close()
				return eventInput(field, "Arşiv içeriği okunamadı.")
			}
		}
		_ = rc.Close()
	}
	return nil
}

func isSafeZIPPath(name string, allowEmpty bool) bool {
	if name == "" {
		return allowEmpty
	}
	if strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\:\x00") {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return false
		}
	}
	return true
}

func hasExecutableMagic(head []byte) bool {
	if len(head) >= 2 && bytes.Equal(head[:2], mzMagicHeader) {
		return true
	}
	if len(head) >= 4 && bytes.Equal(head[:4], elfMagicHeader) {
		return true
	}
	return false
}

func containsEICARChunk(tail, chunk []byte) bool {
	if bytes.Contains(chunk, eicarSignature) {
		return true
	}
	if len(tail) == 0 {
		return false
	}
	combined := make([]byte, 0, len(tail)+min(len(chunk), len(eicarSignature)))
	combined = append(combined, tail...)
	combined = append(combined, chunk[:min(len(chunk), len(eicarSignature))]...)
	return bytes.Contains(combined, eicarSignature)
}

func keepTail(prev, chunk []byte, maxLen int) []byte {
	if maxLen <= 0 {
		return nil
	}
	if len(chunk) >= maxLen {
		return append(prev[:0], chunk[len(chunk)-maxLen:]...)
	}
	combined := append(prev, chunk...)
	if len(combined) > maxLen {
		combined = combined[len(combined)-maxLen:]
	}
	out := make([]byte, len(combined))
	copy(out, combined)
	return out
}
