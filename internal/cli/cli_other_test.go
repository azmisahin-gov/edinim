//go:build !windows

package cli

import (
	"strings"
	"testing"
)

func TestNotImplementedCommands(t *testing.T) {
	if code, _, errs := run("devices"); code != 2 || !strings.Contains(errs, "uygulanmadı") {
		t.Fatalf("devices code=%d err=%q", code, errs)
	}
	if code, _, _ := run("acquire", "--source", "E:", "--out", t.TempDir()); code != 2 {
		t.Fatal("acquire bu platformda 2 dönmeli")
	}
}
