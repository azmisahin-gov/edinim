// Package diskv1, AKİS'in okuduğu `akis.disk.v1` yardımcı manifestini üretir.
// Raw sektör, boş alan veya silinmiş veri içermez; yalnız disk/bölüm/birim ve
// dizin listesini taşır.
package diskv1

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/azmisahin-gov/edinim/internal/device"
)

const Schema = "akis.disk.v1"

type Source struct {
	Type             string `json:"type"`
	Path             string `json:"path"`
	TimeZone         string `json:"timeZone"`
	UTCOffsetMinutes int    `json:"utcOffsetMinutes"`
}

type Device struct {
	Model          string `json:"model,omitempty"`
	Serial         string `json:"serial,omitempty"`
	VID            string `json:"vid,omitempty"`
	PID            string `json:"pid,omitempty"`
	Label          string `json:"label,omitempty"`
	BusType        string `json:"busType"`
	SizeBytes      int64  `json:"sizeBytes,omitempty"`
	Removable      bool   `json:"removable"`
	Number         int    `json:"number"`
	PartitionStyle string `json:"partitionStyle,omitempty"`
	IsReadOnly     bool   `json:"isReadOnly"`
	IsBoot         bool   `json:"isBoot"`
	IsSystem       bool   `json:"isSystem"`
}

type Partition struct {
	Number      int    `json:"number"`
	OffsetBytes int64  `json:"offsetBytes"`
	SizeBytes   int64  `json:"sizeBytes"`
	Type        string `json:"type,omitempty"`
	DriveLetter string `json:"driveLetter,omitempty"`
	IsActive    bool   `json:"isActive"`
	IsHidden    bool   `json:"isHidden"`
}

type Volume struct {
	DriveLetter   string `json:"driveLetter"`
	FileSystem    string `json:"fileSystem,omitempty"`
	Label         string `json:"label,omitempty"`
	DriveType     string `json:"driveType,omitempty"`
	SizeBytes     int64  `json:"sizeBytes,omitempty"`
	SizeRemaining int64  `json:"sizeRemaining,omitempty"`
	VolumeSerial  string `json:"volumeSerial,omitempty"`
}

type Content struct {
	Root        string   `json:"root"`
	Directories []string `json:"directories"`
	FileCount   int      `json:"fileCount"`
}

type Doc struct {
	Schema     string      `json:"schema"`
	CapturedAt string      `json:"capturedAt"`
	Source     Source      `json:"source"`
	Device     Device      `json:"device"`
	Partitions []Partition `json:"partitions"`
	Volumes    []Volume    `json:"volumes"`
	Content    Content     `json:"content"`
}

func New(d device.Device, contentRoot string, directories []string, fileCount int) *Doc {
	_, off := time.Now().Zone()
	driveType := "Fixed"
	if d.Removable {
		driveType = "Removable"
	}
	doc := &Doc{
		Schema:     Schema,
		CapturedAt: time.Now().Format(time.RFC3339Nano),
		Source: Source{
			Type:             "device",
			Path:             d.SourcePath,
			TimeZone:         time.Local.String(),
			UTCOffsetMinutes: off / 60,
		},
		Device: Device{
			Model: d.Model, Serial: d.Serial, VID: d.VID, PID: d.PID,
			Label: volumeLabel(d), BusType: string(d.BusType), SizeBytes: d.SizeBytes,
			Removable: d.Removable, Number: d.Number, PartitionStyle: d.PartitionStyle,
			IsReadOnly: d.IsReadOnly, IsBoot: d.IsBoot, IsSystem: d.IsSystem,
		},
		Partitions: make([]Partition, 0, len(d.Partitions)),
		Volumes:    make([]Volume, 0, len(d.Volumes)),
		Content: Content{
			Root:        contentRoot,
			Directories: directories,
			FileCount:   fileCount,
		},
	}
	for _, p := range d.Partitions {
		doc.Partitions = append(doc.Partitions, Partition{
			Number: p.Number, OffsetBytes: p.OffsetBytes, SizeBytes: p.SizeBytes,
			Type: p.Type, DriveLetter: p.DriveLetter,
		})
	}
	for _, v := range d.Volumes {
		doc.Volumes = append(doc.Volumes, Volume{
			DriveLetter: v.DriveLetter, FileSystem: v.FileSystem, Label: v.Label,
			DriveType: driveType, SizeBytes: v.SizeBytes, VolumeSerial: v.VolumeSerial,
		})
	}
	if doc.Content.Directories == nil {
		doc.Content.Directories = []string{}
	}
	return doc
}

func volumeLabel(d device.Device) string {
	for _, v := range d.Volumes {
		if v.Label != "" {
			return v.Label
		}
	}
	return ""
}

func Write(path string, doc *Doc) error {
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return fmt.Errorf("disk.json kodlanamadı: %w", err)
	}
	b = append(b, '\n')
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".disk-*.tmp")
	if err != nil {
		return fmt.Errorf("geçici dosya açılamadı: %w", err)
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return fmt.Errorf("disk.json yazılamadı: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("disk.json diske işlenemedi: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("geçici dosya kapatılamadı: %w", err)
	}
	return os.Rename(name, path)
}
