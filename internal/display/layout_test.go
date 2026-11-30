package display

import "testing"

func TestLayouts(t *testing.T) {
	for _, mode := range []string{"overlay", "window"} {
		l := ForMode(mode)
		inside := func(b Box) {
			t.Helper()
			if b.X < 0 || b.Y < 0 || b.X+b.W > l.Width || b.Y+b.H > l.Height {
				t.Fatalf("%s out of bounds %+v", mode, b)
			}
		}
		inside(l.Header)
		inside(l.Button)
		inside(l.Footer)
		for i := 0; i < 5; i++ {
			r := l.Row(i)
			for _, b := range []Box{r.Region, r.Pokemon, r.Location, r.Detail} {
				inside(b)
				if b.Y < l.Top+int32(i)*l.Step || b.Y+b.H > l.Top+int32(i)*l.Step+l.RowHeight {
					t.Fatalf("row outside card %v", b)
				}
			}
			if r.Detail.Y == r.Pokemon.Y && r.Pokemon.X+r.Pokemon.W > r.Detail.X {
				t.Fatal("overlap")
			}
		}
		if l.Top+4*l.Step+l.RowHeight > l.Footer.Y {
			t.Fatal("footer overlap")
		}
	}
	a, b := ForMode("overlay"), ForMode("window")
	if a.Width*a.Height*2 >= b.Width*b.Height {
		t.Fatal("overlay should occupy less than half area")
	}
}
func TestClamp(t *testing.T) {
	x, y := Clamp(1700, 1000, 520, 517, 0, 0, 1920, 1032)
	if x != 1400 || y != 515 {
		t.Fatal(x, y)
	}
	x, y = Clamp(-500, 20, 350, 233, -1920, 0, 0, 1080)
	if x != -500 || y != 20 {
		t.Fatal(x, y)
	}
}

func TestResizableOverlay(t *testing.T) {
	for _, sz := range [][2]int32{{0, 0}, {300, 228}, {425, 290}, {700, 400}, {2000, 2000}} {
		l := ForSize("overlay", sz[0], sz[1])
		if l.Width < MinOverlayW || l.Height < MinOverlayH {
			t.Fatal(l)
		}
		for i := 0; i < 5; i++ {
			r := l.Row(i)
			for _, b := range []Box{r.Region, r.Pokemon, r.Location, r.Detail} {
				if b.X < 0 || b.W <= 0 || b.X+b.W > l.Width || b.Y < l.Top+int32(i)*l.Step || b.Y+b.H > l.Top+int32(i)*l.Step+l.RowHeight {
					t.Fatal(l, b)
				}
			}
			if r.Pokemon.X+r.Pokemon.W > r.Detail.X {
				t.Fatal("overlap", r)
			}
		}
		if l.Top+4*l.Step+l.RowHeight > l.Footer.Y {
			t.Fatal("footer overlaps", l)
		}
	}
	if ResizeHit(1, 1, 350, 233) != 13 || ResizeHit(349, 232, 350, 233) != 17 || ResizeHit(100, 100, 350, 233) != 0 || ResizeHit(349, 100, 350, 233) != 11 {
		t.Fatal("edge detection")
	}
}

func TestDragBounds(t *testing.T) {
	b := Box{100, 200, 350, 278}
	for _, tc := range []struct {
		hit, dx, dy int32
		want        Box
	}{
		{2, -50, 10, Box{50, 210, 350, 278}},
		{17, 100, 70, Box{100, 200, 450, 348}},
		{13, 400, 400, Box{120, 225, 330, 253}},
		{10, -100, 0, Box{0, 200, 450, 278}},
		{11, -350, 0, Box{100, 200, 330, 278}},
		{15, 0, 2000, Box{100, 200, 350, 1000}},
	} {
		if got := DragBounds(b, tc.hit, tc.dx, tc.dy); got != tc.want {
			t.Fatalf("hit %d: got %+v want %+v", tc.hit, got, tc.want)
		}
	}
}

func TestOverlayStackingPolicy(t *testing.T) {
	for _, tt := range []struct {
		mode         string
		hidden, want bool
	}{{"overlay", false, true}, {"overlay", true, false}, {"window", false, false}, {"window", true, false}} {
		if got := ShouldTopmost(tt.mode, tt.hidden); got != tt.want {
			t.Errorf("ShouldTopmost(%q,%v)=%v, want %v", tt.mode, tt.hidden, got, tt.want)
		}
	}
}

func TestCompatibleBorderless(t *testing.T) {
	for _, tc := range []struct{ in, want Box }{
		{Box{0, 0, 1920, 1080}, Box{0, 1, 1920, 1079}},
		{Box{-2560, -1440, 2560, 1440}, Box{-2560, -1439, 2560, 1439}},
		{Box{0, 0, 1, 1}, Box{0, 0, 1, 1}},
	} {
		if got := CompatibleBorderless(tc.in); got != tc.want {
			t.Errorf("bounds: got %+v, want %+v", got, tc.want)
		}
	}
}
func TestPanelPosition(t *testing.T) {
	for _, v := range []struct {
		a, work Box
		x, y    int32
	}{
		{Box{1472, 160, 364, 241}, Box{0, 0, 1920, 1080}, 1006, 160},
		{Box{40, 60, 350, 233}, Box{0, 0, 1920, 1080}, 402, 60},
		{Box{-400, 30, 350, 233}, Box{-1920, 0, 1920, 1080}, -866, 30},
	} {
		x, y := PanelPosition(v.a, 454, 398, v.work)
		if x != v.x || y != v.y {
			t.Fatalf("%+v got %d,%d", v, x, y)
		}
	}
}
func TestSpriteRow(t *testing.T) {
	for _, l := range []Layout{ForSize("overlay", 300, 228), ForMode("overlay"), ForMode("window")} {
		for i := 0; i < 5; i++ {
			r, s := l.SpriteRow(i)
			if s.X+s.W > r.Pokemon.X || r.Pokemon.W < 1 || r.Location.W < 1 || s.Y < l.Top+int32(i)*l.Step || s.Y+s.H > l.Top+int32(i)*l.Step+l.RowHeight {
				t.Fatal(l, r, s)
			}
		}
	}
}

func TestOverlayDefaultSpacing(t *testing.T) {
	l := ForMode("overlay")
	if l.Width != 400 || l.Height != 278 { t.Fatal(l) }
	r, sp := l.SpriteRow(0)
	if r.Pokemon.W < 180 || r.Pokemon.X+r.Pokemon.W > r.Detail.X || sp.X+sp.W >= r.Pokemon.X { t.Fatal(r, sp) }
	if l.RowHeight-r.Pokemon.H-r.Location.H < 6 { t.Fatal("insufficient vertical padding") }
}

func TestGroupedCardBounds(t *testing.T) {
	for _,mode:=range []string{"overlay","window"} {
		l:=ForMode(mode)
		a,b:=l.CardBounds(0,true),l.CardBounds(1,false)
		if a.Y+a.H!=b.Y || b.Y+b.H>=l.CardBounds(2,false).Y { t.Fatal(a,b) }
	}
}
