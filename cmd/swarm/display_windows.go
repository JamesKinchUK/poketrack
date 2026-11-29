//go:build windows

package main

import (
	"log"
	"pokemmo-companion/internal/config"
	"pokemmo-companion/internal/display"
	"pokemmo-companion/internal/hotkey"
	"pokemmo-companion/internal/win"
	"time"
	"unsafe"
)

const idMode = 601
const wsExAppWindow = 0x00040000
const swpNoActivate = 0x0010
const swpFrameChanged = 0x0020
const swpNoMove = 0x0002
const wsExLayered = 0x00080000
const wsExNoActivate = 0x08000000
const lwaAlpha = 0x2

var getWindowLong = win.User32.NewProc("GetWindowLongPtrW")
var setLayeredAlpha = win.User32.NewProc("SetLayeredWindowAttributes")
var invalidateRect = win.User32.NewProc("InvalidateRect")

var (
	setWindowLong        = win.User32.NewProc("SetWindowLongPtrW")
	getForeground        = win.User32.NewProc("GetForegroundWindow")
	getWindowPID         = win.User32.NewProc("GetWindowThreadProcessId")
	getRelatedWindow     = win.User32.NewProc("GetWindow")
	lastForegroundWindow uintptr
	lastStackLog         time.Time
	lastStackError       time.Time
)

func displayStyles() (uint32, uint32) {
	if settings.SwarmMode == "overlay" {
		return win.WS_POPUP, wsExAppWindow | wsExLayered | wsExNoActivate | win.WS_EX_TOPMOST // persistent topmost, non-activating popup
	}
	return win.WS_OVERLAPPED | win.WS_CAPTION | win.WS_SYSMENU | win.WS_MINIMIZEBOX, wsExAppWindow
}
func captureOverlaySize() {
	if settings.SwarmMode != "overlay" {
		return
	}
	var r win.Rect
	if v, _, _ := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); v != 0 && r.Right >= display.MinOverlayW && r.Bottom >= display.MinOverlayH {
		settings.OverlayWidth, settings.OverlayHeight = display.OverlaySize(r.Right, r.Bottom)
	}
}
func saveDisplaySettings() {
	if previewActive {
		return
	}
	captureOverlaySize()
	r := win.GetRect(hwnd)
	if iconic, _, _ := win.User32.NewProc("IsIconic").Call(hwnd); iconic != 0 {
		r.Left, r.Top = settings.OverlayX, settings.OverlayY
		r.Right, r.Bottom = r.Left+1, r.Top+1
	}
	if r.Right <= r.Left || r.Bottom <= r.Top {
		return
	}
	// Read latest settings to avoid overwriting changes made by the launcher.
	current := config.Load()
	current.SwarmMode = settings.SwarmMode
	current.SwarmOpacity = settings.SwarmOpacity
	current.SetShortcuts(settings.Shortcuts())
	current.OverlayX, current.OverlayY = r.Left, r.Top
	current.OverlayWidth, current.OverlayHeight = settings.OverlayWidth, settings.OverlayHeight
	if err := config.Save(current); err != nil {
		log.Printf("display settings save failed: %v", err)
	}
	settings.OverlayX, settings.OverlayY = r.Left, r.Top
}
func changeMode(mode string) {
	if settings.SwarmMode == mode {
		return
	}
	captureOverlaySize()
	settings.SwarmMode = mode
	style, ex := displayStyles()
	// Preserve the actual Z-order bits while changing layered-window style.
	oldEx, _, _ := getWindowLong.Call(hwnd, ^uintptr(19))
	nextEx := (oldEx &^ (wsExLayered | wsExNoActivate | wsExAppWindow)) | uintptr(ex&^win.WS_EX_TOPMOST)
	// Topmost is changed by SetWindowPos, not SetWindowLongPtr.
	if settings.SwarmMode != "overlay" && oldEx&wsExLayered != 0 {
		setLayeredAlpha.Call(hwnd, 0, 255, lwaAlpha)
	}
	setWindowLong.Call(hwnd, ^uintptr(19), nextEx)
	setWindowLong.Call(hwnd, ^uintptr(15), uintptr(style|win.WS_VISIBLE))
	layout := preferredLayout()
	r := win.Rect{Right: layout.Width, Bottom: layout.Height}
	if mode != "overlay" {
		adjustWindowRect.Call(uintptr(unsafe.Pointer(&r)), uintptr(style), 0, uintptr(ex))
	}
	width, height := r.Right-r.Left, r.Bottom-r.Top
	old := win.GetRect(hwnd)
	x, y := old.Left, old.Top
	if m, ok := win.MonitorBounds(hwnd); ok {
		x, y = display.Clamp(x, y, width, height, m.Work.Left, m.Work.Top, m.Work.Right, m.Work.Bottom)
	}
	win.SetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(width), uintptr(height), win.SWP_NOZORDER|swpNoActivate|swpFrameChanged)
	applyLayout()
	applyOpacity()
	refresh()
	invalidateRect.Call(hwnd, 0, 1)
	updateOverlayZOrder()
	saveDisplaySettings()
	log.Printf("display mode: %s", settings.SwarmMode)
}

