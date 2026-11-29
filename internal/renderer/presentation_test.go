package renderer

import "testing"

func TestPresentation(t *testing.T) {
	cases := []struct {
		mode              string
		verified, blocked bool
		want              Presentation
	}{
		{"ANGLE", true, false, Presentation{Status: "✓  ANGLE already set", Ready: true}},
		{"ANGLE", true, true, Presentation{Status: "✓  ANGLE already set", Ready: true}},
		{"OpenGL", true, false, Presentation{Status: "Configured graphics API: OpenGL", ShowSwitch: true, CanSwitch: true}},
		{"OpenGL", true, true, Presentation{Status: "OpenGL — close game first", ShowSwitch: true}},
		{"ANGLE", false, false, Presentation{Status: "Graphics API not verified — use in-game settings"}},
		{"", false, false, Presentation{Status: "Graphics API not verified — use in-game settings"}},
		{"unknown", true, false, Presentation{Status: "Graphics API not verified — use in-game settings"}},
	}
	for _, c := range cases {
		if got := Present(c.mode, c.verified, c.blocked); got != c.want {
			t.Errorf("Present(%q,%v,%v) = %+v; want %+v", c.mode, c.verified, c.blocked, got, c.want)
		}
	}
}
