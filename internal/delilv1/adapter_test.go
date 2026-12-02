package delilv1

import (
	"encoding/json"
	"testing"

	"github.com/azmisahin-gov/edinim/internal/manifest"
)

func sampleV2() *manifest.Manifest {
	return &manifest.Manifest{
		Schema:     manifest.SchemaV2,
		Tool:       manifest.Tool{Name: "Edinim", Version: "0.1.0", Engine: "go"},
		AcquiredAt: "2026-12-02T10:00:00Z",
		Operator:   manifest.Operator{Name: "Operatör", Registry: "9"},
		Device: manifest.Device{
			BusType:   "usb",
			Model:     "VendorCo ProductCode",
			Serial:    "000000000000",
			VID:       "0781",
			PID:       "5567",
			Label:     "DELIL-7",
			SizeBytes: 16000000000,
			Removable: true,
			Volumes:   []manifest.Volume{{DriveLetter: "E"}},
		},
		Method:  manifest.Method{CopyType: manifest.CopyLogical, Tool: manifest.Tool{Name: "Edinim", Version: "0.1.0", Engine: "go"}},
		Content: manifest.Content{Root: "icerik/000000000000", FileCount: 1},
		Files: []manifest.File{{
			Name:        "a.wav",
			RelPath:     "DCIM/Voice/a.wav",
			PackagePath: "icerik/000000000000/DCIM/Voice/a.wav",
			SizeBytes:   10,
			SHA256:      "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		}},
	}
}

func TestFromV2(t *testing.T) {
	v1 := FromV2(sampleV2())
	if v1 == nil {
		t.Fatal("nil döndü")
	}
	if v1.Schema != manifest.SchemaV1 {
		t.Fatalf("şema = %q", v1.Schema)
	}
	if len(v1.Device.Volumes) != 1 || v1.Device.Volumes[0] != "E:" {
		t.Fatalf("birimler = %v", v1.Device.Volumes)
	}
	if v1.Device.VID != "0781" || v1.Device.PID != "5567" {
		t.Fatalf("VID/PID taşınmadı: %+v", v1.Device)
	}
	if v1.Method.Tool.Name != "Edinim" || v1.Method.Tool.Version != "0.1.0" {
		t.Fatalf("araç = %+v", v1.Method.Tool)
	}
	if v1.Content.FileCount != 1 || len(v1.Files) != 1 {
		t.Fatalf("dosya sayısı = %d/%d", v1.Content.FileCount, len(v1.Files))
	}
	if v1.Files[0].PackagePath == "" || v1.Files[0].RelPath == "" {
		t.Fatal("yollar taşınmadı")
	}
}

func TestFromV2Nil(t *testing.T) {
	if FromV2(nil) != nil {
		t.Fatal("nil girdi nil dönmeli")
	}
}

func TestV1JSONShape(t *testing.T) {
	b, err := json.Marshal(FromV2(sampleV2()))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schema", "acquiredAt", "operator", "device", "method", "content", "files"} {
		if _, ok := m[key]; !ok {
			t.Fatalf("v1 çıktısında %q yok", key)
		}
	}
}
