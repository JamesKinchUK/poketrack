//go:build windows

package main

import (
	"fmt"
	"log"
	"pokemmo-companion/internal/config"
	"pokemmo-companion/internal/display"
	"pokemmo-companion/internal/hotkey"
	"pokemmo-companion/internal/win"
	"strings"
	"syscall"
	"unsafe"
)

const shortcutBase = 710
const modNoRepeat = 0x4000
const swShowNoActivate = 4

var (
	eventButtons [7]uintptr
	originalExtraHeight int32
	registerHotKey                                              = win.User32.NewProc("RegisterHotKey")
	unregisterHotKey                                            = win.User32.NewProc("UnregisterHotKey")
	setForegroundWindow                                         = win.User32.NewProc("SetForegroundWindow")
	registered                                                  [3]bool
	registrationError                                           string
	userHidden                                                  bool
	settingsWindow, opacitySlider, opacityValue, settingsStatus uintptr
	settingsLabels                                              []uintptr
	modeButtons                                                 [2]uintptr
	draftMode                                                   string
	draftOpacity                                                int
	sliderDragging                                              bool
	shortcutInputs                                              [3]uintptr
	settingsClassRegistered                                     bool
	originalSettings                                            config.Settings
	originalRect                                                win.Rect
	previewActive                                               bool
)

