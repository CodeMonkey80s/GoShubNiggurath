package game

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

const (
	// spawnGlyph marks the map cell the player starts on.
	spawnGlyph = '<'
	// moveDuration is how long the player takes to slide from one tile to the
	// next. Short enough to feel responsive, long enough to read as motion.
	moveDuration = 90 * time.Millisecond

	// bumpDuration is how long a wall bump takes to push in and spring back.
	// Shorter than a full slide so a blocked move reads as a tap, not a walk.
	bumpDuration = 60 * time.Millisecond
	// bumpDistance is how far, in tile fractions, the sprite pushes into the
	// obstacle before bouncing back. Kept well under half a tile so it only
	// grazes the blocking glyph.
	bumpDistance = 0.3

	// healFlashDuration is how long the player stays green after regenerating.
	healFlashDuration = 300 * time.Millisecond

	// teleportFadeDuration is how long the player takes to fade out at the
	// origin and fade back in at the destination.
	teleportFadeDuration = 150 * time.Millisecond

	// Starting vitals. Health and action points begin below their maximums so
	// the HUD reads as partially drained from the first frame.
	initialHP    = 3
	initialMaxHP = 5
	initialAP    = 1
	initialMaxAP = 3
)

// Ability numbers shown in the HUD, matching the keys in the design doc.
const (
	abilityMutate = iota
	abilityStomp
	abilityPrey
	abilityTeleport
	abilityBleat
	abilityFrenzy
	abilityRegenerate
	abilityCount
)

// abilityKeys is the key assigned to each ability, matching the keybindings
// in the design doc.
var abilityKeys = [abilityCount]rune{
	abilityMutate:     'm',
	abilityStomp:      's',
	abilityPrey:       'p',
	abilityTeleport:   't',
	abilityBleat:      'b',
	abilityFrenzy:     'f',
	abilityRegenerate: 'r',
}

// abilityCosts is the AP cost of each ability. Mutate (0) has no AP cost; it
// is available only when AP is full, so its entry is zero here.
var abilityCosts = [abilityCount]int{
	abilityMutate:     0,
	abilityStomp:      1,
	abilityPrey:       1,
	abilityTeleport:   2,
	abilityBleat:      2,
	abilityFrenzy:     2,
	abilityRegenerate: 3,
}

// Player is the character controlled by the user.
type Player struct {
	Name  string
	Glyph rune
	X, Y  int

	// Vitals shown in the HUD. HP and AP are current values; MaxHP and MaxAP
	// are the caps they can never exceed.
	HP, MaxHP int
	AP, MaxAP int

	// Abilities marks which ability numbers are enabled for the player,
	// indexed by ability ID.
	Abilities [abilityCount]bool

	// Animation state. X/Y always hold the destination tile; the sprite is
	// interpolated from (fromX, fromY) to (X, Y) over speed.
	fromX, fromY int
	elapsed      time.Duration
	speed        time.Duration
	animating    bool

	// Bump state. When a move is blocked, the sprite pushes toward the
	// obstacle (bumpDX, bumpDY) and springs back without changing X/Y.
	bumpDX, bumpDY int
	bumpElapsed    time.Duration
	bumpSpeed      time.Duration
	bumping        bool

	// energy tracks the player's Normal-speed turn meter. The player starts
	// ready and regains exactly the action it spends each turn.
	energy turnMeter

	// bloodiedUntil is the first turn on which the player is no longer bright
	// red after being hit. Reset to turn+bloodiedTurns on every hit.
	bloodiedUntil int

	// healFor is the remaining green flash time after using Regenerate.
	healFor time.Duration

	// Teleport fade state. While teleporting, the player logically occupies
	// X/Y but renders at (teleportFromX, teleportFromY) fading out, then at
	// X/Y fading in.
	teleporting                  bool
	teleportFromX, teleportFromY int
	teleportElapsed              time.Duration

	// dead marks the player as slain. The sprite stops animating, Glyph
	// becomes the corpse glyph and it is rendered in blood red behind the
	// death screen tint.
	dead bool
}

// colorHeal tints the player and the floating healed-HP number on Regenerate.
var colorHeal = sdl.Color{R: 80, G: 220, B: 100, A: 255}

// NewPlayer creates the player and places it on the map cell holding the
// spawn glyph. The map must contain exactly one spawn glyph. The player's
// name is generated from seed, which the caller draws from the game-start
// random source.
func NewPlayer(m *config.Map, seed int64) (*Player, error) {
	p := &Player{
		Name: newName(seed), Glyph: '@',
		HP: initialHP, MaxHP: initialMaxHP,
		AP: initialAP, MaxAP: initialMaxAP,
		Abilities: [abilityCount]bool{
			abilityMutate:     true,
			abilityPrey:       true,
			abilityTeleport:   true,
			abilityRegenerate: true,
		},
		speed: moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}

	x, y, err := findSpawn(m)
	if err != nil {
		return nil, err
	}
	p.X, p.Y = x, y
	p.fromX, p.fromY = x, y

	return p, nil
}

