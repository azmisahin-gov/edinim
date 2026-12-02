//go:build windows

package imaging

import (
	"os"
	"syscall"
	"time"
)

// fileTimes, Windows'ta oluşturma/erişim/değişiklik zamanlarını döndürür.
// Bu değerler GÖZLEMDİR; kayıt zamanı değildir.
func fileTimes(fi os.FileInfo) (created, modified, accessed string) {
	if d, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		created = time.Unix(0, d.CreationTime.Nanoseconds()).Format(time.RFC3339Nano)
		modified = time.Unix(0, d.LastWriteTime.Nanoseconds()).Format(time.RFC3339Nano)
		accessed = time.Unix(0, d.LastAccessTime.Nanoseconds()).Format(time.RFC3339Nano)
		return
	}
	modified = fi.ModTime().Format(time.RFC3339Nano)
	return
}