func unregisterShortcuts() {
	for i, v := range registered {
		if v {
			unregisterHotKey.Call(hwnd, uintptr(shortcutBase+i))
			registered[i] = false
		}
	}
}
func registerShortcuts(values [3]string) error {
	bindings, err := hotkey.ParseSet(values)
	if err != nil {
		return err
	}
	unregisterShortcuts()
	for i, b := range bindings {
		r, _, e := registerHotKey.Call(hwnd, uintptr(shortcutBase+i), uintptr(b.Modifiers|modNoRepeat), uintptr(b.Key))
		if r == 0 {
			unregisterShortcuts()
			registrationError = fmt.Sprintf("Shortcut %s unavailable: %v", values[i], e)
			return fmt.Errorf("%s", registrationError)
		}
		registered[i] = true
	}
	registrationError = ""
	return nil
}
func handleShortcut(id int) {
	i := id - shortcutBase
	if i < 0 || i >= len(registered) || !registered[i] || settingsWindow != 0 {
		return
	}
	switch i {
	case 0:
		userHidden = !userHidden
		if userHidden {
			win.ShowWindow.Call(hwnd, win.SW_HIDE)
		} else {
			win.ShowWindow.Call(hwnd, swShowNoActivate)
			updateOverlayZOrder()
			refresh()
		}
	case 1, 2:
		if settings.SwarmMode != "overlay" {
			return
		}
		delta := 1
		if i == 1 {
			delta = -1
		}
		next := hotkey.StepOpacity(settings.SwarmOpacity, delta)
		if next != settings.SwarmOpacity {
			settings.SwarmOpacity = next
			applyOpacity()
			saveDisplaySettings()
		}
	}
}
func openSettings() {
	if settingsWindow != 0 {
		setForegroundWindow.Call(settingsWindow)
		return
	}
	if !settingsClassRegistered {
		if !win.RegisterClass("PokeMMOCompanionSwarmSettings", syscall.NewCallback(settingsProc)) || !win.RegisterClass("PokeMMOCompanionOpacitySlider", syscall.NewCallback(sliderProc)) {
			win.Error("Could not open swarm settings.")
			return
		}
		settingsClassRegistered = true
	}
	const w, h int32 = 454, 600
	parent := win.GetRect(hwnd)
	x, y := settingsPosition(parent, w, h)
	originalSettings, originalRect = settings, parent
	originalExtraHeight=autoExtraHeight
	previewActive = true
	draftMode = settings.SwarmMode
	draftOpacity = hotkey.SnapOpacity(settings.SwarmOpacity)
	settingsWindow = win.Create("PokeMMOCompanionSwarmSettings", "Swarm Tracker Settings", 0, win.WS_POPUP, x, y, w, h, hwnd, 0)
	if settingsWindow == 0 {
		previewActive = false
		win.Error("Could not create settings window.")
		return
	}
	win.Show(settingsWindow)
	setForegroundWindow.Call(settingsWindow)
}
func settingsLabel(h uintptr, s string, x, y, w, ht int32, fg uintptr, f uintptr) uintptr {
	c := label(h, s, x, y, w, ht, fg, false, f)
	settingsLabels = append(settingsLabels, c)
	return c
}
func settingsButton(h uintptr, s string, x, y, w, ht int32, id int) uintptr {
	c := win.Control("BUTTON", s, 0x0000000B|win.WS_TABSTOP, x, y, w, ht, h, id)
	win.Send(c, win.WM_SETFONT, normalFont, 1)
	return c
}
func settingsProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case win.WM_CREATE:
		settingsWindow = h
		settingsLabel(h, "Tracker settings", 16, 10, 380, 27, bright, headerFont)
		settingsLabel(h, "Display mode", 16, 51, 170, 24, muted, normalFont)
		modeButtons[0] = settingsButton(h, "Overlay", 186, 45, 120, 30, 801)
		modeButtons[1] = settingsButton(h, "Window", 313, 45, 125, 30, 808)
		settingsLabel(h, "Overlay opacity", 16, 92, 165, 22, muted, normalFont)
		opacityValue = settingsLabel(h, fmt.Sprintf("%d%%", draftOpacity), 392, 92, 48, 22, accent, boldFont)
		opacitySlider = win.Create("PokeMMOCompanionOpacitySlider", "Overlay opacity", 0, win.WS_CHILD|win.WS_VISIBLE|win.WS_TABSTOP, 178, 113, 260, 28, h, 802)
		settingsLabel(h, "20%", 186, 144, 48, 18, muted, compactFont)
		settingsLabel(h, "100%", 399, 144, 48, 18, muted, compactFont)
		settingsLabel(h, "Keyboard shortcuts", 16, 169, 420, 24, bright, boldFont)
		titles := [3]string{"Show / hide tracker", "Decrease opacity", "Increase opacity"}
		values := settings.Shortcuts()
		for i := range titles {
			y := int32(202 + i*33)
			settingsLabel(h, titles[i], 16, y+4, 165, 24, muted, normalFont)
			shortcutInputs[i] = win.Control("EDIT", values[i], win.WS_BORDER|win.WS_TABSTOP|win.ES_AUTOHSCROLL, 186, y, 252, 25, h, 803+i)
			win.Send(shortcutInputs[i], win.WM_SETFONT, normalFont, 1)
		}
		settingsLabel(h, "Ctrl, Alt or Shift + key · Opacity changes in 10% steps", 16, 304, 420, 19, muted, compactFont)
		status := ""
		if registrationError != "" {
			status = "Shortcuts inactive: " + registrationError
		}
		settingsLabel(h, "Live events", 16, 328, 138, 25, bright, boldFont)
		settingsLabel(h, "Event history", 16, 366, 150, 25, bright, boldFont)
		names := []string{"Swarms","Alphas","Phenos"}
		for i,n:=range names {
			eventButtons[i]=settingsButton(h,n,176+int32(i)*88,324,84,30,820+i)
			eventButtons[i+3]=settingsButton(h,n,176+int32(i)*88,405,84,30,823+i)
		}
		eventButtons[6]=settingsButton(h,"Show history",176,363,262,30,826)
		settingsLabel(h,"History types",16,410,152,22,muted,normalFont)
		settingsStatus = settingsLabel(h, status, 16, 454, 420, 30, rgb(255, 185, 140), compactFont)
		settingsLabel(h,"Event data: Alphapedia (community reports)",16,489,422,20,muted,compactFont)
		settingsFeedStatus=settingsLabel(h,lastText[feedStatusLabel],16,511,422,39,muted,compactFont)
		settingsLabel(h, "Designed by Mr. Kinch", 16, 568, 228, 19, muted, compactFont)
		settingsButton(h, "Save", 252, 562, 90, 28, 806)
		settingsButton(h, "Cancel", 350, 562, 88, 28, 807)
		updateEventButtons()
		return 0
	case 0x0014: // WM_ERASEBKGND
		var r win.Rect
		getClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
		fillRect.Call(w, uintptr(unsafe.Pointer(&r)), backgroundBrush)
		return 1
	case 0x0138: // WM_CTLCOLORSTATIC
		if s, ok := labels[l]; ok {
			setTextColor.Call(w, s.foreground)
			setBkColor.Call(w, s.background)
			return s.brush
		}
	case 0x0133: // WM_CTLCOLOREDIT
		setTextColor.Call(w, bright)
		setBkColor.Call(w, cardBg)
		return rowBrush
	case 0x002B: // WM_DRAWITEM
		if l != 0 {
			drawSettingsButton(l)
			return 1
		}
	case 0x0084: // allow dragging the custom title
		r := win.GetRect(h)
		y := int32(int16(win.GetHiWord(l))) - r.Top
		if y >= 0 && y < 39 {
			return 2
		}
	case win.WM_COMMAND:
		switch int(win.GetLoWord(w)) {
		case 801, 808:
			draftMode = "overlay"
			if int(win.GetLoWord(w)) == 808 {
				draftMode = "window"
			}
			changeMode(draftMode)
			repositionSettingsIfOverlapping()
			for _, b := range modeButtons {
				invalidateRect.Call(b, 0, 1)
			}
		case 820,821,822,823,824,825,826:
			id:=int(win.GetLoWord(w))
			switch {
			case id<=822: settings.LiveKinds ^= uint8(1<<(id-820))
			case id<=825: settings.ToggleHistoryKind(uint8(1<<(id-823)))
			default: settings.ToggleHistory()
			}
			pageIndex=0
			updateEventButtons()
			refresh()
			repositionSettingsIfOverlapping()
		case 806:
			saveFromDialog()
		case 807:
			cancelSettings()
		}
		return 0
	case win.WM_CLOSE:
		cancelSettings()
		return 0
	case win.WM_DESTROY:
		for _, c := range settingsLabels {
			delete(labels, c)
			delete(lastText, c)
		}
		settingsLabels = nil
		settingsFeedStatus=0
		settingsWindow = 0
		opacitySlider = 0
		sliderDragging = false
		return 0
	}
	return win.Default(h, msg, w, l)
}
func eventSelected(id uint32) bool {
	switch {
	case id>=820 && id<=822: return settings.LiveKinds & uint8(1<<(id-820))!=0
	case id>=823 && id<=825: return settings.HistoryKinds & uint8(1<<(id-823))!=0
	case id==826: return settings.ShowHistory
	}
	return false
}
func updateEventButtons() {
	names:=[]string{"Swarms","Alphas","Phenos","Swarms","Alphas","Phenos","Show history"}
	for i,b:=range eventButtons {
		if b==0 { continue }
		s:=names[i]
		if eventSelected(uint32(820+i)) { s="✓ "+s }
		win.Text(b,s)
		invalidateRect.Call(b,0,1)
	}
}
func drawSettingsButton(l uintptr) {
	d := (*drawItem)(unsafe.Pointer(l))
	id := d.controlID
	selected := id == 801 && draftMode == "overlay" || id == 808 && draftMode == "window" || id == 806 || eventSelected(id)
	bgBrush := rowBrush
	fg := bright
	if selected {
		bgBrush = backgroundBrush
		fg = accent
	}
	fillRect.Call(d.dc, uintptr(unsafe.Pointer(&d.rect)), bgBrush)
	if selected || d.state&0x10 != 0 || d.state&1 != 0 {
		b, _, _ := createBrush.Call(accent)
		win.User32.NewProc("FrameRect").Call(d.dc, uintptr(unsafe.Pointer(&d.rect)), b)
		deleteObject.Call(b)
	}
	old, _, _ := selectObject.Call(d.dc, normalFont)
	setBkMode.Call(d.dc, 1)
	setTextColor.Call(d.dc, fg)
	drawText.Call(d.dc, uintptr(unsafe.Pointer(win.UTF16(win.GetText(d.itemWindow)))), ^uintptr(0), uintptr(unsafe.Pointer(&d.rect)), 0x1|0x4|0x20|0x800)
	if old != 0 {
		selectObject.Call(d.dc, old)
	}
}
func saveFromDialog() {
	var values [3]string
	for i, h := range shortcutInputs {
		values[i] = strings.TrimSpace(win.GetText(h))
	}
	if _, err := hotkey.ParseSet(values); err != nil {
		win.Text(settingsStatus, err.Error())
		return
	}
	old := settings.Shortcuts()
	if err := registerShortcuts(values); err != nil {
		problem := err.Error()
		if restore := registerShortcuts(old); restore != nil {
			problem += "; previous shortcuts unavailable"
			log.Printf("shortcut rollback: %v", restore)
		}
		win.Text(settingsStatus, problem)
		log.Printf("shortcut update rejected: %s", problem)
		return
	}
	settings.SetShortcuts(values)
	settings.SwarmOpacity = draftOpacity
	previewActive = false
	win.DestroyWindow.Call(settingsWindow)
	refresh()
	applyOpacity()
	saveDisplaySettings()
	log.Printf("swarm preferences changed: mode=%s opacity=%d shortcuts=%v", settings.SwarmMode, settings.SwarmOpacity, values)
}

