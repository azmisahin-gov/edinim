// Package manifest, edinim paketinin makine-okunur beyanını (manifest v2)
// tanımlar, doğrular ve dosya özetleriyle birlikte denetler.
package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/azmisahin-gov/edinim/internal/hash"
	"github.com/azmisahin-gov/edinim/internal/logchain"
)

const (
	// SchemaV2 bu paketin ürettiği şemadır.
	SchemaV2 = "akis.delil.v2"
	// SchemaV1 AKİS'in bugün okuduğu eski şemadır (uyum için).
	SchemaV1 = "akis.delil.v1"

	CopyLogical   = "logical-file-copy"
	CopyFullImage = "full-device-image"
	CopyUsedBlock = "used-block-image"
)

// Tool, edinimi yapan aletin kimliğidir. Ürün adı değil, aletin adıdır.
type Tool struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Engine  string `json:"engine,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
}

// Operator, edinmeyi fiilen yapan kişidir.
type Operator struct {
	Name         string `json:"name"`
	Registry     string `json:"registry,omitempty"`
	Organization string `json:"organization,omitempty"`
}

// Delivery, kaydı teslim eden kişi/kurumdur (operatörden ayrıdır).
type Delivery struct {
	DeliveredBy string `json:"deliveredBy,omitempty"`
	Registry    string `json:"registry,omitempty"`
	DeliveredAt string `json:"deliveredAt,omitempty"`
	Place       string `json:"place,omitempty"`
}

// Partition, disk üzerindeki bölümün ham sınırlarıdır.
type Partition struct {
	Number      int    `json:"number"`
	OffsetBytes int64  `json:"offsetBytes"`
	SizeBytes   int64  `json:"sizeBytes"`
	Type        string `json:"type,omitempty"`
	DriveLetter string `json:"driveLetter,omitempty"`
}

// Volume, bağlı birimin dosya sistemi bilgisidir.
type Volume struct {
	DriveLetter  string `json:"driveLetter,omitempty"`
	FileSystem   string `json:"fileSystem,omitempty"`
	Label        string `json:"label,omitempty"`
	VolumeSerial string `json:"volumeSerial,omitempty"`
	SizeBytes    int64  `json:"sizeBytes,omitempty"`
}

// Device, edinilen ortamın kimliğidir.
type Device struct {
	BusType        string      `json:"busType"`
	Number         int         `json:"number,omitempty"`
	Model          string      `json:"model,omitempty"`
	Serial         string      `json:"serial,omitempty"`
	VID            string      `json:"vid,omitempty"`
	PID            string      `json:"pid,omitempty"`
	Label          string      `json:"label,omitempty"`
	SizeBytes      int64       `json:"sizeBytes,omitempty"`
	Removable      bool        `json:"removable"`
	IsReadOnly     bool        `json:"isReadOnly,omitempty"`
	IsSystem       bool        `json:"isSystem,omitempty"`
	IsBoot         bool        `json:"isBoot,omitempty"`
	PartitionStyle string      `json:"partitionStyle,omitempty"`
	Partitions     []Partition `json:"partitions,omitempty"`
	Volumes        []Volume    `json:"volumes,omitempty"`
}

// Method, edinme yöntemidir; raporda aynen görünür.
type Method struct {
	CopyType             string `json:"copyType"`
	ReadOnly             string `json:"readOnly,omitempty"`
	HardwareWriteBlocker bool   `json:"hardwareWriteBlocker"`
	BadSectorPolicy      string `json:"badSectorPolicy,omitempty"`
	Tool                 Tool   `json:"tool"`
}

// File, mantıksal kopyalanan tek dosyadır.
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

// BadSector, okunamayan sektör aralığını kaydeder; sessizce atlanmaz.
type BadSector struct {
	OffsetBytes int64  `json:"offsetBytes"`
	SizeBytes   int64  `json:"sizeBytes"`
	Attempts    int    `json:"attempts,omitempty"`
	Error       string `json:"error,omitempty"`
}

// Image, Tier 2 tam aygıt imajıdır (ham .dd veya sıkıştırılmış).
type Image struct {
	Path        string      `json:"path"`
	SizeBytes   int64       `json:"sizeBytes"`
	SHA256      string      `json:"sha256"`
	Compression string      `json:"compression,omitempty"`
	BadSectors  []BadSector `json:"badSectors,omitempty"`
}

// Content, paket içindeki dosyaların kök dizinini ve sayısını taşır
// (AKİS'in v1 şemasıyla uyum için).
type Content struct {
	Root      string `json:"root,omitempty"`
	FileCount int    `json:"fileCount,omitempty"`
}

// Manifest, paketin kök beyanıdır. Log hash zinciriyle korunur.
type Manifest struct {
	Schema     string           `json:"schema"`
	Tool       Tool             `json:"tool"`
	AcquiredAt string           `json:"acquiredAt"`
	Operator   Operator         `json:"operator"`
	Delivery   Delivery         `json:"delivery,omitempty"`
	Device     Device           `json:"device"`
	Method     Method           `json:"method"`
	Content    Content          `json:"content,omitempty"`
	Image      *Image           `json:"image,omitempty"`
	Files      []File           `json:"files,omitempty"`
	Log        []logchain.Entry `json:"log"`
	Warnings   []string         `json:"warnings,omitempty"`
	Incomplete bool             `json:"incomplete,omitempty"`
	Notes      string           `json:"notes,omitempty"`
}

// Validate, manifestin zorunlu alanlarını ve günlük zincirini denetler.
// Doğrulanamayan paket "geçerli" sayılmaz.
func (m *Manifest) Validate() error {
	if m == nil {
		return fmt.Errorf("manifest boş")
	}
	if m.Schema != SchemaV2 {
		return fmt.Errorf("desteklenmeyen şema: %q (beklenen %q)", m.Schema, SchemaV2)
	}
	if strings.TrimSpace(m.Tool.Name) == "" || strings.TrimSpace(m.Tool.Version) == "" {
		return fmt.Errorf("araç adı ve sürümü zorunlu")
	}
	if m.AcquiredAt == "" {
		return fmt.Errorf("alınma zamanı (acquiredAt) zorunlu")
	}
	if _, err := time.Parse(time.RFC3339Nano, m.AcquiredAt); err != nil {
		return fmt.Errorf("acquiredAt RFC3339 değil: %w", err)
	}
	if strings.TrimSpace(m.Operator.Name) == "" {
		return fmt.Errorf("operatör adı zorunlu")
	}
	if err := validateIdentity(m.Device); err != nil {
		return err
	}
	switch m.Method.CopyType {
	case CopyLogical, CopyFullImage, CopyUsedBlock:
	default:
		return fmt.Errorf("geçersiz copyType: %q", m.Method.CopyType)
	}
	if m.Method.CopyType == CopyFullImage {
		if m.Image == nil {
			return fmt.Errorf("tam imaj yönteminde image zorunlu")
		}
	}
	if m.Image != nil {
		if strings.TrimSpace(m.Image.Path) == "" {
			return fmt.Errorf("image.path zorunlu")
		}
		if m.Image.SizeBytes <= 0 {
			return fmt.Errorf("image.sizeBytes sıfırdan büyük olmalı")
		}
		if !hash.IsHex64(m.Image.SHA256) {
			return fmt.Errorf("image.sha256 geçersiz")
		}
	}
	for i, f := range m.Files {
		if strings.TrimSpace(f.Name) == "" || strings.TrimSpace(f.RelPath) == "" {
			return fmt.Errorf("dosya %d: ad ve relPath zorunlu", i+1)
		}
		if f.SizeBytes < 0 {
			return fmt.Errorf("dosya %d: boyut negatif olamaz", i+1)
		}
		if !hash.IsHex64(f.SHA256) {
			return fmt.Errorf("dosya %d: sha256 geçersiz", i+1)
		}
	}
	if err := logchain.Verify(m.Log); err != nil {
		return fmt.Errorf("işlem günlüğü doğrulanamadı: %w", err)
	}
	return nil
}

func validateIdentity(d Device) error {
	if strings.TrimSpace(d.Model) == "" && strings.TrimSpace(d.Serial) == "" && (d.VID == "" || d.PID == "") {
		return fmt.Errorf("cihaz kimliği eksik (model/seri veya VID+PID)")
	}
	if (d.VID == "") != (d.PID == "") {
		return fmt.Errorf("VID ve PID birlikte yazılmalı")
	}
	if d.VID != "" && (!isHex4(d.VID) || !isHex4(d.PID)) {
		return fmt.Errorf("VID/PID dört haneli onaltılık olmalı")
	}
	return nil
}

func isHex4(s string) bool {
	if len(s) != 4 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// VerifyFiles, manifestteki tüm dosya ve imaj özetlerini baseDir altında
// yeniden hesaplayarak karşılaştırır.
func (m *Manifest) VerifyFiles(baseDir string) error {
	if m == nil {
		return fmt.Errorf("manifest boş")
	}
	for i, f := range m.Files {
		rel := f.PackagePath
		if rel == "" {
			rel = f.RelPath
		}
		p := filepath.Join(baseDir, filepath.FromSlash(rel))
		got, err := hash.FileSHA256(p)
		if err != nil {
			return fmt.Errorf("dosya %d (%s): %w", i+1, rel, err)
		}
		if got != strings.ToLower(f.SHA256) {
			return fmt.Errorf("dosya %d (%s): özet uyuşmuyor", i+1, rel)
		}
	}
	if m.Image != nil {
		p := filepath.Join(baseDir, filepath.FromSlash(m.Image.Path))
		got, err := hash.FileSHA256(p)
		if err != nil {
			return fmt.Errorf("imaj (%s): %w", m.Image.Path, err)
		}
		if got != strings.ToLower(m.Image.SHA256) {
			return fmt.Errorf("imaj (%s): özet uyuşmuyor", m.Image.Path)
		}
	}
	return nil
}

// Load, JSON manifest dosyasını okur.
func Load(path string) (*Manifest, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("manifest okunamadı: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, fmt.Errorf("manifest JSON değil: %w", err)
	}
	return &m, nil
}

// Save, manifesti doğrulayıp atomik olarak yazar (yarım dosya kalmaz).
func (m *Manifest) Save(path string) error {
	if err := m.Validate(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("manifest kodlanamadı: %w", err)
	}
	b = append(b, '\n')
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".manifest-*.tmp")
	if err != nil {
		return fmt.Errorf("geçici dosya açılamadı: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return fmt.Errorf("manifest yazılamadı: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("manifest diske işlenemedi: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("geçici dosya kapatılamadı: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("manifest yerine konamadı: %w", err)
	}
	return nil
}
