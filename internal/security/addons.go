package security

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
)

// TrustedAddons is bound into the launcher at build time, not read from addon.json.
// Only reviewed add-ons whose executable hashes are recorded here may start.
var TrustedAddons string

type TrustedAddon struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Executable     string `json:"executable"`
	SHA256         string `json:"sha256"`
	DefaultEnabled bool   `json:"default_enabled"`
}

func Registry() []TrustedAddon {
	var a []TrustedAddon
	if json.Unmarshal([]byte(TrustedAddons), &a) != nil || len(a) > 20 {
		return nil
	}
	return a
}
func (a TrustedAddon) Verify(root string) error {
	if a.ID == "" || filepath.Base(a.ID) != a.ID || a.ID == ".." || a.ID == "." || strings.ContainsAny(a.ID, `:/\`) || filepath.Base(a.Executable) != a.Executable || strings.ContainsAny(a.Executable, `:/\`) || !strings.EqualFold(filepath.Ext(a.Executable), ".exe") {
		return fmt.Errorf("invalid trusted add-on path")
	}
	return VerifyFile(filepath.Join(root, a.ID, a.Executable), a.SHA256, 64<<20)
}
