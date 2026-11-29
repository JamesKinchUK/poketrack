//go:build windows

package main

import (
	"fmt"
	"pokemmo-companion/internal/hotkey"
	"pokemmo-companion/internal/win"
	"unsafe"
)

type paintStruct struct {
	DC              uintptr
	Erase           int32
	Rect            win.Rect
	Restore, Update int32
	Reserved        [32]byte
}

func setDraftOpacity(n int) {
	draftOpacity = hotkey.SnapOpacity(n)
	settings.SwarmOpacity = draftOpacity
	applyOpacity()
	if opacityValue != 0 {
		win.Text(opacityValue, fmt.Sprintf("%d%%", draftOpacity))
	}
	if opacitySlider != 0 {
		invalidateRect.Call(opacitySlider, 0, 0)
	}
}
func sliderPointer(h uintptr, l uintptr) {
	var r win.Rect
	getClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
	x := int(int16(win.GetLoWord(l)))
	setDraftOpacity(hotkey.SliderOpacity(x-8, int(r.Right)-16))
}
func sliderProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x0014:
		return 1
	case 0x0087:
		return 1 // DLGC_WANTARROWS
	case 0x0007, 0x0008:
		invalidateRect.Call(h, 0, 0)
		return 0
	case 0x0201: // left down
		win.User32.NewProc("SetFocus").Call(h)
		sliderDragging = true
		setCapture.Call(h)
		sliderPointer(h, l)
		return 0
	case 0x0200:
		if sliderDragging {
			sliderPointer(h, l)
		}
		return 0
	case 0x0202:
		if sliderDragging {
			sliderPointer(h, l)
			sliderDragging = false
			releaseCapture.Call()
		}
		return 0
	case 0x0215, 0x001F:
		sliderDragging = false
		return 0
	case 0x0100:
		switch w {
		case 0x25, 0x28:
			setDraftOpacity(hotkey.StepOpacity(draftOpacity, -1))
			return 0
		case 0x27, 0x26:
			setDraftOpacity(hotkey.StepOpacity(draftOpacity, 1))
			return 0
		case 0x24:
			setDraftOpacity(hotkey.MinOpacity)
			return 0
		case 0x23:
			setDraftOpacity(hotkey.MaxOpacity)
			return 0
		}
	case 0x000F:
		var p paintStruct
		dc, _, _ := win.User32.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		var r win.Rect
		getClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
		fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), backgroundBrush)
		cy := r.Bottom / 2
		right := r.Right - 8
		x := int32(8) + (right-8)*int32(draftOpacity-hotkey.MinOpacity)/int32(hotkey.MaxOpacity-hotkey.MinOpacity)
		track := win.Rect{Left: 8, Top: cy - 3, Right: right, Bottom: cy + 3}
		fillRect.Call(dc, uintptr(unsafe.Pointer(&track)), rowBrush)
		brush, _, _ := createBrush.Call(accent)
		track.Right = x
		fillRect.Call(dc, uintptr(unsafe.Pointer(&track)), brush)
		pen, _, _ := win.Gdi32.NewProc("CreatePen").Call(5, 0, 0)
		oldB, _, _ := selectObject.Call(dc, brush)
		oldP, _, _ := selectObject.Call(dc, pen)
		win.Gdi32.NewProc("Ellipse").Call(dc, uintptr(x-6), uintptr(cy-6), uintptr(x+7), uintptr(cy+7))
		selectObject.Call(dc, oldB)
		selectObject.Call(dc, oldP)
		deleteObject.Call(pen)
		if focus, _, _ := win.User32.NewProc("GetFocus").Call(); focus == h {
			win.User32.NewProc("FrameRect").Call(dc, uintptr(unsafe.Pointer(&r)), brush)
		}
		deleteObject.Call(brush)
		win.User32.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		return 0
	}
	return win.Default(h, msg, w, l)
}
