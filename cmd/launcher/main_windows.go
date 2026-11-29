//go:build windows

package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"pokemmo-companion/internal/config"
	"pokemmo-companion/internal/renderer"
	"pokemmo-companion/internal/security"
	"pokemmo-companion/internal/session"
	"pokemmo-companion/internal/win"
	"pokemmo-companion/internal/winprocess"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	idBrowse        = 1001
	idLaunch        = 1002
	idSavePath      = 1003
	idBorderless    = 1004
	idAngle         = 1005
	idCheckboxStart = 1200
	WM_GAME_EXIT    = win.WM_APP + 10
	WM_PICK_DONE    = win.WM_APP + 11
)

type Addon struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Executable     string `json:"executable"`
	DefaultEnabled bool   `json:"default_enabled"`
	directory      string
	trusted        security.TrustedAddon
	checkbox       uintptr
}

var (
	hwnd               uintptr
	gameInput          uintptr
	startButton        uintptr
	settings           config.Settings
	addons             []Addon
	children           []*exec.Cmd
	stderrFiles        []*security.Log
	gameActive         bool
	pickerRunning      atomic.Bool
	pickerMu           sync.Mutex
	pickerPath         string
	pickerErr          error
	launchY            int32
	gameValidation     uintptr
	lastValidation     string
	rendererStatus     uintptr
	angleButton        uintptr
	lastRendererState  renderer.Presentation
	rendererStateSet   bool
	borderlessCheckbox uintptr
	monitorCancel      chan struct{}
	monitorDone        chan struct{}
)

func discover() []Addon {
	me, e := os.Executable()
	if e != nil {
		return nil
	}
	root := filepath.Join(filepath.Dir(me), "addons")
	out := []Addon{}
	for _, t := range security.Registry() {
		if e := t.Verify(root); e != nil {
			log.Printf("trusted add-on %q blocked: integrity or file validation failed", t.ID)
			continue
		}
		out = append(out, Addon{ID: t.ID, Name: t.Name, Executable: t.Executable, DefaultEnabled: t.DefaultEnabled, directory: filepath.Join(root, t.ID), trusted: t})
	}
	return out
}
func probeGamePath() string {
	local := os.Getenv("LOCALAPPDATA")
	test := filepath.Join(local, "Programs", "PokeMMO", "PokeMMO.exe")
	if _, e := os.Stat(test); e == nil {
		return test
	}
	return ""
}
func cleanPath(p string) string { return strings.Trim(strings.TrimSpace(p), "\"") }
func validGame(p string) bool {
	if security.PlainPath(p) != nil {
		return false
	}
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular() && strings.EqualFold(filepath.Base(p), "PokeMMO.exe")
}
func validatePaths() {
	game := cleanPath(win.GetText(gameInput))
	g := "✗  PokeMMO.exe not validated"
	if validGame(game) {
		g = "✓  PokeMMO.exe found"
	}
	if g != lastValidation {
		win.Text(gameValidation, g)
		setValidationColor(gameValidation, validGame(game))
		log.Printf("validation: %s", g)
		lastValidation = g
	}
}
func readRenderer(game string) (string, []byte, string, error) {
	if !validGame(game) {
		return "", nil, "", fmt.Errorf("validate PokeMMO.exe first")
	}
	path, e := renderer.Resolve(game, os.Getenv("LOCALAPPDATA"))
	if e != nil {
		return "", nil, "", e
	}
	data, e := renderer.Read(path)
	if e != nil {
		return path, nil, "", e
	}
	mode, _, e := renderer.Inspect(data)
	return path, data, mode, e
}
func validateRenderer() {
	game := cleanPath(win.GetText(gameInput))
	_, _, mode, e := readRenderer(game)
	blocked := gameActive
	if e == nil && mode == "OpenGL" && !blocked {
		blocked = gameClosed(game) != nil
	}
	state := renderer.Present(mode, e == nil, blocked)
	if rendererStateSet && state == lastRendererState {
		return
	}
	rendererStateSet = true
	lastRendererState = state
	win.Text(rendererStatus, state.Status)
	fg := muted
	if state.Ready {
		fg = green
	}
	setLabelColor(rendererStatus, fg)
	width := uintptr(480)
	if state.ShowSwitch {
		width = 298
	}
	win.User32.NewProc("MoveWindow").Call(rendererStatus, 30, 310, width, 24, 1)
	enable, show := uintptr(0), uintptr(win.SW_HIDE)
	if state.CanSwitch {
		enable = 1
	}
	if state.ShowSwitch {
		show = win.SW_SHOW
	}
	win.User32.NewProc("EnableWindow").Call(angleButton, enable)
	win.ShowWindow.Call(angleButton, show)
	// Repaint the card when hiding the button so no old button pixels remain.
	r := win.Rect{Left: 20, Top: 298, Right: 520, Bottom: 350}
	invalidate.Call(hwnd, uintptr(unsafe.Pointer(&r)), 1)
}

