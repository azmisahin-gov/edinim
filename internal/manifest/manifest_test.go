package manifest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/azmisahin-gov/edinim/internal/logchain"
)

const abcSHA = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"

func validManifest(t *testing.T) *Manifest {
	t.Helper()
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	l := logchain.New()
	if _, err := l.Append(at, "acquire.start", "kaynak E:"); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Append(at.Add(time.Minute), "acquire.done", "1 dosya"); err != nil {
		t.Fatal(err)
	}
	return &Manifest{
		Schema:     SchemaV2,
		Tool:       Tool{Name: "Edinim", Version: "0.1.0", Engine: "go"},
		AcquiredAt: at.Format(time.RFC3339Nano),
		Operator:   Operator{Name: "Test Kullanıcı", Registry: "1234"},
		Device: Device{
			BusType:   "usb",
			Model:     "SanDisk",
			Serial:    "SN123",
			VID:       "0781",
			PID:       "5567",
			SizeBytes: 16000000000,
			Removable: true,
		},
		Method: Method{CopyType: CopyLogical, Tool: Tool{Name: "Edinim", Version: "0.1.0"}},
		Files: []File{{
			Name:        "a.txt",
			RelPath:     "a.txt",
			PackagePath: "icerik/a.txt",
			SizeBytes:   3,
			SHA256:      abcSHA,
		}},
		Log: l.Entries(),
	}
}

func TestValidateOK(t *testing.T) {
	if err := validManifest(t).Validate(); err != nil {
		t.Fatalf("geçerli manifest reddedildi: %v", err)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Manifest)
	}{
		{"şema", func(m *Manifest) { m.Schema = "x" }},
		{"araç sürümü", func(m *Manifest) { m.Tool.Version = "" }},
		{"alınma zamanı", func(m *Manifest) { m.AcquiredAt = "dün" }},
		{"operatör", func(m *Manifest) { m.Operator.Name = "" }},
		{"cihaz kimliği", func(m *Manifest) { m.Device = Device{BusType: "usb"} }},
		{"yarım VID", func(m *Manifest) { m.Device.PID = "" }},
		{"bozuk VID", func(m *Manifest) { m.Device.VID = "78" }},
		{"copyType", func(m *Manifest) { m.Method.CopyType = "x" }},
		{"imaj yok", func(m *Manifest) { m.Method.CopyType = CopyFullImage; m.Image = nil }},
		{"dosya özeti", func(m *Manifest) { m.Files[0].SHA256 = "abc" }},
		{"günlük", func(m *Manifest) { m.Log[0].Detail = "değişti" }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m := validManifest(t)
			c.edit(m)
			if err := m.Validate(); err == nil {
				t.Fatalf("%s: geçersiz manifest kabul edildi", c.name)
			}
		})
	}
}

func TestVerifyFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "icerik"), 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "icerik", "a.txt")
	if err := os.WriteFile(p, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	m := validManifest(t)
	if err := m.VerifyFiles(dir); err != nil {
		t.Fatalf("özet doğrulanamadı: %v", err)
	}
	if err := os.WriteFile(p, []byte("abd"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.VerifyFiles(dir); err == nil {
		t.Fatal("değişmiş dosya yakalanmadı")
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "delil.v2.json")
	m := validManifest(t)
	if err := m.Save(p); err != nil {
		t.Fatalf("kaydedilemedi: %v", err)
	}
	got, err := Load(p)
	if err != nil {
		t.Fatalf("okunamadı: %v", err)
	}
	if err := got.Validate(); err != nil {
		t.Fatalf("okunan manifest geçersiz: %v", err)
	}
	if got.Device.VID != "0781" || got.Device.PID != "5567" {
		t.Fatalf("VID/PID kayboldu: %+v", got.Device)
	}
}
