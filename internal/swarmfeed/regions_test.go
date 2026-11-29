package swarmfeed

import (
	"testing"
	"time"
)

func TestFiveRegionsAndDeduplication(t *testing.T) {
	now := time.Unix(1000, 0)
	regions := []string{"Kanto", "Johto", "Hoenn", "Sinnoh", "Unova"}
	all := []Report{}
	for _, r := range regions {
		all = append(all, Report{Region: r, Pokemon: "Example", Location: "Route 7", Reported: now, Expires: now.Add(time.Minute), Source: "MMOBreeder"})
	}
	all = append(all, Report{Region: "unova", Pokemon: "Example", Location: "Route 7", Reported: now.Add(-time.Second), Expires: now.Add(time.Minute), Estimated: true, Source: "Chat"}, Report{Region: "Unova", Pokemon: "Old", Location: "Route 1", Expires: now})
	for _, r := range regions {
		got := ForRegion(all, r, now)
		if len(got) != 1 {
			t.Fatalf("%s: %v", r, got)
		}
		if r == "Unova" && got[0].Source != "Chat" {
			t.Fatal(got)
		}
	}
	if len(ForRegion(all, "Unova", now.Add(time.Minute))) != 0 {
		t.Fatal("expired rows")
	}
}
