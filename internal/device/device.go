// Package device, edinilebilir ortamların (USB, SD, harici disk) ortak
// tanımını ve güvenlik kurallarını taşır. Platforma özgü numaralandırma
// ayrı dosyalarda (build tag) uygulanır; bu paket saf veri tutar.
package device

import "errors"

// BusType, ortamın veri yolu türüdür (kod; etiket değil).
type BusType string

const (
	BusUSB     BusType = "usb"
	BusSD      BusType = "sd"
	BusMMC     BusType = "mmc"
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
// (ör. Windows'ta disk numarası, Linux'ta /dev/sdX).
type Device struct {
	ID             string
	BusType        BusType
	Model          string
	Serial         string
	VID            string
	PID            string
	SizeBytes      int64
	Removable      bool
	IsSystem       bool
	IsBoot         bool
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

// List, bu platformda bulunan ortamları döndürür.
func List() ([]Device, error) { return nil, ErrNotImplemented }

// ByID, kimliğe göre tek ortam döndürür.
func ByID(id string) (Device, error) { return Device{}, ErrNotImplemented }
