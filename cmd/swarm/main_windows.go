//go:build windows

package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"pokemmo-companion/internal/config"
	"pokemmo-companion/internal/display"
	"pokemmo-companion/internal/security"
	"pokemmo-companion/internal/swarmfeed"
	"pokemmo-companion/internal/win"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	WM_REPORT_UPDATED = win.WM_APP + 31
)

const maxVisibleRows = 12
var regions = swarmfeed.Regions
var history = swarmfeed.History{}
var landingReports []swarmfeed.Report
var landingHealthy bool
var phenoLiveVerified bool
var visibleRows = 5
var pageIndex, pageCount int
var pageButton uintptr
var rowRegions [maxVisibleRows]string
var rowHistorical [maxVisibleRows]bool
var historyBrush uintptr
var settingsFeedStatus uintptr
var (
	hwnd, feedStatusLabel, modeButton, headerLabel, subtitleLabel            uintptr
	rows                                                                     [maxVisibleRows]regionRow
	labels                                                                   = map[uintptr]labelStyle{}
	lastText                                                                 = map[uintptr]string{}
	backgroundBrush, rowBrush, normalFont, boldFont, headerFont, compactFont uintptr
	settings                                                                 config.Settings
	feed                                                                     FeedSettings
	mx                                                                       sync.RWMutex
	remoteReports                                                            []swarmfeed.Report
	feedState                                                                string = "Live swarms: connecting..."
	started                                                                  bool
	feedLoaded                                                               bool
	feedHealthy                                                              bool
)

type FeedSettings struct {
	URL         string `json:"url"`
	PollSeconds int    `json:"poll_seconds"`
	Enabled     bool   `json:"enabled"`
}

var privateDiagnostic string

func readFeed() FeedSettings {
	return FeedSettings{URL: security.FeedURL, PollSeconds: 120, Enabled: privateDiagnostic != "true"}
}

type regionRow struct{ region, pokemon, location, detail, sprite uintptr }
type labelStyle struct{ foreground, background, brush uintptr }

const clientW int32 = 520
const clientH int32 = 517
const rowTop int32 = 62
const rowHeight int32 = 78
const rowStep int32 = 82

var (
	createBrush          = win.Gdi32.NewProc("CreateSolidBrush")
	deleteObject         = win.Gdi32.NewProc("DeleteObject")
	createFont           = win.Gdi32.NewProc("CreateFontW")
	setTextColor         = win.Gdi32.NewProc("SetTextColor")
	setBkColor           = win.Gdi32.NewProc("SetBkColor")
	fillRect             = win.User32.NewProc("FillRect")
	getClientRect        = win.User32.NewProc("GetClientRect")
	adjustWindowRect     = win.User32.NewProc("AdjustWindowRectEx")
	systemParametersInfo = win.User32.NewProc("SystemParametersInfoW")
)

