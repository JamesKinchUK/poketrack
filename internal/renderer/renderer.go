// Package renderer edits only the verified PokeMMO graphics API property.
package renderer

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"pokemmo-companion/internal/security"
	"regexp"
	"strings"
)

var lineRE = regexp.MustCompile(`(?m)^([\t ]*client\.graphics\.graphics_api[\t ]*=[\t ]*)([^\r\n]*)(\r?)$`)
var keyRE = regexp.MustCompile(`(?m)^[\t ]*client\.graphics\.graphics_api(?:[\t :=]|\r?$)`)

// Inspect preserves the original bytes; unusual or duplicate declarations fail closed.
func Inspect(data []byte) (string, []byte, error) {
	body := data
	offset := 0
	if bytes.HasPrefix(body, []byte{0xef, 0xbb, 0xbf}) {
		body = body[3:]
		offset = 3
	}
	if bytes.IndexByte(body, 0) >= 0 {
		return "", nil, errors.New("unsupported config encoding")
	}
	matches := lineRE.FindAllSubmatchIndex(body, -1)
	if len(matches) != 1 || len(keyRE.FindAllIndex(body, -1)) != 1 {
		return "", nil, errors.New("expected exactly one graphics API property")
	}
	m := matches[0]
	if m[0] > 0 {
		prev := bytes.TrimSuffix(body[:m[0]-1], []byte("\r"))
		n := 0
		for i := len(prev) - 1; i >= 0 && prev[i] == '\\'; i-- {
			n++
		}
		if n%2 != 0 {
			return "", nil, errors.New("graphics API property is continued from another line")
		}
	}
	raw := string(body[m[4]:m[5]])
	value := strings.TrimRight(raw, " \t")
	suffix := raw[len(value):]
	if !strings.EqualFold(value, "OpenGL") && !strings.EqualFold(value, "ANGLE") {
		return "", nil, fmt.Errorf("unrecognized graphics API: %q", value)
	}
	if strings.EqualFold(value, "ANGLE") {
		return "ANGLE", data, nil
	}
	result := make([]byte, 0, len(data)+5)
	result = append(result, data[:offset+m[4]]...)
	result = append(result, []byte("ANGLE"+suffix)...)
	result = append(result, data[offset+m[5]:]...)
	return "OpenGL", result, nil
}

// Resolve refuses to guess when both the install and VirtualStore copies exist.
func Resolve(game, local string) (string, error) {
	direct := filepath.Join(filepath.Dir(game), "config", "main.properties")
	candidates := []string{direct}
	if local != "" {
		vol := filepath.VolumeName(direct)
		tail := strings.TrimLeft(strings.TrimPrefix(direct, vol), `/\`)
		if vol != "" && len(vol) == 2 && vol[1] == ':' {
			candidates = append(candidates, filepath.Join(local, "VirtualStore", tail))
		}
	}
	found := ""
	for _, p := range candidates {
		i, e := os.Lstat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		if !i.Mode().IsRegular() || security.PlainPath(p) != nil {
			return "", fmt.Errorf("not a regular config file: %s", p)
		}
		if found != "" {
			return "", errors.New("multiple config copies found; switch inside PokeMMO instead")
		}
		found = p
	}
	if found == "" {
		return "", errors.New("config/main.properties not found")
	}
	return found, nil
}
func Read(path string) ([]byte, error) { return security.ReadBounded(path, 2<<20) }

// Switch creates a unique exact backup before replacing the file, never writes
// through an open file in place, and refuses a concurrently changed config.
func Switch(path string, expected []byte) (backup string, err error) {
	original, e := Read(path)
	if e != nil {
		return "", e
	}
	if !bytes.Equal(expected, original) {
		return "", errors.New("config changed; try again with PokeMMO closed")
	}
	mode, next, e := Inspect(original)
	if e != nil {
		return "", e
	}
	if mode == "ANGLE" {
		return "", nil
	}
	info, e := os.Stat(path)
	if e != nil {
		return "", e
	}
	write := func(pattern string, data []byte) (name string, err error) {
		f, e := os.CreateTemp(filepath.Dir(path), pattern)
		if e != nil {
			return "", e
		}
		name = f.Name()
		defer func() {
			if err != nil {
				_ = os.Remove(name)
			}
		}()
		if e = f.Chmod(info.Mode().Perm()); e != nil {
			f.Close()
			return name, e
		}
		if _, e = f.Write(data); e != nil {
			f.Close()
			return name, e
		}
		if e = f.Sync(); e != nil {
			f.Close()
			return name, e
		}
		return name, f.Close()
	}
	backup, e = write("main.properties.companion-backup-*", original)
	if e != nil {
		return "", e
	}
	temp, e := write("main.properties.companion-tmp-*", next)
	if e != nil {
		return backup, e
	}
	defer os.Remove(temp)
	current, e := Read(path)
	if e != nil {
		return backup, e
	}
	latest, statErr := os.Stat(path)
	if statErr != nil || !os.SameFile(info, latest) || !bytes.Equal(current, original) {
		return backup, errors.New("config changed during backup; no replacement made")
	}
	if e = security.PlainPath(path); e != nil {
		return backup, e
	}
	if e = os.Rename(temp, path); e != nil {
		return backup, e
	}
	verified, e := Read(path)
	if e != nil {
		return backup, e
	}
	if !bytes.Equal(verified, next) {
		return backup, errors.New("config verification failed after replacement; backup retained")
	}
	return backup, nil
}
