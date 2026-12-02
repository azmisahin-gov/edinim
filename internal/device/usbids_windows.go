//go:build windows

package device

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	digcfPresent    = 0x00000002
	digcfAllClasses = 0x00000004
)

type spDevInfoData struct {
	cbSize    uint32
	ClassGuid windows.GUID
	DevInst   uint32
	Reserved  uintptr
}

var (
	setupapi                         = windows.NewLazySystemDLL("setupapi.dll")
	procSetupDiGetClassDevsW         = setupapi.NewProc("SetupDiGetClassDevsW")
	procSetupDiEnumDeviceInfo        = setupapi.NewProc("SetupDiEnumDeviceInfo")
	procSetupDiGetDeviceInstanceIDW  = setupapi.NewProc("SetupDiGetDeviceInstanceIdW")
	procSetupDiDestroyDeviceInfoList = setupapi.NewProc("SetupDiDestroyDeviceInfoList")
)

// usbVidPidForSerial, USB numaralandırıcısındaki örnek kimliklerini tarar ve
// seri numarası eşleşen cihazın VID/PID'sini döndürür. Bulunamazsa boş kalır.
func usbVidPidForSerial(serial string) (string, string) {
	serial = strings.TrimSpace(serial)
	if serial == "" {
		return "", ""
	}
	enum, err := windows.UTF16PtrFromString("USB")
	if err != nil {
		return "", ""
	}
	h, _, _ := procSetupDiGetClassDevsW.Call(
		0,
		uintptr(unsafe.Pointer(enum)),
		0,
		uintptr(digcfPresent|digcfAllClasses),
	)
	if h == 0 || h == ^uintptr(0) {
		return "", ""
	}
	defer procSetupDiDestroyDeviceInfoList.Call(h)

	var data spDevInfoData
	data.cbSize = uint32(unsafe.Sizeof(data))
	for i := 0; ; i++ {
		ok, _, _ := procSetupDiEnumDeviceInfo.Call(h, uintptr(i), uintptr(unsafe.Pointer(&data)))
		if ok == 0 {
			break
		}
		buf := make([]uint16, 1024)
		var required uint32
		ok, _, _ = procSetupDiGetDeviceInstanceIDW.Call(
			h,
			uintptr(unsafe.Pointer(&data)),
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(len(buf)),
			uintptr(unsafe.Pointer(&required)),
		)
		if ok == 0 {
			continue
		}
		vid, pid, inst := parseUSBInstance(windows.UTF16ToString(buf))
		if vid == "" {
			continue
		}
		if serialMatches(inst, serial) {
			return vid, pid
		}
	}
	return "", ""
}

// parseUSBInstance, "USB\VID_0781&PID_5567\SERIAL" biçimini çözer.
func parseUSBInstance(id string) (vid, pid, inst string) {
	parts := strings.Split(id, `\`)
	if len(parts) < 3 || !strings.EqualFold(parts[0], "USB") {
		return "", "", ""
	}
	ids := strings.Split(parts[1], "&")
	for _, p := range ids {
		up := strings.ToUpper(strings.TrimSpace(p))
		if strings.HasPrefix(up, "VID_") && len(up) == 8 {
			vid = up[4:]
		}
		if strings.HasPrefix(up, "PID_") && len(up) == 8 {
			pid = up[4:]
		}
	}
	if vid == "" || pid == "" {
		return "", "", ""
	}
	return vid, pid, parts[2]
}

func serialMatches(inst, serial string) bool {
	a := strings.ToUpper(strings.TrimSpace(inst))
	b := strings.ToUpper(strings.TrimSpace(serial))
	if a == "" || b == "" {
		return false
	}
	return a == b || strings.Contains(a, b) || strings.Contains(b, a)
}
