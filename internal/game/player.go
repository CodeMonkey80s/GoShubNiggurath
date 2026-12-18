package game

import (
	"fmt"
	"strconv"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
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
	stompStunTurns = 6

	// bleatConfuseTurns is how many turns a monster hit by Bleat stays
	// confused.
	bleatConfuseTurns = 5

	// teleportFadeDuration is how long the player takes to fade out at the
	// origin and fade back in at the destination.
	teleportFadeDuration = 150 * time.Millisecond

	// teleportDistance is how many tiles the player blinks in their facing
	// direction when using Teleport. The blink stops short at the first
	// non-walkable tile.
	teleportDistance = 4

	// teleportStunTurns is how many turns a monster standing next to the
	// Teleport landing tile is stunned for.
	teleportStunTurns = 2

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
	abilityTeleport
	abilityBleat
	abilityFrenzy
	abilityRegenerate
	abilityCount
)

// abilityDef describes one ability's keybinding, base AP cost and activation
// handler. Mutate's cost escalates with the player's mutation level, so its
// entry is the first tier's cost rather than a fixed price.
type abilityDef struct {
	key      rune
	cost     int
	activate func(*Game)
}

// abilityDefs is the single source of truth for ability keys, costs and
// handlers. Handlers are attached in init to avoid an initialization cycle
// with abilityCost, which reads the table.
var abilityDefs = [abilityCount]abilityDef{
	abilityMutate:     {key: 'm', cost: 3},
	abilityStomp:      {key: 's', cost: 1},
	abilityTeleport:   {key: 't', cost: 1},
	abilityBleat:      {key: 'b', cost: 1},
	abilityFrenzy:     {key: 'f', cost: 2},
	abilityRegenerate: {key: 'r', cost: 1},
}

func init() {
	abilityDefs[abilityMutate].activate = (*Game).mutatePlayer
	abilityDefs[abilityStomp].activate = (*Game).stompPlayer
	abilityDefs[abilityTeleport].activate = (*Game).teleportPlayer
	abilityDefs[abilityBleat].activate = (*Game).bleatPlayer
	abilityDefs[abilityFrenzy].activate = (*Game).frenzyPlayer
	abilityDefs[abilityRegenerate].activate = (*Game).regeneratePlayer
}

// abilityKey returns the key assigned to an ability, or '?' for an invalid id.
func abilityKey(id int) rune {
	if id < 0 || id >= abilityCount {
		return '?'
	}
	return abilityDefs[id].key
}

// Player is the character controlled by the user.
type Player struct {
	Name  string
	Glyph rune
	X, Y  int

	// facing is the last direction the player moved, reused by the Bleat and
	// Teleport abilities. A zero pos means no direction is recorded.
	facing pos

	// Vitals shown in the HUD. HP and AP are current values; MaxHP and MaxAP
	// are the caps they can never exceed.
	HP, MaxHP int
	AP, MaxAP int

	// Abilities marks which ability numbers are enabled for the player,
	// indexed by ability ID.
	Abilities [abilityCount]bool

	// Mutations is how many times the player has used Mutate. It drives the
	// escalating AP cost and the alternating MaxHP/MaxAP gains.
	Mutations int

	// spriteMotion holds the slide, bump and teleport animation state. X/Y
	// always hold the destination tile; the sprite is interpolated from
	// (fromX, fromY) to (X, Y) over speed.
	spriteMotion

	// energy tracks the player's Normal-speed turn meter. The player starts
	// ready and regains exactly the action it spends each turn.
	energy turnMeter

	// bloodiedUntil is the first turn on which the player is no longer bright
	// red after being hit. Reset to turn+bloodiedTurns on every hit.
	bloodiedUntil int

	// stunnedTurns is how many upcoming player actions are skipped. It is
	// decremented only when the player spends a stunned turn.
	stunnedTurns int

	// healFor is the remaining green flash time after using Regenerate.
	healFor time.Duration

	// dead marks the player as slain. The sprite stops animating, Glyph
	// becomes the corpse glyph and it is rendered in blood red behind the
	// death screen tint.
	dead bool

	// hidden keeps the player invisible, e.g. after fading out to leave the
	// dungeon on the final exit.
	hidden bool
}

