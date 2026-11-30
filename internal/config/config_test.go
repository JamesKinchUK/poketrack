package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	original := Settings{
		TrueBorderless: true,
		GamePath:       `C:\Program Files\PokeMMO\PokeMMO.exe`,
		Enabled:        map[string]bool{"swarm": true},
		SwarmMode:      "window",
		OverlayX:       753,
		OverlayY:       107,
	}
	if err := Save(original); err != nil {
		t.Fatal(err)
	}
	loaded := Load()
	if !loaded.TrueBorderless || loaded.GamePath != original.GamePath || loaded.SwarmMode != original.SwarmMode || loaded.OverlayX != original.OverlayX || loaded.OverlayY != original.OverlayY || !loaded.Enabled["swarm"] {
		t.Fatalf("settings round trip failed: %+v", loaded)
	}
	if _, err := os.Stat(Path()); err != nil {
		t.Fatalf("settings file not created: %v", err)
	}
}

func TestOldSettingsDefaultAndZeroPosition(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(filepath.Dir(Path()), 0700); err != nil {
		t.Fatal(err)
	}
	old := `{"game_path":"C:\\PokeMMO\\PokeMMO.exe","enabled_addons":{"swarm":true,"future":false},"region":"Unova","overlay_x":0,"overlay_y":0,"chat_log_folder":"old"}`
	if err := os.WriteFile(Path(), []byte(old), 0600); err != nil {
		t.Fatal(err)
	}
	s := Load()
	if s.TrueBorderless || s.SwarmMode != "overlay" || s.OverlayX != 0 || s.OverlayY != 0 || !s.Enabled["swarm"] || s.GamePath == "" {
		t.Fatalf("old settings: %+v", s)
	}
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(Path())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "chat_log_folder") {
		t.Fatal("legacy field persisted")
	}
	s = Load()
	if s.OverlayX != 0 || s.OverlayY != 0 {
		t.Fatalf("zero position lost: %+v", s)
	}
	s.SwarmMode = "window"
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	if Load().SwarmMode != "window" {
		t.Fatal("mode not saved")
	}
}

func TestSwarmPreferences(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := Load()
	if s.SwarmOpacity != 90 || s.SwarmToggleKey != "Ctrl+Alt+F8" {
		t.Fatalf("defaults: %+v", s)
	}
	s.SwarmOpacity = 55
	s.SetShortcuts([3]string{"Ctrl+F2", "Alt+F3", "Shift+F4"})
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	r := Load()
	if r.SwarmOpacity != 60 || r.Shortcuts() != s.Shortcuts() {
		t.Fatal(r)
	}
}

func TestOverlayGeometry(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := Load()
	if s.OverlayWidth != 400 || s.OverlayHeight != 278 {
		t.Fatal(s)
	}
	s.OverlayX = -500
	s.OverlayY = 80
	s.OverlayWidth = 425
	s.OverlayHeight = 290
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	r := Load()
	if r.OverlayX != s.OverlayX || r.OverlayY != s.OverlayY || r.OverlayWidth != 425 || r.OverlayHeight != 290 {
		t.Fatal(r)
	}
}

func TestMigrateOldDefaultGeometry(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := Load()
	s.OverlayWidth, s.OverlayHeight = 350, 233
	if err := Save(s); err != nil { t.Fatal(err) }
	s = Load()
	if s.OverlayWidth != 400 || s.OverlayHeight != 278 { t.Fatal(s) }
}

func TestEventPreferences(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME",t.TempDir())
	s:=Load()
	if s.LiveKinds!=7 || s.HistoryKinds!=0 || s.ShowHistory { t.Fatal(s) }
	s.LiveKinds=0;s.HistoryKinds=2;s.ShowHistory=false
	if e:=Save(s);e!=nil { t.Fatal(e) }
	s=Load()
	if s.LiveKinds!=0 || s.HistoryKinds!=0 || s.ShowHistory { t.Fatal(s) }
}

func TestHistoryControlSync(t *testing.T) {
	s:=Settings{HistoryKinds:7,ShowHistory:true,LiveKinds:3}
	s.ToggleHistory()
	if s.ShowHistory || s.HistoryKinds!=0 { t.Fatal(s) }
	s.ToggleHistoryKind(2)
	if !s.ShowHistory || s.HistoryKinds!=2 { t.Fatal(s) }
	s.ToggleHistoryKind(2)
	if s.ShowHistory || s.HistoryKinds!=0 { t.Fatal(s) }
	s.ToggleHistory()
	if !s.ShowHistory || s.HistoryKinds!=7 || s.LiveKinds!=3 { t.Fatal(s) }
	t.Setenv("XDG_CONFIG_HOME",t.TempDir())
	s.HistoryKinds=2
	if e:=Save(s);e!=nil { t.Fatal(e) }
	got:=Load()
	if !got.ShowHistory || got.HistoryKinds!=2 { t.Fatal(got) }
}
