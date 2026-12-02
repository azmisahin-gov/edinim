// Package cli, edinim aracının komut satırı yüzüdür. İş mantığı alt
// paketlerdedir; bu katman yalnız komutları yönlendirir ve çıktıyı yazar.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/azmisahin-gov/edinim/internal/buildinfo"
	"github.com/azmisahin-gov/edinim/internal/device"
	"github.com/azmisahin-gov/edinim/internal/imaging"
	"github.com/azmisahin-gov/edinim/internal/manifest"
)

const usage = `Edinim — adli delil edinme aracı (Tier 1 / Tier 2)

Kullanım:
  edinim version
  edinim devices
  edinim verify [-dir <klasör>] <manifest.json>
  edinim acquire --device <id> --out <klasör> [--tier logical|image]

Komutlar:
  version   Araç sürümünü yazar.
  devices   Bu makinedeki edinilebilir ortamları listeler.
  verify    Manifesti ve dosya özetlerini doğrular.
  acquire   Yeni edinme başlatır (bu iskelette henüz uygulanmadı).

Güvenlik: kaynak asla yazılmaz; sistem/boot diski reddedilir.
`

// Run, komutu çalıştırır ve süreç çıkış kodunu döndürür.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, usage)
		return 2
	}
	switch args[0] {
	case "version", "-version", "--version":
		fmt.Fprintln(stdout, buildinfo.String())
		return 0
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "devices":
		return runDevices(stdout, stderr)
	case "verify":
		return runVerify(args[1:], stdout, stderr)
	case "acquire":
		return runAcquire(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "bilinmeyen komut: %q\n\n%s", args[0], usage)
		return 2
	}
}

func runDevices(stdout, stderr io.Writer) int {
	list, err := device.List()
	if errors.Is(err, device.ErrNotImplemented) {
		fmt.Fprintln(stderr, "HATA: cihaz numaralandırma bu derlemede henüz uygulanmadı.")
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	if len(list) == 0 {
		fmt.Fprintln(stdout, "Edinilebilir ortam bulunamadı.")
		return 0
	}
	fmt.Fprintf(stdout, "%-8s %-8s %-28s %-16s %s\n", "KİMLİK", "TÜR", "MODEL", "SERİ", "BOYUT")
	for _, d := range list {
		fmt.Fprintf(stdout, "%-8s %-8s %-28s %-16s %d\n", d.ID, d.BusType, d.Model, d.Serial, d.SizeBytes)
	}
	return 0
}

func runVerify(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	fs.SetOutput(stderr)
	dir := fs.String("dir", "", "özetlerin aranacağı klasör (varsayılan: manifest klasörü)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "kullanım: edinim verify [-dir <klasör>] <manifest.json>")
		return 2
	}
	path := fs.Arg(0)
	m, err := manifest.Load(path)
	if err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	if err := m.Validate(); err != nil {
		fmt.Fprintf(stderr, "HATA: manifest geçersiz: %v\n", err)
		return 1
	}
	base := *dir
	if base == "" {
		base = filepath.Dir(path)
	}
	if err := m.VerifyFiles(base); err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	kind := "dosya"
	n := len(m.Files)
	if m.Image != nil {
		kind = "imaj"
		n = 1
	}
	fmt.Fprintf(stdout, "DOĞRULANDI: %s (%d %s, %d günlük kaydı)\n", path, n, kind, len(m.Log))
	return 0
}

func runAcquire(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("acquire", flag.ContinueOnError)
	fs.SetOutput(stderr)
	deviceID := fs.String("device", "", "kaynak ortam kimliği (edinim devices)")
	out := fs.String("out", "", "hedef klasör")
	tier := fs.String("tier", "logical", "logical veya image")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if strings.TrimSpace(*deviceID) == "" || strings.TrimSpace(*out) == "" {
		fmt.Fprintln(stderr, "kullanım: edinim acquire --device <id> --out <klasör> [--tier logical|image]")
		return 2
	}
	t := imaging.TierLogical
	if *tier == "image" {
		t = imaging.TierFullImage
	} else if *tier != "logical" {
		fmt.Fprintf(stderr, "HATA: geçersiz tier: %q\n", *tier)
		return 2
	}
	_, err := imaging.Run(context.Background(), imaging.Plan{DeviceID: *deviceID, TargetDir: *out, Tier: t}, nil)
	if errors.Is(err, imaging.ErrNotImplemented) {
		fmt.Fprintln(stderr, "HATA: edinme motoru bu derlemede henüz uygulanmadı.")
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "Edinme tamamlandı.")
	return 0
}
