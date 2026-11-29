package session

import (
	"testing"
	"time"
)

func TestBootstrapHandoff(t *testing.T) {
	now := time.Unix(1000, 0)
	m := New(1, "PokeMMO.exe")
	root := Process{PID: 1, Name: "PokeMMO.exe"}
	child := Process{PID: 2, Parent: 1, Name: "javaw.exe"}
	m.Observe([]Process{root}, now)
	m.Observe([]Process{child}, now.Add(2*time.Second))
	if a, c := m.Observe([]Process{child}, now.Add(125*time.Second)); c || len(a) != 1 {
		t.Fatal(a, c)
	}
	if _, c := m.Observe(nil, now.Add(130*time.Second)); c {
		t.Fatal("early close")
	}
	if _, c := m.Observe(nil, now.Add(131*time.Second)); !c {
		t.Fatal("not closed")
	}
}
func TestUnidentifiedHandoffFailsOpen(t *testing.T) {
	now := time.Unix(1000, 0)
	m := New(1, "PokeMMO.exe")
	m.Observe([]Process{{PID: 1, Name: "PokeMMO.exe"}}, now)
	if _, c := m.Observe(nil, now.Add(5*time.Minute)); c {
		t.Fatal("unconfirmed game must stay open")
	}
}
func TestInstalledGameAndUnrelatedJava(t *testing.T) {
	now := time.Unix(1000, 0)
	m := New(1, "PokeMMO.exe")
	a, _ := m.Observe([]Process{{PID: 3, Name: "javaw.exe", Installed: true}, {PID: 4, Name: "javaw.exe"}}, now)
	if len(a) != 1 || a[0].PID != 3 {
		t.Fatal(a)
	}
}
func TestCompanionNotMistakenForGame(t *testing.T) {
	m := New(1, "PokeMMO.exe")
	a, _ := m.Observe([]Process{{PID: 10, Name: "PokeMMO Companion.exe", Installed: true}}, time.Now())
	if len(a) != 0 {
		t.Fatal(a)
	}
}

func TestConfirmedRootShutdownAndTransientGap(t *testing.T) {
	now := time.Unix(1000, 0)
	m := New(1, "PokeMMO.exe")
	root := Process{PID: 1, Name: "PokeMMO.exe"}
	m.Observe([]Process{root}, now)
	m.Observe([]Process{root}, now.Add(60*time.Second))
	if _, c := m.Observe(nil, now.Add(61*time.Second)); c {
		t.Fatal("closed immediately")
	}
	if _, c := m.Observe(nil, now.Add(61500*time.Millisecond)); c {
		t.Fatal("closed before grace")
	}
	if _, c := m.Observe([]Process{root}, now.Add(66*time.Second)); c {
		t.Fatal("closed despite recovery")
	}
	if _, c := m.Observe(nil, now.Add(67*time.Second)); c {
		t.Fatal("grace did not reset")
	}
	if _, c := m.Observe(nil, now.Add(68*time.Second)); !c {
		t.Fatal("did not close after one second")
	}
}
