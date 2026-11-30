package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"pokemmo-companion/internal/display"
	"pokemmo-companion/internal/hotkey"
	"pokemmo-companion/internal/security"
)

type Settings struct {
	LiveKinds uint8 `json:"live_event_kinds"`
	HistoryKinds uint8 `json:"history_event_kinds"`
	ShowHistory bool `json:"show_event_history"`
	SwarmOpacity   int             `json:"swarm_opacity"`
	SwarmToggleKey string          `json:"swarm_toggle_key"`
	SwarmLessKey   string          `json:"swarm_less_key"`
	SwarmMoreKey   string          `json:"swarm_more_key"`
	TrueBorderless bool            `json:"true_borderless"`
	GamePath       string          `json:"game_path"`
	Enabled        map[string]bool `json:"enabled_addons"`
	SwarmMode      string          `json:"swarm_display_mode"`
	OverlayX       int32           `json:"overlay_x"`
	OverlayWidth   int32           `json:"overlay_width"`
	OverlayHeight  int32           `json:"overlay_height"`
	OverlayY       int32           `json:"overlay_y"`
}

func Path() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "PokeMMOCompanion", "settings.json")
}
func Load() Settings {
	s := Settings{LiveKinds: 7, HistoryKinds: 0, ShowHistory: false, Enabled: map[string]bool{}, SwarmMode: "overlay", OverlayX: 1100, OverlayY: 70, SwarmOpacity: hotkey.DefaultOpacity, SwarmToggleKey: hotkey.DefaultToggle, SwarmLessKey: hotkey.DefaultLess, SwarmMoreKey: hotkey.DefaultMore}
	b, e := security.ReadBounded(Path(), 64<<10)
	if e == nil {
		_ = json.Unmarshal(b, &s)
	}
	s.LiveKinds &= 7
	s.HistoryKinds &= 7
	if !s.ShowHistory { s.HistoryKinds=0 }
	s.ShowHistory=s.HistoryKinds!=0
	if s.Enabled == nil {
		s.Enabled = map[string]bool{}
	}
	if s.SwarmMode != "window" && s.SwarmMode != "overlay" {
		s.SwarmMode = "overlay"
	}
	// Migrate only the old exact default; retain other saved sizes within safe minima.
	if s.OverlayWidth == 350 && s.OverlayHeight == 233 {
		s.OverlayWidth, s.OverlayHeight = display.DefaultOverlayW, display.DefaultOverlayH
	}
	s.OverlayWidth, s.OverlayHeight = display.OverlaySize(s.OverlayWidth, s.OverlayHeight)
	if s.SwarmOpacity < hotkey.MinOpacity || s.SwarmOpacity > hotkey.MaxOpacity {
		s.SwarmOpacity = hotkey.DefaultOpacity
	}
	s.SwarmOpacity = hotkey.SnapOpacity(s.SwarmOpacity)
	if _, err := hotkey.ParseSet(s.Shortcuts()); err != nil {
		s.SwarmToggleKey = hotkey.DefaultToggle
		s.SwarmLessKey = hotkey.DefaultLess
		s.SwarmMoreKey = hotkey.DefaultMore
	}
	return s
}
func (s *Settings) ToggleHistory() {
	if s.ShowHistory { s.HistoryKinds=0 } else { s.HistoryKinds=7 }
	s.ShowHistory=s.HistoryKinds!=0
}
func (s *Settings) ToggleHistoryKind(kind uint8) {
	s.HistoryKinds=(s.HistoryKinds^kind)&7
	s.ShowHistory=s.HistoryKinds!=0
}
func (s Settings) Shortcuts() [3]string {
	return [3]string{s.SwarmToggleKey, s.SwarmLessKey, s.SwarmMoreKey}
}
func (s *Settings) SetShortcuts(v [3]string) {
	s.SwarmToggleKey = v[0]
	s.SwarmLessKey = v[1]
	s.SwarmMoreKey = v[2]
}

func Save(s Settings) error {
	p := Path()
	if p == "" {
		return fmt.Errorf("user config directory unavailable")
	}
	if e := os.MkdirAll(filepath.Dir(p), 0700); e != nil {
		return e
	}
	b, e := json.MarshalIndent(s, "", "  ")
	if e != nil {
		return e
	}
	if e := security.PlainPath(filepath.Dir(p)); e != nil {
		return e
	}
	if _, e := os.Lstat(p); e == nil {
		if e = security.PlainPath(p); e != nil {
			return e
		}
	} else if !os.IsNotExist(e) {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), "settings-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), p)
}
