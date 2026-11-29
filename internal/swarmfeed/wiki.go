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
		if x.Topic != "swarmpings" {
			continue
		}
		if x.ID <= 0 || species.Name(x.Pokemon) == "" || !validLocation(x.Location) || x.Original.Despawn <= 0 {
			return nil, fmt.Errorf("invalid swarm record %d", x.ID)
		}
		region := ""
		for _, v := range []string{"Kanto", "Johto", "Hoenn", "Sinnoh", "Unova"} {
			if strings.EqualFold(v, strings.TrimSpace(x.Region)) {
				region = v
				break
			}
		}
		if region == "" {
			return nil, fmt.Errorf("unknown swarm region in record %d", x.ID)
		}
		expiry := time.Unix(x.Original.Despawn, 0)
		if !expiry.After(now) || seen[x.ID] {
			continue
		}
		reported, err := time.Parse("2006-01-02 15:04:05", x.Timestamp)
		if err != nil || reported.After(expiry) || expiry.Sub(reported) > 30*time.Minute {
			return nil, fmt.Errorf("invalid report timestamp in record %d", x.ID)
		}
		if reported.After(now.Add(2*time.Minute)) || expiry.After(now.Add(32*time.Minute)) {
			continue
		}
		seen[x.ID] = true
		out = append(out, Report{Pokemon: species.Name(x.Pokemon), Location: strings.TrimSpace(x.Location), Region: region, Reported: reported, Expires: expiry, Source: "Alphapedia"})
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
