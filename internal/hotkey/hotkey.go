// Package hotkey describes Windows registered shortcuts without keyboard hooks.
package hotkey

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	DefaultToggle  = "Ctrl+Alt+F8"
	DefaultLess    = "Ctrl+Alt+F9"
	DefaultMore    = "Ctrl+Alt+F10"
	MinOpacity     = 20
	MaxOpacity     = 100
	DefaultOpacity = 90
	OpacityStep    = 10
)

type Binding struct{ Modifiers, Key uint32 }

func Parse(s string) (Binding, error) {
	var b Binding
	parts := strings.Split(strings.ToUpper(strings.TrimSpace(s)), "+")
	if len(parts) < 2 {
		return b, fmt.Errorf("use at least one modifier, e.g. Ctrl+Alt+F8")
	}
	for _, part := range parts[:len(parts)-1] {
		var m uint32
		switch strings.TrimSpace(part) {
		case "ALT":
			m = 1
		case "CTRL", "CONTROL":
			m = 2
		case "SHIFT":
			m = 4
		default:
			return b, fmt.Errorf("unknown modifier %q", part)
		}
		if b.Modifiers&m != 0 {
			return b, fmt.Errorf("duplicate modifier")
		}
		b.Modifiers |= m
	}
	k := strings.TrimSpace(parts[len(parts)-1])
	if len(k) == 1 && (k[0] >= 'A' && k[0] <= 'Z' || k[0] >= '0' && k[0] <= '9') {
		b.Key = uint32(k[0])
		return b, nil
	}
	if strings.HasPrefix(k, "F") {
		n, e := strconv.Atoi(k[1:])
		if e == nil && n >= 1 && n <= 24 && n != 12 {
			b.Key = uint32(0x70 + n - 1)
			return b, nil
		}
	}
	keys := map[string]uint32{"UP": 0x26, "DOWN": 0x28, "LEFT": 0x25, "RIGHT": 0x27, "HOME": 0x24, "END": 0x23, "PAGEUP": 0x21, "PAGEDOWN": 0x22, "INSERT": 0x2d, "DELETE": 0x2e, "SPACE": 0x20}
	if v, ok := keys[k]; ok {
		b.Key = v
		return b, nil
	}
	return b, fmt.Errorf("unsupported key %q (F12 is reserved by Windows)", k)
}
func ParseSet(values [3]string) ([3]Binding, error) {
	var out [3]Binding
	names := [3]string{"Show/hide", "Decrease opacity", "Increase opacity"}
	seen := map[Binding]bool{}
	for i, s := range values {
		b, e := Parse(s)
		if e != nil {
			return out, fmt.Errorf("%s: %w", names[i], e)
		}
		if seen[b] {
			return out, fmt.Errorf("shortcuts must be different (%s)", names[i])
		}
		seen[b] = true
		out[i] = b
	}
	return out, nil
}
func ClampOpacity(n int) int {
	if n < MinOpacity {
		return MinOpacity
	}
	if n > MaxOpacity {
		return MaxOpacity
	}
	return n
}
func Alpha(n int) uintptr { return uintptr((ClampOpacity(n)*255 + 50) / 100) }

// SnapOpacity maps the old 5% settings and slider positions to the new 10% grid.
func SnapOpacity(n int) int {
	return ClampOpacity((ClampOpacity(n) + OpacityStep/2) / OpacityStep * OpacityStep)
}
func StepOpacity(n, direction int) int { return ClampOpacity(SnapOpacity(n) + direction*OpacityStep) }

// SliderOpacity maps the pointer to the closest discrete setting.
func SliderOpacity(x, width int) int {
	if width <= 0 {
		return MinOpacity
	}
	x = max(0, min(x, width))
	steps := (MaxOpacity - MinOpacity) / OpacityStep
	return MinOpacity + ((x*steps+width/2)/width)*OpacityStep
}