func rgb(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

var bg = rgb(24, 29, 38)
var cardBg = rgb(34, 42, 54)
var bright = rgb(235, 241, 248)
var muted = rgb(168, 184, 202)
var accent = rgb(125, 207, 231)
var historyBg = rgb(29, 35, 45)
const historyStrength uint32 = 65

func fadeColour(fg,bg uintptr, strength uint32) uintptr {
	var out uintptr
	for _, shift:=range []uint{0,8,16} {
		a,b:=uint32((fg>>shift)&255),uint32((bg>>shift)&255)
		out |= uintptr((a*strength+b*(100-strength))/100)<<shift
	}
	return out
}
func styleHistoryRow(i int, historical bool) {
	r:=rows[i]
	cols:=[]uintptr{accent,bright,bright,muted}
	for j,h:=range []uintptr{r.region,r.pokemon,r.location,r.detail} {
		st:=labelStyle{cols[j],cardBg,rowBrush}
		if historical { st=labelStyle{fadeColour(cols[j],historyBg,historyStrength),historyBg,historyBrush} }
		labels[h]=st
		invalidateRect.Call(h,0,1)
	}
	invalidateRect.Call(r.sprite,0,1)
}

func font(height int32, weight uintptr) uintptr {
	f, _, _ := createFont.Call(uintptr(height), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(win.UTF16("Segoe UI"))))
	return f
}
func label(h uintptr, value string, x, y, w, height int32, fg uintptr, card bool, f uintptr) uintptr {
	// SS_NOPREFIX preserves ampersands in report text.
	control := win.Control("STATIC", value, 0x80|0x4000, x, y, w, height, h, 0)
	style := labelStyle{fg, bg, backgroundBrush}
	if card {
		style.background = cardBg
		style.brush = rowBrush
	}
	labels[control] = style
	lastText[control] = value
	if f != 0 {
		win.Send(control, win.WM_SETFONT, f, 1)
	}
	return control
}
func updateText(h uintptr, s string) {
	if lastText[h] != s {
		win.Text(h, s)
		lastText[h] = s
	}
}
func refresh() {
	mx.RLock()
	all := append([]swarmfeed.Report(nil), remoteReports...)
	all = append(all,landingReports...)
	phenoHealthy := landingHealthy
	loaded, healthy := feedLoaded, feedHealthy
	fs := feedState
	mx.RUnlock()
	now := time.Now()
	history.Observe(all, now)
	for _, r := range all { if r.EventKind()==swarmfeed.Pheno && !r.HistoryOnly && r.Expires.After(now) { phenoLiveVerified=true } }
	phenoSeen := phenoHealthy && phenoLiveVerified
	items := swarmfeed.Rows(all, history, now, swarmfeed.Kind(settings.LiveKinds), swarmfeed.Kind(settings.HistoryKinds), settings.ShowHistory, loaded && healthy, phenoSeen, phenoHealthy)
	if (settings.LiveKinds & uint8(swarmfeed.Pheno) != 0 || (settings.ShowHistory && settings.HistoryKinds & uint8(swarmfeed.Pheno) != 0)) { if !phenoHealthy { fs += " · Pheno offline" } else if !phenoLiveVerified { fs += " · Pheno live unverified" } }
	changed := syncEventViewport(len(items))
	pageCount = max(1,(len(items)+visibleRows-1)/visibleRows)
	if pageIndex >= pageCount { pageIndex = 0 }
	start := pageIndex*visibleRows
	for i, row := range rows {
		idx := start+i
		if i >= visibleRows || idx >= len(items) {
			if rowRegions[i]!="" { rowRegions[i]="";changed=true }
			if rowHistorical[i] { rowHistorical[i]=false;styleHistoryRow(i,false);changed=true }
			setRowSprite(row.sprite, "")
			if activeSpriteRows[i] { activeSpriteRows[i]=false; changed=true }
			updateText(row.region,"")
			updateText(row.pokemon,"")
			updateText(row.location,"")
			updateText(row.detail,"")
			continue
		}
		v := items[idx]
		if rowRegions[i]!=v.Region { rowRegions[i]=v.Region;changed=true }
		if rowHistorical[i]!=v.Historical { rowHistorical[i]=v.Historical;styleHistoryRow(i,v.Historical);changed=true }
		updateText(row.region,v.Region)
		updateText(row.pokemon,v.Title)
		updateText(row.location,v.Location)
		updateText(row.detail,v.Detail)
		oldSpriteCount:=strings.Count(spriteNames[row.sprite],"|")
		setRowSprite(row.sprite,v.Sprite)
		if oldSpriteCount!=strings.Count(spriteNames[row.sprite],"|") { changed=true }
		ready := spriteReady(row.sprite)
		if activeSpriteRows[i] != ready { activeSpriteRows[i]=ready; changed=true }
	}
	updateText(feedStatusLabel,fs)
	if settingsFeedStatus!=0 { updateText(settingsFeedStatus,fs) }
	if pageCount>1 {
		win.Text(pageButton,fmt.Sprintf("%d/%d >",pageIndex+1,pageCount))
	} else { win.Text(pageButton,"") }
	if changed || lastPageCount != pageCount {
		lastPageCount=pageCount
		applyLayout()
		invalidateRect.Call(hwnd,0,1)
	}
}

// Classify failures without logging arbitrary response content, URLs or tokens.
func feedErrorCategory(err error) string {
	if err == nil { return "none" }
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() { return "network timeout" }
	// These errors are generated by our own HTTP guard, not the remote body.
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "feed redirect destination rejected (host="):
		return msg
	case msg == "feed redirect limit reached", msg == "feed request rejected":
		return msg
	default:
		return "network or TLS error"
	}
}

