package imaging

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/azmisahin-gov/edinim/internal/buildinfo"
	"github.com/azmisahin-gov/edinim/internal/delilv1"
	"github.com/azmisahin-gov/edinim/internal/device"
	"github.com/azmisahin-gov/edinim/internal/diskv1"
	"github.com/azmisahin-gov/edinim/internal/hash"
	"github.com/azmisahin-gov/edinim/internal/logchain"
	"github.com/azmisahin-gov/edinim/internal/manifest"
	"github.com/azmisahin-gov/edinim/internal/readonly"
)

var audioExt = map[string]bool{
	".wav": true, ".mp3": true, ".m4a": true, ".ogg": true, ".flac": true, ".aac": true,
}

type fileRec struct {
	path string
	info os.FileInfo
	rel  string
}

type runLogger struct {
	chain *logchain.Log
	file  *os.File
	out   io.Writer
}

func newRunLogger(pkgDir string, out io.Writer) (*runLogger, error) {
	f, err := os.Create(filepath.Join(pkgDir, "delil.log"))
	if err != nil {
		return nil, fmt.Errorf("delil.log açılamadı: %w", err)
	}
	return &runLogger{chain: logchain.New(), file: f, out: out}, nil
}

func (l *runLogger) event(name, format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	now := time.Now()
	line := now.Format("2006-01-02T15:04:05") + " " + msg
	if l.out != nil {
		fmt.Fprintln(l.out, line)
	}
	if l.file != nil {
		fmt.Fprintln(l.file, line)
	}
	if l.chain != nil {
		_, _ = l.chain.Append(now, name, msg)
	}
}

func (l *runLogger) close() {
	if l.file != nil {
		_ = l.file.Sync()
		_ = l.file.Close()
	}
}

