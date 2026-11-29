package swarmfeed

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"pokemmo-companion/internal/species"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ParseLandingPhenos extracts only whitelisted fields from the fixed public
// landing-status JSON. HTML is never displayed, executed, or used to fetch URLs.
var cardPattern = regexp.MustCompile(`(?is)<article\s+class="pheno-card(?: [a-z-]+)*"\s*>(.*?)</article\s*>`)
var tagPattern = regexp.MustCompile(`(?is)<(p|span)\s+[^<>]{1,2048}>`)
var attrPattern = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9-]*)="([^"]*)"`)

func attrs(tag string) map[string]string {
	out := map[string]string{}
	for _, a := range attrPattern.FindAllStringSubmatch(tag, -1) {
		out[strings.ToLower(a[1])] = html.UnescapeString(a[2])
	}
	return out
}
func classHas(v, class string) bool {
	for _, s := range strings.Fields(v) { if s == class { return true } }
	return false
}
func ParseLandingPhenos(r io.Reader, now time.Time) ([]Report, error) {
	b, e := io.ReadAll(io.LimitReader(r, MaxFeedBytes+1))
	if e != nil || len(b)>MaxFeedBytes || !utf8.Valid(b) { return nil, fmt.Errorf("invalid landing response") }
	var d struct {
		Section string `json:"pheno_section_html"`
		Now string `json:"now_label"`
	}
	dec:=json.NewDecoder(bytes.NewReader(b))
	if dec.Decode(&d)!=nil { return nil,fmt.Errorf("invalid landing JSON") }
	var extra any
	if dec.Decode(&extra)!=io.EOF { return nil,fmt.Errorf("trailing landing data") }
	stamp,e:=time.Parse("2006-01-02 15:04:05 GMT (UTC+00:00)",d.Now)
	if e!=nil || stamp.Before(now.Add(-5*time.Minute)) || stamp.After(now.Add(2*time.Minute)) { return nil,fmt.Errorf("stale or invalid landing timestamp") }
	if len(d.Section)>128<<10 { return nil,fmt.Errorf("pheno section too large") }
	cards:=cardPattern.FindAllStringSubmatch(d.Section,5)
	if len(cards)!=4 { return nil,fmt.Errorf("unexpected pheno card count") }
	out:=[]Report{}
	seen:=map[string]bool{}
	for _, card:=range cards {
		kind,location:="",""
		names,keys:=[]string{},[]string{}
		ageSec,remaining:=int64(-1),int64(-1)
		for _, tag:=range tagPattern.FindAllString(card[1],-1) {
			a:=attrs(tag)
			if classHas(a["class"],"swarm-card-region") {
				switch a["data-i18n"] {
				case "Dust Pheno": kind="Dust"
				case "Grass Pheno": kind="Grass"
				case "Shadow Pheno": kind="Shadow"
				case "Water Pheno": kind="Water"
				}
			}
			if v,ok:=a["data-location"];ok { location=strings.TrimSpace(v) }
			if v,ok:=a["data-pokemon"];ok {
				name:=species.Name(v)
				display:=name
				if v=="Blue-Striped Basculin" || v=="Red-Striped Basculin" { name="Basculin";display=v }
				if name=="" || len(names)>=2 { return nil,fmt.Errorf("invalid pheno species list") }
				names=append(names,display);keys=append(keys,name)
			}
			if classHas(a["class"],"swarm-card-age") {
				v,e:=strconv.ParseInt(a["data-timedelta"],10,64)
				if e!=nil || v<0 || v>30*24*3600 { return nil,fmt.Errorf("invalid pheno age") }
				ageSec=v
			}
			// The site uses explicit despawn markup on active swarm cards.
			// Accept it for a pheno only if a real pheno card supplies that exact marker.
			if a["data-i18n"]=="Despawns in __(timedelta::text::timestamp)__" {
				v,e:=strconv.ParseInt(a["data-timedelta"],10,64)
				if e!=nil || v<=0 || v>30*60 { return nil,fmt.Errorf("invalid pheno despawn") }
				remaining=v
			}
		}
		if kind=="" || seen[kind] || !validLocation(location) || len(names)==0 || (ageSec<0 && remaining<0) { return nil,fmt.Errorf("invalid pheno card") }
		seen[kind]=true
		rec:=Report{Kind:Pheno,Phenomenon:kind,Pokemon:strings.Join(names,", "),SpriteNames:strings.Join(keys,"|"),Region:"Unova",Location:location,Source:"Alphapedia landing",HistoryOnly:true}
		if ageSec>=0 { rec.Reported=stamp.Add(-time.Duration(ageSec)*time.Second) } else { rec.Reported=stamp }
		if remaining>0 {
			rec.Expires=stamp.Add(time.Duration(remaining)*time.Second)
			rec.HistoryOnly=false
		}
		out=append(out,rec)
	}
	return out,nil
}
