//go:build !windows

package device

// List, Windows dışındaki platformlarda henüz uygulanmadı.
func List() ([]Device, error) { return nil, ErrNotImplemented }

// ByID, Windows dışındaki platformlarda henüz uygulanmadı.
func ByID(id string) (Device, error) { return Device{}, ErrNotImplemented }
