//go:build windows

package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"pokemmo-companion/internal/sprites"
	"pokemmo-companion/internal/win"
	"sync"
	"strings"
	"time"
	"unsafe"
)

const WM_SPRITE_UPDATED = win.WM_APP + 32

//go:embed gear.png
var gearBytes []byte
var gearImage, _ = png.Decode(bytes.NewReader(gearBytes))
var spriteMu sync.Mutex
var spriteImages = map[string]image.Image{}
var spriteRetry = map[string]time.Time{}
var spritePending = map[string]bool{}
var spriteNames = map[uintptr]string{}
var stretchDIB = win.Gdi32.NewProc("StretchDIBits")

// Blit a transparent sprite against the themed background. Premultiplied Go
// RGBA is blended before copying a top-down 32-bit DIB to GDI.
func drawImage(dc uintptr, img image.Image, r win.Rect, bg uintptr, crop bool, strength ...uint32) {
	if img == nil {
		return
	}
	src := img.Bounds()
	if crop {
		src = sprites.Crop(img)
	}
	w, h := int(r.Right-r.Left), int(r.Bottom-r.Top)
	if w < 1 || h < 1 || w > 512 || h > 512 || src.Empty() {
		return
	}
	dw, dh := w, h
	if src.Dx()*h > src.Dy()*w {
		dh = max(1, w*src.Dy()/src.Dx())
	} else {
		dw = max(1, h*src.Dx()/src.Dy())
	}
	x0, y0 := (w-dw)/2, (h-dh)/2
	pixels := make([]byte, w*h*4)
	br, bgG, bb := uint32(bg&255), uint32(bg>>8&255), uint32(bg>>16&255)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := (y*w + x) * 4
			R, G, B := br, bgG, bb
			if x >= x0 && x < x0+dw && y >= y0 && y < y0+dh {
				sr, sg, sb, a := img.At(src.Min.X+(x-x0)*src.Dx()/dw, src.Min.Y+(y-y0)*src.Dy()/dh).RGBA()
				R = sr/257 + br*(65535-a)/65535
				G = sg/257 + bgG*(65535-a)/65535
				B = sb/257 + bb*(65535-a)/65535
				if len(strength)>0 { n:=strength[0]; R=(R*n+br*(100-n))/100;G=(G*n+bgG*(100-n))/100;B=(B*n+bb*(100-n))/100 }
			}
			pixels[i], pixels[i+1], pixels[i+2] = byte(B), byte(G), byte(R)
		}
	}
	type bitmapHeader struct {
		Size                   uint32
		Width, Height          int32
		Planes, BitCount       uint16
		Compression, SizeImage uint32
		XPels, YPels           int32
		ClrUsed, ClrImportant  uint32
	}
	bmi := bitmapHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	stretchDIB.Call(dc, uintptr(r.Left), uintptr(r.Top), uintptr(w), uintptr(h), 0, 0, uintptr(w), uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&bmi)), 0, 0x00CC0020)
}
func spriteReady(h uintptr) bool {
	spriteMu.Lock()
	defer spriteMu.Unlock()
	for _, key := range strings.Split(spriteNames[h],"|") { if spriteImages[key]!=nil { return true } }
	return false
}

func setRowSprite(h uintptr, name string) {
	names:=strings.Split(name,"|")
	if len(names)>2 { return }
	keys:=[]string{}
	for _, n:=range names { if k:=sprites.Key(n);k!="" { keys=append(keys,k) } }
	joined:=strings.Join(keys,"|")
	if spriteNames[h]!=joined { spriteNames[h]=joined;invalidateRect.Call(h,0,0) }
	for _,n:=range names { requestSprite(n) }
}
func requestSprite(name string) {
	key:=sprites.Key(name)
	if key=="" || sprites.TrustedSprites=="" { return }
	spriteMu.Lock()
	if spriteImages[key] != nil || spritePending[key] || time.Now().Before(spriteRetry[key]) {
		spriteMu.Unlock()
		return
	}
	spritePending[key] = true
	spriteMu.Unlock()
	go func() {
		me, _ := os.Executable()
		img, e := sprites.Load(filepath.Join(filepath.Dir(me), "sprites"), name)
		if e != nil && sprites.RemoteSprites == "true" {
			img, e = sprites.Fetch(name)
		}
		spriteMu.Lock()
		delete(spritePending, key)
		if e == nil {
			spriteImages[key] = img
		} else {
			spriteRetry[key] = time.Now().Add(5 * time.Minute)
		}
		spriteMu.Unlock()
		if e != nil {
			log.Printf("sprite %q unavailable: %v", key, e)
		}
		win.Post(hwnd, WM_SPRITE_UPDATED, 0, 0)
	}()
}
func spriteProc(h uintptr, msg uint32, w, l uintptr) uintptr {
	switch msg {
	case 0x0014:
		return 1
	case 0x000F:
		var p paintStruct
		dc, _, _ := win.User32.NewProc("BeginPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		var r win.Rect
		getClientRect.Call(h, uintptr(unsafe.Pointer(&r)))
		brush,col,opacity:=rowBrush,cardBg,uint32(100)
		for i,row:=range rows { if row.sprite==h && rowHistorical[i] { brush,col,opacity=historyBrush,historyBg,historyStrength;break } }
		fillRect.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
		spriteMu.Lock()
		imgs:=[]image.Image{}
		for _,k:=range strings.Split(spriteNames[h],"|") { if im:=spriteImages[k];im!=nil { imgs=append(imgs,im) } }
		spriteMu.Unlock()
		for i,img:=range imgs {
			part:=r
			part.Left=r.Left+int32(i)*(r.Right-r.Left)/int32(len(imgs))
			part.Right=r.Left+int32(i+1)*(r.Right-r.Left)/int32(len(imgs))
			drawImage(dc,img,part,col,true,opacity)
		}
		win.User32.NewProc("EndPaint").Call(h, uintptr(unsafe.Pointer(&p)))
		return 0
	}
	return win.Default(h, msg, w, l)
}
