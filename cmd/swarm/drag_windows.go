//go:build windows

package main

import (
	"pokemmo-companion/internal/display"
	"pokemmo-companion/internal/win"
	"unsafe"
)

var (
	getCursorPos   = win.User32.NewProc("GetCursorPos")
	setCapture     = win.User32.NewProc("SetCapture")
	releaseCapture = win.User32.NewProc("ReleaseCapture")
	getCapture     = win.User32.NewProc("GetCapture")
	setCursor      = win.User32.NewProc("SetCursor")
	drawText       = win.User32.NewProc("DrawTextW")
	selectObject   = win.Gdi32.NewProc("SelectObject")
	setBkMode      = win.Gdi32.NewProc("SetBkMode")
)
var drag struct {
	active bool
	hit    int32
	origin win.Point
	rect   win.Rect
}

func cursorPoint() (win.Point, bool) {
	var p win.Point
	r, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	return p, r != 0
}
func startDrag(hit int32) {
	p, ok := cursorPoint()
	if !ok {
		return
	}
	drag.active, drag.hit, drag.origin, drag.rect = true, hit, p, win.GetRect(hwnd)
	setCapture.Call(hwnd)
}
func moveDrag() {
	p, ok := cursorPoint()
	if !ok {
		return
	}
	r := drag.rect
	b := display.DragBounds(display.Box{X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top}, drag.hit, p.X-drag.origin.X, p.Y-drag.origin.Y)
	win.SetWindowPos.Call(hwnd, 0, uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H), win.SWP_NOZORDER|swpNoActivate)
}
func finishDrag() {
	drag.active = false
	if c, _, _ := getCapture.Call(); c == hwnd {
		releaseCapture.Call()
	}
	saveDisplaySettings()
}
func setDragCursor(hit int32) bool {
	var id uintptr
	switch hit {
	case 10, 11:
		id = 32644
	case 12, 15:
		id = 32645
	case 13, 17:
		id = 32642
	case 14, 16:
		id = 32643
	default:
		return false
	}
	c, _, _ := win.LoadCursorW.Call(0, id)
	if c == 0 {
		return false
	}
	setCursor.Call(c)
	return true
}

// Win64 DRAWITEMSTRUCT, with native alignment of the HWND and HDC fields.
type drawItem struct {
	controlType, controlID, itemID, action, state uint32
	itemWindow, dc                                uintptr
	rect                                          win.Rect
	data                                          uintptr
}

func drawGear(l uintptr) {
	d := (*drawItem)(unsafe.Pointer(l))
	brush, col := backgroundBrush, bg
	if d.state&1 != 0 {
		brush, col = rowBrush, cardBg
	}
	fillRect.Call(d.dc, uintptr(unsafe.Pointer(&d.rect)), brush)
	cx, cy := (d.rect.Left+d.rect.Right)/2, (d.rect.Top+d.rect.Bottom)/2
	drawImage(d.dc, gearImage, win.Rect{Left: cx - 7, Top: cy - 7, Right: cx + 7, Bottom: cy + 7}, col, false)
}
