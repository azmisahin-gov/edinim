package imaging

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// zipDir, klasörü (alt klasörler dahil) tek ZIP'e yazar.
func zipDir(srcDir, zipPath string) error {
	f, err := os.Create(zipPath)
	if err != nil {
		return fmt.Errorf("ZIP açılamadı: %w", err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	walkErr := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		hdr, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(w, src)
		closeErr := src.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
	if walkErr != nil {
		zw.Close()
		return fmt.Errorf("ZIP yazılamadı: %w", walkErr)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("ZIP kapatılamadı: %w", err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("ZIP diske işlenemedi: %w", err)
	}
	return nil
}