// Run, Tier 1 mantıksal edinmeyi uygular. Tier 2 henüz yoktur.
func Run(ctx context.Context, p Plan, progress func(Progress)) (Result, error) {
	if p.Tier == "" {
		p.Tier = TierLogical
	}
	if p.Tier != TierLogical {
		return Result{}, fmt.Errorf("%w: %s", ErrNotImplemented, p.Tier)
	}
	if strings.TrimSpace(p.Operator) == "" {
		return Result{}, fmt.Errorf("operatör adı zorunlu")
	}
	if strings.TrimSpace(p.TargetDir) == "" {
		return Result{}, fmt.Errorf("hedef klasör zorunlu")
	}

	dev, err := device.Find(p.Source)
	if err != nil {
		return Result{}, err
	}
	if err := dev.SafeSource(); err != nil {
		return Result{}, err
	}
	if !p.AllowNonRemovable && !dev.Removable {
		return Result{}, fmt.Errorf("kaynak çıkarılabilir USB/SD değil (bus=%s); sistem diski olabilir", dev.BusType)
	}

	outAbs, err := filepath.Abs(p.TargetDir)
	if err != nil {
		return Result{}, fmt.Errorf("hedef çözümlenemedi: %w", err)
	}
	if err := os.MkdirAll(outAbs, 0o755); err != nil {
		return Result{}, fmt.Errorf("hedef klasör açılamadı: %w", err)
	}
	if insideVolume(dev.SourcePath, outAbs) {
		return Result{}, fmt.Errorf("hedef kaynak sürücünün içinde olamaz")
	}

	start := time.Now()
	stamp := start.Format("20060102_150405")
	pkgDir := uniqueDir(outAbs, "Edinim_"+stamp)
	if err := os.MkdirAll(pkgDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("paket klasörü açılamadı: %w", err)
	}
	lg, err := newRunLogger(pkgDir, os.Stdout)
	if err != nil {
		return Result{}, err
	}
	defer lg.close()
	lg.event("acquire.start", "kaynak %s · hedef %s", dev.SourcePath, pkgDir)

	root := safeRoot(dev)
	contentRoot := "icerik/" + root
	rootDir := filepath.Join(pkgDir, "icerik", root)
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("içerik klasörü açılamadı: %w", err)
	}

	guard, err := readonly.New(dev)
	if err != nil {
		return Result{}, err
	}
	if err := guard.Set(); err != nil {
		lg.event("readonly.error", "%v", err)
		return Result{}, err
	}
	defer func() {
		if rerr := guard.Release(); rerr != nil {
			lg.event("readonly.release.error", "%v", rerr)
			fmt.Fprintf(os.Stderr, "UYARI: salt-okunurluk kaldırılamadı: %v\n", rerr)
		} else {
			lg.event("readonly.release", "salt-okunurluk kaldırıldı")
		}
	}()
	lg.event("readonly.set", "%s", guard.Method())

	files, dirs, warnings, err := collect(dev.SourcePath, p.AudioOnly, lg)
	if err != nil {
		return Result{}, err
	}
	if len(files) == 0 {
		return Result{}, fmt.Errorf("kopyalanacak dosya bulunamadı")
	}

	var total int64
	for _, f := range files {
		total += f.info.Size()
	}
	if free, ferr := freeSpace(outAbs); ferr == nil && free > 0 && free < total+(64<<20) {
		return Result{}, fmt.Errorf("hedefte yeterli boş alan yok (gerekli ~%d bayt, boş %d)", total, free)
	}

	var entries []manifest.File
	var done int64
	for i, f := range files {
		if err := ctx.Err(); err != nil {
			lg.event("acquire.cancel", "iptal edildi")
			return Result{}, err
		}
		dest := filepath.Join(rootDir, filepath.FromSlash(f.rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return Result{}, fmt.Errorf("%s: klasör açılamadı: %w", f.rel, err)
		}
		sum, n, err := copyFileHash(f.path, dest)
		if err != nil {
			lg.event("file.error", "%s: %v", f.rel, err)
			return Result{}, fmt.Errorf("%s: %w", f.rel, err)
		}
		_ = os.Chtimes(dest, f.info.ModTime(), f.info.ModTime())
		created, modified, accessed := fileTimes(f.info)
		entries = append(entries, manifest.File{
			Name:        f.info.Name(),
			RelPath:     f.rel,
			PackagePath: contentRoot + "/" + f.rel,
			SizeBytes:   n,
			SHA256:      sum,
			CreatedAt:   created,
			ModifiedAt:  modified,
			AccessedAt:  accessed,
		})
		done += n
		lg.event("file.copied", "[%d/%d] %s | SHA-256 %s", i+1, len(files), f.rel, sum)
		if progress != nil {
			progress(Progress{Phase: "copy", Current: f.rel, BytesDone: done, BytesTotal: total})
		}
	}

	dirs = append(dirs, allParents(entries)...)
	dirs = uniqueSorted(dirs)

	tool := manifest.Tool{Name: buildinfo.Name, Version: buildinfo.Version, Engine: "go"}
	if exe, err := os.Executable(); err == nil {
		if s, err := hash.FileSHA256(exe); err == nil {
			tool.SHA256 = s
		}
	}
	m := &manifest.Manifest{
		Schema:     manifest.SchemaV2,
		Tool:       tool,
		AcquiredAt: start.UTC().Format(time.RFC3339Nano),
		Operator: manifest.Operator{
			Name: p.Operator, Registry: p.OperatorRegistry, Organization: p.Organization,
		},
		Delivery: manifest.Delivery{
			DeliveredBy: p.DeliveredBy, Registry: p.DeliveredRegistry,
			DeliveredAt: p.DeliveredAt, Place: p.DeliveryPlace,
		},
		Device: toManifestDevice(dev, guard.Method()),
		Method: manifest.Method{
			CopyType:             manifest.CopyLogical,
			ReadOnly:             guard.Method(),
			HardwareWriteBlocker: p.HardwareWriteBlocker,
			BadSectorPolicy:      "record-and-continue",
			Tool:                 tool,
		},
		Content:  manifest.Content{Root: contentRoot, FileCount: len(entries)},
		Files:    entries,
		Warnings: warnings,
		Notes:    "Tier 1 mantıksal kopya. Donanım write-blocker yoksa çıktı adli imaj değildir.",
	}
	lg.event("manifest.written", "akis.delil.v2 · %d dosya", len(entries))
	m.Log = lg.chain.Entries()
	if err := m.Save(filepath.Join(pkgDir, "delil.v2.json")); err != nil {
		return Result{}, err
	}
	if err := delilv1.Save(filepath.Join(pkgDir, "delil.json"), delilv1.FromV2(m)); err != nil {
		return Result{}, err
	}
	lg.event("delil.written", "delil.json · AKİS uyumlu v1")
	if err := diskv1.Write(filepath.Join(pkgDir, "disk.json"), diskv1.New(dev, contentRoot, dirs, len(entries))); err != nil {
		return Result{}, err
	}
	lg.event("disk.written", "disk.json · akis.disk.v1")

	zipPath := pkgDir + ".zip"
	if err := zipDir(pkgDir, zipPath); err != nil {
		return Result{}, err
	}
	lg.event("acquire.done", "paket %s · %d dosya · %d bayt", zipPath, len(entries), done)

	return Result{
		PackageDir:   pkgDir,
		ZipPath:      zipPath,
		Files:        len(entries),
		Bytes:        done,
		ManifestPath: filepath.Join(pkgDir, "delil.v2.json"),
	}, nil
}

