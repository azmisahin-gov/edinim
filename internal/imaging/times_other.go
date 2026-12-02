//go:build !windows

package imaging

import (
	"os"
	"time"
)

// fileTimes, Windows dışında yalnız değişiklik zamanını verir; oluşturma ve
// erişim zamanı taşınmaz (boş kalır, uydurulmaz).
func fileTimes(fi os.FileInfo) (created, modified, accessed string) {
	modified = fi.ModTime().Format(time.RFC3339Nano)
	return
}
