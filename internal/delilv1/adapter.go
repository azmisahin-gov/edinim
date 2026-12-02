// Package delilv1, v2 manifestini AKİS'in bugün okuduğu v1 şemasına çevirir.
// Amaç geçiş döneminde uygulamayı kırmamak: yeni motor hem delil.v2.json
// hem de uyumlu delil.json üretir.
package delilv1

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/azmisahin-gov/edinim/internal/manifest"
)

// Manifest, AKİS'in beklediği `akis.delil.v1` yapısıdır.
type Manifest struct {
	Schema     string   `json:"schema"`
	AcquiredAt string   `json:"acquiredAt"`
	Operator   Operator `json:"operator"`
	Delivery   Delivery `json:"delivery,omitempty"`
	Device     Device   `json:"device"`
	Method     Method   `json:"method"`
	Content    Content  `json:"content"`
	Files      []File   `json:"files"`
	Notes      string   `json:"notes,omitempty"`
}

type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Engine  string `json:"engine,omitempty"`
}

type Operator struct {
	Name         string `json:"name"`
	Registry     string `json:"registry,omitempty"`
	Organization string `json:"organization,omitempty"`
}

type Delivery struct {
	DeliveredBy string `json:"deliveredBy,omitempty"`
	Registry    string `json:"registry,omitempty"`
	DeliveredAt string `json:"deliveredAt,omitempty"`
	Place       string `json:"place,omitempty"`
}

type Device struct {
	BusType   string   `json:"busType"`
	Model     string   `json:"model,omitempty"`
	Serial    string   `json:"serial,omitempty"`
	VID       string   `json:"vid,omitempty"`
	PID       string   `json:"pid,omitempty"`
	Label     string   `json:"label,omitempty"`
	SizeBytes int64    `json:"sizeBytes,omitempty"`
	Volumes   []string `json:"volumes,omitempty"`
	Removable bool     `json:"removable"`
}

type Method struct {
	ReadOnly             string      `json:"readOnly,omitempty"`
	HardwareWriteBlocker bool        `json:"hardwareWriteBlocker"`
	CopyType             string      `json:"copyType"`
	Image                interface{} `json:"image"`
	Tool                 Tool        `json:"tool"`
}

type Content struct {
	Root      string `json:"root,omitempty"`
	FileCount int    `json:"fileCount"`
}

type File struct {
	Name        string `json:"name"`
	RelPath     string `json:"relPath"`
	PackagePath string `json:"packagePath,omitempty"`
	SizeBytes   int64  `json:"sizeBytes"`
	SHA256      string `json:"sha256"`
	CreatedAt   string `json:"createdAt,omitempty"`
	ModifiedAt  string `json:"modifiedAt,omitempty"`
	AccessedAt  string `json:"accessedAt,omitempty"`
}

// FromV2, v2 manifestini v1 yapısına çevirir. Nil girdide nil döner.
func FromV2(m *manifest.Manifest) *Manifest {
	if m == nil {
		return nil
	}
	tool := m.Method.Tool
	if strings.TrimSpace(tool.Name) == "" {
		tool = m.Tool
	}
	vols := make([]string, 0, len(m.Device.Volumes))
	for _, v := range m.Device.Volumes {
		d := strings.TrimSpace(v.DriveLetter)
		if d == "" {
			continue
		}
		if !strings.HasSuffix(d, ":") {
			d += ":"
		}
		vols = append(vols, d)
	}
	files := make([]File, 0, len(m.Files))
	for _, f := range m.Files {
		files = append(files, File{
			Name:        f.Name,
			RelPath:     f.RelPath,
			PackagePath: f.PackagePath,
			SizeBytes:   f.SizeBytes,
			SHA256:      f.SHA256,
			CreatedAt:   f.CreatedAt,
			ModifiedAt:  f.ModifiedAt,
			AccessedAt:  f.AccessedAt,
		})
	}
	count := m.Content.FileCount
	if count == 0 {
		count = len(files)
	}
	return &Manifest{
		Schema:     manifest.SchemaV1,
		AcquiredAt: m.AcquiredAt,
		Operator: Operator{
			Name:         m.Operator.Name,
			Registry:     m.Operator.Registry,
			Organization: m.Operator.Organization,
		},
		Delivery: Delivery{
			DeliveredBy: m.Delivery.DeliveredBy,
			Registry:    m.Delivery.Registry,
			DeliveredAt: m.Delivery.DeliveredAt,
			Place:       m.Delivery.Place,
		},
		Device: Device{
			BusType:   m.Device.BusType,
			Model:     m.Device.Model,
			Serial:    m.Device.Serial,
			VID:       m.Device.VID,
			PID:       m.Device.PID,
			Label:     m.Device.Label,
			SizeBytes: m.Device.SizeBytes,
			Volumes:   vols,
			Removable: m.Device.Removable,
		},
		Method: Method{
			ReadOnly:             m.Method.ReadOnly,
			HardwareWriteBlocker: m.Method.HardwareWriteBlocker,
			CopyType:             m.Method.CopyType,
			Image:                nil,
			Tool: Tool{
				Name:    tool.Name,
				Version: tool.Version,
				Engine:  tool.Engine,
			},
		},
		Content: Content{Root: m.Content.Root, FileCount: count},
		Files:   files,
		Notes:   m.Notes,
	}
}

// Save, v1 manifestini atomik olarak yazar.
func Save(path string, m *Manifest) error {
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("delil.json kodlanamadı: %w", err)
	}
	b = append(b, '\n')
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".delil-*.tmp")
	if err != nil {
		return fmt.Errorf("geçici dosya açılamadı: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return fmt.Errorf("delil.json yazılamadı: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("delil.json diske işlenemedi: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("geçici dosya kapatılamadı: %w", err)
	}
	return os.Rename(name, path)
}
