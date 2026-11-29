package mmobreeder

import (
	"testing"
	"time"
)

func TestUnchangedDoesNotRenew(t *testing.T) {
	t0 := time.Unix(1000, 0)
	f := Freshness{}
	r := []Swarm{{"Unova", "Metagross", "Giant Chasm"}}
	first := f.Observe(r, t0)
	if len(first) != 1 || !first[0].Initial {
		t.Fatal(first)
	}
	second := f.Observe(r, t0.Add(time.Minute))
	if len(second) != 1 || !second[0].FirstSeen.Equal(t0) {
		t.Fatal(second)
	}
	if got := f.Observe(r, t0.Add(15*time.Minute)); len(got) != 0 {
		t.Fatal(got)
	}
	if got := f.Observe(r, t0.Add(16*time.Minute)); len(got) != 0 {
		t.Fatal(got)
	}
	r[0].Pokemon = "Zangoose"
	got := f.Observe(r, t0.Add(17*time.Minute))
	if len(got) != 1 || got[0].Initial {
		t.Fatal(got)
	}
	if got := f.Observe(nil, t0.Add(18*time.Minute)); len(got) != 0 {
		t.Fatal(got)
	}
}
