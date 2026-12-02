package buildinfo

import "testing"

func TestStringContainsNameAndVersion(t *testing.T) {
	Name = "Edinim"
	Version = "1.2.3"
	Commit = "abc123"
	Date = "2026-12-02T00:00:00Z"
	got := String()
	want := "Edinim 1.2.3 (commit abc123, 2026-12-02T00:00:00Z)"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
