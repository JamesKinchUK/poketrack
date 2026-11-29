package mmobreeder

import (
	"strings"
	"testing"
)

func TestExtractPublicLiveSwarmSection(t *testing.T) {
	page := `<html><head><script>window.fake="Swarms Live Sign in to report"</script></head><body>
        <h2>Swarms</h2><span>Live</span><a>Sign in to report</a>
        <h3>Kanto</h3><p>No recent swarm.</p>
        <h3>Johto</h3><a>Miltank</a> <span>Near Route 39</span>
        <h3>Hoenn</h3><a>Vaporeon</a> Near Route 134
        <h3>Sinnoh</h3> <a>Farfetch’d</a> Near Route 209
        <h3>Unova</h3><a>Zangoose</a> Near Route 7
        <p>Swarms called by Alphapedia and MMOBreeder players.</p>
       </body></html>`
	reports, err := ParseHomepage(page)
	if err != nil {
		t.Fatal(err)
	}
	if len(reports) != 4 {
		t.Fatalf("got %#v", reports)
	}
	if reports[3].Region != "Unova" || reports[3].Pokemon != "Zangoose" || reports[3].Location != "Route 7" {
		t.Fatalf("bad unova report: %#v", reports[3])
	}
}
func TestNoSwarmDoesNotMeanConnectionError(t *testing.T) {
	page := `<h2>Swarms</h2>Live Sign in to report Kanto No recent swarm. Johto No recent swarm. Hoenn No recent swarm. Sinnoh No recent swarm. Unova No recent swarm. Swarms called by Alphapedia`
	s, err := ParseHomepage(page)
	if err != nil || len(s) != 0 {
		t.Fatalf("expected zero reports, got %#v error %v", s, err)
	}
}
func TestIncompletePageIsError(t *testing.T) {
	_, err := ParseHomepage("<h1>Welcome</h1>")
	if err == nil {
		t.Fatal("website outage must not be misread as no swarms")
	}
	_, err = ParseHomepage(strings.Repeat("garbage", 10))
	if err == nil {
		t.Fatal("expected error")
	}
}
