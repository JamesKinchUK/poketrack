//go:build windows

package main

import (
	"pokemmo-companion/internal/win"
	"unsafe"
)

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

var bg = rgb(24, 29, 38)
var card = rgb(34, 42, 54)
var bright = rgb(235, 241, 248)
var muted = rgb(168, 184, 202)
var accent = rgb(125, 207, 231)
var warn = rgb(255, 195, 132)
var green = rgb(130, 215, 165)
var red = rgb(255, 155, 155)
var baseBrush, cardBrush, accentBrush, normalFont, boldFont, titleFont uintptr
var getClient = win.User32.NewProc("GetClientRect")
var fill = win.User32.NewProc("FillRect")
var brush = win.Gdi32.NewProc("CreateSolidBrush")
var selectObj = win.Gdi32.NewProc("SelectObject")
var del = win.Gdi32.NewProc("DeleteObject")
var invalidate = win.User32.NewProc("InvalidateRect")
var textColor = win.Gdi32.NewProc("SetTextColor")
var bkColor = win.Gdi32.NewProc("SetBkColor")
var bkMode = win.Gdi32.NewProc("SetBkMode")
var drawText = win.User32.NewProc("DrawTextW")
var labelStyles = map[uintptr]struct{ fg, bg, b uintptr }{}
var checks = map[uintptr]bool{}

func makeFont(h int32, w uintptr) uintptr {
	f, _, _ := win.Gdi32.NewProc("CreateFontW").Call(uintptr(h), 0, 0, 0, w, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(win.UTF16("Segoe UI"))))
	return f
}
func initTheme() {
	baseBrush, _, _ = brush.Call(bg)
	cardBrush, _, _ = brush.Call(card)
	accentBrush, _, _ = brush.Call(accent)
	normalFont = makeFont(-14, 400)
	boldFont = makeFont(-14, 600)
	titleFont = makeFont(-25, 600)
}
func themedLabel(text string, x, y, w, h int32, fg, font uintptr, onCard bool) uintptr {
	c := win.Control("STATIC", text, 0x80, x, y, w, h, hwnd, 0)
	b, bgCol := baseBrush, bg
	if onCard {
		b, bgCol = cardBrush, card
	}
	labelStyles[c] = struct{ fg, bg, b uintptr }{fg, bgCol, b}
	win.Send(c, win.WM_SETFONT, font, 1)
	return c
}
func themedButton(text string, x, y, w, h int32, id int) uintptr {
	c := win.Control("BUTTON", text, 0xB|win.WS_TABSTOP, x, y, w, h, hwnd, id)
	win.Send(c, win.WM_SETFONT, boldFont, 1)
	return c
}
func themedCheck(text string, x, y, w, h int32, id int, checked bool) uintptr {
	c := themedButton(text, x, y, w, h, id)
	checks[c] = checked
	return c
}
func checked(c uintptr) bool { return checks[c] }
func flip(c uintptr)         { checks[c] = !checks[c]; invalidate.Call(c, 0, 1) }
func setLabelColor(c, fg uintptr) {
	s := labelStyles[c]
	s.fg = fg
	labelStyles[c] = s
	invalidate.Call(c, 0, 1)
}
func setValidationColor(c uintptr, valid bool) {
	fg := red
	if valid {
		fg = green
	}
	setLabelColor(c, fg)
}

type drawItem struct {
	controlType, controlID, itemID, action, state uint32
	itemWindow, dc                                uintptr
	rect                                          win.Rect
	data                                          uintptr
}

func drawButton(l uintptr) {
	d := (*drawItem)(unsafe.Pointer(l))
	r := d.rect
	fg, b := bright, cardBrush
	if d.state&0x4 != 0 {
		fg = muted
	}
	if d.controlID == idLaunch || (d.controlID == idAngle && d.state&0x4 == 0) {
		fg, b = bg, accentBrush
	}
	fill.Call(d.dc, uintptr(unsafe.Pointer(&r)), b)
	if d.state&0x10 != 0 || d.state&1 != 0 {
		outline := accentBrush
		if d.controlID == idAngle && b == accentBrush {
			outline = baseBrush
		}
		win.User32.NewProc("FrameRect").Call(d.dc, uintptr(unsafe.Pointer(&r)), outline)
	}
	old, _, _ := selectObj.Call(d.dc, boldFont)
	bkMode.Call(d.dc, 1)
	textColor.Call(d.dc, fg)
	flags := uintptr(0x1 | 0x4 | 0x20 | 0x800)
	if v, ok := checks[d.itemWindow]; ok {
		sq := win.Rect{Left: r.Left + 9, Top: r.Top + 7, Right: r.Left + 25, Bottom: r.Top + 23}
		win.User32.NewProc("FrameRect").Call(d.dc, uintptr(unsafe.Pointer(&sq)), accentBrush)
		if v {
			fill.Call(d.dc, uintptr(unsafe.Pointer(&sq)), accentBrush)
			textColor.Call(d.dc, bg)
			drawText.Call(d.dc, uintptr(unsafe.Pointer(win.UTF16("✓"))), ^uintptr(0), uintptr(unsafe.Pointer(&sq)), flags)
			textColor.Call(d.dc, fg)
		}
		r.Left += 34
		flags = 0x4 | 0x20 | 0x800
	}
	drawText.Call(d.dc, uintptr(unsafe.Pointer(win.UTF16(win.GetText(d.itemWindow)))), ^uintptr(0), uintptr(unsafe.Pointer(&r)), flags)
	selectObj.Call(d.dc, old)
}
func darkTitle(h uintptr) {
	dwm := win.SystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	if dwm.Find() == nil {
		v := int32(1)
		dwm.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4)
	}
}
