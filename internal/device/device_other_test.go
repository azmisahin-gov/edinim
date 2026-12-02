//go:build !windows

package device

import (
	"errors"
	"testing"
)

func TestListNotImplemented(t *testing.T) {
	if _, err := List(); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("ErrNotImplemented bekleniyordu: %v", err)
	}
}
