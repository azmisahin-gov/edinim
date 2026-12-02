package hash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReaderSHA256KnownValue(t *testing.T) {
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	got, err := ReaderSHA256(strings.NewReader("abc"))
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("SHA-256 = %s, want %s", got, want)
	}
}

func TestFileSHA256(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "a.txt")
	if err := os.WriteFile(p, []byte("abc"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := FileSHA256(p)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("beklenmeyen özet: %s", got)
	}
}

func TestIsHex64(t *testing.T) {
	ok := strings.Repeat("a", 64)
	if !IsHex64(ok) {
		t.Fatal("geçerli özet reddedildi")
	}
	for _, bad := range []string{"", "abc", strings.Repeat("A", 64), strings.Repeat("g", 64)} {
		if IsHex64(bad) {
			t.Fatalf("geçersiz özet kabul edildi: %q", bad)
		}
	}
}
