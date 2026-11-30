package display

type Box struct{ X, Y, W, H int32 }
type Layout struct {
	Width, Height, Top, Step, RowHeight, ButtonX int32
	Header, Subtitle, Button, Footer             Box
	Compact                                      bool
}
type RowBoxes struct{ Region, Pokemon, Location, Detail Box }

const DefaultOverlayW int32 = 400
const DefaultOverlayH int32 = 278
const MinOverlayW int32 = 330
const MinOverlayH int32 = 253
const MaxOverlayW int32 = 1600
const MaxOverlayH int32 = 1000

func OverlaySize(w, h int32) (int32, int32) {
	if w == 0 {
		w = DefaultOverlayW
	}
	if h == 0 {
		h = DefaultOverlayH
	}
	return max(MinOverlayW, min(MaxOverlayW, w)), max(MinOverlayH, min(MaxOverlayH, h))
}

func ForSize(mode string, w, h int32) Layout {
	if mode != "overlay" {
		return ForMode(mode)
	}
	w, h = OverlaySize(w, h)
	step := (h - 58) / 5
	return Layout{Width: w, Height: h, Top: 32, Step: step, RowHeight: step - 3, ButtonX: w - 34, Header: Box{10, 5, w - 50, 24}, Button: Box{w - 34, 6, 22, 20}, Footer: Box{10, h - 24, w - 20, 20}, Compact: true}
}

// Resize hit test values match Win32 HTLEFT through HTBOTTOMRIGHT.
func ResizeHit(x, y, w, h int32) int32 {
	const e int32 = 6
	left, right, top, bottom := x >= 0 && x < e, x >= w-e && x < w, y >= 0 && y < e, y >= h-e && y < h
	if top && left {
		return 13
	}
	if top && right {
		return 14
	}
	if bottom && left {
		return 16
	}
	if bottom && right {
		return 17
	}
	if left {
		return 10
	}
	if right {
		return 11
	}
	if top {
		return 12
	}
	if bottom {
		return 15
	}
	return 0
}

func ForMode(mode string) Layout {
	if mode == "overlay" {
		return ForSize(mode, DefaultOverlayW, DefaultOverlayH)
	}
	return Layout{Width: 520, Height: 517, Top: 62, Step: 82, RowHeight: 78, ButtonX: 477, Header: Box{14, 7, 320, 29}, Subtitle: Box{15, 34, 490, 24}, Button: Box{477, 9, 22, 20}, Footer: Box{15, 482, 490, 24}}
}
func (l Layout) Row(i int) RowBoxes {
	y := l.Top + int32(i)*l.Step
	if l.Compact {
		line := int32(17)
		if l.RowHeight < 38 {
			line = 16
		}
		offset := (l.RowHeight - 2*line) / 2
		return RowBoxes{Box{10, y + offset, 65, line}, Box{83, y + offset, l.Width - 164, line}, Box{83, y + offset + line, l.Width - 95, line}, Box{l.Width - 71, y + offset, 65, line}}
	}
	return RowBoxes{Box{18, y + 8, 92, 24}, Box{120, y + 4, 386, 24}, Box{120, y + 28, 386, 21}, Box{120, y + 49, 386, 27}}
}
func Clamp(x, y, w, h, left, top, right, bottom int32) (int32, int32) {
	if x+w > right {
		x = right - w
	}
	if x < left {
		x = left
	}
	if y+h > bottom {
		y = bottom - h
	}
	if y < top {
		y = top
	}
	return x, y
}

// DragBounds uses the initial rectangle and screen-coordinate mouse delta.
// Resizing from left/top keeps the opposite edge anchored when clamped.
func DragBounds(b Box, hit, dx, dy int32) Box {
	if hit == 2 {
		b.X += dx
		b.Y += dy
		return b
	}
	left := hit == 10 || hit == 13 || hit == 16
	right := hit == 11 || hit == 14 || hit == 17
	top := hit == 12 || hit == 13 || hit == 14
	bottom := hit == 15 || hit == 16 || hit == 17
	w, h := b.W, b.H
	if left {
		w -= dx
	} else if right {
		w += dx
	}
	if top {
		h -= dy
	} else if bottom {
		h += dy
	}
	w, h = OverlaySize(max(1, w), max(1, h))
	if left {
		b.X += b.W - w
	}
	if top {
		b.Y += b.H - h
	}
	b.W, b.H = w, h
	return b
}

// Overlay mode is always above ordinary desktop windows while shown.
// Foreground application detection is deliberately not a prerequisite.
func ShouldTopmost(mode string, hidden bool) bool { return mode == "overlay" && !hidden }

// CompatibleBorderless avoids exact monitor coverage without using the
// taskbar-reduced work area. It is a graphics-driver workaround, not a
// guarantee of composition. Preserve the bottom edge and monitor origin in X.
func CompatibleBorderless(m Box) Box {
	if m.H > 1 {
		m.Y++
		m.H--
	}
	return m
}

// Place the settings next to the tracker, preferring right, then left,
// then below or above. If the monitor is too small, maximize separation.
func PanelPosition(a Box, w, h int32, work Box) (int32, int32) {
	const gap int32 = 12
	right, bottom := work.X+work.W, work.Y+work.H
	candidates := [][2]int32{{a.X + a.W + gap, a.Y}, {a.X - w - gap, a.Y}, {a.X, a.Y + a.H + gap}, {a.X, a.Y - h - gap}}
	best := int64(1 << 62)
	var bx, by int32
	for _, c := range candidates {
		x, y := Clamp(c[0], c[1], w, h, work.X, work.Y, right, bottom)
		iw := max(0, min(x+w, a.X+a.W)-max(x, a.X))
		ih := max(0, min(y+h, a.Y+a.H)-max(y, a.Y))
		overlap := int64(iw) * int64(ih)
		if overlap < best {
			best, bx, by = overlap, x, y
		}
		if overlap == 0 {
			return x, y
		}
	}
	return bx, by
}

// Sprite placement is only reserved for rows with an active report.
func (l Layout) SpriteRow(i int) (RowBoxes, Box) { return l.SpriteRowCount(i,1) }
func (l Layout) SpriteRowCount(i,count int) (RowBoxes,Box) {
	b := l.Row(i)
	size := int32(48)
	if l.Compact {
		size = min(32, l.RowHeight-4)
	}
	y := l.Top + int32(i)*l.Step + (l.RowHeight-size)/2
	w:=size*int32(min(2,max(1,count)))
	sp := Box{b.Pokemon.X, y, w, size}
	shift := w + 7
	b.Pokemon.X += shift
	b.Pokemon.W -= shift
	b.Location.X += shift
	b.Location.W -= shift
	if !l.Compact {
		b.Detail.X += shift
		b.Detail.W -= shift
	}
	return b, sp
}

 // WithRows adapts the five-row layout to a larger or paginated viewport.
func WithRows(l Layout, count int) Layout {
	if count<1 { count=1 }
	l.Step=(l.Footer.Y-l.Top)/int32(count)
	l.RowHeight=l.Step-3
	return l
}

func (l Layout) CardBounds(i int, joined bool) Box {
	h:=l.RowHeight
	if joined { h=l.Step }
	return Box{6,l.Top+int32(i)*l.Step,l.Width-12,h}
}
