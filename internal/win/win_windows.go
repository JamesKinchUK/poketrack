package win

import (
	"fmt"
	"path/filepath"
	"pokemmo-companion/internal/security"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	User32               = SystemDLL("user32.dll")
	Kernel32             = SystemDLL("kernel32.dll")
	Gdi32                = SystemDLL("gdi32.dll")
	Comdlg32             = SystemDLL("comdlg32.dll")
	DefWindowProcW       = User32.NewProc("DefWindowProcW")
	RegisterClassExW     = User32.NewProc("RegisterClassExW")
	CreateWindowExW      = User32.NewProc("CreateWindowExW")
	ShowWindow           = User32.NewProc("ShowWindow")
	UpdateWindow         = User32.NewProc("UpdateWindow")
	GetMessageW          = User32.NewProc("GetMessageW")
	TranslateMessage     = User32.NewProc("TranslateMessage")
	DispatchMessageW     = User32.NewProc("DispatchMessageW")
	PostQuitMessage      = User32.NewProc("PostQuitMessage")
	DestroyWindow        = User32.NewProc("DestroyWindow")
	SendMessageW         = User32.NewProc("SendMessageW")
	PostMessageW         = User32.NewProc("PostMessageW")
	SetWindowTextW       = User32.NewProc("SetWindowTextW")
	GetWindowTextW       = User32.NewProc("GetWindowTextW")
	GetWindowRect        = User32.NewProc("GetWindowRect")
	MoveWindow           = User32.NewProc("MoveWindow")
	SetWindowPos         = User32.NewProc("SetWindowPos")
	IsWindowVisible      = User32.NewProc("IsWindowVisible")
	EnumWindows          = User32.NewProc("EnumWindows")
	MessageBoxW          = User32.NewProc("MessageBoxW")
	GetModuleHandleW     = Kernel32.NewProc("GetModuleHandleW")
	LoadCursorW          = User32.NewProc("LoadCursorW")
	GetStockObject       = Gdi32.NewProc("GetStockObject")
	GetOpenFileNameW     = Comdlg32.NewProc("GetOpenFileNameW")
	CommDlgExtendedError = Comdlg32.NewProc("CommDlgExtendedError")
	SetTimer             = User32.NewProc("SetTimer")
	KillTimer            = User32.NewProc("KillTimer")
)

const (
	WS_OVERLAPPED       = 0x00000000
	WS_POPUP            = 0x80000000
	WS_CAPTION          = 0x00C00000
	WS_SYSMENU          = 0x00080000
	WS_MINIMIZEBOX      = 0x00020000
	WS_OVERLAPPEDWINDOW = 0x00CF0000
	WS_CHILD            = 0x40000000
	WS_VISIBLE          = 0x10000000
	WS_TABSTOP          = 0x00010000
	WS_BORDER           = 0x00800000
	ES_AUTOHSCROLL      = 0x0080
	WS_EX_TOPMOST       = 0x00000008
	BS_PUSHBUTTON       = 0x00000000
	BS_AUTOCHECKBOX     = 0x00000003
	CBS_DROPDOWNLIST    = 0x0003
	WS_VSCROLL          = 0x00200000
	SS_LEFT             = 0x00000000
	WM_DESTROY          = 0x0002
	WM_MOVE             = 0x0003
	WM_CLOSE            = 0x0010
	WM_COMMAND          = 0x0111
	WM_CREATE           = 0x0001
	WM_TIMER            = 0x0113
	WM_SETFONT          = 0x0030
	WM_APP              = 0x8000
	BM_GETCHECK         = 0x00F0
	BM_SETCHECK         = 0x00F1
	BST_CHECKED         = 1
	CB_ADDSTRING        = 0x0143
	CB_GETCURSEL        = 0x0147
	CB_SETCURSEL        = 0x014E
	CBN_SELCHANGE       = 1
	SW_SHOW             = 5
	SW_HIDE             = 0
	COLOR_WINDOW        = 5
	IDC_ARROW           = 32512
	DEFAULT_GUI_FONT    = 17
	MB_OK               = 0
	MB_ICONERROR        = 0x10
	SWP_NOSIZE          = 0x0001
	SWP_NOZORDER        = 0x0004
)

type WndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSmall  uintptr
}
type Point struct{ X, Y int32 }
type Msg struct {
	Hwnd     uintptr
	Message  uint32
	WParam   uintptr
	LParam   uintptr
	Time     uint32
	Pt       Point
	LPrivate uint32
}
type Rect struct{ Left, Top, Right, Bottom int32 }
type OpenFilename struct {
	StructSize      uint32
	Owner           uintptr
	Instance        uintptr
	Filter          *uint16
	CustomFilter    *uint16
	MaxCustomFilter uint32
	FilterIndex     uint32
	File            *uint16
	MaxFile         uint32
	FileTitle       *uint16
	MaxFileTitle    uint32
	InitialDir      *uint16
	Title           *uint16
	Flags           uint32
	FileOffset      uint16
	FileExtension   uint16
	DefExt          *uint16
	CustData        uintptr
	Hook            uintptr
	TemplateName    *uint16
	ReservedPtr     uintptr
	ReservedInt     uint32
	FlagsEx         uint32
}

