//go:build windows

package winprocess

import (
	"path/filepath"
	"pokemmo-companion/internal/session"
	"pokemmo-companion/internal/win"
	"strings"
	"syscall"
	"unsafe"
)

var queryImage = win.Kernel32.NewProc("QueryFullProcessImageNameW")

func InstalledProcess(pid uint32, dir string) bool {
	h, e := syscall.OpenProcess(0x1000, false, pid)
	if e != nil {
		return false
	}
	defer syscall.CloseHandle(h)
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	r, _, _ := queryImage.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 {
		return false
	}
	p := syscall.UTF16ToString(buf[:n])
	rel, e := filepath.Rel(dir, p)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, "..\\") && !filepath.IsAbs(rel)
}
func Snapshot(dir string) ([]session.Process, error) {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return nil, e
	}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	e = syscall.Process32First(h, &p)
	if e != nil {
		return nil, e
	}
	var out []session.Process
	for {
		name := syscall.UTF16ToString(p.ExeFile[:])
		lower := strings.ToLower(name)
		installed := false
		if lower == "java.exe" || lower == "javaw.exe" || strings.HasPrefix(lower, "pokemmo") {
			installed = InstalledProcess(p.ProcessID, dir)
		}
		out = append(out, session.Process{PID: p.ProcessID, Parent: p.ParentProcessID, Name: name, Installed: installed})
		e = syscall.Process32Next(h, &p)
		if e == syscall.ERROR_NO_MORE_FILES {
			return out, nil
		}
		if e != nil {
			return nil, e
		}
	}
}
