package swarmfeed

import (
	"fmt"
	"time"
)

type Kind uint8
const (
	Swarm Kind = 1 << iota
	Alpha
	Pheno
	AllKinds = Swarm | Alpha | Pheno
)
func (k Kind) String() string {
	switch k {
	case Alpha: return "Alpha"
	case Pheno: return "Pheno"
	default: return "Swarm"
	}
}
func (r Report) EventKind() Kind {
	if r.Kind == 0 { return Swarm }
	return r.Kind
}
func (r Report) Name() string {
	if r.Pokemon != "" { return r.Pokemon }
	return r.Phenomenon
}
func (r Report) Title() string {
	if r.EventKind()==Pheno && r.Phenomenon!="" && r.Pokemon!="" { return r.Phenomenon+" Pheno: "+r.Pokemon }
	return r.EventKind().String() + ": " + r.Name()
}
func (r Report) Sprites() string { if r.SpriteNames!="" { return r.SpriteNames };return r.Pokemon }
func (r Report) HistoryTime() time.Time { if r.HistoryOnly { return r.Reported };return r.Expires }

var Regions = []string{"Kanto","Johto","Hoenn","Sinnoh","Unova"}

// History holds at most one expired, validated report per region and kind.
// Source history plus session observations; never claims to be a complete archive.
type History map[string]Report
func (h History) Observe(all []Report, now time.Time) {
	for _, r := range all {
		if r.HistoryTime().After(now) || r.HistoryTime().Before(now.Add(-30*24*time.Hour)) { continue }
		k := r.Region + "/" + r.EventKind().String()
		if old, ok := h[k]; !ok || r.HistoryTime().After(old.HistoryTime()) { h[k] = r }
	}
	for k,r := range h { if r.HistoryTime().Before(now.Add(-30*24*time.Hour)) { delete(h,k) } }
}
func (h History) Latest(region string, mask Kind) (Report,bool) {
	var best Report
	found := false
	for _, k := range []Kind{Swarm,Alpha,Pheno} {
		if mask & k == 0 { continue }
		r,ok := h[region+"/"+k.String()]
		if ok && (!found || r.HistoryTime().After(best.HistoryTime())) { best,found = r,true }
	}
	return best,found
}
type DisplayRow struct {
	Region, Title, Location, Detail, Sprite string
	Historical bool
}
func historyTitle(r Report) string {
	if r.HistoryOnly { return "Seen "+r.Title() }
	return "Last "+r.Title()
}
func age(t, now time.Time) string {
	d := now.Sub(t)
	if d < time.Minute { return "just now" }
	if d < time.Hour { return fmt.Sprintf("%dm ago",int(d/time.Minute)) }
	if d < 24*time.Hour { return fmt.Sprintf("%dh ago",int(d/time.Hour)) }
	return fmt.Sprintf("%dd ago",int(d/(24*time.Hour)))
}
// Rows groups every matching active event and independently the latest expired
// report matching the chosen history types. There is no synthetic countdown.
func Rows(all []Report, h History, now time.Time, live, historical Kind, showHistory, healthy, phenoSeen bool, phenoHealth ...bool) []DisplayRow {
	out := []DisplayRow{}
	for _, region := range Regions {
		start := len(out)
		applicable := live
		if region != "Unova" { applicable &^= Pheno }
		for _, r := range ForRegion(all,region,now) {
			if applicable & r.EventKind() == 0 { continue }
			sec := int((r.Expires.Sub(now)+time.Second-1)/time.Second)
			detail := fmt.Sprintf("%02d:%02d",sec/60,sec%60)
			ok:=healthy
			if r.EventKind()==Pheno && len(phenoHealth)>0 { ok=phenoHealth[0] }
			if !ok { detail += "*" }
			out = append(out,DisplayRow{Region:region,Title:r.Title(),Location:r.Location,Detail:detail,Sprite:r.Sprites()})
		}
		if showHistory && historical != 0 {
			if r,ok := h.Latest(region,historical); ok {
				out = append(out,DisplayRow{Region:region,Title:historyTitle(r),Location:r.Location,Detail:age(r.HistoryTime(),now),Sprite:r.Sprites(),Historical:true})
			}
		}
		if len(out)==start {
			title := "No active reports"
			switch {
			case applicable == 0: title = "No selected events"
			case applicable == Pheno && len(phenoHealth)>0 && !phenoHealth[0]: title = "Pheno feed unavailable"
			case applicable == Pheno && !phenoSeen: title = "Pheno live unverified"
			case applicable != Pheno && !healthy: title = "Feed unavailable"
			case applicable == Swarm: title = "No active swarm"
			case applicable == Alpha: title = "No active alpha"
			}
			out = append(out,DisplayRow{Region:region,Title:title,Location:"—"})
		}
	}
	return out
}
