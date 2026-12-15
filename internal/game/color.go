package game

import (
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"

	"github.com/veandco/go-sdl2/sdl"
)

// resolveTint parses a configured tint, returning fallback when the setting is
// empty or invalid.
func resolveTint(logger *slog.Logger, value string, fallback sdl.Color, name string) sdl.Color {
	if value == "" {
		return fallback
	}
	c, err := parseHexColorRGBA(value)
	if err != nil {
		logger.Warn("invalid tint, using fallback", "setting", name, "value", value, "error", err)
		return fallback
	}
	return c
}

// parseHexColor converts a "#rrggbb" string into an opaque sdl.Color.
func parseHexColor(s string) (sdl.Color, error) {
	s = strings.TrimPrefix(s, "#")
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 3 {
		return sdl.Color{}, fmt.Errorf("invalid hex color %q", s)
	}
	return sdl.Color{R: b[0], G: b[1], B: b[2], A: 255}, nil
}

// parseHexColorRGBA converts a "#rrggbb" or "#rrggbbaa" string, or a CSS/X11
// color name such as "red", into an sdl.Color. When no alpha is given it is
// opaque.
func parseHexColorRGBA(s string) (sdl.Color, error) {
	trimmed := strings.TrimSpace(s)
	if c, ok := namedColors[strings.ToLower(trimmed)]; ok {
		return c, nil
	}
	trimmed = strings.TrimPrefix(trimmed, "#")
	b, err := hex.DecodeString(trimmed)
	if err != nil {
		return sdl.Color{}, fmt.Errorf("invalid color %q", s)
	}
	switch len(b) {
	case 3:
		return sdl.Color{R: b[0], G: b[1], B: b[2], A: 255}, nil
	case 4:
		return sdl.Color{R: b[0], G: b[1], B: b[2], A: b[3]}, nil
	default:
		return sdl.Color{}, fmt.Errorf("invalid color %q: want #rrggbb, #rrggbbaa, or a color name", s)
	}
}