// Poll the same public export used by ShoutWiki, respecting report expiry.
func pollFeed() {
	if !feed.Enabled {
		mx.Lock()
		feedState = "Private diagnostic: live feed disabled"
		mx.Unlock()
		win.Post(hwnd, WM_REPORT_UPDATED, 0, 0)
		return
	}
	client := security.FeedClient()
	failures:=0
	for {
		req, err := http.NewRequest(http.MethodGet, feed.URL, nil)
		var reports []swarmfeed.Report
		failure := "request creation"
		if err == nil {
			req.Header.Set("User-Agent", "PokeMMOCompanion/0.2.0 (community swarm reader)")
			req.Header.Set("Accept", "text/plain, application/json, */*")
			req.Header.Set("Cache-Control", "no-cache")
			req.Header.Set("Pragma", "no-cache")
			var resp *http.Response
			resp, err = client.Do(req)
			failure = feedErrorCategory(err)
			if err == nil {
				log.Printf("Alphapedia HTTP status=%d", resp.StatusCode)
				if resp.StatusCode != http.StatusOK {
					err = fmt.Errorf("HTTP %d", resp.StatusCode)
					failure = fmt.Sprintf("HTTP %d", resp.StatusCode)
				} else {
					body, e := io.ReadAll(io.LimitReader(resp.Body, swarmfeed.MaxFeedBytes+1))
					if e != nil {
						err = e
						failure = "response read failed"
					} else if len(body) > swarmfeed.MaxFeedBytes {
						err = fmt.Errorf("response too large")
						failure = "response too large"
					} else {
						reports, err = swarmfeed.ParseEvents(strings.NewReader(strings.TrimPrefix(string(body), "\ufeff")), time.Now())
						failure = "JSON or report validation failed"
					}
					log.Printf("Alphapedia response bytes=%d", len(body))
				}
				resp.Body.Close()
			}
		}
		mx.Lock()
		feedHealthy = err == nil
		if err != nil {
			log.Printf("Alphapedia fetch failed: %s", failure)
			feedState = "Alphapedia: check failed; retrying"
		} else {
			feedLoaded = true
			remoteReports = reports
			active := 0
			for _, r := range reports {
				if r.Expires.After(time.Now()) { active++ }
			}
			feedState = fmt.Sprintf("Alphapedia: %s · %d active", time.Now().Format("15:04:05"), active)
			log.Printf("Alphapedia validated reports=%d active=%d", len(reports),active)
		}
		mx.Unlock()
		win.Post(hwnd, WM_REPORT_UPDATED, 0, 0)
		if err!=nil { failures=min(failures+1,4) } else { failures=0 }
		time.Sleep(swarmfeed.PollDelay(time.Duration(feed.PollSeconds)*time.Second,failures))
	}
}
func wndProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case win.WM_CREATE:
		hwnd = h
		backgroundBrush, _, _ = createBrush.Call(bg)
		rowBrush, _, _ = createBrush.Call(cardBg)
		historyBrush, _, _ = createBrush.Call(historyBg)
		normalFont = font(-14, 400)
		boldFont = font(-16, 600)
		headerFont = font(-21, 600)
		compactFont = font(-13, 400)
		headerLabel = label(h, "Event reports", 14, 7, 320, 29, bright, false, headerFont)
		subtitleLabel = label(h, "All regions · Reported despawn times", 15, 34, 490, 24, muted, false, normalFont)
		for i := range rows {
			region := ""
			if i < len(regions) { region = regions[i] }
			y := rowTop + int32(i)*rowStep
			rows[i] = regionRow{
				region:   label(h, region, 18, y+8, 92, 24, accent, true, boldFont),
				pokemon:  label(h, "Waiting for reports…", 120, y+4, 386, 24, bright, true, boldFont),
				location: label(h, "—", 120, y+28, 386, 21, bright, true, normalFont),
				detail:   label(h, "", 120, y+49, 386, 27, muted, true, normalFont),
				sprite:   win.Create("PokeMMOCompanionSpeciesSprite", "", 0, win.WS_CHILD, 0, 0, 1, 1, h, 0),
			}
		}
		feedStatusLabel = label(h, "Connecting…", 15, 482, 490, 24, muted, false, normalFont)
		modeButton = win.Control("BUTTON", "⚙", 0x0000000B|win.WS_TABSTOP, 365, 8, 140, 27, h, idMode)
		pageButton = win.Control("BUTTON", "", 0x0000000B|win.WS_TABSTOP, 0, 0, 54, 20, h, 602)
		applyLayout()
		started = true
		win.SetTimer.Call(h, 1, 1000, 0)
		win.SetTimer.Call(h, 2, 250, 0)
		refresh()
		go pollFeed()
		go pollPhenos()
		return 0
	case 0x0014: // WM_ERASEBKGND: paint background and region cards.
		var rect win.Rect
		getClientRect.Call(h, uintptr(unsafe.Pointer(&rect)))
		fillRect.Call(w, uintptr(unsafe.Pointer(&rect)), backgroundBrush)
		for i := 0; i < visibleRows; i++ {
			layout := currentLayout()
			if rowRegions[i]=="" { continue }
			joined:=i+1<visibleRows && rowRegions[i]==rowRegions[i+1]
			b:=layout.CardBounds(i,joined)
			rect = win.Rect{Left:b.X,Top:b.Y,Right:b.X+b.W,Bottom:b.Y+b.H}
			brush:=rowBrush
			if rowHistorical[i] { brush=historyBrush }
			fillRect.Call(w, uintptr(unsafe.Pointer(&rect)), brush)
		}
		return 1
	case 0x0138: // WM_CTLCOLORSTATIC
		if style, ok := labels[l]; ok {
			setTextColor.Call(w, style.foreground)
			setBkColor.Call(w, style.background)
			return style.brush
		}
	case WM_SPRITE_UPDATED:
		refresh()
		for _, r := range rows {
			invalidateRect.Call(r.sprite, 0, 0)
		}
		return 0
	case WM_REPORT_UPDATED:
		refresh()
		return 0
	case win.WM_TIMER:
		if w == 2 {
			updateOverlayZOrder()
		} else {
			refresh()
		}
		return 0
	case 0x0312: // WM_HOTKEY
		handleShortcut(int(w))
		return 0
	case win.WM_COMMAND:
		switch int(win.GetLoWord(w)) {
		case idMode: openSettings()
		case 602:
			if pageCount > 1 { pageIndex=(pageIndex+1)%pageCount; refresh() }
		}
		return 0
	case 0x002B: // WM_DRAWITEM: flat, dark cog instead of native white button.
		if w == idMode && l != 0 {
			drawGear(l)
			return 1
		}
		if w == 602 && l != 0 { drawSettingsButton(l); return 1 }
	case 0x0021: // WM_MOUSEACTIVATE: viewing/clicking the overlay must not steal game focus.
		if settings.SwarmMode == "overlay" {
			hit := win.GetLoWord(l)
			if hit == 2 || (hit >= 10 && hit <= 17) {
				// An intentional move/resize may activate for mouse capture.
				return 1 // MA_ACTIVATE
			}
			return 3 // MA_NOACTIVATE (cog can still open its own settings window)
		}
	case 0x00A1: // WM_NCLBUTTONDOWN: manually move/resize the frameless popup.
		if settings.SwarmMode == "overlay" && (w == 2 || (w >= 10 && w <= 17)) {
			startDrag(int32(w))
			return 0
		}
	case 0x0200: // WM_MOUSEMOVE (captured during drag)
		if drag.active {
			moveDrag()
			return 0
		}
	case 0x0202, 0x0215, 0x001F: // button up, capture changed, cancel mode
		if drag.active {
			finishDrag()
			return 0
		}
	case 0x0020: // WM_SETCURSOR
		if settings.SwarmMode == "overlay" && setDragCursor(int32(win.GetLoWord(l))) {
			return 1
		}
	case 0x0024: // WM_GETMINMAXINFO
		if settings.SwarmMode == "overlay" && l != 0 {
			info := (*[5]win.Point)(unsafe.Pointer(l))
			info[3] = win.Point{X: display.MinOverlayW, Y: display.MinOverlayH}
			info[4] = win.Point{X: display.MaxOverlayW, Y: display.MaxOverlayH}
			return 0
		}
	case 0x0005: // WM_SIZE
		if started && w != 1 {
			applyLayout()
			invalidateRect.Call(h, 0, 1)
		}
		return 0
	case 0x0084: // WM_NCHITTEST: resize at edges or drag the header.
		result := win.Default(h, msg, w, l)
		if settings.SwarmMode == "overlay" {
			r := win.GetRect(h)
			x, y := int32(int16(win.GetLoWord(l)))-r.Left, int32(int16(win.GetHiWord(l)))-r.Top
			if hit := display.ResizeHit(x, y, r.Right-r.Left, r.Bottom-r.Top); hit != 0 {
				return uintptr(hit)
			}
			if x >= 0 && x < currentLayout().ButtonX-4 && y >= 0 && y < currentLayout().Top {
				return 2
			}
		}
		return result
	case win.WM_EXITSIZEMOVE:
		if started {
			saveDisplaySettings()
		}
		return 0
	case win.WM_CLOSE:
		if settingsWindow != 0 {
			cancelSettings()
		}
		if started {
			saveDisplaySettings()
		}
		win.DestroyWindow.Call(h)
		return 0
	case win.WM_DESTROY:
		unregisterShortcuts()
		win.KillTimer.Call(h, 1)
		win.KillTimer.Call(h, 2)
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
	logger := security.NewLog(filepath.Join(filepath.Dir(config.Path()), "swarm.log"))
	defer logger.Close()
	log.SetOutput(logger)
	log.Print("Swarm Tracker v0.2.0 startup")
	settings = config.Load()
	log.Printf("displaying all five regions; display mode=%s", settings.SwarmMode)
	feed = readFeed()
	style, exStyle := displayStyles()
	layout := preferredLayout()
	rect := win.Rect{Right: layout.Width, Bottom: layout.Height}
	if settings.SwarmMode != "overlay" {
		if r, _, _ := adjustWindowRect.Call(uintptr(unsafe.Pointer(&rect)), uintptr(style), 0, uintptr(exStyle)); r == 0 {
			rect.Right = layout.Width + 20
			rect.Bottom = layout.Height + 45
		}
	}
	width, height := rect.Right-rect.Left, rect.Bottom-rect.Top
	var work win.Rect
	savedRect := win.Rect{Left: settings.OverlayX, Top: settings.OverlayY, Right: settings.OverlayX + width, Bottom: settings.OverlayY + height}
	if m, ok := win.MonitorBoundsForRect(savedRect); ok {
		work = m.Work
	} else if r, _, _ := systemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0); r == 0 {
		sw, _, _ := win.GetSystemMetrics.Call(0)
		sh, _, _ := win.GetSystemMetrics.Call(1)
		work.Right = int32(sw)
		work.Bottom = int32(sh)
	}
	x, y := settings.OverlayX, settings.OverlayY
	if x < work.Left || x+width > work.Right {
		x = work.Right - width - 10
	}
	if x < work.Left {
		x = work.Left
	}
	if y < work.Top || y+height > work.Bottom {
		y = work.Bottom - height - 10
	}
	if y < work.Top {
		y = work.Top
	}
	cb := syscall.NewCallback(wndProc)
	if !win.RegisterClass("PokeMMOCompanionSwarm", cb) || !win.RegisterClass("PokeMMOCompanionSpeciesSprite", syscall.NewCallback(spriteProc)) {
		win.Error("Could not register swarm window.")
		return
	}
	hwnd = win.Create("PokeMMOCompanionSwarm", "Swarm Tracker — v0.2.0", exStyle, style, x, y, width, height, 0, 0)
	if hwnd == 0 {
		win.Error("Could not create swarm overlay.")
		return
	}
	applyOpacity()
	if err := registerShortcuts(settings.Shortcuts()); err != nil {
		log.Printf("shortcut registration: %v", err)
	}
	if settings.SwarmMode == "overlay" {
		win.ShowWindow.Call(hwnd, swShowNoActivate)
		win.UpdateWindow.Call(hwnd)
	} else {
		win.Show(hwnd)
	}
	updateOverlayZOrder()
	swarmMessageLoop()
	for _, obj := range []uintptr{backgroundBrush, rowBrush, normalFont, boldFont, headerFont, compactFont} {
		if obj != 0 {
			deleteObject.Call(obj)
		}
	}
	log.Print("Swarm Tracker v0.2.0 window closed normally")
}
