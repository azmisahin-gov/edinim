// Package readonly, kaynağı salt-okunur yapma ve bunu doğrulama sözleşmesini
// tanımlar. Yazılımsal salt-okunur bir GÜVENLİK KATMANIDIR; donanım
// write-blocker'ın yerine geçmez ve raporda böyle yazılır.
package readonly

import "errors"

// Guard, tek bir ortamın salt-okunurluğunu yönetir.
type Guard interface {
	// Set, ortamı salt-okunur yapar. Başarısızsa edinme başlamamalıdır.
	Set() error
	// Verify, salt-okunurluğun gerçekten etkin olduğunu denetler.
	Verify() error
	// Release, aracın açtığı salt-okunurluğu kaldırır.
	Release() error
	// Method, raporda yazılacak yöntem metnidir (ör. diskpart komutu).
	Method() string
}

// ErrNotImplemented, bu derlemede platform desteği olmadığını söyler.
var ErrNotImplemented = errors.New("salt-okunur koruma bu derlemede uygulanmadı")

// New, kimliğe göre bir Guard döndürür.
func New(deviceID string) (Guard, error) { return nil, ErrNotImplemented }
