package diskv1

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/azmisahin-gov/edinim/internal/device"
)

func TestNewAndWrite(t *testing.T) {
	d := device.Device{
		ID: "E:\\", Number: 2, SourcePath: "E:\\",
		BusType: device.BusUSB, Model: "VendorCo ProductCode", Serial: "0001",
		VID: "0781", PID: "5567", SizeBytes: 1000, Removable: true,
		Volumes: []device.Volume{{DriveLetter: "E:", FileSystem: "FAT32", Label: "DELIL", VolumeSerial: "1A2B"}},
	}
	doc := New(d, "icerik/0001", []string{"DCIM", "DCIM/Voice"}, 2)
	if doc.Schema != Schema {
		t.Fatalf("şema = %q", doc.Schema)
	}
	if doc.Device.VID != "0781" || doc.Device.Number != 2 {
		t.Fatalf("cihaz = %+v", doc.Device)
	}
	if len(doc.Content.Directories) != 2 || doc.Content.FileCount != 2 {
		t.Fatalf("içerik = %+v", doc.Content)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "disk.json")
	if err := Write(p, doc); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["schema"] != Schema {
		t.Fatalf("json şeması = %v", raw["schema"])
	}
	content := raw["content"].(map[string]any)
	if _, ok := content["directories"].([]any); !ok {
		t.Fatalf("directories dizi değil: %T", content["directories"])
	}
}

func TestNilDirectoriesBecomeArray(t *testing.T) {
	doc := New(device.Device{ID: "E:\\"}, "icerik/x", nil, 0)
	if doc.Content.Directories == nil {
		t.Fatal("nil directories JSON'da null olur")
	}
}
