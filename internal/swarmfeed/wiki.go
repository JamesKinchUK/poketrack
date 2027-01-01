package swarmfeed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"pokemmo-companion/internal/species"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type wikiRecord struct {
	ID        int64  `json:"id"`
	Topic     string `json:"topic"`
	Pokemon   string `json:"pokemon"`
	Region    string `json:"region"`
	Location  string `json:"location"`
	Timestamp string `json:"timestamp"`
	Original  struct {
		Despawn int64 `json:"despawnTimestamp"`
	} `json:"originalJson"`
}

// ParseWiki parses the public document used by ShoutWiki. Historical reports
// and alpha pings are never presented as active ordinary swarms.
func ParseWiki(r io.Reader, now time.Time) ([]Report, error) {
	all, err := parseEvents(r, now, true)
	if err != nil { return nil, err }
	out := []Report{}
	for _, x := range all {
		if x.Expires.After(now) { out = append(out, x) }
	}
	return out, nil
}

// ParseEvents accepts only typed, validated community records, including history.
func ParseEvents(r io.Reader, now time.Time) ([]Report, error) { return parseEvents(r, now, false) }
func parseEvents(r io.Reader, now time.Time, swarmOnly bool) ([]Report, error) {
	body, err := io.ReadAll(io.LimitReader(r, MaxFeedBytes+1))
	if err != nil || len(body) > MaxFeedBytes || !utf8.Valid(body) {
		return nil, fmt.Errorf("invalid or oversized feed")
	}
	dec := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(body, []byte{0xef, 0xbb, 0xbf})))
	var records []wikiRecord
	if err := dec.Decode(&records); err != nil {
		return nil, fmt.Errorf("invalid report JSON: %w", err)
	}
	if records == nil || len(records) > 2048 {
		return nil, fmt.Errorf("expected JSON array")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("unexpected trailing response data")
	}
	out := []Report{}
	seen := map[int64]bool{}
	for _, x := range records {
		kind := Swarm
		switch x.Topic {
		case "swarmpings":
		case "alphapings": kind = Alpha
		case "phenopings": kind = Pheno // provisional schema; never infer a pheno from ordinary reports
		default: continue
		}
		if swarmOnly && kind != Swarm { continue }
		name := species.Name(x.Pokemon)
		phenomenon := ""
		if kind == Pheno && name == "" {
			switch strings.ToLower(strings.TrimSpace(x.Pokemon)) {
			case "rustling grass": phenomenon = "Rustling grass"
			case "dust cloud": phenomenon = "Dust cloud"
			case "rippling water": phenomenon = "Rippling water"
			case "shadow": phenomenon = "Shadow"
			case "": phenomenon = "Phenomenon"
			}
		}
		// Seasonal swarms can be reported with only a region.
		if kind == Swarm && x.Location == "" {
			x.Location = "Location unknown"
		}
		if x.ID <= 0 || (name == "" && phenomenon == "") || !validLocation(x.Location) || x.Original.Despawn <= 0 {
			if kind == Swarm { return nil, fmt.Errorf("invalid swarm record %d", x.ID) }
			continue
		}
		region := ""
		for _, v := range []string{"Kanto", "Johto", "Hoenn", "Sinnoh", "Unova"} {
			if strings.EqualFold(v, strings.TrimSpace(x.Region)) {
				region = v
				break
			}
		}
		if region == "" || (kind == Pheno && region != "Unova") {
			if kind == Swarm { return nil, fmt.Errorf("unknown swarm region in record %d", x.ID) }
			continue
		}
		expiry := time.Unix(x.Original.Despawn, 0)
		if (swarmOnly && !expiry.After(now)) || seen[x.ID] || expiry.Before(now.Add(-30*24*time.Hour)) { continue }
		reported, err := time.Parse("2006-01-02 15:04:05", x.Timestamp)
		limit := 30*time.Minute
		if kind == Alpha { limit = 75*time.Minute }
		if err != nil || reported.After(expiry) || expiry.Sub(reported) > limit {
			// Keep malformed new categories from taking down the working swarm feed.
			if kind == Swarm && expiry.After(now) { return nil, fmt.Errorf("invalid report timestamp in record %d", x.ID) }
			continue
		}
		if reported.After(now.Add(2*time.Minute)) || expiry.After(now.Add(limit+2*time.Minute)) { continue }
		seen[x.ID] = true
		out = append(out, Report{Kind: kind, Pokemon: name, Phenomenon: phenomenon, Location: strings.TrimSpace(x.Location), Region: region, Reported: reported, Expires: expiry, Source: "Alphapedia"})
	}
	return out, nil
}

const MaxFeedBytes = 1 << 20

func validLocation(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 160 || utf8.RuneCountInString(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune(" .-'’&()/,:é", c)) {
			return false
		}
	}
	return true
}
