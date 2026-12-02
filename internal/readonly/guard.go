// Package readonly, kaynağı salt-okunur yapma ve bunu doğrulama sözleşmesini
// tanımlar. Yazılımsal salt-okunur bir GÜVENLİK KATMANIDIR; donanım
// write-blocker'ın yerine geçmez ve raporda böyle yazılır.
package readonly

import (
	"errors"

	"github.com/azmisahin-gov/edinim/internal/device"
)

// Guard, tek bir ortamın salt-okunurluğunu yönetir.
type Guard interface {
	// Set, ortamı salt-okunur yapar. Başarısızsa edinme başlamamalıdır.
	Set() error
	// Verify, salt-okunurluğun gerçekten etkin olduğunu denetler.
	Verify() error
	// Release, aracın açtığı salt-okunurluğu kaldırır.
	Release() error
	// Method, raporda yazılacak yöntem metnidir.
	Method() string
}

// ErrNotImplemented, bu derlemede platform desteği olmadığını söyler.
var ErrNotImplemented = errors.New("salt-okunur koruma bu derlemede uygulanmadı")

// New, cihaza göre bir Guard döndürür.
func New(d device.Device) (Guard, error) { return newGuard(d) }
