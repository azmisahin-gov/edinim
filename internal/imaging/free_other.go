//go:build !windows

package imaging

// freeSpace, Windows dışında denetlenmez (0 = bilinmiyor).
func freeSpace(path string) (int64, error) { return 0, nil }
