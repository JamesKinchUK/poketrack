package sprites

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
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

// TrustedSprites is set at build time from a reviewed local pack, never from a network or mutable manifest.
var TrustedSprites string

func Load(dir, name string) (image.Image, error) {
	id := species.ID(name)
	if id == 0 {
		return nil, fmt.Errorf("unknown species")
	}
	var hashes map[string]string
	if json.Unmarshal([]byte(TrustedSprites), &hashes) != nil {
		return nil, fmt.Errorf("no verified local sprite pack")
	}
	key := strconv.Itoa(id)
	want := hashes[key]
	if len(want) != 64 {
		return nil, fmt.Errorf("no verified sprite")
	}
	p := filepath.Join(dir, key+".png")
	b, e := security.ReadBounded(p, 512<<10)
	if e != nil {
		return nil, e
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != want {
		return nil, fmt.Errorf("sprite integrity check failed")
	}
	return decode(b)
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
