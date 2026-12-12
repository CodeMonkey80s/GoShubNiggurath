package game

import (
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/veandco/go-sdl2/sdl"
)

// parseHexColor converts a "#rrggbb" string into an opaque sdl.Color.
func parseHexColor(s string) (sdl.Color, error) {
	s = strings.TrimPrefix(s, "#")
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 3 {
		return sdl.Color{}, fmt.Errorf("invalid hex color %q", s)
	}
	return sdl.Color{R: b[0], G: b[1], B: b[2], A: 255}, nil
}

// parseHexColorRGBA converts a "#rrggbb" or "#rrggbbaa" string into an
// sdl.Color. When no alpha is given it is opaque.
func parseHexColorRGBA(s string) (sdl.Color, error) {
	s = strings.TrimPrefix(s, "#")
	b, err := hex.DecodeString(s)
	if err != nil {
		return sdl.Color{}, fmt.Errorf("invalid hex color %q", s)
	}
	switch len(b) {
	case 3:
		return sdl.Color{R: b[0], G: b[1], B: b[2], A: 255}, nil
	case 4:
		return sdl.Color{R: b[0], G: b[1], B: b[2], A: b[3]}, nil
	default:
		return sdl.Color{}, fmt.Errorf("invalid hex color %q: want #rrggbb or #rrggbbaa", s)
	}
}