// findSpawn returns the coordinates of the map's single spawn glyph.
func findSpawn(m *config.Map) (int, int, error) {
	var sx, sy int
	found := false
	for y, line := range m.Grid {
		for x, key := range []rune(line) {
			if key != spawnGlyph {
				continue
			}
			if found {
				return 0, 0, fmt.Errorf("invalid map %q: more than one spawn glyph %q", m.Name, spawnGlyph)
			}
			sx, sy = x, y
			found = true
		}
	}

	if !found {
		return 0, 0, fmt.Errorf("invalid map %q: no spawn glyph %q", m.Name, spawnGlyph)
	}

	return sx, sy, nil
}

// moving reports whether a slide is still in progress.
func (p *Player) moving() bool {
	return p.animating
}

// bump starts the wall-bump animation toward (dx, dy). The logical position is
// unchanged; only the rendered sprite pushes toward the obstacle and springs
// back to where it started.
func (p *Player) bump(dx, dy int) {
	p.bumpDX, p.bumpDY = dx, dy
	p.bumpElapsed = 0
	p.bumping = true
}

// update advances the slide and bump animations by dt.
func (p *Player) update(dt time.Duration) {
	if p.animating {
		p.elapsed += dt
		if p.elapsed >= p.speed {
			p.animating = false
		}
	}
	if p.bumping {
		p.bumpElapsed += dt
		if p.bumpElapsed >= p.bumpSpeed {
			p.bumping = false
		}
	}
	if p.healFor > 0 {
		p.healFor -= dt
		if p.healFor < 0 {
			p.healFor = 0
		}
	}
	if p.teleporting {
		p.teleportElapsed += dt
		if p.teleportElapsed >= 2*teleportFadeDuration {
			p.teleporting = false
			p.teleportElapsed = 0
		}
	}
}

// renderPosition returns the player's position in tile space. It is
// interpolated between the origin and destination tiles during a slide and
// pushed toward the obstacle during a wall bump; otherwise it rests on the
// logical tile.
func (p *Player) renderPosition() (float64, float64) {
	if p.teleporting {
		if p.teleportElapsed < teleportFadeDuration {
			return float64(p.teleportFromX), float64(p.teleportFromY)
		}
		return float64(p.X), float64(p.Y)
	}

	if p.moving() {
		t := float64(p.elapsed) / float64(p.speed)
		if t < 0 {
			t = 0
		}
		if t > 1 {
			t = 1
		}
		return float64(p.fromX) + float64(p.X-p.fromX)*t,
			float64(p.fromY) + float64(p.Y-p.fromY)*t
	}

	if off := p.bumpOffset(); off != 0 {
		return float64(p.X) + float64(p.bumpDX)*off,
			float64(p.Y) + float64(p.bumpDY)*off
	}

	return float64(p.X), float64(p.Y)
}

// renderAlpha returns the player's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (p *Player) renderAlpha() uint8 {
	if !p.teleporting {
		return 255
	}
	if p.teleportElapsed < teleportFadeDuration {
		t := float64(p.teleportElapsed) / float64(teleportFadeDuration)
		return uint8(math.Round(255 * (1 - t)))
	}
	t := float64(p.teleportElapsed-teleportFadeDuration) / float64(teleportFadeDuration)
	if t > 1 {
		t = 1
	}
	return uint8(math.Round(255 * t))
}

// bumpOffset returns how far, in tile fractions, the sprite is displaced
// toward the obstacle for the current bump phase. It follows a half sine wave
// so the push eases in, peaks at the midpoint, and eases back to rest.
func (p *Player) bumpOffset() float64 {
	if !p.bumping {
		return 0
	}
	t := float64(p.bumpElapsed) / float64(p.bumpSpeed)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return bumpDistance * math.Sin(math.Pi*t)
}

// tileAt returns the tile definition for the cell (x, y) and whether the cell
// is inside the map.
func (g *Game) tileAt(x, y int) (config.Tile, bool) {
	return tileAtMap(g.gameMap, g.tiles, x, y)
}

// waitPlayer consumes one player action and advances the world without moving
// the player. Like movement, it is ignored while a slide or bump is playing.
func (g *Game) waitPlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if target, ok := g.forwardExitTarget(); ok {
		if err := g.travelForward(target); err != nil {
			g.logTravelError(err)
		}
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	g.advanceTurn()
}

// preyPlayer activates the Prey ability when the player has enough ability
// points: it spends the ability's AP cost, enables prey vision for the scene
// and consumes one turn. Input is ignored during a slide or bump.
func (g *Game) preyPlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if !g.player.Abilities[abilityPrey] || g.preyVision {
		return
	}
	cost := abilityCosts[abilityPrey]
	if !abilityAvailable(abilityPrey, g.player.AP, g.player.MaxAP) {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	g.player.AP -= cost
	g.preyVision = true
	g.advanceTurn()
}