func SystemDLL(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(security.SystemDirectory(), name))
}
func UTF16(s string) *uint16 { return syscall.StringToUTF16Ptr(strings.ReplaceAll(s, "\x00", "�")) }
func UTF16Buf(s string, n int) []uint16 {
	b := make([]uint16, n)
	copy(b, syscall.StringToUTF16(strings.ReplaceAll(s, "\x00", "�")))
	return b
}
func Str(p []uint16) string {
	var n int
	for n < len(p) && p[n] != 0 {
		n++
	}
	return syscall.UTF16ToString(p[:n])
}
func ModuleHandle() uintptr { r, _, _ := GetModuleHandleW.Call(0); return r }
func RegisterClass(name string, wndProc uintptr) bool {
	cursor, _, _ := LoadCursorW.Call(0, uintptr(IDC_ARROW))
	c := WndClassEx{Size: uint32(unsafe.Sizeof(WndClassEx{})), WndProc: wndProc, Instance: ModuleHandle(), Cursor: cursor, Background: uintptr(COLOR_WINDOW + 1), ClassName: UTF16(name)}
	r, _, _ := RegisterClassExW.Call(uintptr(unsafe.Pointer(&c)))
	return r != 0
}
func Create(class, title string, exStyle, style uint32, x, y, w, h int32, parent uintptr, id uintptr) uintptr {
	r, _, _ := CreateWindowExW.Call(uintptr(exStyle), uintptr(unsafe.Pointer(UTF16(class))), uintptr(unsafe.Pointer(UTF16(title))), uintptr(style), uintptr(x), uintptr(y), uintptr(w), uintptr(h), parent, id, ModuleHandle(), 0)
	return r
}
func Text(hwnd uintptr, s string) { SetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(UTF16(s)))) }
func Send(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := SendMessageW.Call(hwnd, uintptr(msg), w, l)
	return r
}
func Post(hwnd uintptr, msg uint32, w, l uintptr) { PostMessageW.Call(hwnd, uintptr(msg), w, l) }
func Font(hwnd uintptr) {
	f, _, _ := GetStockObject.Call(uintptr(DEFAULT_GUI_FONT))
	Send(hwnd, WM_SETFONT, f, 1)
}
func Control(class, title string, style uint32, x, y, w, h int32, parent uintptr, id int) uintptr {
	r := Create(class, title, 0, WS_CHILD|WS_VISIBLE|style, x, y, w, h, parent, uintptr(id))
	Font(r)
	return r
}
func Show(hwnd uintptr) { ShowWindow.Call(hwnd, SW_SHOW); UpdateWindow.Call(hwnd) }
func Loop() {
	var m Msg
	for {
		r, _, _ := GetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		TranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		DispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}
func Default(hwnd uintptr, msg uint32, w, l uintptr) uintptr {
	r, _, _ := DefWindowProcW.Call(hwnd, uintptr(msg), w, l)
	return r
}
func Info(title, s string) {
	MessageBoxW.Call(0, uintptr(unsafe.Pointer(UTF16(s))), uintptr(unsafe.Pointer(UTF16(title))), MB_OK)
}
func Error(s string) {
	MessageBoxW.Call(0, uintptr(unsafe.Pointer(UTF16(s))), uintptr(unsafe.Pointer(UTF16("PokeMMO Companion"))), MB_OK|MB_ICONERROR)
}

// OpenExe opens Windows' normal executable picker and distinguishes Cancel from an error.
// Call only on the thread that created the owner window (LockOSThread in main).
func OpenExe(hwnd uintptr) (string, error) {
	buf := make([]uint16, 4096)
	filter := syscall.StringToUTF16("Executable files (*.exe)\x00*.exe\x00All files (*.*)\x00*.*\x00")
	title := syscall.StringToUTF16("Select PokeMMO.exe")
	const ofnExplorer = 0x00080000
	const ofnFileMustExist = 0x00001000
	const ofnPathMustExist = 0x00000800
	const ofnNoChangeDir = 0x00000008
	ofn := OpenFilename{
		StructSize: uint32(unsafe.Sizeof(OpenFilename{})),
		Owner:      hwnd,
		Filter:     &filter[0],
		File:       &buf[0],
		MaxFile:    uint32(len(buf)),
		Title:      &title[0],
		Flags:      ofnExplorer | ofnFileMustExist | ofnPathMustExist | ofnNoChangeDir,
	}
	r, _, _ := GetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	// Explicitly retain all referenced Go buffers across the native modal dialog.
	runtime.KeepAlive(filter)
	runtime.KeepAlive(title)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(ofn)
	if r == 0 {
		code, _, _ := CommDlgExtendedError.Call()
		if code == 0 { // User cancelled; not a crash.
			return "", nil
		}
		return "", fmt.Errorf("common dialog error 0x%04X", code)
	}
	return Str(buf), nil
}
func GetRect(hwnd uintptr) Rect {
	var r Rect
	GetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}
func GetText(hwnd uintptr) string {
	var buf [4096]uint16
	GetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return Str(buf[:])
}
func SetPosition(hwnd uintptr, x, y int32) {
	SetWindowPos.Call(hwnd, 0, uintptr(x), uintptr(y), 0, 0, SWP_NOSIZE|SWP_NOZORDER)
}
func GetLoWord(n uintptr) uint16 { return uint16(n & 0xFFFF) }
func GetHiWord(n uintptr) uint16 { return uint16(n >> 16) }

var GetSystemMetrics = User32.NewProc("GetSystemMetrics")

const WM_EXITSIZEMOVE = 0x0232
