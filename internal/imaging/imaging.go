// Package imaging, edinme işinin planını ve sonucunu tanımlar. Tier 1
// mantıksal dosya kopyasıdır; Tier 2 tam aygıt imajıdır. Uygulama platform
// katmanında yapılır; bu paket saf sözleşmedir.
package imaging

import (
	"context"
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
	DeviceID             string
	SourceRoot           string
	TargetDir            string
	Tier                 Tier
	HardwareWriteBlocker bool
	Operator             string
	OperatorRegistry     string
	Organization         string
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
	Files        int
	Bytes        int64
	ImagePath    string
	ImageSHA256  string
	ManifestPath string
}

// ErrNotImplemented, bu derlemede edinme motoru olmadığını söyler.
var ErrNotImplemented = errors.New("edinme motoru bu derlemede uygulanmadı")

// Run, planı uygular. İptal edilebilir; yarıda kalan iş "tamam" sayılmaz.
func Run(ctx context.Context, p Plan, progress func(Progress)) (Result, error) {
	return Result{}, ErrNotImplemented
}
