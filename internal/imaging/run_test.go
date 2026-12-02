package imaging

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/azmisahin-gov/edinim/internal/device"
	"github.com/azmisahin-gov/edinim/internal/logchain"
	"github.com/azmisahin-gov/edinim/internal/manifest"
)

func TestSafeRoot(t *testing.T) {
	cases := []struct {
		name string
		d    device.Device
		want string
	}{
		{"seri", device.Device{Serial: "SN 1:2"}, "SN_1_2"},
		{"etiket", device.Device{Volumes: []device.Volume{{Label: "DELIL-7"}}}, "DELIL-7"},
		{"model", device.Device{Model: "VendorCo ProductCode"}, "VendorCo_ProductCode"},
		{"bos", device.Device{}, "cihaz"},
		{"yasak", device.Device{Serial: `a/b\c:d*e?f"g<h>i|j`}, "a_b_c_d_e_f_g_h_i_j"},
	}
	for _, c := range cases {
		if got := safeRoot(c.d); got != c.want {
			t.Errorf("%s: safeRoot = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestInsideVolume(t *testing.T) {
	base := filepath.Join(t.TempDir(), "src")
	if err := os.MkdirAll(filepath.Join(base, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !insideVolume(base, filepath.Join(base, "sub")) {
		t.Fatal("alt klasör kaynak içinde sayılmadı")
	}
	if insideVolume(base, filepath.Join(t.TempDir(), "out")) {
		t.Fatal("ayrı klasör kaynak içinde sayıldı")
	}
}

func TestAllParents(t *testing.T) {
	got := allParents([]manifest.File{{RelPath: "a/b/c.txt"}, {RelPath: "a/d.txt"}})
	if len(got) != 2 || !contains(got, "a") || !contains(got, "a/b") {
		t.Fatalf("allParents = %v", got)
	}
}

func TestCollect(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "DCIM", "Voice"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "DCIM", "Voice", "a.wav"), []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "b.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	lg := &runLogger{chain: logchain.New(), out: io.Discard}
	files, dirs, warnings, err := collect(src, false, lg)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || len(warnings) != 0 {
		t.Fatalf("files=%d warnings=%v", len(files), warnings)
	}
	if files[0].rel != "DCIM/Voice/a.wav" {
		t.Fatalf("sıra/rel = %q", files[0].rel)
	}
	if !contains(dirs, "DCIM") || !contains(dirs, "DCIM/Voice") {
		t.Fatalf("dirs = %v", dirs)
	}
	// Yalnız ses
	files, _, _, err = collect(src, true, lg)
	if err != nil || len(files) != 1 || files[0].rel != "DCIM/Voice/a.wav" {
		t.Fatalf("audio-only = %d %v", len(files), err)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestCopyFileHash(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.txt")
	dst := filepath.Join(dir, "b.txt")
	if err := os.WriteFile(src, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	sum, n, err := copyFileHash(src, dst)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 || sum != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("n=%d sum=%s", n, sum)
	}
	got, err := os.ReadFile(dst)
	if err != nil || strings.TrimSpace(string(got)) != "abc" {
		t.Fatalf("kopya = %q %v", got, err)
	}
}

func TestRunTier2NotImplemented(t *testing.T) {
	_, err := Run(context.Background(), Plan{Operator: "Test", TargetDir: t.TempDir(), Tier: TierFullImage}, nil)
	if err == nil || !strings.Contains(err.Error(), ErrNotImplemented.Error()) {
		t.Fatalf("Tier 2 ErrNotImplemented bekleniyordu: %v", err)
	}
}
