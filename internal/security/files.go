package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// PlainPath rejects relative/remote paths, symbolic links, junctions and other reparse points along the path.
func PlainPath(p string) error {
	if !filepath.IsAbs(p) || strings.HasPrefix(p, `\\`) {
		return fmt.Errorf("expected local absolute path")
	}
	p = filepath.Clean(p)
	for {
		i, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if i.Mode()&os.ModeSymlink != 0 || reparse(p) {
			return fmt.Errorf("linked or redirected path rejected")
		}
		parent := filepath.Dir(p)
		if parent == p {
			return nil
		}
		p = parent
	}
}
func ReadBounded(p string, n int64) ([]byte, error) {
	if e := PlainPath(p); e != nil {
		return nil, e
	}
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	i, e := f.Stat()
	if e != nil || !i.Mode().IsRegular() || i.Size() > n {
		return nil, fmt.Errorf("unexpected file type or size")
	}
	b, e := io.ReadAll(io.LimitReader(f, n+1))
	if int64(len(b)) > n {
		return nil, fmt.Errorf("file too large")
	}
	return b, e
}
func VerifyFile(p, want string, max int64) error {
	if len(want) != 64 {
		return fmt.Errorf("no trusted digest")
	}
	b, e := ReadBounded(p, max)
	if e != nil {
		return e
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != want {
		return fmt.Errorf("integrity verification failed")
	}
	return nil
}
