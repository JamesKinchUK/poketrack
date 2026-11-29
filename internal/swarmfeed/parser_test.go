package swarmfeed

import (
	"strings"
	"testing"
	"time"
)

func TestNtfySwarm(t *testing.T) {
	now := time.Unix(1771000000, 0)
	data := `{"event":"message","title":"Swarm: Mismagius","message":"at Route 122 (Hoenn)","time":1770999900}` + "\n"
	r, e := ParseNtfy(strings.NewReader(data), now)
	if e != nil || len(r) != 1 {
		t.Fatalf("want report, got %v %v", r, e)
	}
	if r[0].Pokemon != "Mismagius" || r[0].Location != "Route 122" || r[0].Region != "Hoenn" {
		t.Fatalf("wrong fields: %+v", r[0])
	}
}
func TestIgnoreAlphas(t *testing.T) {
	now := time.Unix(1771000000, 0)
	data := `{"event":"message","title":"Alpha swarm: Mismagius","message":"at Route 122 (Hoenn)","time":1770999900}` + "\n"
	r, e := ParseNtfy(strings.NewReader(data), now)
	if e != nil || len(r) != 0 {
		t.Fatalf("expected no ordinary swarms: %v %v", r, e)
	}
}
func TestIgnoreOld(t *testing.T) {
	now := time.Unix(1771000000, 0)
	data := `{"event":"message","title":"Swarm: Mismagius","message":"at Route 122 (Hoenn)","time":1770990000}` + "\n"
	r, e := ParseNtfy(strings.NewReader(data), now)
	if e != nil || len(r) != 0 {
		t.Fatalf("stale report: %v %v", r, e)
	}
}

func TestKeyValueSwarm(t *testing.T) {
	now := time.Unix(1771000000, 0)
	data := `{"event":"message","title":"Swarm found!","message":"Pokemon: Mismagius\nLocation: Route 122\nRegion: Hoenn","time":1770999900}` + "\n"
	r, e := ParseNtfy(strings.NewReader(data), now)
	if e != nil || len(r) != 1 || r[0].Pokemon != "Mismagius" || r[0].Location != "Route 122" {
		t.Fatalf("parse failed: %v %v", r, e)
	}
}
