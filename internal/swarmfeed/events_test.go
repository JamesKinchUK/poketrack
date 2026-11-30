package swarmfeed

import (
	"os"
	"strings"
	"testing"
	"time"
)
func TestEventHistoryRealSample(t *testing.T) {
	b,e := os.ReadFile("testdata/wiki_sample.json"); if e!=nil { t.Fatal(e) }
	now,_ := time.Parse(time.RFC3339,"2026-11-24T22:00:00Z")
	all,e := ParseEvents(strings.NewReader(string(b)),now); if e!=nil { t.Fatal(e) }
	h := History{}; h.Observe(all,now)
	r,ok := h.Latest("Unova",Alpha); if !ok || r.Pokemon!="Patrat" { t.Fatal(r,ok) }
	active := ForRegion(all,"Johto",now)
	found := false
	for _, r := range active { if r.EventKind()==Alpha && r.Pokemon=="Victreebel" { found=true } }
	if !found { t.Fatal("active alpha missing") }
}
func TestSimultaneousAndFilters(t *testing.T) {
	now := time.Unix(1800000000,0)
	all:=[]Report{
		{Kind:Swarm,Pokemon:"Trapinch",Region:"Unova",Location:"Route 4",Reported:now.Add(-time.Minute),Expires:now.Add(20*time.Minute)},
		{Kind:Pheno,Phenomenon:"Dust cloud",Region:"Unova",Location:"Route 4",Reported:now.Add(-time.Minute),Expires:now.Add(10*time.Minute)},
		{Kind:Alpha,Pokemon:"Salamence",Region:"Unova",Location:"Route 5",Reported:now.Add(-2*time.Hour),Expires:now.Add(-time.Hour)},
	}
	h:=History{};h.Observe(all,now)
	rows:=Rows(all,h,now,Swarm|Pheno,Alpha,true,true,true)
	count:=0;for _,r:=range rows { if r.Region=="Unova" { count++ } }
	if count!=3 { t.Fatal(rows) }
	rows=Rows(all,h,now,Alpha,Swarm,false,true,true)
	for _,r:=range rows { if strings.Contains(r.Title,":") { t.Fatal(rows) } }
	h.Observe(all,now.Add(21*time.Minute))
	if _,ok:=h.Latest("Unova",Pheno);!ok { t.Fatal("expired pheno not retained") }
}
func TestProvisionalPhenoSchema(t *testing.T) {
	now:=time.Unix(1795561500,0)
	s:=`[{"id":1,"topic":"phenopings","pokemon":"Dust cloud","region":"Unova","location":"Route 4","timestamp":"2026-11-24 23:05:00","originalJson":{"despawnTimestamp":1795561840}}]`
	all,e:=ParseEvents(strings.NewReader(s),now)
	if e!=nil||len(all)!=1||all[0].EventKind()!=Pheno||all[0].Phenomenon!="Dust cloud" { t.Fatal(all,e) }
	all,e=ParseEvents(strings.NewReader(strings.Replace(s,"Unova","Kanto",1)),now)
	if e!=nil||len(all)!=0 { t.Fatal(all,e) }
}

func TestDistinctPhenosSameLocation(t *testing.T) {
	now:=time.Unix(1800000000,0)
	a:=Report{Kind:Pheno,Phenomenon:"Dust cloud",Region:"Unova",Location:"Route 4",Reported:now,Expires:now.Add(time.Minute)}
	b:=a;b.Phenomenon="Shadow"
	if len(ForRegion([]Report{a,b},"Unova",now))!=2 { t.Fatal("distinct phenomena merged") }
}

func TestHistoryUsesDespawn(t *testing.T) {
	now:=time.Unix(1800000000,0)
	h:=History{}
	h.Observe([]Report{
		{Kind:Alpha,Pokemon:"Salamence",Region:"Unova",Reported:now.Add(-75*time.Minute),Expires:now.Add(-3*time.Minute)},
		{Kind:Swarm,Pokemon:"Trapinch",Region:"Unova",Reported:now.Add(-45*time.Minute),Expires:now.Add(-15*time.Minute)},
	},now)
	r,ok:=h.Latest("Unova",AllKinds)
	if !ok || r.Kind!=Alpha { t.Fatal(r,ok) }
	for _, row:=range Rows(nil,h,now,AllKinds,AllKinds,true,true,true) {
		if row.Region=="Unova" && (!row.Historical || row.Detail!="3m ago") { t.Fatal(row) }
	}
	h=History{}
	h.Observe([]Report{{Kind:Pheno,Phenomenon:"Dust",Pokemon:"Drilbur",Region:"Unova",HistoryOnly:true,Reported:now.Add(-2*time.Hour)}},now)
	for _,row:=range Rows(nil,h,now,AllKinds,AllKinds,true,true,true) {
		if row.Region=="Unova" && (!row.Historical || row.Detail!="2h ago" || !strings.HasPrefix(row.Title,"Seen ")) { t.Fatal(row) }
	}
}
