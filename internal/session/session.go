package session

import (
	"strings"
	"time"
)

// Snapshot is Windows process metadata only, not game memory or window titles.
type Process struct {
	PID, Parent uint32
	Name        string
	Installed   bool
}
type Monitor struct {
	Root         uint32
	RootName     string
	Known        map[uint32]Process
	FirstSeen    map[uint32]time.Time
	Confirmed    bool
	MissingSince time.Time
}

func New(root uint32, name string) *Monitor {
	return &Monitor{Root: root, RootName: name, Known: map[uint32]Process{}, FirstSeen: map[uint32]time.Time{}}
}
func candidate(p Process, rootName string) bool {
	n := strings.ToLower(p.Name)
	return strings.EqualFold(n, rootName) || n == "java.exe" || n == "javaw.exe" || (strings.HasPrefix(n, "pokemmo") && !strings.Contains(n, "companion"))
}

// Observe returns true only after a positively identified, established game process
// has disappeared for one second. An unrecognized handoff fails open.
func (m *Monitor) Observe(ps []Process, now time.Time) (alive []Process, closeSession bool) {
	if _, ok := m.Known[m.Root]; !ok {
		m.Known[m.Root] = Process{PID: m.Root, Name: m.RootName}
	}
	linked := map[uint32]bool{m.Root: true}
	for pid := range m.Known {
		linked[pid] = true
	}
	for changed := true; changed; {
		changed = false
		for _, p := range ps {
			if !linked[p.PID] && (linked[p.Parent] || (p.Installed && candidate(p, m.RootName))) {
				linked[p.PID] = true
				changed = true
			}
		}
	}
	for _, p := range ps {
		if !linked[p.PID] {
			continue
		}
		old, known := m.Known[p.PID]
		if known && !strings.EqualFold(old.Name, p.Name) {
			continue
		}
		m.Known[p.PID] = p
		if !candidate(p, m.RootName) {
			continue
		}
		alive = append(alive, p)
		first, ok := m.FirstSeen[p.PID]
		if !ok {
			first = now
			m.FirstSeen[p.PID] = first
		}
		// A short-lived bootstrap is not proof that we saw the actual game.
		min := 5 * time.Second
		if p.PID == m.Root {
			min = 15 * time.Second
		}
		if now.Sub(first) >= min {
			m.Confirmed = true
		}
	}
	if len(alive) > 0 {
		m.MissingSince = time.Time{}
		return alive, false
	}
	if !m.Confirmed {
		return nil, false
	}
	if m.MissingSince.IsZero() {
		m.MissingSince = now
	}
	return nil, now.Sub(m.MissingSince) >= time.Second
}
