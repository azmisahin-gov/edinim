//go:build windows

package readonly

import (
	"fmt"
	"os/exec"
	"strings"
	"unsafe"

	"github.com/azmisahin-gov/edinim/internal/device"
	"golang.org/x/sys/windows"
)

const (
	ioctlDiskGetDiskAttributes = 0x000700F0
	diskAttributeReadOnly      = 2
)

// GET_DISK_ATTRIBUTES: Version, Reserved1, Attributes (DWORDLONG).
// DISK_ATTRIBUTE_READ_ONLY = 0x2; 0x1 OFFLINE'dır.
type getDiskAttributes struct {
	Version    uint32
	Reserved1  uint32
	Attributes uint64
}

type windowsGuard struct {
	number int
}

func newGuard(d device.Device) (Guard, error) {
	if d.Number < 0 {
		return nil, fmt.Errorf("disk numarası bilinmiyor")
	}
	return &windowsGuard{number: d.Number}, nil
}

func (g *windowsGuard) Method() string {
	return fmt.Sprintf("diskpart: select disk %d; attributes disk set readonly", g.number)
}

func (g *windowsGuard) Set() error {
	script := fmt.Sprintf("select disk %d\r\nattributes disk set readonly\r\n", g.number)
	out, err := runDiskpart(script)
	if err != nil {
		return fmt.Errorf("salt-okunur yapılamadı: %w", err)
	}
	if err := g.Verify(); err != nil {
		return fmt.Errorf("salt-okunur doğrulanamadı: %w (diskpart: %s)", err, compact(out))
	}
	return nil
}

func (g *windowsGuard) Verify() error {
	ro, err := g.readOnly()
	if err != nil {
		return err
	}
	if !ro {
		return fmt.Errorf("disk %d salt-okunur görünmüyor", g.number)
	}
	return nil
}

func (g *windowsGuard) Release() error {
	script := fmt.Sprintf("select disk %d\r\nattributes disk clear readonly\r\n", g.number)
	if _, err := runDiskpart(script); err != nil {
		return fmt.Errorf("salt-okunurluk kaldırılamadı: %w", err)
	}
	return nil
}

func (g *windowsGuard) readOnly() (bool, error) {
	name, _ := windows.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, g.number))
	h, err := windows.CreateFile(name, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false, fmt.Errorf("disk açılamadı: %w", err)
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, unsafe.Sizeof(getDiskAttributes{}))
	ga := (*getDiskAttributes)(unsafe.Pointer(&buf[0]))
	ga.Version = uint32(unsafe.Sizeof(getDiskAttributes{}))
	var ret uint32
	if err := windows.DeviceIoControl(h, ioctlDiskGetDiskAttributes, nil, 0, &buf[0], uint32(len(buf)), &ret, nil); err != nil {
		return false, fmt.Errorf("disk nitelikleri okunamadı: %w", err)
	}
	return ga.Attributes&diskAttributeReadOnly != 0, nil
}

func runDiskpart(script string) (string, error) {
	cmd := exec.Command("diskpart.exe")
	cmd.Stdin = strings.NewReader(script)
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil {
		return text, fmt.Errorf("%v: %s", err, text)
	}
	return text, nil
}

func compact(s string) string {
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " | ")
	if len(s) > 400 {
		s = s[:400] + "..."
	}
	return s
}
