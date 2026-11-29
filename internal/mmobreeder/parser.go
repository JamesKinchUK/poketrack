package mmobreeder

import (
	"errors"
	"html"
	"regexp"
	"strings"
)

type Swarm struct {
	Region   string
	Pokemon  string
	Location string
}

var (
	tags    = regexp.MustCompile(`(?s)<[^>]*>`)
	spaces  = regexp.MustCompile(`\s+`)
	section = regexp.MustCompile(`(?i)\bSwarms\s+Live\s+Sign\s+in\s+to\s+report\b`)
	near    = regexp.MustCompile(`(?i)^(.+?)\s+Near\s+(.+)$`)
)
var regions = []string{"Kanto", "Johto", "Hoenn", "Sinnoh", "Unova"}

// ParseHomepage parses MMOBreeder's public, server-rendered swarm section.
// It deliberately returns an error if the expected markup/text is absent,
// rather than claiming there are no active reports.
func ParseHomepage(page string) ([]Swarm, error) {
	// Script/style/svg data isn't page copy, so don't let it create false reports.
	for _, tag := range []string{"script", "style", "svg"} {
		re := regexp.MustCompile(`(?is)<` + tag + `\b[^>]*>.*?</` + tag + `\s*>`)
		page = re.ReplaceAllString(page, " ")
	}
	text := html.UnescapeString(tags.ReplaceAllString(page, " "))
	text = strings.TrimSpace(spaces.ReplaceAllString(text, " "))
	m := section.FindStringIndex(text)
	if m == nil {
		return nil, errors.New("public swarm section not found; website may have changed")
	}
	text = text[m[1]:]
	if p := strings.Index(strings.ToLower(text), "swarms called by"); p >= 0 {
		text = text[:p]
	} else {
		return nil, errors.New("public swarm section not complete")
	}
	// Use the five region headings as section boundaries.
	starts := make([]int, len(regions))
	lower := strings.ToLower(text)
	prev := 0
	for i, region := range regions {
		at := strings.Index(lower[prev:], strings.ToLower(region))
		if at < 0 {
			return nil, errors.New("regional swarm listings incomplete")
		}
		starts[i] = prev + at
		prev = starts[i] + len(region)
	}
	out := make([]Swarm, 0, 5)
	for i, region := range regions {
		start := starts[i] + len(region)
		end := len(text)
		if i+1 < len(regions) {
			end = starts[i+1]
		}
		block := strings.TrimSpace(text[start:end])
		if strings.Contains(strings.ToLower(block), "no recent swarm") || block == "" {
			continue
		}
		// Location can be missing in an Alphapedia-only report.
		if x := near.FindStringSubmatch(block); x != nil {
			species := strings.TrimSpace(x[1])
			loc := strings.TrimSpace(x[2])
			if species != "" && loc != "" && len(species) < 60 && len(loc) < 120 {
				out = append(out, Swarm{Region: region, Pokemon: species, Location: loc})
			}
		} else if len(block) < 60 && !strings.Contains(strings.ToLower(block), "sign in") {
			out = append(out, Swarm{Region: region, Pokemon: block, Location: "Location not reported"})
		} else {
			return nil, errors.New("unrecognized swarm listing for " + region)
		}
	}
	return out, nil
}
