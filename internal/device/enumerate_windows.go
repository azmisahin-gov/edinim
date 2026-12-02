//go:build windows

package device

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ioctlVolumeGetDiskExtents   = 0x00560000
	ioctlDiskGetDriveGeometryEx = 0x000700A0
	ioctlStorageQueryProperty   = 0x002D1400
	ioctlDiskGetDriveLayoutEx   = 0x00070050
	ioctlDiskGetDiskAttributes  = 0x000700F0
	storageDeviceProperty       = 0
	propertyStandardQuery       = 0
	busTypeUsb                  = 7
	busTypeSd                   = 12
	busTypeMmc                  = 13
	busTypeVirtual              = 14
	busTypeFileBackedVirtual    = 15
	diskAttributeReadOnly       = 2
)

type storagePropertyQuery struct {
	PropertyID uint32
	QueryType  uint32
	Additional [1]byte
}

type storageDeviceDescriptor struct {
	Version               uint32
	Size                  uint32
	DeviceType            byte
	DeviceTypeModifier    byte
	RemovableMedia        byte
	CommandQueueing       byte
	VendorIDOffset        uint32
	ProductIDOffset       uint32
	ProductRevisionOffset uint32
	SerialNumberOffset    uint32
	BusType               uint32
	RawPropertiesLength   uint32
	RawDeviceProperties   [1]byte
}

type diskGeometry struct {
	Cylinders         int64
	MediaType         uint32
	TracksPerCylinder uint32
	SectorsPerTrack   uint32
	BytesPerSector    uint32
}

type diskGeometryEx struct {
	Geometry diskGeometry
	DiskSize int64
	Data     [1]byte
}

type diskExtent struct {
	DiskNumber     uint32
	_              uint32
	StartingOffset int64
	ExtentLength   int64
}

type volumeDiskExtents struct {
	NumberOfDiskExtents uint32
	_                   uint32
	Extents             [1]diskExtent
}

// GET_DISK_ATTRIBUTES: Version, Reserved1, Attributes (DWORDLONG).
// DISK_ATTRIBUTE_READ_ONLY = 0x2; 0x1 OFFLINE'dır.
type getDiskAttributes struct {
	Version    uint32
	Reserved1  uint32
	Attributes uint64
}

type diskInfo struct {
	model      string
	serial     string
	vid        string
	pid        string
	sizeBytes  int64
	sectorSize int64
	bus        BusType
	readOnly   bool
	style      string
	err        error
}

