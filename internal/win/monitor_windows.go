package win

import "unsafe"

var monitorFromWindow = User32.NewProc("MonitorFromWindow")
var getMonitorInfo = User32.NewProc("GetMonitorInfoW")

type MonitorInfo struct {
	Size          uint32
	Monitor, Work Rect
	Flags         uint32
}

func MonitorBounds(h uintptr) (MonitorInfo, bool) {
	m, _, _ := monitorFromWindow.Call(h, 2) // MONITOR_DEFAULTTONEAREST
	i := MonitorInfo{Size: uint32(unsafe.Sizeof(MonitorInfo{}))}
	if m == 0 {
		return i, false
	}
	r, _, _ := getMonitorInfo.Call(m, uintptr(unsafe.Pointer(&i)))
	return i, r != 0
}

func MonitorBoundsForRect(rect Rect) (MonitorInfo, bool) {
	m, _, _ := User32.NewProc("MonitorFromRect").Call(uintptr(unsafe.Pointer(&rect)), 2)
	i := MonitorInfo{Size: uint32(unsafe.Sizeof(MonitorInfo{}))}
	if m == 0 {
		return i, false
	}
	r, _, _ := getMonitorInfo.Call(m, uintptr(unsafe.Pointer(&i)))
	return i, r != 0
}
