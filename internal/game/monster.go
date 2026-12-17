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

// Confused-enemy presentation: a small amber '?' sways above the monster,
// while the monster glyph itself takes an amber tint.
const (
	confuseGlyph         = '?'
	confuseSwayPeriod    = 600 * time.Millisecond
	confuseSwayAmplitude = 0.08 // tile fractions
	confuseBobAmplitude  = 0.04 // tile fractions
)

var (
	colorStun    = sdl.Color{R: 127, G: 212, B: 230, A: 255}
	colorConfuse = sdl.Color{R: 255, G: 191, B: 71, A: 255}
)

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

	// spriteMotion holds the slide, bump and teleport animation state. x/y
	// always hold the destination tile; the sprite is interpolated from
	// (fromX, fromY) over speed.
	spriteMotion

	// AI state. target is the cell the monster is moving toward; hasTarget is
	// false until one is chosen. pursuing is true while the monster currently
	// chases the player. lastTeleportTurn records the game turn of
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

	// ivyCharge counts completed charging turns. It is preserved while the
	// Ivy cannot see the player along a cardinal firing line.
	ivyCharge int

	// Lurker state. spawnTurn is the turn the monster spawned, used to hide it
	// after lurkerHideTurns. lastAttackDir is the side of the player it last
	// attacked from, and repositioning marks that it should walk around to a
	// different randomly chosen side before attacking again.
	spawnTurn     int
	lastAttackDir pos
	repositioning bool
	repositionDir pos

	// fleeUntil is the first turn on which the monster stops avoiding the
	// player: the Hound after eating a corpse, the Mindflyer after draining
	// an ability point.
	fleeUntil int

	// Shoggoth state. regenCounter counts turns toward its next regeneration.
	regenCounter int

	// recoilTurns is how many upcoming Slough actions it still spends
	// retreating away from the player after being hit to 1 HP.
	recoilTurns int

	color  sdl.Color
	hitFor time.Duration // remaining hit-flash time

	// bloodiedUntil is the first turn on which a monster at 1 HP is no longer
	// bright red. Reset when an attack leaves it with 1 HP.
	bloodiedUntil int

	// stunnedTurns is how many upcoming turns the monster still skips because
	// of Stomp, Teleport or a Blue Ivy shot. Decremented once per game turn
	// in advanceTurn.
	stunnedTurns int

	// confusedTurns is how many upcoming turns the monster stays confused
	// because of Bleat. Decremented once per game turn in advanceTurn.
	confusedTurns int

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

// confused reports whether the monster is currently confused.
func (m *monster) confused() bool {
	return m.confusedTurns > 0
}

// confuse adds bleatConfuseTurns turns to the monster's confusion and clears
// its pursuit state so it reacquires a target normally after recovering.
// Repeated hits stack, extending the confusion further each time.
func (m *monster) confuse() {
	m.confusedTurns += bleatConfuseTurns
	m.pursuing = false
	m.hasTarget = false
	m.repositioning = false
	m.repositionDir = pos{}
}

// stunMonster applies a stun of turns upcoming turns without shortening an
// existing longer stun.
func stunMonster(m *monster, turns int) {
	if m == nil || turns <= 0 {
		return
	}
	m.stunnedTurns = max(m.stunnedTurns, turns)
}

// monsterVisible reports whether the monster should be rendered. Ordinary
// monsters are always visible; a Lurker is visible for its first
// lurkerHideTurns turns after spawning, while briefly attacking, and while
// stunned or confused.
func (g *Game) monsterVisible(m *monster) bool {
	if m.def.Name != lurkerName {
		return true
	}
	return m.stunned() || m.confused() || m.bumping || g.turn-m.spawnTurn < lurkerHideTurns
}

// spawnMonster places a live monster of the given definition on the map and
// returns it.
func (g *Game) spawnMonster(def config.Monster, x, y int) *monster {
	color := colorWhite
	if c, err := parseHexColorRGBA(def.Fg); err == nil {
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
		spawnTurn:        g.turn,
	}
	if def.Name == causticName {
		m.nextWanderTurn = g.turn + causticAwaitTurns
	}
	g.monsters = append(g.monsters, m)
	g.monsterPos[pos{x: x, y: y}] = m
	return m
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
	g.playSound(soundCueAttack)
	g.spawnFloater(m.x, m.y, "1", g.bloodBrightColor())

	if m.hp <= 0 {
		g.killMonsterOnTurn(m, hitTurn)
		return
	}
	if m.def.Name == bloaterName {
		g.placeAcid(m.x, m.y, hitTurn)
	}
	if m.hp == 1 {
		if !g.bloodDisabled {
			m.bloodiedUntil = hitTurn + bloodiedTurns
		}
		g.splashBlood(m.x, m.y)
		if m.def.Name == sloughName {
			m.recoilTurns = sloughRecoilTurns
		}
	}
}