func utf16p(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func openDevice(path string, access uint32) (windows.Handle, error) {
	return windows.CreateFile(
		utf16p(path),
		access,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE,
		nil,
		windows.OPEN_EXISTING,
		0,
		0,
	)
}

func ioctl(h windows.Handle, code uint32, in, out []byte) (uint32, error) {
	var ret uint32
	var inPtr, outPtr *byte
	if len(in) > 0 {
		inPtr = &in[0]
	}
	if len(out) > 0 {
		outPtr = &out[0]
	}
	err := windows.DeviceIoControl(h, code, inPtr, uint32(len(in)), outPtr, uint32(len(out)), &ret, nil)
	return ret, err
}

func cstring(buf []byte, off uint32) string {
	if off == 0 || int(off) >= len(buf) {
		return ""
	}
	end := int(off)
	for end < len(buf) && buf[end] != 0 {
		end++
	}
	return strings.TrimSpace(string(buf[off:end]))
}

func mapBus(b uint32) BusType {
	switch b {
	case busTypeUsb:
		return BusUSB
	case busTypeSd:
		return BusSD
	case busTypeMmc:
		return BusMMC
	case busTypeVirtual, busTypeFileBackedVirtual:
		return BusVirtual
	default:
		return BusFixed
	}
}

func volumeInfo(root string) (label, fs, serial string, size int64) {
	var labelBuf [261]uint16
	var fsBuf [261]uint16
	var serialNum, maxComp, flags uint32
	if err := windows.GetVolumeInformation(
		utf16p(root), &labelBuf[0], uint32(len(labelBuf)),
		&serialNum, &maxComp, &flags, &fsBuf[0], uint32(len(fsBuf)),
	); err == nil {
		label = windows.UTF16ToString(labelBuf[:])
		fs = windows.UTF16ToString(fsBuf[:])
		serial = fmt.Sprintf("%08X", serialNum)
	}
	var free, total, totalFree uint64
	if err := windows.GetDiskFreeSpaceEx(utf16p(root), &free, &total, &totalFree); err == nil {
		size = int64(total)
	}
	return
}

func volumeDiskNumber(root string) (int, error) {
	name := `\\.\` + strings.TrimSuffix(root, `\`)
	h, err := openDevice(name, windows.GENERIC_READ)
	if err != nil {
		return 0, err
	}
	defer windows.CloseHandle(h)
	buf := make([]byte, 1024)
	if _, err := ioctl(h, ioctlVolumeGetDiskExtents, nil, buf); err != nil {
		return 0, err
	}
	ve := (*volumeDiskExtents)(unsafe.Pointer(&buf[0]))
	if ve.NumberOfDiskExtents == 0 {
		return 0, fmt.Errorf("birim disk uzantısı yok")
	}
	return int(ve.Extents[0].DiskNumber), nil
}

func readDiskInfo(number int) diskInfo {
	out := diskInfo{bus: BusUnknown}
	h, err := openDevice(fmt.Sprintf(`\\.\PhysicalDrive%d`, number), windows.GENERIC_READ)
	if err != nil {
		out.err = err
		return out
	}
	defer windows.CloseHandle(h)

	geo := make([]byte, 4096)
	if _, err := ioctl(h, ioctlDiskGetDriveGeometryEx, nil, geo); err == nil {
		g := (*diskGeometryEx)(unsafe.Pointer(&geo[0]))
		out.sizeBytes = g.DiskSize
		out.sectorSize = int64(g.Geometry.BytesPerSector)
	}

	q := storagePropertyQuery{PropertyID: storageDeviceProperty, QueryType: propertyStandardQuery}
	in := (*[unsafe.Sizeof(storagePropertyQuery{})]byte)(unsafe.Pointer(&q))[:]
	desc := make([]byte, 2048)
	if _, err := ioctl(h, ioctlStorageQueryProperty, in, desc); err == nil {
		d := (*storageDeviceDescriptor)(unsafe.Pointer(&desc[0]))
		vendor := cstring(desc, d.VendorIDOffset)
		product := cstring(desc, d.ProductIDOffset)
		out.serial = cstring(desc, d.SerialNumberOffset)
		out.model = strings.TrimSpace(strings.Join([]string{vendor, product}, " "))
		out.bus = mapBus(d.BusType)
	}

	attrs := make([]byte, unsafe.Sizeof(getDiskAttributes{}))
	ga := (*getDiskAttributes)(unsafe.Pointer(&attrs[0]))
	ga.Version = uint32(unsafe.Sizeof(getDiskAttributes{}))
	if _, err := ioctl(h, ioctlDiskGetDiskAttributes, nil, attrs); err == nil {
		out.readOnly = ga.Attributes&diskAttributeReadOnly != 0
	}

	layout := make([]byte, 4096)
	if n, err := ioctl(h, ioctlDiskGetDriveLayoutEx, nil, layout); err == nil && n >= 4 {
		switch *(*uint32)(unsafe.Pointer(&layout[0])) {
		case 0:
			out.style = "MBR"
		case 1:
			out.style = "GPT"
		}
	}
	return out
}

func systemDiskNumber() int {
	root := os.Getenv("SystemRoot")
	if len(root) >= 3 && root[1] == ':' {
		if n, err := volumeDiskNumber(root[:3]); err == nil {
			return n
		}
	}
	if n, err := volumeDiskNumber(`C:\`); err == nil {
		return n
	}
	return -1
}

type volumeRec struct {
	root       string
	label      string
	fileSystem string
	serial     string
	sizeBytes  int64
	disk       int
	driveType  uint32
}

// List, Windows'ta sürücü harflerini ve disk bilgilerini döndürür.
func List() ([]Device, error) {
	drives, err := windows.GetLogicalDrives()
	if err != nil {
		return nil, fmt.Errorf("sürücüler okunamadı: %w", err)
	}
	var vols []volumeRec
	for i := 0; i < 26; i++ {
		if drives&(1<<uint(i)) == 0 {
			continue
		}
		root := string(rune('A'+i)) + `:\`
		dt := windows.GetDriveType(utf16p(root))
		if dt != windows.DRIVE_REMOVABLE && dt != windows.DRIVE_FIXED {
			continue
		}
		label, fs, serial, size := volumeInfo(root)
		disk, derr := volumeDiskNumber(root)
		if derr != nil {
			disk = -1
		}
		vols = append(vols, volumeRec{
			root: root, label: label, fileSystem: fs, serial: serial,
			sizeBytes: size, disk: disk, driveType: dt,
		})
	}

	sys := systemDiskNumber()
	cache := map[int]diskInfo{}
	var out []Device
	for _, v := range vols {
		info, ok := cache[v.disk]
		if !ok && v.disk >= 0 {
			info = readDiskInfo(v.disk)
			if info.bus == BusUSB {
				info.vid, info.pid = usbVidPidForSerial(info.serial)
			}
			cache[v.disk] = info
		}
		d := Device{
			ID:             v.root,
			Number:         v.disk,
			SourcePath:     v.root,
			SizeBytes:      info.sizeBytes,
			SectorSize:     info.sectorSize,
			Model:          info.model,
			Serial:         info.serial,
			VID:            info.vid,
			PID:            info.pid,
			BusType:        info.bus,
			IsReadOnly:     info.readOnly,
			PartitionStyle: info.style,
			Removable:      v.driveType == windows.DRIVE_REMOVABLE || info.bus == BusUSB || info.bus == BusSD || info.bus == BusMMC,
			IsSystem:       v.disk == sys,
			IsBoot:         v.disk == sys,
		}
		if d.Model == "" {
			d.Model = "Bilinmeyen cihaz"
		}
		if d.BusType == "" {
			d.BusType = BusUnknown
		}
		if d.SizeBytes == 0 {
			d.SizeBytes = v.sizeBytes
		}
		for _, other := range vols {
			if other.disk == v.disk {
				d.Volumes = append(d.Volumes, Volume{
					DriveLetter:  strings.TrimSuffix(other.root, `\`),
					FileSystem:   other.fileSystem,
					Label:        other.label,
					VolumeSerial: other.serial,
					SizeBytes:    other.sizeBytes,
				})
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// ByID, kimliğe göre tek ortam döndürür.
func ByID(id string) (Device, error) { return Find(id) }