func gameClosed(game string) error {
	if gameActive {
		return fmt.Errorf("close PokeMMO first")
	}
	ps, e := winprocess.Snapshot(filepath.Dir(game))
	if e != nil {
		return fmt.Errorf("cannot check running processes: %w", e)
	}
	for _, p := range ps {
		n := strings.ToLower(p.Name)
		if (strings.HasPrefix(n, "pokemmo") && !strings.Contains(n, "companion")) || (p.Installed && (n == "java.exe" || n == "javaw.exe")) {
			return fmt.Errorf("close PokeMMO before changing its graphics API")
		}
	}
	return nil
}
func switchAngle() {
	game := cleanPath(win.GetText(gameInput))
	path, data, mode, e := readRenderer(game)
	if e != nil {
		win.Error(e.Error())
		return
	}
	if mode == "ANGLE" {
		return
	}
	if e = gameClosed(game); e != nil {
		win.Error(e.Error())
		return
	}
	msg := "Switch PokeMMO to ANGLE? This changes only its graphics API setting and saves a backup. ANGLE libraries may need to be installed by PokeMMO. If it cannot start, restore the backup or switch inside the game."
	v, _, _ := win.MessageBoxW.Call(hwnd, uintptr(unsafe.Pointer(win.UTF16(msg))), uintptr(unsafe.Pointer(win.UTF16("Switch to ANGLE"))), 0x124)
	if v != 6 {
		return
	}
	if e = gameClosed(game); e != nil {
		win.Error(e.Error())
		return
	}
	b, e := renderer.Switch(path, data)
	if e != nil {
		log.Printf("ANGLE switch failed: %v; backup=%q", e, b)
		detail := ""
		if b != "" {
			detail = "\nBackup: " + b
		}
		win.Error("Could not change graphics API: " + e.Error() + detail + "\nUse PokeMMO's own video settings if the config is not writable.")
		return
	}
	log.Printf("ANGLE switch saved; backup=%q", b)
	validateRenderer()
	win.Info("PokeMMO Companion", "ANGLE configured. Launch PokeMMO to apply it. If ANGLE libraries are missing, use the game's own renderer setup.\nBackup: "+b)
}
func initUI() {
	initTheme()
	themedLabel("PokeMMO Companion", 20, 13, 500, 34, bright, titleFont, false)
	themedLabel("PokeMMO executable", 20, 64, 500, 22, muted, boldFont, false)
	gameInput = win.Control("EDIT", "", win.WS_BORDER|win.WS_TABSTOP|win.ES_AUTOHSCROLL, 20, 88, 500, 29, hwnd, 11)
	win.Send(gameInput, win.WM_SETFONT, normalFont, 1)
	gameValidation = themedLabel("Checking...", 20, 121, 500, 22, muted, normalFont, false)
	themedButton("Choose PokeMMO.exe…", 20, 150, 240, 31, idBrowse)
	themedButton("Save game path", 270, 150, 250, 31, idSavePath)
	themedLabel("ANGLE REQUIRED FOR RELIABLE FULLSCREEN OVERLAYS", 30, 206, 480, 20, warn, boldFont, true)
	themedLabel("Switch to ANGLE in PokeMMO Settings → Video → Graphics API and restart. OpenGL can hide the overlay while the game is focused. Use windowed or borderless mode; exclusive fullscreen is not supported.", 30, 231, 480, 66, bright, normalFont, true)
	rendererStatus = themedLabel("Checking graphics API…", 30, 310, 480, 24, muted, normalFont, true)
	angleButton = themedButton("Switch to ANGLE", 340, 302, 170, 36, idAngle)
	themedLabel("Display", 20, 379, 500, 23, muted, boldFont, false)
	borderlessCheckbox = themedCheck("True borderless fullscreen (windowed game)", 20, 407, 500, 31, idBorderless, settings.TrueBorderless)
	themedLabel("Add-ons (verified official builds)", 20, 449, 500, 23, muted, boldFont, false)
	y := int32(479)
	for i := range addons {
		a := &addons[i]
		enabled, ok := settings.Enabled[a.ID]
		if !ok {
			enabled = a.ID == "swarm" && a.DefaultEnabled
		}
		a.checkbox = themedCheck(a.Name, 20, y, 500, 31, idCheckboxStart+i, enabled)
		y += 36
	}
	launchY = y + 16
	startButton = themedButton("Launch PokeMMO + Add-ons", 20, launchY, 500, 39, idLaunch)
	themedLabel("Companion v0.1.21 | Settings saved locally", 20, launchY+53, 500, 23, muted, normalFont, false)
	themedLabel("Designed by Mr. Kinch", 20, launchY+76, 500, 22, muted, normalFont, false)
	themedLabel("Unofficial; not approved by PokeMMO. Stop using immediately if a client tampering warning appears.", 20, launchY+100, 500, 44, muted, normalFont, false)
	win.Text(gameInput, settings.GamePath)
	validatePaths()
	validateRenderer()
	win.SetTimer.Call(hwnd, 2, 2000, 0)
}
func saveGamePath() bool {
	p := strings.Trim(strings.TrimSpace(win.GetText(gameInput)), "\"")
	if p == "" {
		win.Error("Enter the full path to PokeMMO.exe (you can paste it).")
		return false
	}
	if !validGame(p) {
		win.Error("That path does not point to an existing PokeMMO.exe file.")
		return false
	}
	latest := config.Load()
	latest.GamePath = p
	latest.TrueBorderless = checked(borderlessCheckbox)
	settings = latest
	if err := config.Save(settings); err != nil {
		win.Error("Unable to save game path: " + err.Error())
		return false
	}
	return true
}

