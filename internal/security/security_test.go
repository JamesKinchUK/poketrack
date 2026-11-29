package security

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFeedDestinations(t *testing.T) {
	for _, s := range []string{FeedURL, "https://doc-abc-123-docs.googleusercontent.com/export/abc", "https://docs.googleusercontent.com/export/abc", "https://doc-0s-1k-docstext.googleusercontent.com/export/abc?token=sample"} {
		u, _ := url.Parse(s)
		if !AllowedFeed(u, false) {
			t.Fatal(s)
		}
	}
	for _, s := range []string{"http://docs.googleusercontent.com/export", "https://docs.google.com.evil.example/", "https://docs.googleusercontent.com.evil.example/", "https://doc-x.docs.googleusercontent.com/", "https://doc-x-docstext.googleusercontent.com.evil.example/", "https://doc-x-docstext.googleusercontent.com:444/", "https://evil-docstext.googleusercontent.com/", "https://doc-x-docstext.googleusercontent.com./", "https://user@docs.googleusercontent.com/", "https://docs.googleusercontent.com:444/", "https://127.0.0.1/", "file:///etc/passwd", "https://docs.google.com/document/d/wrong/export?format=txt"} {
		u, _ := url.Parse(s)
		if AllowedFeed(u, false) {
			t.Fatal(s)
		}
	}
}
func TestAddonIntegrity(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "swarm")
	os.Mkdir(dir, 0700)
	p := filepath.Join(dir, "tracker.exe")
	os.WriteFile(p, []byte("test"), 0600)
	a := TrustedAddon{ID: "swarm", Executable: "tracker.exe", SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte("test")))}
	if e := a.Verify(root); e != nil {
		t.Fatal(e)
	}
	os.WriteFile(p, []byte("tampered"), 0600)
	if a.Verify(root) == nil {
		t.Fatal("tampered accepted")
	}
	a.ID = ".."
	if a.Verify(root) == nil {
		t.Fatal("traversal accepted")
	}
	a.ID = "swarm"
	a.Executable = "tracker.exe:alternate"
	if a.Verify(root) == nil {
		t.Fatal("ADS accepted")
	}
}
func TestBoundedAndLinks(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "data")
	os.WriteFile(p, []byte("12345"), 0600)
	if _, e := ReadBounded(p, 4); e == nil {
		t.Fatal("oversized accepted")
	}
	l := filepath.Join(d, "link")
	if os.Symlink(p, l) == nil {
		if _, e := ReadBounded(l, 10); e == nil {
			t.Fatal("symlink accepted")
		}
	}
}
func TestLogLimits(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "log")
	l := NewLog(p)
	l.Write([]byte(`C:\Users\Sample\private.txt` + "\nhttps://example.com/private?q=token\n"))
	for i := 0; i < 150; i++ {
		l.Write([]byte(strings.Repeat("a", 8191) + "\n"))
	}
	l.Close()
	for _, f := range []string{p, p + ".1"} {
		b, e := os.ReadFile(f)
		if e != nil || len(b) > logLimit || strings.Contains(string(b), "Sample") || strings.Contains(string(b), "token") {
			t.Fatal(f, e, len(b))
		}
	}
}

func TestDiagnosticHost(t *testing.T) {
	for _, tc := range []struct{ raw, want string }{
		{"https://doc-0s-1k-docstext.googleusercontent.com/export?secret=private", "doc-0s-1k-docstext.googleusercontent.com"},
		{"https://private.example/secret", "unapproved"},
	} {
		u, err := url.Parse(tc.raw)
		if err != nil || diagnosticHost(u) != tc.want { t.Fatalf("unexpected diagnostic host: %v", err) }
	}
}
