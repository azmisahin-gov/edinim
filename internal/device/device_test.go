package device

import (
	"errors"
	"testing"
)

func TestSafeSource(t *testing.T) {
	ok := Device{ID: "2", BusType: BusUSB}
	if err := ok.SafeSource(); err != nil {
		t.Fatalf("geçerli kaynak reddedildi: %v", err)
	}
	for _, d := range []Device{
		{ID: "0", IsSystem: true},
		{ID: "0", IsBoot: true},
		{ID: ""},
	} {
		if err := d.SafeSource(); err == nil {
			t.Fatalf("güvensiz kaynak kabul edildi: %+v", d)
		}
	}
	if !errors.Is(Device{IsSystem: true}.SafeSource(), ErrUnsafeSource) {
		t.Fatal("sistem diski için ErrUnsafeSource bekleniyordu")
	}
}

func TestListNotImplemented(t *testing.T) {
	if _, err := List(); !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("ErrNotImplemented bekleniyordu: %v", err)
	}
}
