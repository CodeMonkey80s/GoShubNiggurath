package game

import (
	"math"

	"github.com/veandco/go-sdl2/sdl"
)

// hudHealthGlyph and hudActionGlyph are the CP437 glyphs used for the health
// (hearts) and action-point (sun) bars. Both live in the atlas's control
// graphics row and blit with a transparent background.
const (
	hudHealthGlyph = '♥'
	hudActionGlyph = '♪'
)

// defaultHudTint is used when hud_tint is not set: 70% black, matching the
// default overlay tint.
var defaultHudTint = sdl.Color{R: 0, G: 0, B: 0, A: 179}

// hudMode selects how the HUD is laid out along the bottom row.
type hudMode int

const (
	// hudCentered draws the two bars together, centered.
	hudCentered hudMode = iota
	// hudSplit draws health on the left edge and actions on the right edge.
	hudSplit
	// hudHealthCentered centers health and draws actions immediately after it.
	hudHealthCentered
)

// parseHudMode maps the configured hud_mode string to a hudMode. Any value
// other than "split" or "health_centered" selects the centered layout.
func parseHudMode(s string) hudMode {
	switch s {
	case "split":
		return hudSplit
	case "health_centered":
		return hudHealthCentered
	default:
		return hudCentered
	}
}

// hudRow is the tile row the HUD occupies, flush with the bottom of the
// viewport.
const hudRow = viewportRows - 2

// drawHUD renders the player's health and action points on the bottom row of
// the viewport. A full-width tint strip is filled first so the vitals stay
// readable over the map tiles beneath, its alpha controlled by hud_tint.
func (g *Game) drawHUD() error {
	row := float64(hudRow)

	strip := sdl.Rect{
		Y: (int32(hudRow) * g.font.cellHeight) - g.font.cellHeight,
		W: viewportCols * g.font.cellWidth,
		H: g.font.cellHeight * 3,
	}
	if err := g.renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		return err
	}
	if err := g.renderer.SetDrawColor(g.hudTint.R, g.hudTint.G, g.hudTint.B, g.hudTint.A); err != nil {
		return err
	}
	if err := g.renderer.FillRect(&strip); err != nil {
		return err
	}
	if err := g.renderer.SetDrawBlendMode(sdl.BLENDMODE_NONE); err != nil {
		return err
	}

	switch g.hud {
	case hudSplit:
		return g.drawHUDSplit(row)
	case hudHealthCentered:
		return g.drawHUDHealthCentered(row)
	default:
		return g.drawHUDCentered(row)
	}
}

// drawHUDCentered draws the health and action bars side by side, centered on
// the bottom row.
func (g *Game) drawHUDCentered(row float64) error {
	hpWidth := float64(g.hudBarWidth(g.player.HP, g.player.MaxHP))
	apWidth := float64(g.hudBarWidth(g.player.AP, g.player.MaxAP))
	// One empty tile separates the two bars.
	total := hpWidth + 1 + apWidth
	x := float64(viewportCols-total) / 2

	if err := g.drawVitalsBar(x, row, g.player.HP, g.player.MaxHP, hudHealthGlyph,
		g.themeColors[themeHealth], g.themeColors[themeHealthShade]); err != nil {
		return err
	}
	return g.drawVitalsBar(x+hpWidth+1, row, g.player.AP, g.player.MaxAP, hudActionGlyph,
		g.themeColors[themeAction], g.themeColors[themeActionShade])
}

// drawHUDSplit draws health flush left and actions flush right, each inset by
// one tile from the viewport edge.
func (g *Game) drawHUDSplit(row float64) error {
	const margin = 1.0

	if err := g.drawVitalsBar(margin, row, g.player.HP, g.player.MaxHP, hudHealthGlyph,
		g.themeColors[themeHealth], g.themeColors[themeHealthShade]); err != nil {
		return err
	}

	apX := float64(viewportCols) - margin - float64(g.hudBarWidth(g.player.AP, g.player.MaxAP))
	return g.drawVitalsBar(apX, row, g.player.AP, g.player.MaxAP, hudActionGlyph,
		g.themeColors[themeAction], g.themeColors[themeActionShade])
}

// drawHUDHealthCentered centers health on the bottom row and draws actions
// immediately after the last health glyph, separated by one tile.
func (g *Game) drawHUDHealthCentered(row float64) error {
	hpWidth := float64(g.hudBarWidth(g.player.HP, g.player.MaxHP))
	hpX := float64(viewportCols-hpWidth) / 2
	if err := g.drawVitalsBar(hpX, row, g.player.HP, g.player.MaxHP, hudHealthGlyph,
		g.themeColors[themeHealth], g.themeColors[themeHealthShade]); err != nil {
		return err
	}

	apX := hpX + hpWidth + 1
	return g.drawVitalsBar(apX, row, g.player.AP, g.player.MaxAP, hudActionGlyph,
		g.themeColors[themeAction], g.themeColors[themeActionShade])
}

// hudBarWidth returns how many glyphs a vitals bar occupies. When only current
// values are shown it is the current amount; otherwise the full maximum.
func (g *Game) hudBarWidth(current, max int) int {
	if g.cfg.OptionHudCurrentOnly {
		return current
	}
	return max
}

// drawVitalsBar renders a vitals bar as max shadowy glyphs with the first
// current glyphs recolored bright on top of them. When only current values are
// shown, just the bright glyphs are drawn.
func (g *Game) drawVitalsBar(x, row float64, current, max int, glyph rune, bright, shadow sdl.Color) error {
	if !g.cfg.OptionHudCurrentOnly {
		for i := 0; i < max; i++ {
			if err := g.blitGlyphAt(x+float64(i), row, glyph, shadow); err != nil {
				return err
			}
		}
	}
	for i := 0; i < current; i++ {
		if err := g.blitGlyphAt(x+float64(i), row, glyph, bright); err != nil {
			return err
		}
	}
	return nil
}

// blitGlyphAt blits a single glyph at tile coordinates (x, row) tinted with
// fg, leaving the background transparent.
func (g *Game) blitGlyphAt(x, row float64, glyph rune, fg sdl.Color) error {
	dest := sdl.Rect{
		X: int32(math.Round(x * float64(g.font.cellWidth))),
		Y: int32(math.Round(row * float64(g.font.cellHeight))),
		W: g.font.cellWidth,
		H: g.font.cellHeight,
	}
	return g.blitGlyph(dest, glyph, fg)
}
