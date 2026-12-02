// Package buildinfo, aracın sürüm bilgisini taşır. Değerler derleme sırasında
// -ldflags ile değiştirilir; rapor ve manifest bu sürümü aynen yazar.
package buildinfo

import "fmt"

var (
	// Name ürün değil, aletin kendisidir (rapor "Edinim v..." yazar).
	Name = "Edinim"
	// Version anlamsal sürümdür; adli kayıtta sabitlenir.
	Version = "0.2.1"
	// Commit derlemenin git kısa özetidir.
	Commit = "dev"
	// Date derleme zamanıdır (UTC, RFC3339).
	Date = "unknown"
)

// String, tek satırlık sürüm metnini döndürür.
func String() string {
	return fmt.Sprintf("%s %s (commit %s, %s)", Name, Version, Commit, Date)
}
