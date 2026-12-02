//go:build windows

package device

import "testing"

func TestParseUSBInstance(t *testing.T) {
	vid, pid, inst := parseUSBInstance(`USB\VID_0781&PID_5567\4C530001`)
	if vid != "0781" || pid != "5567" || inst != "4C530001" {
		t.Fatalf("vid=%s pid=%s inst=%s", vid, pid, inst)
	}
	if vid, _, _ := parseUSBInstance(`USBSTOR\DISK&VEN_X\1`); vid != "" {
		t.Fatal("USB olmayan kimlik kabul edildi")
	}
}

func TestSerialMatches(t *testing.T) {
	if !serialMatches("4C530001", "4C530001") || !serialMatches("4C530001&0", "4C530001") {
		t.Fatal("eşleşme bulunamadı")
	}
	if serialMatches("", "x") || serialMatches("abc", "xyz") {
		t.Fatal("yanlış eşleşme")
	}
}
