package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

// hitFlashDuration is how long a monster stays tinted bloody red after a hit.
const hitFlashDuration = 200 * time.Millisecond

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
	energy turnMeter

	// Animation state, matching Player. x/y always hold the destination tile;
	// the sprite is interpolated from (fromX, fromY) over speed.
	fromX, fromY int
	elapsed      time.Duration
	speed        time.Duration
	animating    bool

	// Bump state, matching Player. A blocked move or attack pushes the sprite
	// toward (bumpDX, bumpDY) and springs back without changing x/y.
	bumpDX, bumpDY int
	bumpElapsed    time.Duration
	bumpSpeed      time.Duration
	bumping        bool

	// Teleport fade state, matching Player. While teleporting, the monster
	// logically occupies x/y but renders at (teleportFromX, teleportFromY)
	// fading out, then at x/y fading in.
	teleporting                  bool
	teleportFromX, teleportFromY int
	teleportElapsed              time.Duration

	// AI state. target is the cell the monster is moving toward; hasTarget is
	// false until one is chosen. pursuing is true while the monster currently
	// sees and chases the player. lastTeleportTurn records the game turn of
	// the monster's most recent teleport, used by the Mindflyer's cooldown.
	target           pos
	hasTarget        bool
	pursuing         bool
	lastTeleportTurn int

	// Caustic AI state. nextWanderTurn is the first game turn on which the
	// Caustic may pick a new wander destination while awaiting; nextShotTurn
	// is the first turn on which it may fire again.
	nextWanderTurn int
	nextShotTurn   int

	color  sdl.Color
	hitFor time.Duration // remaining hit-flash time

	// bloodiedUntil is the first turn on which a monster at 1 HP is no longer
	// bright red. Reset when an attack leaves it with 1 HP.
	bloodiedUntil int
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
		def:              def,
		x:                x,
		y:                y,
		fromX:            x,
		fromY:            y,
		hp:               def.HP,
		energy:           newTurnMeter(def.Speed),
		speed:            moveDuration,
		bumpSpeed:        bumpDuration,
		color:            color,
		lastTeleportTurn: g.turn,
	}
	if def.Name == causticName {
		m.nextWanderTurn = g.turn + causticAwaitTurns
	}
	g.monsters = append(g.monsters, m)
	g.monsterPos[pos{x: x, y: y}] = m
	return m
}

// preyGlyph returns the single-digit health glyph shown for a monster under
// prey vision. Current monsters never have more than 9 HP; out-of-range values
// fall back to '?'.
func preyGlyph(hp int) rune {
	if hp < 1 || hp > 9 {
		return '?'
	}
	return '0' + rune(hp)
}

// attackMonster applies one point of damage to the monster: it flashes bloody
// red, a floating red "1" rises off it, and it dies when its HP reaches zero.
// A monster left with 1 HP turns bright red for bloodiedTurns and splashes
// blood on its tile; a killed monster leaves a corpse and splashes blood on
// its tile and cardinal neighbours.
func (g *Game) attackMonster(m *monster) {
	m.hp--
	m.hitFor = hitFlashDuration
	g.spawnFloater(m.x, m.y, "1", g.bloodBrightColor())

	switch {
	case m.hp <= 0:
		g.killMonster(m)
	case m.hp == 1:
		// Player attacks resolve before advanceTurn increments g.turn, so the
		// hit belongs to the upcoming turn.
		if !g.bloodDisabled {
			m.bloodiedUntil = g.turn + 1 + bloodiedTurns
		}
		g.splashBlood(m.x, m.y)
	}
}

