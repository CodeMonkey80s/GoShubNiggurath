package game

import "github.com/veandco/go-sdl2/sdl"

const (
	// acidTurns is how many game turns an acid pool stays on the floor.
	acidTurns = 14
	// acidGlyph marks an acid pool, matching the floor glyph.
	acidGlyph = '.'
	// bloaterName identifies the Bloater among the monster definitions.
	bloaterName = "Bloater"
)

// colorAcid tints acid pools and corpses lying in them bright toxic green.
var colorAcid = sdl.Color{R: 158, G: 240, B: 26, A: 255}

// placeAcid puts an acid pool on (x, y) until acidTurns turns after hitTurn.
// Hitting the same tile again refreshes the existing pool instead of stacking.
func (g *Game) placeAcid(x, y, hitTurn int) {
	if _, ok := g.tileAt(x, y); !ok {
		return
	}
	if g.acid == nil {
		g.acid = make(map[pos]int)
	}
	g.playSound(soundCueAcidPlace)
	g.acid[pos{x: x, y: y}] = hitTurn + acidTurns
}

// isAcid reports whether (x, y) currently holds an acid pool.
func (g *Game) isAcid(x, y int) bool {
	until, ok := g.acid[pos{x: x, y: y}]
	return ok && g.turn < until
}

// pruneExpiredAcid deletes acid pools whose expiry turn has been reached.
func (g *Game) pruneExpiredAcid() {
	for p, until := range g.acid {
		if g.turn >= until {
			delete(g.acid, p)
		}
	}
}

// clearAcid removes any acid pool from (x, y).
func (g *Game) clearAcid(x, y int) {
	delete(g.acid, pos{x: x, y: y})
}

// triggerAcid damages the player for entering an acid pool attributed to
// hitTurn, then removes the pool. Monsters are unaffected and never call this.
func (g *Game) triggerAcid(x, y, hitTurn int) {
	if !g.isAcid(x, y) {
		return
	}
	g.playSound(soundCueAcidBurn)
	g.clearAcid(x, y)
	g.attackPlayerOnTurn(hitTurn, damageSourceAcid, nil)
}
