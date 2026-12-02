// Package imaging, Tier 1 mantıksal kopya ve Tier 2 imaj işlerinin planını,
// ilerlemesini ve sonucunu tanımlar. Tier 2 henüz uygulanmadı.
package imaging

import (
	"errors"
)

// Tier, edinme kademesidir.
type Tier string

const (
	TierLogical   Tier = "logical-file-copy"
	TierFullImage Tier = "full-device-image"
	TierUsedBlock Tier = "used-block-image"
)

// Plan, tek bir edinme işinin girdisidir.
type Plan struct {
	Source               string
	TargetDir            string
	Tier                 Tier
	HardwareWriteBlocker bool
	Operator             string
	OperatorRegistry     string
	Organization         string
	DeliveredBy          string
	DeliveredRegistry    string
	DeliveredAt          string
	DeliveryPlace        string
	AudioOnly            bool
	// AllowNonRemovable yalnız testlerde (VHD) kullanılır; gerçek delilde false.
	AllowNonRemovable bool
}

// Progress, uzun süren işlerde kullanıcıya gösterilecek ilerlemedir.
type Progress struct {
	Phase      string
	Current    string
	BytesDone  int64
	BytesTotal int64
}

// Result, tamamlanan edinmenin özetidir.
type Result struct {
	PackageDir   string
	ZipPath      string
	Files        int
	Bytes        int64
	ImagePath    string
	ImageSHA256  string
	ManifestPath string
}

// ErrNotImplemented, istenen kademe bu derlemede yoksa döner.
var ErrNotImplemented = errors.New("istenen edinme kademesi bu derlemede uygulanmadı")
