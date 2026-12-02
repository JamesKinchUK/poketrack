package sprites

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"net/http"
	"time"
	"image/png"
	"path/filepath"
	"pokemmo-companion/internal/security"
	"pokemmo-companion/internal/species"
	"strconv"
	"strings"
	"unicode"
)

// Key normalizes ordinary Pokémon names to PokéAPI's resource names.
func Key(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.NewReplacer("♀", "-f", "♂", "-m", "é", "e", "’", "", "'", "", ".", "", ":", "").Replace(name)
	var b strings.Builder
	for _, c := range name {
		if c == '-' || unicode.IsSpace(c) {
			b.WriteByte('-')
		} else if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	k := strings.Trim(b.String(), "-")
	switch k {
	case "nidoran-female":
		return "nidoran-f"
	case "nidoran-male":
		return "nidoran-m"
	case "deoxys":
		return "deoxys-normal"
	case "wormadam":
		return "wormadam-plant"
	case "giratina":
		return "giratina-altered"
	case "shaymin":
		return "shaymin-land"
	case "basculin":
		return "basculin-red-striped"
	case "darmanitan":
		return "darmanitan-standard"
	case "tornadus", "thundurus", "landorus":
		return k + "-incarnate"
	case "keldeo":
		return "keldeo-ordinary"
	case "meloetta":
		return "meloetta-aria"
	}
	return k
}
func decode(b []byte) (image.Image, error) {
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 128 || cfg.Height > 128 {
		return nil, fmt.Errorf("invalid sprite size")
	}
	return png.Decode(bytes.NewReader(b))
}

// TrustedSprites is set at build time from a pinned source or reviewed local pack, never from a runtime mutable manifest.
var TrustedSprites string

// RemoteSprites is enabled only by a sprite-enabled candidate/release build.
var RemoteSprites string
const SourceRevision = "c0542f7c51215d9672439012838c99f520596cbd"
const sourceURL = "https://raw.githubusercontent.com/PokeAPI/sprites/" + SourceRevision + "/sprites/pokemon/versions/generation-v/black-white/"
const maxSpriteBytes = 512 << 10

func expectedSprite(name string) (string, string, error) {
	id := species.ID(name)
	if id < 1 || id > 649 {
		return "", "", fmt.Errorf("unknown species")
	}
	var hashes map[string]string
	if json.Unmarshal([]byte(TrustedSprites), &hashes) != nil {
		return "", "", fmt.Errorf("no verified sprite manifest")
	}
	key := strconv.Itoa(id)
	want := hashes[key]
	if len(want) != 64 {
		return "", "", fmt.Errorf("no verified sprite")
	}
	return key, want, nil
}
func verifiedDecode(b []byte, want string) (image.Image, error) {
	if len(b) > maxSpriteBytes {
		return nil, fmt.Errorf("sprite too large")
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != want {
		return nil, fmt.Errorf("sprite integrity check failed")
	}
	return decode(b)
}
func Load(dir, name string) (image.Image, error) {
	key, want, err := expectedSprite(name)
	if err != nil { return nil, err }
	b, err := security.ReadBounded(filepath.Join(dir, key+".png"), maxSpriteBytes)
	if err != nil { return nil, err }
	return verifiedDecode(b, want)
}

func noSpriteRedirect(_ *http.Request, _ []*http.Request) error {
	return fmt.Errorf("sprite redirect rejected")
}
var spriteClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		MaxResponseHeaderBytes: 64 << 10,
		ResponseHeaderTimeout: 10 * time.Second,
		IdleConnTimeout: 30 * time.Second,
		MaxConnsPerHost: 4,
	},
	CheckRedirect: noSpriteRedirect,
}
// Fetch only requests a fixed, revision-pinned PNG by local species ID.
// The bytes must match the build-bound SHA-256 before any PNG decoding.
func Fetch(name string) (image.Image, error) {
	if RemoteSprites != "true" {
		return nil, fmt.Errorf("remote sprites disabled")
	}
	key, want, err := expectedSprite(name)
	if err != nil { return nil, err }
	req, err := http.NewRequest(http.MethodGet, sourceURL+key+".png", nil)
	if err != nil { return nil, fmt.Errorf("sprite request creation failed") }
	req.Header.Set("Accept", "image/png")
	resp, err := spriteClient.Do(req)
	if err != nil { return nil, fmt.Errorf("sprite network request failed") }
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("sprite HTTP status %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxSpriteBytes+1))
	if err != nil { return nil, fmt.Errorf("sprite response read failed") }
	return verifiedDecode(b, want)
}
func Crop(img image.Image) image.Rectangle {
	r := img.Bounds()
	minX, minY, maxX, maxY := r.Max.X, r.Max.Y, r.Min.X, r.Min.Y
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a > 0 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x+1 > maxX {
					maxX = x + 1
				}
				if y+1 > maxY {
					maxY = y + 1
				}
			}
		}
	}
	if minX >= maxX || minY >= maxY {
		return r
	}
	return image.Rect(minX, minY, maxX, maxY)
}