func collect(root string, audioOnly bool, lg *runLogger) ([]fileRec, []string, []string, error) {
	var files []fileRec
	dirSet := map[string]bool{}
	var warnings []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			warnings = append(warnings, fmt.Sprintf("%s: %v", path, walkErr))
			lg.event("walk.error", "%s: %v", path, walkErr)
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			rel, err := filepath.Rel(root, path)
			if err == nil && rel != "." {
				dirSet[filepath.ToSlash(rel)] = true
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			warnings = append(warnings, fmt.Sprintf("%s: sembolik bağlantı atlandı", path))
			lg.event("file.skip", "%s: sembolik bağlantı", path)
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if audioOnly && !audioExt[strings.ToLower(filepath.Ext(rel))] {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files = append(files, fileRec{path: path, info: info, rel: rel})
		return nil
	})
	if err != nil {
		return nil, nil, warnings, fmt.Errorf("kaynak taranamadı: %w", err)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	dirs := make([]string, 0, len(dirSet))
	for d := range dirSet {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	return files, dirs, warnings, nil
}

func copyFileHash(src, dst string) (string, int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", 0, fmt.Errorf("kaynak açılamadı: %w", err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", 0, fmt.Errorf("hedef açılamadı: %w", err)
	}
	h := sha256.New()
	n, err := io.CopyBuffer(io.MultiWriter(out, h), in, make([]byte, 1<<20))
	if err != nil {
		out.Close()
		return "", 0, fmt.Errorf("kopyalama hatası: %w", err)
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return "", 0, fmt.Errorf("diske işlenemedi: %w", err)
	}
	if err := out.Close(); err != nil {
		return "", 0, fmt.Errorf("hedef kapatılamadı: %w", err)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func toManifestDevice(d device.Device, readOnly string) manifest.Device {
	label := ""
	for _, v := range d.Volumes {
		if v.Label != "" {
			label = v.Label
			break
		}
	}
	parts := make([]manifest.Partition, 0, len(d.Partitions))
	for _, p := range d.Partitions {
		parts = append(parts, manifest.Partition{
			Number: p.Number, OffsetBytes: p.OffsetBytes, SizeBytes: p.SizeBytes,
			Type: p.Type, DriveLetter: p.DriveLetter,
		})
	}
	vols := make([]manifest.Volume, 0, len(d.Volumes))
	for _, v := range d.Volumes {
		vols = append(vols, manifest.Volume{
			DriveLetter: v.DriveLetter, FileSystem: v.FileSystem, Label: v.Label,
			VolumeSerial: v.VolumeSerial, SizeBytes: v.SizeBytes,
		})
	}
	return manifest.Device{
		BusType: string(d.BusType), Number: d.Number, Model: d.Model, Serial: d.Serial,
		VID: d.VID, PID: d.PID, Label: label, SizeBytes: d.SizeBytes, Removable: d.Removable,
		IsReadOnly: true, IsSystem: d.IsSystem, IsBoot: d.IsBoot,
		PartitionStyle: d.PartitionStyle, Partitions: parts, Volumes: vols,
	}
}

func safeRoot(d device.Device) string {
	s := strings.TrimSpace(d.Serial)
	if s == "" {
		for _, v := range d.Volumes {
			if strings.TrimSpace(v.Label) != "" {
				s = v.Label
				break
			}
		}
	}
	if s == "" {
		s = strings.TrimSpace(d.Model)
	}
	if s == "" {
		s = "cihaz"
	}
	repl := func(r rune) rune {
		switch r {
		case '<', '>', ':', '"', '/', '\\', '|', '?', '*':
			return '_'
		}
		if r == '\t' || r == '\n' || r == '\r' {
			return '_'
		}
		return r
	}
	s = strings.Map(repl, s)
	s = strings.Trim(s, " .")
	s = strings.Join(strings.Fields(s), "_")
	if s == "" {
		s = "cihaz"
	}
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}

func insideVolume(src, target string) bool {
	s := filepath.Clean(src)
	t := filepath.Clean(target)
	sv := filepath.VolumeName(s)
	tv := filepath.VolumeName(t)
	if sv != "" && strings.EqualFold(sv, tv) {
		return true
	}
	rel, err := filepath.Rel(s, t)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)))
}

func uniqueDir(parent, base string) string {
	candidate := filepath.Join(parent, base)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	for i := 2; ; i++ {
		candidate = filepath.Join(parent, fmt.Sprintf("%s_%d", base, i))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

func allParents(entries []manifest.File) []string {
	set := map[string]bool{}
	for _, e := range entries {
		parts := strings.Split(e.RelPath, "/")
		for i := 1; i < len(parts); i++ {
			set[strings.Join(parts[:i], "/")] = true
		}
	}
	out := make([]string, 0, len(set))
	for d := range set {
		out = append(out, d)
	}
	return out
}

func uniqueSorted(in []string) []string {
	set := map[string]bool{}
	for _, s := range in {
		if s != "" {
			set[s] = true
		}
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
