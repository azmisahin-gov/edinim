package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/azmisahin-gov/edinim/internal/logchain"
	"github.com/azmisahin-gov/edinim/internal/manifest"
)

const abcSHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

func writeCase(t *testing.T) (dir, manifestPath, dataPath string) {
	t.Helper()
	dir = t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "icerik"), 0o755); err != nil {
		t.Fatal(err)
	}
	dataPath = filepath.Join(dir, "icerik", "a.txt")
	if err := os.WriteFile(dataPath, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	l := logchain.New()
	if _, err := l.Append(at, "acquire.start", ""); err != nil {
		t.Fatal(err)
	}
	m := &manifest.Manifest{
		Schema:     manifest.SchemaV2,
		Tool:       manifest.Tool{Name: "Edinim", Version: " 0.1.0"},
		AcquiredAt: at.Format(time.RFC3339Nano),
		Operator:   manifest.Operator{Name: "Test"},
		Device:     manifest.Device{BusType: "usb", Model: "SanDisk", Serial: "SN1", VID: "0781", PID: "5567", Removable: true},
		Method:     manifest.Method{CopyType: manifest.CopyLogical, Tool: manifest.Tool{Name: "Edinim", Version: "0.1.0"}},
		Files: []manifest.File{{
			Name: "a.txt", RelPath: "a.txt", PackagePath: "icerik/a.txt", SizeBytes: 3, SHA256: abcSHA,
		}},
		Log: l.Entries(),
	}
	manifestPath = filepath.Join(dir, "delil.v2.json")
	if err := m.Save(manifestPath); err != nil {
		t.Fatal(err)
	}
	return dir, manifestPath, dataPath
}

func run(args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := Run(args, &out, &errb)
	return code, out.String(), errb.String()
}

func TestVersion(t *testing.T) {
	code, out, _ := run("version")
	if code != 0 || !strings.Contains(out, "Edinim") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}

func TestHelpAndUnknown(t *testing.T) {
	if code, out, _ := run("help"); code != 0 || !strings.Contains(out, "Kullanım") {
		t.Fatalf("help code=%d", code)
	}
	if code, _, errs := run("yok"); code != 2 || !strings.Contains(errs, "bilinmeyen komut") {
		t.Fatalf("unknown code=%d err=%q", code, errs)
	}
	if code, _, _ := run(); code != 2 {
		t.Fatalf("boş argüman code=%d", code)
	}
}

func TestVerifyOK(t *testing.T) {
	_, mp, _ := writeCase(t)
	code, out, errs := run("verify", mp)
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errs)
	}
	if !strings.Contains(out, "DOĞRULANDI") {
		t.Fatalf("çıktı: %q", out)
	}
}

func TestVerifyTamperedFile(t *testing.T) {
	_, mp, dp := writeCase(t)
	if err := os.WriteFile(dp, []byte("abd"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := run("verify", mp); code != 1 {
		t.Fatalf("değişmiş dosya kabul edildi (code=%d)", code)
	}
}

func TestVerifyUsage(t *testing.T) {
	if code, _, _ := run("verify"); code != 2 {
		t.Fatal("eksik argüman 2 dönmeli")
	}
}

func TestNotImplementedCommands(t *testing.T) {
	if code, _, errs := run("devices"); code != 2 || !strings.Contains(errs, "uygulanmadı") {
		t.Fatalf("devices code=%d err=%q", code, errs)
	}
	if code, _, _ := run("acquire", "--source", "E:", "--out", t.TempDir()); code != 2 {
		t.Fatal("acquire bu iskelette 2 dönmeli")
	}
}
