//go:build !windows

package winadmin

// EnsureAdmin, Windows dışında bir şey yapmaz.
func EnsureAdmin() error { return nil }
