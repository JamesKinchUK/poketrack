package swarmfeed

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

// Report represents a COMMUNITY report, not a verified in-game client event.
type Report struct {
	Kind Kind `json:"-"`
	SpriteNames string `json:"-"`
	HistoryOnly bool `json:"-"`
	Phenomenon string `json:"-"`
	Pokemon   string    `json:"pokemon"`
	Location  string    `json:"location"`
	Region    string    `json:"region"`
	Reported  time.Time `json:"-"`
	Expires   time.Time `json:"-"`
	Estimated bool      `json:"-"`
	Source    string    `json:"-"`
}
type ntfyMessage struct {
	Title   string   `json:"title"`
	Message string   `json:"message"`
	Event   string   `json:"event"`
	Time    int64    `json:"time"`
	Tags    []string `json:"tags"`
}

var (
	regionRx     = regexp.MustCompile(`(?i)\b(Kanto|Johto|Hoenn|Sinnoh|Unova)\b`)
	speciesRx    = regexp.MustCompile(`(?i)(?:swarm|outbreak)(?:\s+(?:alert|reported|spawned|spotted))?\s*[:\-–]\s*([a-z][a-z0-9 .'’♀♂\-]*?)(?:\s+(?:at|in|near)\b|\s*[|,(—–]|\s*$)`)
	speciesKeyRx = regexp.MustCompile(`(?i)(?:pok[eé]mon|species)\s*[:\-]\s*([a-z][a-z0-9 .'’♀♂\-]+)`)
	speciesInRx  = regexp.MustCompile(`(?i)\b([a-z][a-z0-9.'’\-]+)\s+swarm\b`)
	locationRx   = regexp.MustCompile(`(?i)\b(?:at|location\s*[:\-]|on)\s+([^|\n,(]+)`)
	routeRx      = regexp.MustCompile(`(?i)\bRoute\s+\d{1,3}\b`)
	durationRx   = regexp.MustCompile(`(?i)\b(?:duration|lasts?|remaining)\s*[:\-]?\s*(\d{1,3})\s*(?:min|minutes)\b`)
)

func ParseNtfy(data io.Reader, now time.Time) ([]Report, error) {
	scanner := bufio.NewScanner(data)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	reports := []Report{}
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var n ntfyMessage
		if e := json.Unmarshal([]byte(line), &n); e != nil {
			continue
		}
		if n.Event != "message" || n.Time <= 0 {
			continue
		}
		if r, ok := parseMessage(n, now); ok {
			reports = append(reports, r)
		}
	}
	return reports, scanner.Err()
}
func parseMessage(m ntfyMessage, now time.Time) (Report, bool) {
	combined := strings.TrimSpace(m.Title + "\n" + m.Message)
	lower := strings.ToLower(combined)
	if !strings.Contains(lower, "swarm") && !strings.Contains(lower, "outbreak") {
		return Report{}, false
	}
	if strings.Contains(lower, "alpha swarm") || strings.Contains(lower, "alpha outbreak") {
		return Report{}, false
	}
	reg := regionRx.FindString(combined)
	if reg == "" {
		return Report{}, false
	}
	reg = strings.ToUpper(reg[:1]) + strings.ToLower(reg[1:])
	pokemon := ""
	if match := speciesRx.FindStringSubmatch(m.Title); len(match) > 1 {
		pokemon = strings.TrimSpace(match[1])
	}
	if pokemon == "" {
		if match := speciesRx.FindStringSubmatch(m.Message); len(match) > 1 {
			pokemon = strings.TrimSpace(match[1])
		}
	}
	if pokemon == "" {
		if match := speciesKeyRx.FindStringSubmatch(combined); len(match) > 1 {
			pokemon = strings.TrimSpace(match[1])
		}
	}
	if pokemon == "" {
		if match := speciesInRx.FindStringSubmatch(combined); len(match) > 1 {
			pokemon = strings.TrimSpace(match[1])
		}
	}
	if pokemon == "" {
		return Report{}, false
	}
	if strings.EqualFold(pokemon, "Alpha") || strings.EqualFold(pokemon, "Pokemon") {
		return Report{}, false
	}
	loc := ""
	if match := locationRx.FindStringSubmatch(m.Message); len(match) > 1 {
		loc = strings.TrimSpace(match[1])
	}
	if loc == "" {
		if match := locationRx.FindStringSubmatch(m.Title); len(match) > 1 {
			loc = strings.TrimSpace(match[1])
		}
	}
	if loc == "" {
		for _, line := range []string{m.Title, m.Message} {
			parts := strings.Split(line, "|")
			if len(parts) >= 3 {
				loc = strings.TrimSpace(parts[1])
				break
			}
		}
	}
	if loc == "" {
		loc = routeRx.FindString(combined)
	}
	loc = strings.TrimSpace(strings.Trim(loc, ".,;! "))
	loc = strings.TrimSuffix(loc, " in "+reg)
	if loc == "" || strings.EqualFold(loc, reg) {
		return Report{}, false
	}
	reported := time.Unix(m.Time, 0)
	if reported.After(now.Add(3 * time.Minute)) {
		return Report{}, false
	}
	duration := 20 * time.Minute
	if match := durationRx.FindStringSubmatch(combined); len(match) > 1 {
		var minutes int
		_, _ = fmt.Sscanf(match[1], "%d", &minutes)
		if minutes > 0 && minutes <= 180 {
			duration = time.Duration(minutes) * time.Minute
		}
	}
	expires := reported.Add(duration)
	if expires.Before(now) {
		return Report{}, false
	}
	return Report{Pokemon: pokemon, Location: loc, Region: reg, Reported: reported, Expires: expires, Estimated: true, Source: "Community feed"}, true
}
