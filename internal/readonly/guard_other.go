//go:build !windows

package readonly

import "github.com/azmisahin-gov/edinim/internal/device"

func newGuard(d device.Device) (Guard, error) { return nil, ErrNotImplemented }
