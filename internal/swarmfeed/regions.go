package swarmfeed

import (
	"sort"
	"strings"
	"time"
)

// ForRegion returns one row per distinct reported swarm, most recent first.
// A duplicate with an expiry estimate or timestamp takes precedence over a
// website listing with no expiry information.
func ForRegion(all []Report, region string, now time.Time) []Report {
	out := []Report{}
	seen := map[string]int{}
	for _, r := range all {
		if !strings.EqualFold(r.Region, region) || r.HistoryOnly || !r.Expires.After(now) {
			continue
		}
		key := r.EventKind().String() + "\x00" + strings.ToLower(strings.TrimSpace(r.Name())) + "\x00" + strings.ToLower(strings.TrimSpace(r.Location))
		if i, ok := seen[key]; ok {
			prev := out[i]
			if (prev.Source == "MMOBreeder" && r.Source != "MMOBreeder") || ((prev.Source == "MMOBreeder") == (r.Source == "MMOBreeder") && r.Reported.After(prev.Reported)) {
				out[i] = r
			}
		} else {
			seen[key] = len(out)
			out = append(out, r)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Reported.After(out[j].Reported) })
	return out
}
