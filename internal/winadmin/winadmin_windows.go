//go:build windows

package winadmin

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	shell32          = windows.NewLazySystemDLL("shell32.dll")
	procIsUserAdmin  = shell32.NewProc("IsUserAnAdmin")
	procShellExecute = shell32.NewProc("ShellExecuteW")
)

func isAdmin() bool {
	r, _, _ := procIsUserAdmin.Call()
	return r != 0
}

// EnsureAdmin, yönetici değilse kendini UAC ile yeniden başlatır.
// Başarılıysa ErrElevated döner; çağıran süreç 0 ile çıkmalıdır.
func EnsureAdmin() error {
	if isAdmin() {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("çalıştırılabilir yol bulunamadı: %w", err)
	}
	args := make([]string, 0, len(os.Args)-1)
	for _, a := range os.Args[1:] {
		args = append(args, syscall.EscapeArg(a))
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	file, _ := windows.UTF16PtrFromString(exe)
	params, _ := windows.UTF16PtrFromString(strings.Join(args, " "))
	dir, _ := windows.UTF16PtrFromString("")
	r, _, callErr := procShellExecute.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(params)),
		uintptr(unsafe.Pointer(dir)),
		1, // SW_SHOWNORMAL
	)
	if r <= 32 {
		if callErr != nil && callErr != syscall.Errno(0) {
			return fmt.Errorf("yönetici olarak başlatılamadı: %v", callErr)
		}
		return fmt.Errorf("yönetici izni verilmedi (ShellExecute kodu %d)", r)
	}
	return ErrElevated
}
