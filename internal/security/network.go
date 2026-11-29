package security

import (
	"fmt"
	"net/http"
	"regexp"
	"net/url"
	"strings"
	"time"
)

const FeedURL = "https://docs.google.com/document/d/1r7-6-wBPoseczLfwVFd3UelNkTKCSQuaCZfSp1C8Sdw/export?format=txt"

var exportHost = regexp.MustCompile(`^doc-[a-z0-9]+(?:-[a-z0-9]+)*-(docs|docstext)\.googleusercontent\.compackage security

import (
	"fmt"
	"net/http"
	"regexp"
	"net/url"
	"strings"
	"time"
)

const FeedURL = "https://docs.google.com/document/d/1r7-6-wBPoseczLfwVFd3UelNkTKCSQuaCZfSp1C8Sdw/export?format=txt"

)

// Only the fixed public document and Google document export hosts are accepted.
func AllowedFeed(u *url.URL, initial bool) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Opaque != "" || u.Fragment != "" || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	if initial {
		return u.String() == FeedURL
	}
	h := strings.ToLower(u.Hostname())
	if h == "docs.google.com" {
		return u.String() == FeedURL
	}
	// Google exports redirect to document-specific, temporary hosts. Never accept arbitrary Google subdomains.
	return h == "docs.googleusercontent.com" || exportHost.MatchString(h)
}
func FeedClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second, Transport: guardTransport{base: &http.Transport{Proxy: http.ProxyFromEnvironment, MaxResponseHeaderBytes: 64 << 10, ResponseHeaderTimeout: 10 * time.Second, IdleConnTimeout: 30 * time.Second}}, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return fmt.Errorf("feed redirect limit reached")
		}
		if !AllowedFeed(req.URL, false) {
			return fmt.Errorf("feed redirect destination rejected (host=%s)", diagnosticHost(req.URL))
		}
		req.Header.Del("Referer")
		return nil
	}}
}

// Never include the URL path, query, userinfo or response body in diagnostics.
func diagnosticHost(u *url.URL) string {
	if u == nil { return "none" }
	h := strings.ToLower(u.Hostname())
	if h == "docs.google.com" || h == "docs.googleusercontent.com" || exportHost.MatchString(h) { return h }
	return "unapproved"
}

type guardTransport struct{ base http.RoundTripper }

func (g guardTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if !AllowedFeed(r.URL, false) || r.Method != "GET" {
		return nil, fmt.Errorf("feed request rejected")
	}
	return g.base.RoundTrip(r)
}
