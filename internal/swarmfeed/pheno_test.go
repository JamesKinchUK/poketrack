package swarmfeed

import (
 "encoding/json"
 "fmt"
 "strings"
 "testing"
 "time"
)
func phenoFixture(age string) string {
 var s strings.Builder
 for i,k:=range []string{"Dust","Grass","Shadow","Water"} {
  names:=[]string{"Drilbur","Audino","Ducklett","Blue-Striped Basculin"}
  fmt.Fprintf(&s,"<article class=\"pheno-card has-multiple-icons\"><p class=\"swarm-card-region\" data-i18n=\"%s Pheno\">%s Pheno</p><p><span data-pokemon=\"%s\">x</span>",k,k,names[i])
  if i==0 { s.WriteString("<span data-pokemon=\"Excadrill\">x</span>") }
  fmt.Fprintf(&s,"</p><span data-location=\"Route 4\">x</span><p class=\"swarm-card-age\" data-timedelta=\"%s\">x</p></article>",age)
 }
 b,_:=json.Marshal(map[string]string{"pheno_section_html":s.String(),"now_label":"2026-11-29 23:32:37 GMT (UTC+00:00)"})
 return string(b)
}
func TestLandingPhenoHistory(t *testing.T) {
 now:=time.Date(2026,11,29,23,32,37,0,time.UTC)
 r,e:=ParseLandingPhenos(strings.NewReader(phenoFixture("3600")),now)
 if e!=nil||len(r)!=4 {t.Fatal(r,e)}
 if r[0].Pokemon!="Drilbur, Excadrill" || r[0].Sprites()!="Drilbur|Excadrill" || r[3].Sprites()!="Basculin" || !r[0].HistoryOnly {t.Fatal(r)}
 if len(ForRegion(r,"Unova",now))!=0 {t.Fatal("age treated as live")}
 h:=History{};h.Observe(r,now);if _,ok:=h.Latest("Unova",Pheno);!ok {t.Fatal("missing pheno history")}
 for _,bad:=range []string{phenoFixture("-1"),phenoFixture("999999999"),strings.Replace(phenoFixture("3600"),"Drilbur","Unknown",1),strings.Replace(phenoFixture("3600"),"Dust Pheno","Water Pheno",1)} {
  if _,e:=ParseLandingPhenos(strings.NewReader(bad),now);e==nil {t.Fatal("accepted invalid data")}
 }
 if _,e:=ParseLandingPhenos(strings.NewReader(phenoFixture("3600")),now.Add(time.Hour));e==nil {t.Fatal("stale timestamp accepted")}
}