// Run the system file picker in a *separate Windows process*.
// The previous in-process native dialog caused a hard crash on some computers;
// even a failing picker cannot terminate the launcher using this approach.
func chooseGame() {
	if !pickerRunning.CompareAndSwap(false, true) {
		return
	}
	go func() {
		const script = `Add-Type -AssemblyName System.Windows.Forms; $d=New-Object System.Windows.Forms.OpenFileDialog; $d.Title='Choose PokeMMO.exe'; $d.Filter='Executable files (*.exe)|*.exe'; $d.CheckFileExists=$true; if($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK){[Console]::WriteLine($d.FileName)}`
		cmd := exec.Command(filepath.Join(security.SystemDirectory(), "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-STA", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
		output, err := cmd.CombinedOutput()
		pickerMu.Lock()
		pickerPath = strings.Trim(strings.TrimSpace(string(output)), "\"")
		pickerErr = err
		pickerMu.Unlock()
		win.Post(hwnd, WM_PICK_DONE, 0, 0)
	}()
}
func launch() {
	if gameActive {
		return
	}
	if !saveGamePath() {
		return
	}
	for _, a := range addons {
		settings.Enabled[a.ID] = checked(a.checkbox)
	}
	if e := config.Save(settings); e != nil {
		win.Error("Unable to save settings: " + e.Error())
		return
	}
	game := exec.Command(settings.GamePath)
	game.Dir = filepath.Dir(settings.GamePath)
	if e := game.Start(); e != nil {
		log.Printf("PokeMMO start failure: %v", e)
		win.Error("Could not start PokeMMO: " + e.Error())
		return
	}
	children = nil
	stderrFiles = nil
	log.Printf("game process started (PID %d)", game.Process.Pid)
	for _, a := range addons {
		if !settings.Enabled[a.ID] {
			continue
		}
		if e := a.trusted.Verify(filepath.Dir(a.directory)); e != nil {
			win.Error("Add-on integrity check failed; reinstall from a trusted release.")
			continue
		}
		path := filepath.Join(a.directory, a.Executable)
		locked, e := security.LockVerified(path, a.trusted.SHA256, 64<<20)
		if e != nil {
			win.Error("Unable to lock verified add-on; reinstall from a trusted release.")
			continue
		}
		c := exec.Command(path)
		c.Dir = a.directory
		c.Env = append(os.Environ(), fmt.Sprintf("POKEMMO_GAME_PID=%d", game.Process.Pid))
		// Capture panics from the GUI add-on (which otherwise disappear).
		diagPath := filepath.Join(filepath.Dir(config.Path()), "swarm-stderr.log")
		diag := security.NewLog(diagPath)
		c.Stdout = diag
		c.Stderr = diag
		e = c.Start()
		locked.Close()
		if e != nil {
			if diag != nil {
				_ = diag.Close()
			}
			win.Error(fmt.Sprintf("Unable to start add-on %s: %v", a.Name, e))
			continue
		}
		if diag != nil {
			stderrFiles = append(stderrFiles, diag)
		}
		log.Printf("addon %q started PID %d", a.Name, c.Process.Pid)
		children = append(children, c)
	}
	gameActive = true
	validateRenderer()
	win.Text(startButton, "End companion session (leave game open)")
	win.ShowWindow.Call(hwnd, 6) // minimize; taskbar provides fallback if process is unrecognized
	monitorCancel, monitorDone = make(chan struct{}), make(chan struct{})
	go monitorGame(game, settings.TrueBorderless, monitorCancel, monitorDone)
}
func monitorGame(game *exec.Cmd, borderless bool, cancel <-chan struct{}, done chan<- struct{}) {
	defer close(done)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var display fullscreenController
	if borderless {
		// Use physical monitor coordinates even on mixed-DPI desktops.
		if p := win.User32.NewProc("SetThreadDpiAwarenessContext"); p.Find() == nil {
			if old, _, _ := p.Call(^uintptr(3)); old != 0 {
				defer p.Call(old)
			}
		}
		defer display.restore()
	}
	root := uint32(game.Process.Pid)
	m := session.New(root, filepath.Base(game.Path))
	go func() { e := game.Wait(); log.Printf("original game launch process exited: %v", e) }()
	tick := time.NewTicker(500 * time.Millisecond)
	defer tick.Stop()
	last := ""
	started := time.Now()
	warned := false
	for {
		ps, e := winprocess.Snapshot(filepath.Dir(game.Path))
		if e != nil {
			log.Printf("process snapshot failed (keeping addons alive): %v", e)
			m.MissingSince = time.Time{}
		} else {
			alive, stop := m.Observe(ps, time.Now())
			// A visible, substantial game window can confirm the process before
			// the bootstrap grace period. No title matching or game memory.
			fg, _, _ := fgWindow.Call()
			if fg != 0 {
				pid := ownerPID(fg)
				rect := win.GetRect(fg)
				owner, _, _ := getOwner.Call(fg, 4)
				visible, _, _ := win.IsWindowVisible.Call(fg)
				if owner == 0 && visible != 0 && rect.Right-rect.Left >= 640 && rect.Bottom-rect.Top >= 400 {
					for _, p := range alive {
						if p.PID == pid {
							m.Confirmed = true
							break
						}
					}
				}
			}
			if borderless {
				display.observe(alive)
			}
			summary := ""
			for _, p := range alive {
				summary += fmt.Sprintf("%s[%d parent=%d] ", p.Name, p.PID, p.Parent)
			}
			summary += fmt.Sprintf("established=%v", m.Confirmed)
			if summary != last {
				log.Printf("game processes: %s", summary)
				last = summary
			}
			if !warned && !m.Confirmed && time.Since(started) > 90*time.Second {
				log.Print("game process not confidently identified; keeping addons running; end session via taskbar if needed")
				warned = true
			}
			if stop {
				log.Print("established game processes exited; stopping companion session")
				win.Post(hwnd, WM_GAME_EXIT, 0, 0)
				return
			}
		}
		select {
		case <-cancel:
			return
		case <-tick.C:
		}
	}
}
func shutdownChildren() {
	if len(children) == 0 {
		return
	}
	// Ask companion-owned windows to close normally so they can save state.
	ids := map[uint32]bool{}
	for _, c := range children {
		if c.Process != nil {
			ids[uint32(c.Process.Pid)] = true
		}
	}
	cb := syscall.NewCallback(func(h, _ uintptr) uintptr {
		var pid uint32
		windowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
		if ids[pid] {
			win.Post(h, win.WM_CLOSE, 0, 0)
		}
		return 1
	})
	win.EnumWindows.Call(cb, 0)
	var wg sync.WaitGroup
	for _, c := range children {
		if c.Process == nil {
			continue
		}
		wg.Add(1)
		go func(c *exec.Cmd) {
			defer wg.Done()
			done := make(chan struct{})
			go func() { _ = c.Wait(); close(done) }()
			select {
			case <-done:
			case <-time.After(750 * time.Millisecond):
				_ = c.Process.Kill()
				<-done
			}
		}(c)
	}
	wg.Wait()
	for _, f := range stderrFiles {
		_ = f.Close()
	}
	stderrFiles = nil
	children = nil
	log.Print("companion add-ons stopped")
}
func wndProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case win.WM_CREATE:
		hwnd = h
		initUI()
		return 0
	case win.WM_TIMER:
		validatePaths()
		validateRenderer()
		return 0
	case 0x0014:
		var r win.Rect
		getClient.Call(h, uintptr(unsafe.Pointer(&r)))
		fill.Call(w, uintptr(unsafe.Pointer(&r)), baseBrush)
		r = win.Rect{Left: 20, Top: 198, Right: 520, Bottom: 350}
		fill.Call(w, uintptr(unsafe.Pointer(&r)), cardBrush)
		return 1
	case 0x0138:
		if s, ok := labelStyles[l]; ok {
			textColor.Call(w, s.fg)
			bkColor.Call(w, s.bg)
			return s.b
		}
	case 0x0133:
		textColor.Call(w, bright)
		bkColor.Call(w, card)
		return cardBrush
	case 0x002B:
		if l != 0 {
			drawButton(l)
			return 1
		}
	case win.WM_COMMAND:
		if _, ok := checks[l]; ok && win.GetHiWord(w) == 0 {
			flip(l)
		}
		switch int(win.GetLoWord(w)) {
		case idBorderless:
			if !gameActive {
				latest := config.Load()
				latest.TrueBorderless = checked(borderlessCheckbox)
				if err := config.Save(latest); err != nil {
					log.Printf("display setting save failed: %v", err)
				}
			}
		case idAngle:
			switchAngle()
		case idBrowse:
			chooseGame()
		case idSavePath:
			if saveGamePath() {
				validatePaths()
				validateRenderer()
				win.Info("PokeMMO Companion", "Game path saved.")
			}
		case idLaunch:
			if gameActive {
				log.Print("user ended companion session")
				win.DestroyWindow.Call(h)
			} else {
				launch()
			}
		}
		return 0
	case WM_PICK_DONE:
		pickerMu.Lock()
		p, e := pickerPath, pickerErr
		pickerMu.Unlock()
		pickerRunning.Store(false)
		if e != nil {
			win.Error("Windows picker failed. Paste the PokeMMO.exe path into the field instead.\n" + e.Error())
		} else if p != "" {
			win.Text(gameInput, p)
			_ = saveGamePath()
			validatePaths()
			validateRenderer()
		}
		return 0
	case WM_GAME_EXIT:
		win.DestroyWindow.Call(h)
		return 0
	case win.WM_CLOSE:
		if gameActive {
			log.Print("user closed companion session")
		}
		win.DestroyWindow.Call(h)
		return 0
	case win.WM_DESTROY:
		win.KillTimer.Call(h, 2)
		if monitorCancel != nil {
			close(monitorCancel)
			<-monitorDone
			monitorCancel = nil
		}
		shutdownChildren()
		win.PostQuitMessage.Call(0)
		return 0
	}
	return win.Default(h, msg, w, l)
}
func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if config.Path() == "" {
		win.Error("User settings directory unavailable.")
		return
	}
	_ = os.MkdirAll(filepath.Dir(config.Path()), 0700)
	logger := security.NewLog(filepath.Join(filepath.Dir(config.Path()), "launcher.log"))
	defer logger.Close()
	log.SetOutput(logger)
	log.Print("PokeMMO Companion v0.1.21 started")
	settings = config.Load()
	if settings.GamePath == "" {
		settings.GamePath = probeGamePath()
	}
	addons = discover()
	if len(addons) == 0 {
		win.Error("No verified companion add-ons found. Check the release files before launching.")
	}
	cb := syscall.NewCallback(wndProc)
	if !win.RegisterClass("PokeMMOCompanionLauncher", cb) {
		win.Error("Could not register launcher window.")
		return
	}
	const style = win.WS_OVERLAPPED | win.WS_CAPTION | win.WS_SYSMENU | win.WS_MINIMIZEBOX
	r := win.Rect{Right: 540, Bottom: int32(479 + 36*len(addons) + 16 + 153)}
	if v, _, _ := win.User32.NewProc("AdjustWindowRectEx").Call(uintptr(unsafe.Pointer(&r)), style, 0, 0); v == 0 {
		r.Right += 20
		r.Bottom += 45
	}
	hwnd = win.Create("PokeMMOCompanionLauncher", "PokeMMO Companion — v0.1.21", 0, style, 180, 100, r.Right-r.Left, r.Bottom-r.Top, 0, 0)
	if hwnd == 0 {
		win.Error("Could not create launcher window.")
		return
	}
	darkTitle(hwnd)
	win.Show(hwnd)
	win.Loop()
	for _, v := range []uintptr{baseBrush, cardBrush, accentBrush, normalFont, boldFont, titleFont} {
		if v != 0 {
			del.Call(v)
		}
	}
}