// killMonster kills a monster immediately on the upcoming turn, leaving a
// corpse and splashing blood around its tile. A Bloater also leaves its acid
// pool behind.
func (g *Game) killMonster(m *monster) {
	g.killMonsterOnTurn(m, g.turn+1)
}

// killMonsterOnTurn kills a monster immediately and attributes any Bloater
// acid pool to hitTurn.
func (g *Game) killMonsterOnTurn(m *monster, hitTurn int) {
	g.playSound(soundCueEnemyDeath)
	if m.def.Name == bloaterName {
		g.placeAcid(m.x, m.y, hitTurn)
	}
	if m.def.Name != sloughName {
		g.placeCorpse(m.x, m.y)
		g.splashBloodCross(m.x, m.y)
	}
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
	g.playSound(soundCueMonsterMove)
	m.fromX, m.fromY = m.x, m.y
	m.x, m.y = step.x, step.y
	m.elapsed = 0
	m.animating = true
	delete(g.monsterPos, pos{x: m.fromX, y: m.fromY})
	g.monsterPos[pos{x: m.x, y: m.y}] = m
}

// renderPosition returns the monster's position in tile space, interpolated
// during a slide, displaced during a bump, and swapped halfway through a
// teleport fade, matching Player.renderPosition.
func (m *monster) renderPosition() (float64, float64) {
	return m.renderPositionAt(m.x, m.y)
}

// drawMonster renders the monster glyph over its cell. While teleporting,
// sliding or bumping it blits transparently at the interpolated position, like
// the player; at rest a background fill masks any pod glyph beneath.
// monsterAppearance returns the glyph and color used to draw m, including its
// hit flash, bloodied, stunned and confused tints.
func (g *Game) monsterAppearance(m *monster) (rune, sdl.Color) {
	color := m.color
	glyph := firstRune(m.def.Glyph, '?')

	if m.hitFor > 0 || g.isBloodied(m.bloodiedUntil) {
		color = g.bloodBrightColor()
	} else if m.stunned() {
		color = colorStun
	} else if m.confused() {
		color = colorConfuse
	}
	return glyph, color
}

func (g *Game) drawMonster(m *monster) error {
	if !g.monsterVisible(m) {
		return nil
	}
	glyph, color := g.monsterAppearance(m)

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
// the monster's interpolated position.
func (g *Game) drawStunMarker(m *monster) error {
	if !m.stunned() || !g.monsterVisible(m) {
		return nil
	}
	indicator := g.indicatorGlyphFont()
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

// drawConfuseMarker renders the persistent amber '?' indicator swaying above
// a confused monster. It follows the monster's interpolated position. When
// the monster is also stunned its marker is shifted sideways so it does not
// overlap the stun 'z'.
func (g *Game) drawConfuseMarker(m *monster) error {
	if !m.confused() || !g.monsterVisible(m) {
		return nil
	}
	indicator := g.indicatorGlyphFont()
	if indicator == nil {
		return nil
	}

	fx, fy := m.renderPosition()
	tileW := float64(g.font.cellWidth)
	tileH := float64(g.font.cellHeight)
	indW := float64(indicator.cellWidth)
	indH := float64(indicator.cellHeight)

	phase := 2 * math.Pi * float64(g.animTime) / float64(confuseSwayPeriod)
	sway := math.Sin(phase) * confuseSwayAmplitude * tileW
	if m.stunned() {
		sway += indW * 0.6
	}
	bob := math.Cos(phase) * confuseBobAmplitude * tileH
	y := max(math.Round(fy*tileH-indH+bob), 0)

	dest := sdl.Rect{
		X: int32(math.Round((fx+0.5)*tileW - indW/2 + sway)),
		Y: int32(y),
		W: indicator.cellWidth,
		H: indicator.cellHeight,
	}
	return g.blitGlyphAlphaFrom(indicator, dest, confuseGlyph, colorConfuse, 255)
}
