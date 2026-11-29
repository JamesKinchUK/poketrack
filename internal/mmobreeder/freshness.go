package mmobreeder

import "time"

// A successful refresh does not prove a new sighting. Only a changed listing
// can start a new local observation window. It is never a verified expiry.
type Observation struct {
	Swarm
	FirstSeen time.Time
	Initial   bool
}
type Freshness struct {
	previous    map[string]Observation
	initialized bool
}

func (f *Freshness) Observe(rows []Swarm, now time.Time) []Observation {
	next := make(map[string]Observation, len(rows))
	out := []Observation{}
	for _, r := range rows {
		o, ok := f.previous[r.Region]
		if !ok || o.Swarm != r {
			o = Observation{Swarm: r, FirstSeen: now, Initial: !f.initialized}
		}
		next[r.Region] = o
		if now.Before(o.FirstSeen.Add(15 * time.Minute)) {
			out = append(out, o)
		}
	}
	f.previous = next
	f.initialized = true
	return out
}
