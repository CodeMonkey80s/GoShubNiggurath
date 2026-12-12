package game

import (
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

// energyPerAction is the energy an entity must accumulate before it can act.
// The player gains exactly this much per turn (a fixed 100% speed); monsters
// gain their configured Speed each turn, so a 200% monster acts twice per turn
// and a 50% monster acts once every two turns.
const energyPerAction = 100

// hitFlashDuration is how long a monster stays tinted bloody red after a hit.
const hitFlashDuration = 200 * time.Millisecond

// colorBloodyRed tints a monster on hit and colors the floating damage number.
var colorBloodyRed = sdl.Color{R: 201, G: 32, B: 39, A: 255}

// pos identifies a map cell.
type pos struct {
	x, y int
}

// monster is a live monster occupying a map cell.
type monster struct {
	def config.Monster
	// rule is the spawner that created this monster, used to decrement the
	// rule's alive count when the monster dies. It is nil for monsters that
	// did not come from a pod (none yet).
	rule *spawnRule

	x, y int
	hp   int

	// energy accumulates def.Speed each turn; the monster acts once it reaches
	// energyPerAction.
	energy int

	color  sdl.Color
	hitFor time.Duration // remaining hit-flash time
}

// monsterAt returns the monster occupying the cell (x, y), or nil.
func (g *Game) monsterAt(x, y int) *monster {
	return g.monsterPos[pos{x: x, y: y}]
}

// spawnMonster places a live monster of the given definition on the map and
// returns it.
func (g *Game) spawnMonster(def config.Monster, x, y int) *monster {
	color := colorWhite
	if c, err := parseHexColor(def.Fg); err == nil {
		color = c
	}

	m := &monster{
		def:   def,
		x:     x,
		y:     y,
		hp:    def.HP,
		color: color,
	}
	g.monsters = append(g.monsters, m)
	g.monsterPos[pos{x: x, y: y}] = m
	return m
}

// attackMonster applies one point of damage to the monster: it flashes bloody
// red, a floating red "1" rises off it, and it dies when its HP reaches zero.
func (g *Game) attackMonster(m *monster) {
	m.hp--
	m.hitFor = hitFlashDuration
	g.spawnFloater(m.x, m.y, "1", colorBloodyRed)

	if m.hp <= 0 {
		g.removeMonster(m)
	}
}

// removeMonster deletes a dead monster from the map and returns its cell to
// normal walkability.
func (g *Game) removeMonster(m *monster) {
	if m.rule != nil {
		m.rule.alive--
	}
	delete(g.monsterPos, pos{x: m.x, y: m.y})

	for i, mm := range g.monsters {
		if mm == m {
			g.monsters = append(g.monsters[:i], g.monsters[i+1:]...)
			return
		}
	}
}

// drawMonster renders the monster glyph over its cell. A background fill masks
// the pod glyph beneath so the monster reads as occupying the tile.
func (g *Game) drawMonster(m *monster) error {
	color := m.color
	if m.hitFor > 0 {
		color = colorBloodyRed
	}

	glyph := '?'
	if m.def.Glyph != "" {
		glyph = []rune(m.def.Glyph)[0]
	}

	return g.drawGlyph(m.x, m.y, glyph, color, colorBlack)
}
