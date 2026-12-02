// Package hash, akış hâlinde SHA-256 hesaplar ve hex biçimini doğrular.
// Belleğe tam dosya almadan çalışır; büyük imajlarda da kullanılır.
package hash

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
)

const bufferSize = 1 << 20 // 1 MiB

// ReaderSHA256, r'den okunan baytların SHA-256 hex özetini döndürür.
func ReaderSHA256(r io.Reader) (string, error) {
	h := sha256.New()
	buf := make([]byte, bufferSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			if _, werr := h.Write(buf[:n]); werr != nil {
				return "", werr
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("okuma hatası: %w", err)
		}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// FileSHA256, dosyanın SHA-256 hex özetini döndürür.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("dosya açılamadı: %w", err)
	}
	defer f.Close()
	sum, err := ReaderSHA256(f)
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	return sum, nil
}

// IsHex64, s'nin 64 karakterlik küçük harfli onaltılık SHA-256 olduğunu söyler.
func IsHex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
