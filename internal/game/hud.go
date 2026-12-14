package game

import (
	"math"

	"github.com/veandco/go-sdl2/sdl"
)

// hudPointGlyph is the CP437 square glyph used for health and action-point
// bars. It lives in the atlas's extended glyph row and blits transparently.
const hudPointGlyph = '■'

// defaultHudTint is used when hud_tint is not set: 70% black, matching the
// default overlay tint.
var defaultHudTint = sdl.Color{R: 0, G: 0, B: 0, A: 179}

// hudRow is the tile row the HUD occupies, flush with the bottom of the
// viewport.
const hudRow = viewportRows - 2

// drawHUD renders the player's health, enabled abilities and action points on
// the bottom row of the viewport, as a single centered group:
//
//	■■■ 01 ■■■
//
// A full-width tint strip is filled first so the HUD stays readable over the
// map tiles beneath, its alpha controlled by hud_tint.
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

	abilities := g.enabledAbilities()
	hpWidth := g.player.MaxHP
	abWidth := len(abilities)
	apWidth := g.player.MaxAP

	// One empty tile separates each group.
	total := hpWidth + 1 + abWidth + 1 + apWidth
	x := float64(viewportCols-total) / 2

	if err := g.drawVitalsBar(x, row, g.player.HP, g.player.MaxHP, true,
		g.themeColors[themeHealth], g.themeColors[themeHealthShade]); err != nil {
		return err
	}

	x += float64(hpWidth + 1)
	if err := g.drawAbilities(x, row, abilities); err != nil {
		return err
	}

	x += float64(abWidth + 1)
	return g.drawVitalsBar(x, row, g.player.AP, g.player.MaxAP, false,
		g.themeColors[themeAction], g.themeColors[themeActionShade])
}

// enabledAbilities returns the player's enabled ability numbers in ascending
// order.
func (g *Game) enabledAbilities() []int {
	ids := make([]int, 0, abilityCount)
	for id := 0; id < abilityCount; id++ {
		if g.player.Abilities[id] {
			ids = append(ids, id)
		}
	}
	return ids
}

// drawAbilities renders each enabled ability on the HUD row, using either its
// assigned key or its ability number depending on option_hud_ability_keys. An
// ability is bright when usable with the current AP and shaded otherwise.
func (g *Game) drawAbilities(x, row float64, abilities []int) error {
	keys := g.cfg != nil && g.cfg.OptionHudAbilityKeys
	for i, id := range abilities {
		color := g.themeColors[themeAbilityShade]
		if abilityAvailable(id, g.player.AP, g.player.MaxAP) {
			color = g.themeColors[themeAbility]
		}
		if err := g.blitGlyphAt(x+float64(i), row, abilityGlyph(id, keys), color); err != nil {
			return err
		}
	}
	return nil
}

// abilityGlyph returns the glyph shown on the HUD for an ability: its assigned
// key when keys is true, otherwise its ability number.
func abilityGlyph(id int, keys bool) rune {
	if id < 0 || id >= abilityCount {
		return '?'
	}
	if keys {
		return abilityKeys[id]
	}
	return '0' + rune(id)
}

// abilityAvailable reports whether an ability is usable at the given action
// points. Mutate unlocks only at full AP; every other ability costs AP.
func abilityAvailable(id, ap, maxAP int) bool {
	if id == abilityMutate {
		return ap == maxAP
	}
	if id < 0 || id >= abilityCount {
		return false
	}
	return ap >= abilityCosts[id]
}

// drawVitalsBar renders a vitals bar as max shadowy squares with current
// squares recolored bright on top of them. When fromRight is true the current
// squares fill from the right end toward the left; otherwise they fill from
// the left end toward the right.
func (g *Game) drawVitalsBar(x, row float64, current, max int, fromRight bool, bright, shadow sdl.Color) error {
	if current < 0 {
		current = 0
	}
	if current > max {
		current = max
	}

	for i := 0; i < max; i++ {
		if err := g.blitGlyphAt(x+float64(i), row, hudPointGlyph, shadow); err != nil {
			return err
		}
	}
	start := 0
	if fromRight {
		start = max - current
	}
	for i := 0; i < current; i++ {
		if err := g.blitGlyphAt(x+float64(start+i), row, hudPointGlyph, bright); err != nil {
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
