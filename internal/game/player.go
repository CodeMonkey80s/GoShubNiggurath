package game

import (
	"fmt"
	"sort"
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

	// stompStunTurns is how many turns a monster caught by Stomp misses.
	stompStunTurns = 4

	// teleportFadeDuration is how long the player takes to fade out at the
	// origin and fade back in at the destination.
	teleportFadeDuration = 150 * time.Millisecond

	// Starting vitals. Health and action points begin below their maximums so
	// the HUD reads as partially drained from the first frame.
	initialHP    = 3
	initialMaxHP = 3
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

// abilityCosts is the AP cost of each ability.
var abilityCosts = [abilityCount]int{
	abilityMutate:     3,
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
			abilityStomp:      true,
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

// update advances the slide, bump, heal and teleport animations by dt.
func (p *Player) update(dt time.Duration) {
	advanceTimed(&p.elapsed, &p.animating, dt, p.speed)
	advanceTimed(&p.bumpElapsed, &p.bumping, dt, p.bumpSpeed)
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

// pose snapshots the player's animation state for shared motion math.
func (p *Player) pose() motionPose {
	return motionPose{
		fromX: p.fromX, fromY: p.fromY, x: p.X, y: p.Y,
		elapsed: p.elapsed, speed: p.speed, animating: p.animating,
		bumpDX: p.bumpDX, bumpDY: p.bumpDY,
		bumpElapsed: p.bumpElapsed, bumpSpeed: p.bumpSpeed, bumping: p.bumping,
		teleporting:   p.teleporting,
		teleportFromX: p.teleportFromX, teleportFromY: p.teleportFromY,
		teleportElapsed: p.teleportElapsed,
	}
}

// renderPosition returns the player's position in tile space. It is
// interpolated between the origin and destination tiles during a slide and
// pushed toward the obstacle during a wall bump; otherwise it rests on the
// logical tile.
func (p *Player) renderPosition() (float64, float64) {
	return p.pose().renderPosition()
}

// renderAlpha returns the player's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (p *Player) renderAlpha() uint8 {
	return p.pose().renderAlpha()
}

// bumpOffset returns how far, in tile fractions, the sprite is displaced
// toward the obstacle for the current bump phase.
func (p *Player) bumpOffset() float64 {
	return bumpDisplacement(p.bumping, p.bumpElapsed, p.bumpSpeed)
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
	// Consume one action if the meter is ready; advanceTurn then restores the
	// player's Normal-speed energy for the next turn.
	g.player.energy.spend()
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

// mutatePlayer activates the Mutate ability when the player has enough ability
// points: it spends the ability's AP cost, raises maximum HP and maximum AP by
// one each and consumes one turn. Input is ignored during a slide or bump.
func (g *Game) mutatePlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if !g.player.Abilities[abilityMutate] {
		return
	}
	if !abilityAvailable(abilityMutate, g.player.AP, g.player.MaxAP) {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	g.player.AP -= abilityCosts[abilityMutate]
	g.player.MaxHP++
	g.player.MaxAP++
	g.advanceTurn()
}

// stompPlayer activates the Stomp ability when the player has enough ability
// points: it spends the ability's AP cost, stuns monsters on the four cardinal
// tiles adjacent to the player for stompStunTurns turns and consumes one turn.
// Input is ignored during a slide or bump.
func (g *Game) stompPlayer() {
	if g.player.moving() || g.player.bumping || g.player.teleporting {
		return
	}
	if !g.player.Abilities[abilityStomp] {
		return
	}
	if !abilityAvailable(abilityStomp, g.player.AP, g.player.MaxAP) {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	g.player.AP -= abilityCosts[abilityStomp]
	for _, d := range cardinalSteps {
		if m := g.monsterAt(g.player.X+d.x, g.player.Y+d.y); m != nil {
			m.stunnedTurns = stompStunTurns
		}
	}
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
	cells := make([]pos, 0, len(g.visited))
	for p, visited := range g.visited {
		if !visited || p == from {
			continue
		}
		if _, ok := g.gameMap.RuneAt(p.x, p.y); !ok {
			continue
		}
		cells = append(cells, p)
	}
	if len(cells) == 0 {
		return pos{}, false
	}
	// Sort into row-major grid order so seeded selection stays deterministic.
	sort.Slice(cells, func(i, j int) bool {
		if cells[i].y != cells[j].y {
			return cells[i].y < cells[j].y
		}
		return cells[i].x < cells[j].x
	})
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
				// This hit resolves before advanceTurn increments the turn, so
				// attribute it to the upcoming turn like player attacks.
				g.attackPlayerOnTurn(g.turn + 1)
			}
		} else {
			g.player.fromX, g.player.fromY = g.player.X, g.player.Y
			g.player.X, g.player.Y = x, y
			g.player.elapsed = 0
			g.player.animating = true
			g.visit(x, y)
			if tile.IsHazardous {
				g.attackPlayerOnTurn(g.turn + 1)
			}
		}
	}

	// Death ends the action before the turn advances, so pods and monsters do
	// not act after the killing blow.
	if g.scene == sceneDeath {
		return
	}

	// Every move attempt (including a blocked one) advances a turn, so pods
	// roll to spawn and monsters act after the player.
	g.advanceTurn()
}