// colorHeal tints the player and the floating healed-HP number on Regenerate.
var colorHeal = sdl.Color{R: 80, G: 220, B: 100, A: 255}

// NewPlayer creates the player and places it on the map cell holding the
// spawn glyph. The map must contain exactly one spawn glyph. The player's
// name is generated from seed, which the caller draws from the game-start
// random source.
func NewPlayer(m *config.Map, seed int64, cfg *config.Config) (*Player, error) {
	hp, maxHP := initialHP, initialMaxHP
	ap, maxAP := initialAP, initialMaxAP
	if cfg != nil {
		if cfg.PlayerHP > 0 {
			hp, maxHP = cfg.PlayerHP, cfg.PlayerHP
		}
		if cfg.PlayerAP > 0 {
			ap, maxAP = cfg.PlayerAP, cfg.PlayerAP
		}
	}

	p := &Player{
		Name: newName(seed), Glyph: '@',
		HP: hp, MaxHP: maxHP,
		AP: ap, MaxAP: maxAP,
		Abilities: [abilityCount]bool{
			abilityMutate:     true,
			abilityStomp:      true,
			abilityTeleport:   true,
			abilityBleat:      true,
			abilityFrenzy:     true,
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

// busy reports whether a slide, bump or teleport animation is in progress.
func (p *Player) busy() bool {
	return p.moving() || p.bumping || p.teleporting
}

// stunned reports whether the player's next action must be skipped.
func (p *Player) stunned() bool {
	return p != nil && p.stunnedTurns > 0
}

// update advances the slide, bump, heal and teleport animations by dt.
func (p *Player) update(dt time.Duration) {
	p.spriteMotion.update(dt)
	if p.healFor > 0 {
		p.healFor -= dt
		if p.healFor < 0 {
			p.healFor = 0
		}
	}
}

// renderPosition returns the player's position in tile space. It is
// interpolated between the origin and destination tiles during a slide and
// pushed toward the obstacle during a wall bump; otherwise it rests on the
// logical tile.
func (p *Player) renderPosition() (float64, float64) {
	return p.renderPositionAt(p.X, p.Y)
}

// renderAlpha returns the player's glyph opacity, hiding the player entirely
// once the exit fade has finished.
func (p *Player) renderAlpha() uint8 {
	if p.hidden {
		return 0
	}
	return p.spriteMotion.renderAlpha()
}

// resetForMap anchors the player at (x, y) and clears transient per-map state.
func (p *Player) resetForMap(x, y int) {
	p.X, p.Y = x, y
	p.resetAt(x, y)
	p.healFor = 0
	p.bloodiedUntil = 0
	p.stunnedTurns = 0
	p.facing = pos{}
	p.hidden = false
}

// stunPlayer refreshes the player's stun duration and shows a non-damaging
// status floater. Repeated Blue Ivy hits refresh rather than stack duration.
func (g *Game) stunPlayer(turns int) {
	if g.player == nil || g.player.dead || turns <= 0 {
		return
	}
	g.player.stunnedTurns = turns
	g.playSound(soundCuePlayerStun)
	g.spawnFloater(g.player.X, g.player.Y, "z", colorStun)
}

// skipStunnedPlayerTurn spends one ready player action without performing it,
// then advances the world normally so monsters still act during the stun.
func (g *Game) skipStunnedPlayerTurn() {
	if g.player == nil || g.player.busy() || !g.player.stunned() {
		return
	}
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}
	g.player.stunnedTurns--
	g.playSound(soundCueStunnedTurnSkip)
	g.advanceTurn()
}

// tileAt returns the tile definition for the cell (x, y) and whether the cell
// is inside the map.
func (g *Game) tileAt(x, y int) (config.Tile, bool) {
	return tileAtMap(g.gameMap, g.tiles, x, y)
}

// waitPlayer consumes one player action and advances the world without moving
// the player. Like movement, it is ignored while a slide or bump is playing.
func (g *Game) waitPlayer() {
	g.waitPlayerWithSound(true)
}

// waitPlayerWithSound consumes one player action without moving, optionally
// playing the wait tick when no other action sound already covered the turn.
func (g *Game) waitPlayerWithSound(playWaitSound bool) {
	if g.player.busy() {
		return
	}
	if target, ok := g.forwardExitTarget(); ok {
		g.beginTravelFade(target)
		return
	}
	// Consume one action if the meter is ready; advanceTurn then restores the
	// player's Normal-speed energy for the next turn.
	g.player.energy.spend()
	if playWaitSound {
		g.playSound(soundCueWait)
	}
	g.advanceTurn()
}

// abilityCost returns the AP cost of an ability for the given player. Other
// abilities have a fixed cost; Mutate starts at 3 AP and costs 3, 3, 4, 4,
// 5, 5, ... as mutation levels accumulate.
func abilityCost(id int, p *Player) int {
	if id < 0 || id >= abilityCount {
		return 0
	}
	if id == abilityMutate && p != nil {
		return abilityDefs[id].cost + p.Mutations/2
	}
	return abilityDefs[id].cost
}

// activateAbility runs the shared ability activation sequence: it ignores
// input during a slide, bump or teleport, checks the ability is enabled and
// affordable, spends the energy and AP cost, runs apply and consumes one turn.
// A failed energy spend still advances the world so time can pass.
func (g *Game) activateAbility(id int, pre func() bool, apply func()) {
	if g.player == nil || id < 0 || id >= abilityCount {
		return
	}
	if g.player.busy() {
		return
	}
	if !g.player.Abilities[id] || !abilityAvailable(id, g.player) {
		g.playSound(soundCueAbilityDenied)
		return
	}
	if pre != nil && !pre() {
		g.playSound(soundCueAbilityDenied)
		return
	}
	if !g.player.energy.spend() {
		g.playSound(soundCueAbilityDenied)
		g.advanceTurn()
		return
	}
	g.player.AP -= abilityCost(id, g.player)
	apply()
	if g.scene == sceneDeath {
		return
	}
	g.advanceTurn()
}

// mutatePlayer activates the Mutate ability when the player has enough ability
// points: it spends its escalating AP cost (3, 3, 4, 4, 5, 5, ...), alternates
// between raising maximum HP and maximum AP by one (HP first) and consumes one
// turn. Input is ignored during a slide or bump.
func (g *Game) mutatePlayer() {
	g.activateAbility(abilityMutate, nil, func() {
		if g.player.Mutations%2 == 0 {
			g.player.MaxHP++
		} else {
			g.player.MaxAP++
		}
		g.player.Mutations++
		g.playSound(soundCueAbilityMutate)
	})
}

// stompPlayer activates the Stomp ability when the player has enough ability
// points: it spends the ability's AP cost, stuns monsters on all eight
// surrounding tiles (cardinal and diagonal) for stompStunTurns turns and
// consumes one turn. Input is ignored during a slide or bump.
func (g *Game) stompPlayer() {
	g.activateAbility(abilityStomp, nil, func() {
		stunned := false
		from := pos{x: g.player.X, y: g.player.Y}
		for _, d := range surroundSteps {
			nx, ny := from.x+d.x, from.y+d.y
			if m := g.monsterAt(nx, ny); m != nil {
				stunMonster(m, stompStunTurns)
				stunned = true
			}
			g.destroyPod(nx, ny)
		}
		g.playSound(soundCueAbilityStomp)
		if stunned {
			g.playSound(soundCueEnemyStun)
		}
	})
}

// bleatPlayer activates the Bleat ability in the player's last movement
// direction when the player has enough ability points: it spends the ability's
// AP cost, launches a visual beam until it meets a non-walkable tile, confuses
// every monster along the beam and consumes one turn. It denies (without
// spending AP) when the player has not moved yet. Input is ignored during a
// slide or bump.
func (g *Game) bleatPlayer() {
	dir := g.player.facing
	g.activateAbility(abilityBleat, func() bool {
		return dir != (pos{})
	}, func() {
		from := pos{x: g.player.X, y: g.player.Y}
		endpoint := from
		confused := false
		for {
			next := pos{x: endpoint.x + dir.x, y: endpoint.y + dir.y}
			tile, ok := g.tileAt(next.x, next.y)
			if !ok || !tile.IsWalkable {
				break
			}
			endpoint = next
			g.clearAcid(next.x, next.y)
			if m := g.monsterAt(next.x, next.y); m != nil {
				m.confuse()
				confused = true
			}
		}
		if endpoint != from {
			g.beams = append(g.beams, newBeam(from, endpoint, colorConfuse))
		}
		g.playSound(soundCueAbilityBleat)
		if confused {
			g.playSound(soundCueEnemyConfuse)
		}
	})
}

// frenzyPlayer activates the Frenzy ability when the player has enough ability
// points: it spends the ability's AP cost, then hits every monster on the
// eight surrounding tiles. A stunned or confused monster is killed instantly,
// while any other monster takes one damage. It plays the tentacle burst and
// consumes one turn. Input is ignored during a slide or bump.
func (g *Game) frenzyPlayer() {
	g.activateAbility(abilityFrenzy, nil, func() {
		from := pos{x: g.player.X, y: g.player.Y}
		targets := make([]*monster, 0, len(surroundSteps))
		for _, d := range surroundSteps {
			if m := g.monsterAt(from.x+d.x, from.y+d.y); m != nil {
				targets = append(targets, m)
			}
		}
		g.playSound(soundCueAbilityFrenzy)
		for _, m := range targets {
			if m.stunned() || m.confused() {
				g.killMonster(m)
			} else {
				g.attackMonster(m)
			}
		}
		g.frenzies = append(g.frenzies, newFrenzyBurst(from))
	})
}

// regeneratePlayer activates the Regenerate ability when the player has enough
// ability points: it restores the player to full health, spends the ability's
// AP cost and consumes one turn. Input is ignored during a slide or bump.
func (g *Game) regeneratePlayer() {
	g.activateAbility(abilityRegenerate, func() bool {
		return g.player.HP < g.player.MaxHP
	}, func() {
		healed := max(g.player.MaxHP-g.player.HP, 0)
		g.player.HP = g.player.MaxHP
		g.player.bloodiedUntil = 0
		g.player.healFor = healFlashDuration
		g.lowHealthFlashFor = 0
		g.playSound(soundCueAbilityRegenerate)
		g.spawnFloater(g.player.X, g.player.Y, strconv.Itoa(healed), colorHeal)
	})
}

// consumePlayer consumes the corpse stack lying under the player, then
// advances the turn. A single corpse grants one ability point; a pile of two
// or more refills all ability points in the same single turn. Without a corpse
// (or when the ability point cap is reached) it just waits.
func (g *Game) consumePlayer() {
	if g.player.busy() {
		return
	}
	if target, ok := g.forwardExitTarget(); ok {
		g.beginTravelFade(target)
		return
	}
	at := pos{x: g.player.X, y: g.player.Y}
	count := g.corpseCount(at.x, at.y)
	if count <= 0 || g.player.AP >= g.player.MaxAP {
		g.waitPlayerWithSound(true)
		return
	}

	delete(g.corpses, at)
	gained := 1
	if count >= 2 {
		gained = g.player.MaxAP - g.player.AP
		g.player.AP = g.player.MaxAP
		g.playSound(soundCueConsumePile)
	} else {
		g.player.AP++
		g.playSound(soundCueConsumeCorpse)
	}
	g.spawnFloater(g.player.X, g.player.Y, strconv.Itoa(gained), g.themeColors[themeAbility])
	g.waitPlayerWithSound(false)
}

// blinkDestination ray-casts up to teleportDistance tiles in the player's
// facing direction, stopping at the first non-walkable tile. It returns the
// landing tile and whether there is any valid destination. Monsters do not
// block the ray; they are handled by the caller.
func (g *Game) blinkDestination() (pos, bool) {
	if g.player == nil || g.player.facing == (pos{}) {
		return pos{}, false
	}
	from := pos{x: g.player.X, y: g.player.Y}
	endpoint := from
	for range teleportDistance {
		next := pos{x: endpoint.x + g.player.facing.x, y: endpoint.y + g.player.facing.y}
		tile, ok := g.tileAt(next.x, next.y)
		if !ok || !tile.IsWalkable {
			break
		}
		endpoint = next
	}
	if endpoint == from {
		return pos{}, false
	}
	return endpoint, true
}

// teleportPlayer handles the Teleport ability: it blinks the player up to
// teleportDistance tiles in their facing direction, stopping at the first
// non-walkable tile, kills any monster on the landing tile and stuns its
// neighbours. It spends the ability's AP cost and one turn.
func (g *Game) teleportPlayer() {
	var target pos
	g.activateAbility(abilityTeleport, func() bool {
		var ok bool
		target, ok = g.blinkDestination()
		return ok
	}, func() {
		if m := g.monsterAt(target.x, target.y); m != nil {
			g.killMonster(m)
		}
		g.player.teleportFromX, g.player.teleportFromY = g.player.X, g.player.Y
		g.player.X, g.player.Y = target.x, target.y
		g.player.teleportElapsed = 0
		g.player.teleporting = true
		g.playSound(soundCueAbilityTeleport)
		stunned := false
		for _, d := range surroundSteps {
			if m := g.monsterAt(target.x+d.x, target.y+d.y); m != nil {
				stunMonster(m, teleportStunTurns)
				stunned = true
			}
		}
		if stunned {
			g.playSound(soundCueEnemyStun)
		}
		g.triggerAcid(target.x, target.y, g.nextTurn())
	})
}

// movePlayer attempts to move the player by the given offset. Movement is
// blocked while a slide or bump is already in progress. When the destination is
// outside the map or not passable the move is refused and a bump animation
// plays instead. The logical position is committed immediately on a successful
// move so collisions never observe an in-between state.
func (g *Game) movePlayer(dx, dy int) {
	if g.player.busy() {
		return
	}

	// Every move attempt (including a blocked bump and a free pod smash) updates
	// the direction Bleat and Teleport fire in.
	g.player.facing = pos{x: dx, y: dy}

	x, y := g.player.X+dx, g.player.Y+dy

	// Smashing an empty pod is free: it destroys the pod without spending a
	// turn so the player can preempt pods before they get charged.
	if m := g.monsterAt(x, y); m == nil {
		if tile, ok := g.tileAt(x, y); ok && tile.IsPod && !g.podContainsMonster(x, y) {
			g.player.bump(dx, dy)
			g.destroyPod(x, y)
			return
		}
	}

	// One keypress is one player action. If a future slow effect leaves the
	// player without energy, let time advance until it can act again.
	if !g.player.energy.spend() {
		g.advanceTurn()
		return
	}

	// Moving onto a monster attacks it: the monster takes one damage and
	// the player stays put with a bump animation.
	if m := g.monsterAt(x, y); m != nil {
		g.attackMonster(m)
		g.player.bump(dx, dy)
		g.finishPlayerAction()
		return
	}

	tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsWalkable {
		g.bumpBlockedTile(x, y, dx, dy, tile, ok)
		g.finishPlayerAction()
		return
	}

	g.player.fromX, g.player.fromY = g.player.X, g.player.Y
	g.player.X, g.player.Y = x, y
	g.player.elapsed = 0
	g.player.animating = true
	g.playSound(soundCuePlayerMove)
	if tile.IsHazardous {
		g.attackPlayerOnTurn(g.nextTurn(), damageSourceHazard, nil)
	}
	g.triggerAcid(x, y, g.nextTurn())
	g.finishPlayerAction()
}

// bumpBlockedTile plays the bump animation and resolves any terminal, pod or
// hazard effects on a tile the player could not walk into.
func (g *Game) bumpBlockedTile(x, y, dx, dy int, tile config.Tile, ok bool) {
	g.player.bump(dx, dy)
	handled := false
	if ok && tile.IsTerminal {
		if t := g.terminalAt(x, y); t != nil {
			g.damageTerminal(t)
			handled = true
		}
	}
	if ok && tile.IsPod {
		g.destroyPod(x, y)
		handled = true
	}
	if !handled {
		g.playSound(soundCueBump)
	}
	if ok && tile.IsHazardous {
		// This hit resolves before advanceTurn increments the turn, so
		// attribute it to the upcoming turn like player attacks.
		g.attackPlayerOnTurn(g.nextTurn(), damageSourceHazard, nil)
	}
}

// finishPlayerAction advances the turn unless the action killed the player;
// death ends the action before pods and monsters act.
func (g *Game) finishPlayerAction() {
	if g.scene == sceneDeath {
		return
	}
	g.advanceTurn()
}