// Overlay stacking deliberately does not depend on game-window title or PID
// recognition. A normal topmost, non-activating desktop window is sufficient
// for a composited (windowed/borderless) game. Exclusive fullscreen is not supported.
func updateOverlayZOrder() {
	if hwnd == 0 {
		return
	}
	want := display.ShouldTopmost(settings.SwarmMode, userHidden)
	actual, _, _ := getWindowLong.Call(hwnd, ^uintptr(19))
	if !want && actual&win.WS_EX_TOPMOST == 0 {
		return
	}
	z := ^uintptr(1) // HWND_NOTOPMOST
	if want {
		z = ^uintptr(0)
	} // HWND_TOPMOST
	r, _, err := win.SetWindowPos.Call(hwnd, z, 0, 0, 0, 0, swpNoMove|win.SWP_NOSIZE|swpNoActivate|0x0200)
	if r == 0 {
		if time.Since(lastStackError) >= 5*time.Second {
			log.Printf("overlay SetWindowPos topmost=%v failed: %v", want, err)
			lastStackError = time.Now()
		}
		return
	}
	// Record actual window flags and Z-order on foreground changes, without
	// collecting unrelated window titles or reading the game's memory.
	fg, _, _ := getForeground.Call()
	if fg != lastForegroundWindow || time.Since(lastStackLog) >= 15*time.Second {
		lastForegroundWindow, lastStackLog = fg, time.Now()
		ex, _, _ := getWindowLong.Call(hwnd, ^uintptr(19))
		var pid uint32
		var fgEx uintptr
		if fg != 0 {
			getWindowPID.Call(fg, uintptr(unsafe.Pointer(&pid)))
			fgEx, _, _ = getWindowLong.Call(fg, ^uintptr(19))
		}
		visible, _, _ := win.IsWindowVisible.Call(hwnd)
		above := false
		if fg != 0 && fg != hwnd {
			// GW_HWNDPREV walks toward the top of the desktop Z-order.
			for next, i := hwnd, 0; next != 0 && i < 512; i++ {
				next, _, _ = getRelatedWindow.Call(next, 3)
				if next == fg {
					above = true
					break
				}
			}
		}
		log.Printf("overlay stacking: requested=%v actual=%v visible=%v noactivate=%v foregroundPID=%d foregroundTopmost=%v foregroundAboveOverlay=%v", want, ex&win.WS_EX_TOPMOST != 0, visible != 0, ex&wsExNoActivate != 0, pid, fgEx&win.WS_EX_TOPMOST != 0, above)
	}
}

func preferredLayout() display.Layout {
	return display.ForSize(settings.SwarmMode, settings.OverlayWidth, settings.OverlayHeight)
}
func currentLayout() display.Layout {
	if settings.SwarmMode == "overlay" && hwnd != 0 {
		var r win.Rect
		if v, _, _ := getClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); v != 0 && r.Right >= display.MinOverlayW && r.Bottom >= display.MinOverlayH {
			return display.ForSize("overlay", r.Right, r.Bottom)
		}
	}
	return preferredLayout()
}
func applyOpacity() {
	if settings.SwarmMode == "overlay" {
		if r, _, e := setLayeredAlpha.Call(hwnd, 0, hotkey.Alpha(settings.SwarmOpacity), lwaAlpha); r == 0 {
			log.Printf("overlay opacity failed: %v", e)
		}
	}
}
func applyLayout() {
	l := currentLayout()
	move := func(h uintptr, b display.Box, f uintptr) {
		win.MoveWindow.Call(h, uintptr(b.X), uintptr(b.Y), uintptr(b.W), uintptr(b.H), 1)
		if f != 0 {
			win.Send(h, win.WM_SETFONT, f, 1)
		}
	}
	if settings.SwarmMode == "overlay" {
		move(headerLabel, l.Header, boldFont)
		win.ShowWindow.Call(subtitleLabel, win.SW_HIDE)
	} else {
		move(headerLabel, l.Header, headerFont)
		move(subtitleLabel, l.Subtitle, normalFont)
		win.ShowWindow.Call(subtitleLabel, win.SW_SHOW)
	}
	for i, row := range rows {
		b := l.Row(i)
		if spriteNames[row.sprite] != "" {
			var sp display.Box
			b, sp = l.SpriteRow(i)
			move(row.sprite, sp, 0)
		}
		if settings.SwarmMode == "overlay" {
			move(row.region, b.Region, compactFont)
			move(row.pokemon, b.Pokemon, compactFont)
			move(row.location, b.Location, compactFont)
			move(row.detail, b.Detail, compactFont)
		} else {
			move(row.region, b.Region, boldFont)
			move(row.pokemon, b.Pokemon, boldFont)
			move(row.location, b.Location, normalFont)
			move(row.detail, b.Detail, normalFont)
		}
	}
	move(modeButton, l.Button, 0)
	f := normalFont
	if settings.SwarmMode == "overlay" {
		f = compactFont
	}
	move(feedStatusLabel, l.Footer, f)
}

var activeSpriteRows [5]bool

func layoutRowSprite(i int, active bool) {
	if activeSpriteRows[i] == active {
		return
	}
	activeSpriteRows[i] = active
	if active {
		win.ShowWindow.Call(rows[i].sprite, swShowNoActivate)
	} else {
		win.ShowWindow.Call(rows[i].sprite, win.SW_HIDE)
	}
	applyLayout()
	invalidateRect.Call(hwnd, 0, 1)
}
