package hotkey

import "testing"

func TestBindings(t *testing.T) {
	b, e := Parse(" alt + CONTROL + f8 ")
	if e != nil || b != (Binding{3, 0x77}) {
		t.Fatal(b, e)
	}
	for _, s := range []string{"F8", "Ctrl+Ctrl+A", "Ctrl+F12", "Ctrl+F25", "Foo+A", "Ctrl+", "Ctrl+AA"} {
		if _, e := Parse(s); e == nil {
			t.Fatal(s)
		}
	}
	if _, e := ParseSet([3]string{"Alt+Ctrl+A", "Control+Alt+a", "Ctrl+F3"}); e == nil {
		t.Fatal("duplicate accepted")
	}
	if _, e := ParseSet([3]string{DefaultToggle, DefaultLess, DefaultMore}); e != nil {
		t.Fatal(e)
	}
}
func TestOpacity(t *testing.T) {
	if ClampOpacity(0) != 20 || ClampOpacity(150) != 100 || Alpha(90) != 230 || Alpha(100) != 255 || Alpha(20) != 51 {
		t.Fatal("opacity range")
	}
}

func TestTenPercentOpacity(t *testing.T) {
	for _, tc := range []struct{ n, want int }{{20, 20}, {25, 30}, {55, 60}, {89, 90}, {100, 100}} {
		if got := SnapOpacity(tc.n); got != tc.want {
			t.Errorf("snap %d: %d", tc.n, got)
		}
	}
	if StepOpacity(20, -1) != 20 || StepOpacity(100, 1) != 100 || StepOpacity(80, 1) != 90 || StepOpacity(80, -1) != 70 {
		t.Fatal("steps")
	}
	for i := 0; i <= 8; i++ {
		if got := SliderOpacity(i*30, 240); got != 20+i*10 {
			t.Errorf("slider %d: %d", i, got)
		}
	}
	if SliderOpacity(-10, 240) != 20 || SliderOpacity(250, 240) != 100 || SliderOpacity(0, 0) != 20 {
		t.Fatal("slider bounds")
	}
}
