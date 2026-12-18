package game

import (
	"log/slog"
	"unicode/utf8"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// Theme color names. These match the theme_* keys in config.toml and are the
// names usable in rich-text color tags.
const (
	themePrimary        = "theme_primary"
	themePrimaryShade   = "theme_primary_shade"
	themeSecondary      = "theme_secondary"
	themeSecondaryShade = "theme_secondary_shade"
	themeTetrary        = "theme_tetrary"
	themeTetraryShade   = "theme_tetrary_shade"

	themeHealth       = "theme_health"
	themeHealthShade  = "theme_health_shade"
	themeAbility      = "theme_ability"
	themeAbilityShade = "theme_ability_shade"
	themeAction       = "theme_action"
	themeActionShade  = "theme_action_shade"
)

// Default theme colors, used when a theme_* value is empty or invalid. They
// reproduce the original look: white body, grey separator, orange title
// accent and blood-red death accent. Health, ability and action HUD elements
// add bright and shadowy shades.
var (
	colorGrey          = sdl.Color{R: 128, G: 128, B: 128, A: 255}
	colorOrange        = sdl.Color{R: 255, G: 127, B: 0, A: 255}
	colorBloodRed      = sdl.Color{R: 138, G: 7, B: 7, A: 255}
	colorTetrary       = sdl.Color{R: 68, G: 68, B: 68, A: 255}
	colorTetraryShade  = sdl.Color{R: 17, G: 17, B: 17, A: 255}
	colorBrightBlood   = sdl.Color{R: 255, G: 48, B: 48, A: 255}
	colorShadowBlood   = sdl.Color{R: 90, G: 13, B: 13, A: 255}
	colorBrightAbility = sdl.Color{R: 255, G: 238, B: 238, A: 255}
	colorShadowAbility = sdl.Color{R: 204, G: 187, B: 187, A: 255}
	colorBrightBlue    = sdl.Color{R: 51, G: 153, B: 255, A: 255}
	colorShadowBlue    = sdl.Color{R: 13, G: 42, B: 90, A: 255}
)

// buildThemeColors resolves the configured theme_* colors into an sdl.Color map
// keyed by their tag name. Empty or invalid values fall back to the defaults.
func buildThemeColors(cfg *config.Config, logger *slog.Logger) map[string]sdl.Color {
	if cfg == nil {
		cfg = &config.Config{}
	}
	return map[string]sdl.Color{
		themePrimary:        themeColor(cfg.ThemePrimary, colorWhite, themePrimary, logger),
		themePrimaryShade:   themeColor(cfg.ThemePrimaryShade, colorGrey, themePrimaryShade, logger),
		themeSecondary:      themeColor(cfg.ThemeSecondary, colorOrange, themeSecondary, logger),
		themeSecondaryShade: themeColor(cfg.ThemeSecondaryShade, colorBloodRed, themeSecondaryShade, logger),
		themeTetrary:        themeColor(cfg.ThemeTetrary, colorTetrary, themeTetrary, logger),
		themeTetraryShade:   themeColor(cfg.ThemeTetraryShade, colorTetraryShade, themeTetraryShade, logger),
		themeHealth:         themeColor(cfg.ThemeHealth, colorBrightBlood, themeHealth, logger),
		themeHealthShade:    themeColor(cfg.ThemeHealthShade, colorShadowBlood, themeHealthShade, logger),
		themeAbility:        themeColor(cfg.ThemeAbility, colorBrightAbility, themeAbility, logger),
		themeAbilityShade:   themeColor(cfg.ThemeAbilityShade, colorShadowAbility, themeAbilityShade, logger),
		themeAction:         themeColor(cfg.ThemeAction, colorBrightBlue, themeAction, logger),
		themeActionShade:    themeColor(cfg.ThemeActionShade, colorShadowBlue, themeActionShade, logger),
	}
}

// themeColor parses a single configured theme color, warning and falling back
// to fallback when the value is empty or invalid.
func themeColor(hex string, fallback sdl.Color, name string, logger *slog.Logger) sdl.Color {
	return colorOption(logger, name, hex, fallback)
}

// richTextSegment is one contiguous run of text sharing a single color.
type richTextSegment struct {
	color sdl.Color
	text  string
}

// parseRichText splits a formatted string into colored segments.
//
// Format: {name} colors the text that follows until the next tag. Text before
// any tag uses defaultColor. An unknown name falls back to defaultColor; a
// stray '}' or an unterminated '{' is rendered literally.
func parseRichText(text string, defaultColor sdl.Color, resolve func(string) (sdl.Color, bool)) []richTextSegment {
	var segments []richTextSegment
	current := defaultColor
	var buf []rune

	flush := func() {
		if len(buf) == 0 {
			return
		}
		segments = append(segments, richTextSegment{color: current, text: string(buf)})
		buf = nil
	}

	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		switch r {
		case '{':
			end := -1
			for j := i + 1; j < len(text); j++ {
				if text[j] == '}' {
					end = j
					break
				}
			}
			if end < 0 {
				buf = append(buf, '{')
				i += size
				continue
			}
			flush()
			if c, ok := resolve(text[i+1 : end]); ok {
				current = c
			} else {
				current = defaultColor
			}
			i = end + 1
		case '}':
			buf = append(buf, '}')
			i += size
		default:
			buf = append(buf, r)
			i += size
		}
	}
	flush()

	return segments
}

