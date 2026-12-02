// Package device, edinilebilir ortamların (USB, SD, harici disk) ortak
// tanımını ve güvenlik kurallarını taşır. Platforma özgü numaralandırma
// ayrı dosyalarda (build tag) uygulanır; bu paket saf veri tutar.
package device

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

// BusType, ortamın veri yolu türüdür (kod; etiket değil).
type BusType string

const (
	BusUSB     BusType = "usb"
	BusSD      BusType = "sd"
	BusMMC     BusType = "mmc"
	BusFixed   BusType = "fixed"
	BusVirtual BusType = "virtual"
	BusUnknown BusType = "unknown"
)

// Partition, disk üzerindeki bölümün ham sınırlarıdır.
type Partition struct {
	Number      int
	OffsetBytes int64
	SizeBytes   int64
	Type        string
	DriveLetter string
}

// Volume, bağlı birimin dosya sistemi bilgisidir.
type Volume struct {
	DriveLetter  string
	FileSystem   string
	Label        string
	VolumeSerial string
	SizeBytes    int64
}

// Device, edinilebilir bir ortamdır. ID platforma özgü kararlı kimliktir
// (ör. Windows'ta sürücü kökü).
type Device struct {
	ID             string
	Number         int
	SourcePath     string
	BusType        BusType
	Model          string
	Serial         string
	VID            string
	PID            string
	SizeBytes      int64
	SectorSize     int64
	Removable      bool
	IsSystem       bool
	IsBoot         bool
	IsReadOnly     bool
	PartitionStyle string
	Partitions     []Partition
	Volumes        []Volume
}

// ErrNotImplemented, bu derlemede platform desteği olmadığını söyler.
var ErrNotImplemented = errors.New("cihaz numaralandırma bu derlemede uygulanmadı")

// ErrUnsafeSource, sistem/boot diskinin kaynak seçilmesini engeller.
var ErrUnsafeSource = errors.New("sistem/boot diski kaynak olamaz")

// SafeSource, ortamın delil kaynağı olarak kullanılmasının güvenli olup
// olmadığını denetler. Sistem/boot diski her koşulda reddedilir.
func (d Device) SafeSource() error {
	if d.IsSystem || d.IsBoot {
		return ErrUnsafeSource
	}
	if d.ID == "" {
		return errors.New("cihaz kimliği boş")
	}
	return nil
}

// NormalizeSource, "E", "E:", "E:\\" girdilerini "E:\\" biçimine getirir.
func NormalizeSource(s string) string {
	v := strings.TrimSpace(s)
	v = strings.Trim(v, "\"'")
	if len(v) == 1 {
		v += ":"
	}
	if len(v) == 2 && v[1] == ':' {
		v += `\`
	}
	if len(v) >= 3 && v[1] == ':' && v[2] != '\\' {
		v = v[:2] + `\` + v[3:]
	}
	return v
}

// Find, kaynak metnine göre tek ortam döndürür.
func Find(source string) (Device, error) {
	id := NormalizeSource(source)
	if id == "" {
		return Device{}, errors.New("kaynak boş")
	}
	list, err := List()
	if err != nil {
		return Device{}, err
	}
	for _, d := range list {
		if strings.EqualFold(d.ID, id) {
			return d, nil
		}
	}
	if len(id) >= 2 {
		for _, d := range list {
			if strings.EqualFold(filepath.Clean(d.SourcePath), filepath.Clean(id)) {
				return d, nil
			}
		}
	}
	return Device{}, fmt.Errorf("ortam bulunamadı: %s", source)
}
