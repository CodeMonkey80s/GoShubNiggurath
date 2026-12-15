package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

// hitFlashDuration is how long a monster stays tinted bloody red after a hit.
const hitFlashDuration = 200 * time.Millisecond

// Stunned-enemy presentation: a small cyan 'z' floats above the monster and
// bobs gently, while the monster glyph itself takes a cool cyan tint.
const (
	stunGlyph        = 'z'
	stunBobPeriod    = 800 * time.Millisecond
	stunBobAmplitude = 0.08 // tile fractions
)

var colorStun = sdl.Color{R: 127, G: 212, B: 230, A: 255}

// pos identifies a map cell.
type pos struct {
	x, y int
}

// monster is a live monster occupying a map cell.
type monster struct {
	def config.Monster
	// rule is the spawner that created this monster, used to decrement the
	// rule's alive count when the monster dies. It is nil for monsters that
	// did not come from a pod.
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

	// stunnedTurns is how many upcoming turns the monster still skips because
	// of Stomp. Decremented once per game turn in advanceTurn.
	stunnedTurns int

	// dead marks the monster as removed from the live list so loops holding a
	// snapshot of g.monsters can skip it in O(1).
	dead bool
}

// monsterAt returns the monster occupying the cell (x, y), or nil.
func (g *Game) monsterAt(x, y int) *monster {
	return g.monsterPos[pos{x: x, y: y}]
}

// stunned reports whether the monster is currently stunned and skipping turns.
func (m *monster) stunned() bool {
	return m.stunnedTurns > 0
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
	// Player attacks resolve before advanceTurn increments g.turn, so the hit
	// belongs to the upcoming turn.
	g.attackMonsterOnTurn(m, g.turn+1)
}

// attackMonsterOnTurn applies damage to m attributed to hitTurn, allowing
// attacks that resolve during advanceTurn (such as a Caustic shot) to use the
// current turn and keep the bloodied duration identical.
func (g *Game) attackMonsterOnTurn(m *monster, hitTurn int) {
	m.hp--
	m.hitFor = hitFlashDuration
	g.spawnFloater(m.x, m.y, "1", g.bloodBrightColor())

	switch {
	case m.hp <= 0:
		g.killMonster(m)
	case m.hp == 1:
		if !g.bloodDisabled {
			m.bloodiedUntil = hitTurn + bloodiedTurns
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
	m.dead = true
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

// update advances the monster's slide, bump and teleport animations by dt.
func (m *monster) update(dt time.Duration) {
	advanceTimed(&m.elapsed, &m.animating, dt, m.speed)
	advanceTimed(&m.bumpElapsed, &m.bumping, dt, m.bumpSpeed)
	if m.teleporting {
		m.teleportElapsed += dt
		if m.teleportElapsed >= 2*teleportFadeDuration {
			m.teleporting = false
			m.teleportElapsed = 0
		}
	}
}

// pose snapshots the monster's animation state for shared motion math.
func (m *monster) pose() motionPose {
	return motionPose{
		fromX: m.fromX, fromY: m.fromY, x: m.x, y: m.y,
		elapsed: m.elapsed, speed: m.speed, animating: m.animating,
		bumpDX: m.bumpDX, bumpDY: m.bumpDY,
		bumpElapsed: m.bumpElapsed, bumpSpeed: m.bumpSpeed, bumping: m.bumping,
		teleporting:   m.teleporting,
		teleportFromX: m.teleportFromX, teleportFromY: m.teleportFromY,
		teleportElapsed: m.teleportElapsed,
	}
}

// renderPosition returns the monster's position in tile space, interpolated
// during a slide, displaced during a bump, and swapped halfway through a
// teleport fade, matching Player.renderPosition.
func (m *monster) renderPosition() (float64, float64) {
	return m.pose().renderPosition()
}

// bumpOffset returns how far, in tile fractions, the sprite is displaced for
// the current bump phase (a half sine wave, matching Player.bumpOffset).
func (m *monster) bumpOffset() float64 {
	return bumpDisplacement(m.bumping, m.bumpElapsed, m.bumpSpeed)
}

// renderAlpha returns the monster's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (m *monster) renderAlpha() uint8 {
	return m.pose().renderAlpha()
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
	} else if m.stunned() {
		color = colorStun
	}

	if m.teleporting {
		fx, fy := m.renderPosition()
		return g.blitGlyphAlpha(g.glyphDest(fx, fy), glyph, color, m.renderAlpha())
	}

	if m.animating || m.bumping {
		fx, fy := m.renderPosition()
		return g.blitGlyph(g.glyphDest(fx, fy), glyph, color)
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

// drawStunMarker renders the persistent cyan 'z' indicator floating above a
// stunned monster, bobbing gently so it reads as an active status. It follows
// the monster's interpolated position and stays visible under prey vision.
func (g *Game) drawStunMarker(m *monster) error {
	if !m.stunned() {
		return nil
	}
	indicator := g.indicatorFont
	if indicator == nil {
		indicator = g.font
	}
	if indicator == nil {
		return nil
	}

	fx, fy := m.renderPosition()
	tileW := float64(g.font.cellWidth)
	tileH := float64(g.font.cellHeight)
	indW := float64(indicator.cellWidth)
	indH := float64(indicator.cellHeight)

	phase := 2 * math.Pi * float64(g.animTime) / float64(stunBobPeriod)
	bob := math.Sin(phase) * stunBobAmplitude * tileH
	y := max(math.Round(fy*tileH-indH+bob), 0)

	dest := sdl.Rect{
		X: int32(math.Round((fx+0.5)*tileW - indW/2)),
		Y: int32(y),
		W: indicator.cellWidth,
		H: indicator.cellHeight,
	}
	return g.blitGlyphAlphaFrom(indicator, dest, stunGlyph, colorStun, 255)
}
