// Package cli, edinim aracının komut satırı yüzüdür. İş mantığı alt
// paketlerdedir; bu katman yalnız komutları yönlendirir ve çıktıyı yazar.
package cli

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/azmisahin-gov/edinim/internal/buildinfo"
	"github.com/azmisahin-gov/edinim/internal/device"
	"github.com/azmisahin-gov/edinim/internal/imaging"
	"github.com/azmisahin-gov/edinim/internal/manifest"
	"github.com/azmisahin-gov/edinim/internal/winadmin"
)

const usage = `Edinim — adli delil edinme aracı (Tier 1)

Kullanım:
  edinim version
  edinim devices
  edinim verify [-dir <klasör>] <manifest.json>
  edinim acquire [seçenekler]

acquire seçenekleri:
  -source <E|E:|E:\>     Kaynak sürücü
  -out <klasör>          Hedef klasör
  -operator "<ad>"       Operatör (zorunlu)
  -registry "<sicil>"    Operatör sicili
  -organization "<kurum>"
  -delivered-by "<ad>"   Teslim eden
  -delivered-registry "<sicil>"
  -delivered-at <YYYY-AA-GG>
  -delivery-place "<yer>"
  -audio-only            Yalnız ses dosyaları
  -yes                   Onay sormadan başla
  -pause                 Bitince Enter bekle (BASLAT.bat kullanır)
  -allow-non-removable   YALNIZ TEST (VHD); gerçek delilde kullanmayın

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
	fmt.Fprintf(stdout, "%-6s %-8s %-28s %-16s %10s %s\n", "KİMLİK", "TÜR", "MODEL", "SERİ", "BOYUT", "SİSTEM")
	for _, d := range list {
		mark := ""
		if d.IsSystem {
			mark = "SİSTEM (kaynak olamaz)"
		}
		fmt.Fprintf(stdout, "%-6s %-8s %-28s %-16s %10s %s\n",
			d.ID, d.BusType, d.Model, d.Serial, humanBytes(d.SizeBytes), mark)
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
	source := fs.String("source", "", "kaynak sürücü (E, E:, E:\\)")
	out := fs.String("out", "", "hedef klasör")
	operator := fs.String("operator", "", "operatör adı")
	registry := fs.String("registry", "", "operatör sicili")
	organization := fs.String("organization", "", "kurum")
	deliveredBy := fs.String("delivered-by", "", "teslim eden")
	deliveredReg := fs.String("delivered-registry", "", "teslim eden sicili")
	deliveredAt := fs.String("delivered-at", "", "teslim tarihi")
	deliveryPlace := fs.String("delivery-place", "", "teslim yeri")
	audioOnly := fs.Bool("audio-only", false, "yalnız ses dosyaları")
	yes := fs.Bool("yes", false, "onay sormadan başla")
	pause := fs.Bool("pause", false, "bitince Enter bekle")
	allowNonRemovable := fs.Bool("allow-non-removable", false, "YALNIZ TEST")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	if err := winadmin.EnsureAdmin(); err != nil {
		if errors.Is(err, winadmin.ErrElevated) {
			return 0
		}
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	if *pause {
		defer func() {
			fmt.Fprint(stdout, "\nKapatmak için Enter tuşuna basın...")
			_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
		}()
	}

	in := bufio.NewReader(os.Stdin)
	if strings.TrimSpace(*source) == "" {
		*source = ask(in, stdout, "Kaynak sürücü (ör. E, E: veya E:\\)", "")
	}
	dev, err := device.Find(*source)
	if errors.Is(err, device.ErrNotImplemented) {
		fmt.Fprintln(stderr, "HATA: cihaz numaralandırma bu derlemede henüz uygulanmadı.")
		return 2
	}
	if err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	if err := dev.SafeSource(); err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	if !*allowNonRemovable && !dev.Removable {
		fmt.Fprintln(stderr, "HATA: kaynak çıkarılabilir USB/SD değil; sistem diski olabilir. Edinme durduruldu.")
		return 1
	}
	if strings.TrimSpace(*out) == "" {
		*out = ask(in, stdout, "Hedef klasör (ör. D:\\delil)", "")
	}
	if strings.TrimSpace(*out) == "" {
		fmt.Fprintln(stderr, "HATA: hedef klasör zorunlu.")
		return 2
	}
	if strings.TrimSpace(*operator) == "" {
		*operator = ask(in, stdout, "Operatör ad soyad", "")
	}
	if strings.TrimSpace(*operator) == "" {
		fmt.Fprintln(stderr, "HATA: operatör adı zorunlu.")
		return 2
	}
	if strings.TrimSpace(*registry) == "" {
		*registry = ask(in, stdout, "Operatör sicil no (boş = yok)", "")
	}
	if strings.TrimSpace(*organization) == "" {
		*organization = ask(in, stdout, "Kurum (boş = yok)", "")
	}
	if strings.TrimSpace(*deliveredBy) == "" {
		*deliveredBy = ask(in, stdout, "Teslim eden ad/kurum (boş = yok)", "")
	}
	if strings.TrimSpace(*deliveredReg) == "" {
		*deliveredReg = ask(in, stdout, "Teslim eden sicil/kayıt no (TCKN yazmayın)", "")
	}
	if strings.TrimSpace(*deliveredAt) == "" {
		*deliveredAt = ask(in, stdout, "Teslim tarihi (YYYY-AA-GG, boş = yok)", "")
	}
	if strings.TrimSpace(*deliveryPlace) == "" {
		*deliveryPlace = ask(in, stdout, "Teslim yeri (boş = yok)", "")
	}

	fmt.Fprintln(stdout, "")
	fmt.Fprintln(stdout, "Özet:")
	fmt.Fprintf(stdout, "  Kaynak       : %s · %s · %s · %s\n", dev.SourcePath, dev.Model, dev.Serial, humanBytes(dev.SizeBytes))
	fmt.Fprintf(stdout, "  Hedef        : %s\n", *out)
	fmt.Fprintf(stdout, "  Operatör     : %s%s\n", *operator, suffix(*registry))
	fmt.Fprintf(stdout, "  Teslim eden  : %s%s\n", fallback(*deliveredBy), suffix(*deliveredReg))
	fmt.Fprintf(stdout, "  Teslim yeri  : %s\n", fallback(*deliveryPlace))
	fmt.Fprintf(stdout, "  Kapsam       : %s\n", scopeText(*audioOnly))
	fmt.Fprintln(stdout, "")
	if !*yes {
		ans := ask(in, stdout, "Başlasın mı? (E/h)", "E")
		if strings.EqualFold(strings.TrimSpace(ans), "h") || strings.EqualFold(ans, "hayir") || strings.EqualFold(ans, "hayır") {
			fmt.Fprintln(stdout, "Vazgeçildi; hiçbir dosya kopyalanmadı.")
			return 0
		}
	}

	plan := imaging.Plan{
		Source: dev.SourcePath, TargetDir: *out, Tier: imaging.TierLogical,
		Operator: *operator, OperatorRegistry: *registry, Organization: *organization,
		DeliveredBy: *deliveredBy, DeliveredRegistry: *deliveredReg,
		DeliveredAt: *deliveredAt, DeliveryPlace: *deliveryPlace,
		AudioOnly: *audioOnly, AllowNonRemovable: *allowNonRemovable,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	res, err := imaging.Run(ctx, plan, func(p imaging.Progress) {
		if p.BytesTotal > 0 {
			fmt.Fprintf(stdout, "\r  %s %3d%%  %s", p.Phase, p.BytesDone*100/p.BytesTotal, p.Current)
		}
	})
	fmt.Fprintln(stdout, "")
	if err != nil {
		fmt.Fprintf(stderr, "HATA: %v\n", err)
		return 1
	}
	fmt.Fprintln(stdout, "TAMAM — delil paketi hazır.")
	fmt.Fprintf(stdout, "  Paket  : %s\n", res.ZipPath)
	fmt.Fprintf(stdout, "  Klasör : %s\n", res.PackageDir)
	fmt.Fprintf(stdout, "  Dosya  : %d · %s\n", res.Files, humanBytes(res.Bytes))
	fmt.Fprintln(stdout, "  Sonraki adım: AKİS → Delil paketi yükle")
	return 0
}

func ask(in *bufio.Reader, out io.Writer, prompt, def string) string {
	if def != "" {
		fmt.Fprintf(out, "%s [%s]: ", prompt, def)
	} else {
		fmt.Fprintf(out, "%s: ", prompt)
	}
	line, err := in.ReadString('\n')
	if err != nil && line == "" {
		return def
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func suffix(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	return " · " + s
}

func fallback(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(bilinmiyor)"
	}
	return s
}

func scopeText(audioOnly bool) string {
	if audioOnly {
		return "yalnız ses dosyaları"
	}
	return "TÜM dosyalar (disk yapısı korunur)"
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
