//go:build windows

package main

import (
	"log"
	"net/http"
	"pokemmo-companion/internal/security"
	"pokemmo-companion/internal/swarmfeed"
	"pokemmo-companion/internal/win"
	"time"
)

func pollPhenos() {
	if !feed.Enabled { return }
	client:=security.LandingClient()
	failures:=0
	for {
		var reports []swarmfeed.Report
		req,err:=http.NewRequest(http.MethodGet,security.LandingURL,nil)
		if err==nil {
			req.Header.Set("Accept","application/json")
			req.Header.Set("User-Agent","PokeMMOCompanion/0.2.0 (community event reader)")
			req.Header.Set("Cache-Control","no-cache")
			resp,e:=client.Do(req)
			err=e
			if e==nil {
				log.Printf("Pheno HTTP status=%d",resp.StatusCode)
				if resp.StatusCode==http.StatusOK { reports,err=swarmfeed.ParseLandingPhenos(resp.Body,time.Now()) } else { err=http.ErrNotSupported }
				resp.Body.Close()
			}
		}
		mx.Lock()
		landingHealthy=err==nil
		if err==nil { landingReports=reports;log.Printf("Pheno validated reports=%d",len(reports)) } else { log.Print("Pheno feed check failed (network or validation)") }
		mx.Unlock()
		win.Post(hwnd,WM_REPORT_UPDATED,0,0)
		if err!=nil { failures=min(failures+1,4) } else { failures=0 }
		time.Sleep(swarmfeed.PollDelay(time.Duration(feed.PollSeconds)*time.Second,failures))
	}
}