// Preserve ordinary native text editing and add keyboard tab navigation to the custom panel.
func swarmMessageLoop() {
	var m win.Msg
	isDialogMessage := win.User32.NewProc("IsDialogMessageW")
	for {
		r, _, _ := win.GetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		if settingsWindow != 0 {
			if m.Message == 0x0100 && m.WParam == 0x1b {
				cancelSettings()
				continue
			}
			if v, _, _ := isDialogMessage.Call(settingsWindow, uintptr(unsafe.Pointer(&m))); v != 0 {
				continue
			}
		}
		win.TranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		win.DispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

func settingsPosition(r win.Rect, w, h int32) (int32, int32) {
	if m, ok := win.MonitorBounds(hwnd); ok {
		return display.PanelPosition(display.Box{X: r.Left, Y: r.Top, W: r.Right - r.Left, H: r.Bottom - r.Top}, w, h, display.Box{X: m.Work.Left, Y: m.Work.Top, W: m.Work.Right - m.Work.Left, H: m.Work.Bottom - m.Work.Top})
	}
	return r.Right + 12, r.Top
}
func repositionSettingsIfOverlapping() {
	if settingsWindow == 0 {
		return
	}
	a, b := win.GetRect(hwnd), win.GetRect(settingsWindow)
	if a.Left < b.Right && a.Right > b.Left && a.Top < b.Bottom && a.Bottom > b.Top {
		x, y := settingsPosition(a, b.Right-b.Left, b.Bottom-b.Top)
		win.SetWindowPos.Call(settingsWindow, 0, uintptr(x), uintptr(y), 0, 0, win.SWP_NOSIZE|win.SWP_NOZORDER|swpNoActivate)
	}
}
func cancelSettings() {
	if settingsWindow == 0 {
		return
	}
	if previewActive {
		settings.SwarmOpacity = originalSettings.SwarmOpacity
		settings.LiveKinds,settings.HistoryKinds,settings.ShowHistory=originalSettings.LiveKinds,originalSettings.HistoryKinds,originalSettings.ShowHistory
		pageIndex=0
		// Restore original mode and geometry; preview changes were not persisted.
		changeMode(originalSettings.SwarmMode)
		settings.OverlayWidth, settings.OverlayHeight = originalSettings.OverlayWidth, originalSettings.OverlayHeight
		r := originalRect
		autoExtraHeight=originalExtraHeight
		lastViewportKey=""
		win.SetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), win.SWP_NOZORDER|swpNoActivate)
		applyLayout()
		applyOpacity()
		refresh()
	}
	previewActive = false
	win.DestroyWindow.Call(settingsWindow)
}
