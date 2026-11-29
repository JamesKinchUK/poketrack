package sprites

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestKey(t *testing.T) {
	for n, w := range map[string]string{"Farfetch’d": "farfetchd", "Mr. Mime": "mr-mime", "Nidoran♀": "nidoran-f", "Nidoran Male": "nidoran-m", "Metagross": "metagross", "Darmanitan": "darmanitan-standard"} {
		if k := Key(n); k != w {
			t.Errorf("%s: %s != %s", n, k, w)
		}
	}
}
func TestLocalSprites(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 96, 96))
	im.Set(4, 5, color.NRGBA{255, 0, 0, 255})
	if Crop(im) != image.Rect(4, 5, 5, 6) {
		t.Fatal("crop")
	}
	var b bytes.Buffer
	if e := png.Encode(&b, im); e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	p := filepath.Join(dir, "376.png")
	os.WriteFile(p, b.Bytes(), 0600)
	old := TrustedSprites
	defer func() { TrustedSprites = old }()
	TrustedSprites = ""
	if _, e := Load(dir, "Metagross"); e == nil {
		t.Fatal("unverified sprite accepted")
	}
	sum := sha256.Sum256(b.Bytes())
	TrustedSprites = fmt.Sprintf(`{"376":"%x"}`, sum)
	got, e := Load(dir, "Metagross")
	if e != nil || Crop(got) != Crop(im) {
		t.Fatal(e)
	}
	os.WriteFile(p, []byte("tampered"), 0600)
	if _, e = Load(dir, "Metagross"); e == nil {
		t.Fatal("tamper accepted")
	}
}

func TestRemoteSpriteGuards(t *testing.T) {
	if noSpriteRedirect(&http.Request{}, nil) == nil { t.Fatal("redirect accepted") }
	old := RemoteSprites
	defer func() { RemoteSprites = old }()
	RemoteSprites = ""
	if _, err := Fetch("Metagross"); err == nil { t.Fatal("remote fetch enabled by default") }
	RemoteSprites = "true"
	if _, err := Fetch("https://evil.example/"); err == nil { t.Fatal("invalid species accepted") }
	if _, err := verifiedDecode([]byte("not an image"), strings.Repeat("0",64)); err == nil { t.Fatal("hash mismatch accepted") }
	if _, err := verifiedDecode(make([]byte,maxSpriteBytes+1), ""); err == nil { t.Fatal("oversized accepted") }
}