// resolveTextColor maps a theme color name to its configured color.
func (g *Game) resolveTextColor(name string) (sdl.Color, bool) {
	c, ok := g.themeColors[name]
	return c, ok
}

// drawRichTextFixedWidth renders a formatted string using width cells as the
// centering width. This keeps partially typed text anchored where the final
// text will sit instead of shifting as characters are added.
func (g *Game) drawRichTextFixedWidth(text string, width int) error {
	segments := parseRichText(text, g.themeColors[themePrimary], g.resolveTextColor)
	return g.drawRichTextSegments(segments, width)
}

// drawRichTextRowAlpha renders a formatted string starting at column x on the
// given tile row with the glyphs faded to alpha.
func (g *Game) drawRichTextRowAlpha(text string, x, row float64, alpha uint8) error {
	segments := parseRichText(text, g.themeColors[themePrimary], g.resolveTextColor)
	return g.drawSegmentsRowAlpha(segments, x, row, alpha)
}

// drawSegmentsRowAlpha renders pre-parsed rich-text segments starting at
// column x on the given tile row with the glyphs faded to alpha.
func (g *Game) drawSegmentsRowAlpha(segments []richTextSegment, x, row float64, alpha uint8) error {
	for _, s := range segments {
		if err := g.drawTextRowAlpha(s.text, x, row, s.color, alpha); err != nil {
			return err
		}
		x += float64(utf8.RuneCountInString(s.text))
	}
	return nil
}

// drawRichTextBlockAlpha renders multiple rich-text lines as one centered block
// with the glyphs faded to alpha. Lines share a common left edge and are laid
// out using the widest line, so internal ASCII-art alignment is preserved
// across rows.
func (g *Game) drawRichTextBlockAlpha(lines []string, alpha uint8) error {
	segmentsByLine := make([][]richTextSegment, len(lines))
	maxWidth := 0

	for i, line := range lines {
		segments := parseRichText(line, g.themeColors[themePrimary], g.resolveTextColor)
		segmentsByLine[i] = segments
		lineWidth := 0
		for _, s := range segments {
			lineWidth += utf8.RuneCountInString(s.text)
		}
		if lineWidth > maxWidth {
			maxWidth = lineWidth
		}
	}

	startX := float64(viewportCols-maxWidth) / 2
	startRow := float64(viewportRows-len(lines)) / 2
	for i, segments := range segmentsByLine {
		if err := g.drawSegmentsRowAlpha(segments, startX, startRow+float64(i), alpha); err != nil {
			return err
		}
	}
	return nil
}

// drawRichTextSegments renders pre-parsed rich-text segments centered using
// width cells as the layout width.
func (g *Game) drawRichTextSegments(segments []richTextSegment, width int) error {
	x := float64(viewportCols-width) / 2
	return g.drawSegmentsRowAlpha(segments, x, float64(viewportRows)/2, 255)
}
