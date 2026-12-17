package game

import (
	"unicode/utf8"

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

// upperHudHeight is the number of tile rows the upper HUD strip occupies at
// the top of the viewport, matching the bottom HUD strip's height.
const upperHudHeight = 3

// upperHudRow is the tile row the map name occupies, centered vertically in
// the upper HUD strip.
const upperHudRow = upperHudHeight / 2

// drawHUD renders the upper and bottom HUD strips.
func (g *Game) drawHUD() error {
	if err := g.drawUpperHUD(); err != nil {
		return err
	}
	return g.drawBottomHUD()
}

// drawUpperHUD renders the current map name centered horizontally and
// vertically in a three-row strip at the top of the viewport, over a
// full-width tint controlled by hud_tint.
func (g *Game) drawUpperHUD() error {
	strip := sdl.Rect{
		Y: 0,
		W: viewportCols * g.display.font.cellWidth,
		H: g.display.font.cellHeight * upperHudHeight,
	}
	if err := g.fillBlendedRect(strip, g.hudTint); err != nil {
		return err
	}
	if g.gameMap == nil {
		return nil
	}

	name := g.gameMap.Name
	x := float64(viewportCols-utf8.RuneCountInString(name)) / 2
	return g.drawTextRowAlpha(name, x, float64(upperHudRow), g.themeColors[themePrimary], 255)
}

// drawBottomHUD renders the player's health, enabled abilities and action
// points on the bottom row of the viewport, as a single centered group:
//
//	■■■ 01 ■■■
//
// A full-width tint strip is filled first so the HUD stays readable over the
// map tiles beneath, its alpha controlled by hud_tint.
func (g *Game) drawBottomHUD() error {
	row := float64(hudRow)

	strip := sdl.Rect{
		Y: (int32(hudRow) * g.display.font.cellHeight) - g.display.font.cellHeight,
		W: viewportCols * g.display.font.cellWidth,
		H: g.display.font.cellHeight * 3,
	}
	if err := g.fillBlendedRect(strip, g.hudTint); err != nil {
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
	for id := range abilityCount {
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
	return g.drawAbilitiesFor(x, row, abilities, g.player, keys)
}

// drawAbilitiesFor renders ability glyphs for a specific player state, using
// keys instead of numbers when keys is true.
func (g *Game) drawAbilitiesFor(x, row float64, abilities []int, p *Player, keys bool) error {
	for i, id := range abilities {
		color := g.themeColors[themeAbilityShade]
		if abilityAvailable(id, p) {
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

// abilityAvailable reports whether the player can afford an ability.
func abilityAvailable(id int, p *Player) bool {
	if p == nil || id < 0 || id >= abilityCount {
		return false
	}
	return p.AP >= abilityCost(id, p)
}

// drawVitalsBar renders a vitals bar as max shadowy squares with current
// squares recolored bright on top of them. When fromRight is true the current
// squares fill from the right end toward the left; otherwise they fill from
// the left end toward the right.
func (g *Game) drawVitalsBar(x, row float64, current, maxValue int, fromRight bool, bright, shadow sdl.Color) error {
	if current < 0 {
		current = 0
	}
	if current > maxValue {
		current = maxValue
	}

	for i := range maxValue {
		if err := g.blitGlyphAt(x+float64(i), row, hudPointGlyph, shadow); err != nil {
			return err
		}
	}
	start := 0
	if fromRight {
		start = maxValue - current
	}
	for i := range current {
		if err := g.blitGlyphAt(x+float64(start+i), row, hudPointGlyph, bright); err != nil {
			return err
		}
	}
	return nil
}

// blitGlyphAt blits a single glyph at tile coordinates (x, row) tinted with
// fg, leaving the background transparent.
func (g *Game) blitGlyphAt(x, row float64, glyph rune, fg sdl.Color) error {
	return g.blitGlyph(g.glyphDest(x, row), glyph, fg)
}