// regeneratePlayer activates the Regenerate ability when the player has enough
// ability points: it restores the player to full health, spends the ability's
// AP cost and consumes one turn. Input is ignored during a slide or bump.
func (g *Game) regeneratePlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if !g.player.Abilities[abilityRegenerate] {
		return
	}
	if g.player.HP >= g.player.MaxHP {
		return
	}
	cost := abilityCosts[abilityRegenerate]
	if !abilityAvailable(abilityRegenerate, g.player.AP, g.player.MaxAP) {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	healed := max(g.player.MaxHP-g.player.HP, 0)
	g.player.AP -= cost
	g.player.HP = g.player.MaxHP
	g.player.healFor = healFlashDuration
	g.spawnFloater(g.player.X, g.player.Y, strconv.Itoa(healed), colorHeal)
	g.advanceTurn()
}

// consumePlayer consumes a corpse lying under the player, granting one ability
// point if the player has not reached the cap, then advances the turn. Without
// a corpse (or when the ability point cap is reached) it just waits.
func (g *Game) consumePlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	at := pos{x: g.player.X, y: g.player.Y}
	if g.hasCorpse(at.x, at.y) && g.player.AP < g.player.MaxAP {
		delete(g.corpses, at)
		g.player.AP++
		g.spawnFloater(g.player.X, g.player.Y, "1", g.themeColors[themeAbility])
	}
	g.waitPlayer()
}

// visit marks a tile as visited so it can be selected as a teleport target.
func (g *Game) visit(x, y int) {
	if g.visited == nil {
		g.visited = make(map[pos]bool)
	}
	g.visited[pos{x: x, y: y}] = true
}

// randomVisitedTile picks a pseudo-random previously visited tile other than
// from. It returns false when no such tile exists.
func (g *Game) randomVisitedTile(from pos) (pos, bool) {
	if g.rng == nil || g.gameMap == nil {
		return pos{}, false
	}
	var cells []pos
	for y, line := range g.gameMap.Grid {
		for x := range []rune(line) {
			p := pos{x: x, y: y}
			if p != from && g.visited[p] {
				cells = append(cells, p)
			}
		}
	}
	if len(cells) == 0 {
		return pos{}, false
	}
	return cells[g.rng.Intn(len(cells))], true
}

// teleportPlayer handles the Teleport ability, immediately teleporting the
// player to a pseudo-random previously visited tile. It spends the ability's
// AP cost and one turn, and kills any monster on the destination.
func (g *Game) teleportPlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if !g.player.Abilities[abilityTeleport] {
		return
	}
	if !abilityAvailable(abilityTeleport, g.player.AP, g.player.MaxAP) {
		return
	}

	current := pos{x: g.player.X, y: g.player.Y}
	target, ok := g.randomVisitedTile(current)
	if !ok {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}

	g.player.AP -= abilityCosts[abilityTeleport]
	if m := g.monsterAt(target.x, target.y); m != nil {
		g.killMonster(m)
	}
	g.player.teleportFromX, g.player.teleportFromY = g.player.X, g.player.Y
	g.player.X, g.player.Y = target.x, target.y
	g.player.teleportElapsed = 0
	g.player.teleporting = true
	g.visit(target.x, target.y)
	g.advanceTurn()
}

// movePlayer attempts to move the player by the given offset. Movement is
// blocked while a slide or bump is already in progress. When the destination is
// outside the map or not passable the move is refused and a bump animation
// plays instead. The logical position is committed immediately on a successful
// move so collisions never observe an in-between state.
func (g *Game) movePlayer(dx, dy int) {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}

	// One keypress is one player action. If a future slow effect leaves the
	// player without energy, let time advance until it can act again.
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}

	x, y := g.player.X+dx, g.player.Y+dy

	// Resolve the player's action before monsters take their turns.
	if m := g.monsterAt(x, y); m != nil {
		// Moving onto a monster attacks it: the monster takes one damage and
		// the player stays put with a bump animation.
		g.attackMonster(m)
		g.player.bump(dx, dy)
	} else {
		tile, ok := g.tileAt(x, y)
		if !ok || !tile.IsWalkable {
			g.player.bump(dx, dy)
			if ok && tile.IsTerminal {
				if t := g.terminalAt(x, y); t != nil {
					g.damageTerminal(t)
				}
			}
			if ok && tile.IsHazardous {
				g.attackPlayer()
			}
		} else {
			g.player.fromX, g.player.fromY = g.player.X, g.player.Y
			g.player.X, g.player.Y = x, y
			g.player.elapsed = 0
			g.player.animating = true
			g.visit(x, y)
			if tile.IsHazardous {
				g.attackPlayer()
			}
		}
	}

	// Every move attempt (including a blocked one) advances a turn, so pods
	// roll to spawn and monsters act after the player.
	g.advanceTurn()
}
