// Package winadmin, Windows'ta yönetici iznini isteğe bağlı olarak yükseltir.
// Sürekli servis yoktur; yalnız işlem başında UAC istenir.
package winadmin

import "errors"

// ErrElevated, yeni yükseltilmiş süreç başlatıldığını ve bu sürecin çıkması
// gerektiğini söyler.
var ErrElevated = errors.New("yükseltilmiş süreç başlatıldı")