// killMonster kills a monster immediately, leaving a corpse and splashing
// blood around its tile.
func (g *Game) killMonster(m *monster) {
	g.placeCorpse(m.x, m.y)
	g.splashBloodCross(m.x, m.y)
	g.removeMonster(m)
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

// moveMonsterTo slides a monster one step to step and updates its map
// occupancy immediately, mirroring Player movement.
func (g *Game) moveMonsterTo(m *monster, step pos) {
	m.fromX, m.fromY = m.x, m.y
	m.x, m.y = step.x, step.y
	m.elapsed = 0
	m.animating = true
	delete(g.monsterPos, pos{x: m.fromX, y: m.fromY})
	g.monsterPos[pos{x: m.x, y: m.y}] = m
}

// moving reports whether a slide is still in progress.
func (m *monster) moving() bool {
	return m.animating
}

// bump starts the bump animation toward (dx, dy), mirroring Player.bump.
func (m *monster) bump(dx, dy int) {
	m.bumpDX, m.bumpDY = dx, dy
	m.bumpElapsed = 0
	m.bumping = true
}

// update advances the monster's slide and bump animations by dt.
func (m *monster) update(dt time.Duration) {
	if m.animating {
		m.elapsed += dt
		if m.elapsed >= m.speed {
			m.animating = false
		}
	}
	if m.bumping {
		m.bumpElapsed += dt
		if m.bumpElapsed >= m.bumpSpeed {
			m.bumping = false
		}
	}
	if m.teleporting {
		m.teleportElapsed += dt
		if m.teleportElapsed >= 2*teleportFadeDuration {
			m.teleporting = false
			m.teleportElapsed = 0
		}
	}
}

// renderPosition returns the monster's position in tile space, interpolated
// during a slide, displaced during a bump, and swapped halfway through a
// teleport fade, matching Player.renderPosition.
func (m *monster) renderPosition() (float64, float64) {
	if m.teleporting {
		if m.teleportElapsed < teleportFadeDuration {
			return float64(m.teleportFromX), float64(m.teleportFromY)
		}
		return float64(m.x), float64(m.y)
	}

	if m.moving() {
		t := float64(m.elapsed) / float64(m.speed)
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		return float64(m.fromX) + float64(m.x-m.fromX)*t,
			float64(m.fromY) + float64(m.y-m.fromY)*t
	}

	if off := m.bumpOffset(); off != 0 {
		return float64(m.x) + float64(m.bumpDX)*off,
			float64(m.y) + float64(m.bumpDY)*off
	}

	return float64(m.x), float64(m.y)
}

// bumpOffset returns how far, in tile fractions, the sprite is displaced for
// the current bump phase (a half sine wave, matching Player.bumpOffset).
func (m *monster) bumpOffset() float64 {
	if !m.bumping {
		return 0
	}
	t := float64(m.bumpElapsed) / float64(m.bumpSpeed)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return bumpDistance * math.Sin(math.Pi*t)
}

// renderAlpha returns the monster's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (m *monster) renderAlpha() uint8 {
	if !m.teleporting {
		return 255
	}
	if m.teleportElapsed < teleportFadeDuration {
		t := float64(m.teleportElapsed) / float64(teleportFadeDuration)
		return uint8(math.Round(255 * (1 - t)))
	}
	t := float64(m.teleportElapsed-teleportFadeDuration) / float64(teleportFadeDuration)
	if t > 1 {
		t = 1
	}
	return uint8(math.Round(255 * t))
}

// drawMonster renders the monster glyph over its cell. While teleporting,
// sliding or bumping it blits transparently at the interpolated position, like
// the player; at rest a background fill masks any pod glyph beneath.
func (g *Game) drawMonster(m *monster) error {
	color := m.color
	glyph := '?'
	if m.def.Glyph != "" {
		glyph = []rune(m.def.Glyph)[0]
	}

	if g.preyVision {
		glyph = preyGlyph(m.hp)
		color = colorWhite
		if m.hp == 1 {
			color = g.bloodBrightColor()
		}
	} else if m.hitFor > 0 || g.isBloodied(m.bloodiedUntil) {
		color = g.bloodBrightColor()
	}

	if m.teleporting {
		fx, fy := m.renderPosition()
		dest := sdl.Rect{
			X: int32(math.Round(fx * float64(g.font.cellWidth))),
			Y: int32(math.Round(fy * float64(g.font.cellHeight))),
			W: g.font.cellWidth,
			H: g.font.cellHeight,
		}
		return g.blitGlyphAlpha(dest, glyph, color, m.renderAlpha())
	}

	if m.animating || m.bumping {
		fx, fy := m.renderPosition()
		dest := sdl.Rect{
			X: int32(math.Round(fx * float64(g.font.cellWidth))),
			Y: int32(math.Round(fy * float64(g.font.cellHeight))),
			W: g.font.cellWidth,
			H: g.font.cellHeight,
		}
		return g.blitGlyph(dest, glyph, color)
	}

	bg := colorBlack
	if tile, ok := g.tileAt(m.x, m.y); ok {
		bg = g.tileColor(tile.Bg, colorBlack)
	}
	if g.isBloody(m.x, m.y) {
		bg = g.bloodDimColor()
	}
	return g.drawGlyph(m.x, m.y, glyph, color, bg)
}
