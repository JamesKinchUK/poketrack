package swarmfeed

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestWikiRealSample(t *testing.T) {
	b, e := os.ReadFile("testdata/wiki_sample.json")
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct {
		at        string
		count     int
		metagross bool
	}{{"2026-11-24T23:04:00Z", 3, true}, {"2026-11-24T23:10:39Z", 1, true}, {"2026-11-24T23:10:40Z", 0, false}, {"2026-11-24T23:22:00Z", 0, false}} {
		now, _ := time.Parse(time.RFC3339, tc.at)
		r, e := ParseWiki(strings.NewReader(string(b)), now)
		if e != nil || len(r) != tc.count {
			t.Fatalf("%s: %v %v", tc.at, r, e)
		}
		m := ForRegion(r, "Unova", now)
		if tc.metagross {
			if len(m) != 1 || m[0].Pokemon != "Metagross" || m[0].Expires.Unix() != 1795561840 {
				t.Fatal(m)
			}
		} else if len(m) != 0 {
			t.Fatal(m)
		}
	}
}
func TestWikiRejectsBadResponses(t *testing.T) {
	for _, s := range []string{`null`, `<html>sign in</html>`, `[] {}`, `[{"topic":"swarmpings"}]`} {
		if _, e := ParseWiki(strings.NewReader(s), time.Now()); e == nil {
			t.Errorf("accepted %s", s)
		}
	}
	if r, e := ParseWiki(strings.NewReader(`[]`), time.Now()); e != nil || len(r) != 0 {
		t.Fatal(r, e)
	}
}
func TestWikiAlphaExcluded(t *testing.T) {
	b, _ := os.ReadFile("testdata/wiki_sample.json")
	now, _ := time.Parse(time.RFC3339, "2026-11-24T22:00:00Z")
	r, e := ParseWiki(strings.NewReader(string(b)), now)
	if e != nil {
		t.Fatal(e)
	}
	for _, x := range r {
		if x.Pokemon == "Victreebel" {
			t.Fatal("alpha shown")
		}
	}
}

func TestMaliciousWiki(t *testing.T) {
	now := time.Unix(1795561500, 0)
	good := `[{"id":1,"topic":"swarmpings","pokemon":"Metagross","region":"Unova","location":"Giant Chasm","timestamp":"2026-11-24 23:05:00","originalJson":{"despawnTimestamp":1795561840}}]`
	if r, e := ParseWiki(strings.NewReader(good), now); e != nil || len(r) != 1 {
		t.Fatal(r, e)
	}
	for _, bad := range []string{strings.Replace(good, "Metagross", "Fake species", 1), strings.Replace(good, "Giant Chasm", `evil\u0000payload`, 1), strings.Replace(good, "Giant Chasm", `evil\u202epayload`, 1), strings.Replace(good, "Giant Chasm", strings.Repeat("a", 1000), 1), strings.Replace(good, "1795561840", "9999999999", 1), strings.Repeat(" ", MaxFeedBytes+1)} {
		if r, e := ParseWiki(strings.NewReader(bad), now); e == nil && len(r) != 0 {
			t.Fatal("malicious record accepted")
		}
	}
}
func FuzzWiki(f *testing.F) {
	f.Add([]byte(`[]`))
	f.Add([]byte(`[{"topic":"swarmpings"}]`))
	f.Fuzz(func(t *testing.T, b []byte) { _, _ = ParseWiki(strings.NewReader(string(b)), time.Unix(1795561500, 0)); _, _ = ParseEvents(strings.NewReader(string(b)), time.Unix(1795561500, 0)); _, _ = ParseLandingPhenos(strings.NewReader(string(b)), time.Unix(1795561500, 0)) })
}

func TestBlankSwarmLocationPreservesBatch(t *testing.T) {
	const feed = `[
		{"id":1,"topic":"swarmpings","pokemon":"Snover","region":"Kanto","location":"","timestamp":"2027-01-01 05:23:10.762597","originalJson":{"despawnTimestamp":1798781890}},
		{"id":2,"topic":"swarmpings","pokemon":"Delibird","region":"Hoenn","location":"Route 125","timestamp":"2027-01-01 05:23:10","originalJson":{"despawnTimestamp":1798781890}}
	]`
	now := time.Unix(1798781800, 0)
	reports, err := ParseEvents(strings.NewReader(feed), now)
	if err != nil || len(reports) != 2 || reports[0].Location != "Location unknown" || reports[1].Location != "Route 125" {
		t.Fatalf("unexpected reports %v, error %v", reports, err)
	}
}
