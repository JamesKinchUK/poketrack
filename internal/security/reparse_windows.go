package security

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func reparse(p string) bool {
	if strings.Contains(strings.TrimPrefix(p, filepath.VolumeName(p)), ":") {
		return true
	}
	v, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return true
	}
	a, e := syscall.GetFileAttributes(v)
	return e != nil || a&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

// Kernel32 is a Windows KnownDLL. Query the system directory from Windows itself.
func SystemDirectory() string {
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")
	b := make([]uint16, 32768)
	n, _, _ := p.Call(uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if n == 0 || n >= uintptr(len(b)) {
		panic("cannot resolve Windows system directory")
	}
	return syscall.UTF16ToString(b[:n])
}
