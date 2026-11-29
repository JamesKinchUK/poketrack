//go:build windows

package main

import (
	"log"
	"pokemmo-companion/internal/session"
	"pokemmo-companion/internal/win"
	"time"
	"unsafe"
)

var (
	fgWindow     = win.User32.NewProc("GetForegroundWindow")
	windowPID    = win.User32.NewProc("GetWindowThreadProcessId")
	getStyle     = win.User32.NewProc("GetWindowLongPtrW")
	setStyle     = win.User32.NewProc("SetWindowLongPtrW")
	getOwner     = win.User32.NewProc("GetWindow")
	isWindow     = win.User32.NewProc("IsWindow")
	isIconic     = win.User32.NewProc("IsIconic")
	isZoomed     = win.User32.NewProc("IsZoomed")
	getPlacement = win.User32.NewProc("GetWindowPlacement")
	setPlacement = win.User32.NewProc("SetWindowPlacement")
)

const styleIndex = ^uintptr(15)
const exStyleIndex = ^uintptr(19)
const frameMask = 0x00CF0000
const maxMinState = 0x21000000
const frameChange = 0x0020
const noActivate = 0x0010

type placement struct {
	Length, Flags, Show uint32
	Min, Max            win.Point
	Normal              win.Rect
}
type fullscreenController struct {
	h, candidate      uintptr
	pid               uint32
	originalStyle     uintptr
	originalRect      win.Rect
	originalPlacement placement
	hasPlacement      bool
	lastAttempt       time.Time
	changed           bool
}

func ownerPID(h uintptr) uint32 {
	var pid uint32
	windowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	return pid
}
func (c *fullscreenController) valid() bool {
	if c.h == 0 {
		return false
	}
	v, _, _ := isWindow.Call(c.h)
	return v != 0 && ownerPID(c.h) == c.pid
}
func (c *fullscreenController) restore() {
	if c.valid() && c.changed {
		setStyle.Call(c.h, styleIndex, c.originalStyle)
		r := c.originalRect
		win.SetWindowPos.Call(c.h, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), win.SWP_NOZORDER|noActivate|frameChange)
		if c.hasPlacement {
			setPlacement.Call(c.h, uintptr(unsafe.Pointer(&c.originalPlacement)))
		}
		log.Print("true borderless: restored original game window")
	}
	c.h, c.candidate = 0, 0
	c.changed = false
	c.lastAttempt = time.Time{}
}
func (c *fullscreenController) observe(alive []session.Process) {
	fg, _, _ := fgWindow.Call()
	if c.h != 0 && !c.valid() {
		c.h, c.candidate = 0, 0
		c.changed = false
		c.lastAttempt = time.Time{}
	}
	if fg == 0 {
		c.candidate = 0
		return
	}
	if c.h != 0 && fg != c.h {
		return
	} // never resize another window or steal focus
	pid := ownerPID(fg)
	matched := false
	for _, p := range alive {
		if p.PID == pid {
			matched = true
			break
		}
	}
	if !matched {
		c.candidate = 0
		return
	}
	owner, _, _ := getOwner.Call(fg, 4) // GW_OWNER
	visible, _, _ := win.IsWindowVisible.Call(fg)
	iconic, _, _ := isIconic.Call(fg)
	ex, _, _ := getStyle.Call(fg, exStyleIndex)
	if owner != 0 || visible == 0 || iconic != 0 || ex&0x80 != 0 {
		c.candidate = 0
		return
	}
	r := win.GetRect(fg)
	if r.Right-r.Left < 640 || r.Bottom-r.Top < 400 {
		c.candidate = 0
		return
	}
	mi, ok := win.MonitorBounds(fg)
	if !ok {
		return
	}
	if c.h == 0 {
		if c.candidate != fg {
			c.candidate = fg
			return
		} // two consecutive observations
		c.h, c.pid, c.originalRect = fg, pid, r
		c.originalStyle, _, _ = getStyle.Call(fg, styleIndex)
		c.originalPlacement = placement{Length: uint32(unsafe.Sizeof(placement{}))}
		ret, _, _ := getPlacement.Call(fg, uintptr(unsafe.Pointer(&c.originalPlacement)))
		c.hasPlacement = ret != 0
	}
	style, _, _ := getStyle.Call(fg, styleIndex)
	desired := (style &^ (frameMask | maxMinState)) | win.WS_POPUP
	bounds := mi.Monitor
	// ANGLE is the recommended renderer; retain the full monitor bounds.
	target := bounds
	if r == target && style == desired {
		return
	}
	// Do not hammer a game window that insists on its own sizing.
	if time.Since(c.lastAttempt) < 3*time.Second {
		return
	}
	c.lastAttempt = time.Now()
	c.changed = true
	if z, _, _ := isZoomed.Call(fg); z != 0 {
		win.ShowWindow.Call(fg, 9)
	} // restore before positioning
	if style != desired {
		setStyle.Call(fg, styleIndex, desired)
	}
	result, _, err := win.SetWindowPos.Call(fg, 0, uintptr(target.Left), uintptr(target.Top), uintptr(target.Right-target.Left), uintptr(target.Bottom-target.Top), win.SWP_NOZORDER|noActivate|frameChange)
	if result == 0 {
		log.Printf("true borderless: resize failed: %v", err)
	} else {
		log.Printf("true borderless compatibility: PID %d monitor=%+v requested=%+v actual=%+v", pid, bounds, target, win.GetRect(fg))
	}
}
