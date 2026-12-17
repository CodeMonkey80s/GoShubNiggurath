package game

import (
	"github.com/veandco/go-sdl2/sdl"
)

// corpseGlyph marks a tile holding a dead monster.
const corpseGlyph = '%'

// corpseBackgroundColor returns the background for a corpse tile: dim blood
// when blood visuals are enabled, or the tile's normal background when
// disabled.
func (g *Game) corpseBackgroundColor(x, y int) sdl.Color {
	if !g.bloodDisabled {
		return g.bloodDimColor()
	}
	if tile, ok := g.tileAt(x, y); ok {
		return g.tileColor(tile.Bg, colorBlack)
	}
	return colorBlack
}

// corpseColors returns the foreground and background for a corpse tile. The
// background stays the same for any number of corpses; only the corpse glyph
// brightens: dim blood red for a single corpse, bright blood red for a pile of
// two or more.
func (g *Game) corpseColors(x, y int) (sdl.Color, sdl.Color) {
	fg := g.bloodDimColor()
	if g.isCorpsePile(x, y) {
		fg = g.bloodBrightColor()
	}
	if g.isAcid(x, y) {
		fg = colorAcid
	}
	return fg, g.corpseBackgroundColor(x, y)
}

// placeCorpse adds a monster corpse to an in-bounds walkable tile, stacking
// onto any corpses already there. Non-walkable tiles such as pods and walls
// keep their own glyph and cannot hold consumable corpses.
func (g *Game) placeCorpse(x, y int) {
	tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsWalkable {
		return
	}
	if g.corpses == nil {
		g.corpses = make(map[pos]int)
	}
	g.corpses[pos{x: x, y: y}]++
}

// corpseCount returns the number of monster corpses on the cell (x, y).
func (g *Game) corpseCount(x, y int) int {
	return g.corpses[pos{x: x, y: y}]
}

// hasCorpse reports whether at least one monster corpse lies on the cell
// (x, y).
func (g *Game) hasCorpse(x, y int) bool {
	return g.corpseCount(x, y) > 0
}

// isCorpsePile reports whether two or more monster corpses are stacked on the
// cell (x, y).
func (g *Game) isCorpsePile(x, y int) bool {
	return g.corpseCount(x, y) >= 2
}
