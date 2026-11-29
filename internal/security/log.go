package security

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

const logLimit = 1 << 20

var windowsPath = regexp.MustCompile(`(?i)[a-z]:\\+[^\r\n";]*`)
var urlText = regexp.MustCompile(`https?://[^\s"<>]+`)

func Redact(s string) string {
	if h, e := os.UserHomeDir(); e == nil && h != "" {
		s = strings.ReplaceAll(s, h, "<home>")
		s = strings.ReplaceAll(s, strings.ReplaceAll(h, `\`, `\\`), "<home>")
	}
	s = windowsPath.ReplaceAllString(s, "<path>")
	s = urlText.ReplaceAllString(s, "<url>")
	return s
}

type Log struct {
	mu   sync.Mutex
	path string
	f    *os.File
	n    int64
}

func NewLog(path string) *Log { return &Log{path: path} }
func (l *Log) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := len(p)
	if len(p) > 8192 {
		p = p[:8192]
	}
	p = []byte(Redact(string(p)))
	if l.f == nil {
		if e := PlainPath(filepath.Dir(l.path)); e != nil {
			return n, nil
		}
		if i, e := os.Lstat(l.path); e == nil {
			if !i.Mode().IsRegular() || reparse(l.path) {
				return n, nil
			}
			l.n = i.Size()
		}
		f, e := os.OpenFile(l.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if e != nil {
			return n, nil
		}
		l.f = f
	}
	if l.n+int64(len(p)) > logLimit {
		l.f.Close()
		l.f = nil
		old := l.path + ".1"
		if i, e := os.Lstat(old); e == nil && (!i.Mode().IsRegular() || reparse(old)) {
			return n, nil
		}
		_ = os.Remove(old)
		if e := os.Rename(l.path, old); e != nil {
			return n, nil
		}
		f, e := os.OpenFile(l.path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return n, nil
		}
		l.f = f
		l.n = 0
	}
	w, _ := l.f.Write(p)
	l.n += int64(w)
	return n, nil
}
func (l *Log) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		return l.f.Close()
	}
	return nil
}

var _ io.WriteCloser = (*Log)(nil)
