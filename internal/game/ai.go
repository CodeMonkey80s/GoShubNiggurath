package game

import (
	"strconv"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

const (
	// zombieName identifies the Zombie among the monster definitions.
	zombieName = "Zombie"
	// mindflyerName identifies the Mindflyer among the monster definitions.
	mindflyerName = "Mindflyer"
	// mindflyerWanderRadius confines the Mindflyer's wander targets to a 9x9
	// tile area centred on its current cell.
	mindflyerWanderRadius = 4
	// mindflyerTeleportTurns is how many game turns pass between Mindflyer
	// teleports while it is not pursuing the player.
	mindflyerTeleportTurns = 20
	// mindflyerTeleportMinDistance is the minimum Manhattan distance of a
	// Mindflyer teleport destination, keeping it well outside its wander area.
	mindflyerTeleportMinDistance = 12
	// mindflyerFleeTurns is how many game turns a Mindflyer avoids the player
	// after draining an ability point from them.
	mindflyerFleeTurns = 10

	// causticName identifies the Caustic among the monster definitions.
	causticName = "Caustic"
	// causticAwaitTurns is how many game turns a Caustic waits between
	// wandering trips while it is not pursuing the player.
	causticAwaitTurns = 7
	// causticWanderRadius confines Caustic wander targets to a 9x9 tile area
	// centred on its current cell.
	causticWanderRadius = 4
	// causticShotRange is the Manhattan distance at which a Caustic stops
	// approaching the player and starts shooting from.
	causticShotRange = 5
	// causticShotCooldownTurns is the minimum number of game turns between
	// two Caustic projectiles.
	causticShotCooldownTurns = 4

	// lurkerName identifies the Lurker among the monster definitions.
	lurkerName = "Lurker"
	// lurkerHideTurns is how many turns a newly spawned Lurker is visible
	// before it disappears from the map while still acting normally.
	lurkerHideTurns = 4

	// confusedWaitChance is the percentage chance that a confused monster
	// waits instead of taking a random step on a due action.
	confusedWaitChance = 75
)

// cardinalSteps is the fixed order in which the AI tries neighbouring cells.
var cardinalSteps = [...]pos{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: -1, y: 0},
	{x: 1, y: 0},
}

// surroundSteps is all eight neighbouring cells (cardinal and diagonal), used
// where an ability affects the full ring around a tile.
var surroundSteps = [...]pos{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: -1, y: 0},
	{x: 1, y: 0},
	{x: -1, y: -1},
	{x: 1, y: -1},
	{x: -1, y: 1},
	{x: 1, y: 1},
}

// actMonster performs one due action for a monster, dispatching to the
// behavior specific to its type. The Zombie targets the player whenever a
// walkable path connects them, even without line of sight, while the Bloater
// requires line of sight; both deal damage when adjacent. Other types have
// dedicated handlers: the Caustic shoots, Ivy charges and fires, the Lurker
// hides and repositions, the Hound eats corpses, the Shoggoth spawns Sloughs,
// a wounded Slough recoils away, and the Mindflyer drains ability points before
// teleporting away.
func (g *Game) actMonster(m *monster) {
	if g.player == nil || g.scene == sceneDeath {
		return
	}
	if m.confused() {
		g.actConfused(m)
		return
	}
	switch m.def.Kind() {
	case config.BehaviorCaustic:
		g.actCaustic(m)
		return
	case config.BehaviorBlueIvy, config.BehaviorRedIvy:
		g.actIvy(m)
		return
	case config.BehaviorLurker:
		g.actLurker(m)
		return
	case config.BehaviorHound:
		g.actHound(m)
		return
	case config.BehaviorShoggoth:
		g.actShoggoth(m)
		return
	case config.BehaviorMindflyer:
		g.actMindflyer(m)
		return
	case config.BehaviorSlough:
		if m.recoilTurns > 0 && g.actSloughRecoil(m) {
			return
		}
	}

	// Zombie, Bloater and an unwounded Slough share this default chase-and-wander behavior, except
	// that the Zombie follows any walkable route to the player rather than
	// requiring line of sight.
	playerPos := pos{x: g.player.X, y: g.player.Y}
	pursues := g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y)
	if m.def.Kind() == config.BehaviorZombie {
		pursues = g.hasWalkablePath(pos{x: m.x, y: m.y}, playerPos)
	}
	if !pursues {
		if m.pursuing {
			g.spawnMonsterFloater(m, "?", colorOrange)
			g.playSound(soundCueEnemyLostTarget)
			m.pursuing = false
			m.hasTarget = false
		}
		if !m.hasTarget || m.target == (pos{x: m.x, y: m.y}) {
			target, ok := g.randomWanderTarget(pos{x: m.x, y: m.y})
			if !ok {
				return
			}
			m.target = target
			m.hasTarget = true
		}
		g.moveMonsterTowardTarget(m, playerPos, func() { g.attackPlayer(m) })
		return
	}

	if !m.pursuing {
		g.spawnMonsterFloater(m, "!", colorOrange)
		g.playSound(soundCueEnemyAlert)
		m.pursuing = true
	}
	m.target = playerPos
	m.hasTarget = true
	g.moveMonsterTowardTarget(m, playerPos, func() { g.attackPlayer(m) })
}

// moveMonsterTowardTarget attacks target when adjacent and m is aimed at it,
// otherwise takes one pathfinding step toward m.target, clearing the target
// when no step is available. onAttack runs after the bump animation starts.
func (g *Game) moveMonsterTowardTarget(m *monster, target pos, onAttack func()) {
	if m.target == target {
		dx, dy := target.x-m.x, target.y-m.y
		if abs(dx)+abs(dy) == 1 {
			m.bump(dx, dy)
			onAttack()
			return
		}
	}

	step, ok := g.nextStep(pos{x: m.x, y: m.y}, m.target)
	if !ok || !g.monsterCanEnter(step.x, step.y) {
		// Target is unreachable or occupied; pick a fresh one next action.
		m.hasTarget = false
		return
	}

	g.moveMonsterTo(m, step)
}

// actConfused performs one due action for a confused monster: it mostly waits
// and otherwise takes a random cardinal step into a free walkable cell. It
// never pursues or attacks the player while confused.
func (g *Game) actConfused(m *monster) {
	m.pursuing = false
	m.hasTarget = false
	if isIvy(m) {
		return
	}
	if g.rng == nil || g.rng.Intn(100) < confusedWaitChance {
		return
	}
	dir := cardinalSteps[g.rng.Intn(len(cardinalSteps))]
	step := pos{x: m.x + dir.x, y: m.y + dir.y}
	if !g.monsterCanEnter(step.x, step.y) {
		return
	}
	g.moveMonsterTo(m, step)
}

// actMindflyer performs one due action for the Mindflyer. While it can see the
// player it closes in and, on contact, drains one ability point before
// teleporting away and avoiding the player for mindflyerFleeTurns turns.
// Otherwise it wanders near itself and periodically teleports far away.
func (g *Game) actMindflyer(m *monster) {
	if g.player == nil {
		return
	}
	playerPos := pos{x: g.player.X, y: g.player.Y}

	// After a drain the Mindflyer retreats until the flee window closes.
	if g.turn < m.fleeUntil {
		g.actMindflyerFlee(m, playerPos)
		return
	}

	if !g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y) {
		if m.pursuing {
			g.spawnMonsterFloater(m, "?", colorOrange)
			g.playSound(soundCueEnemyLostTarget)
			m.pursuing = false
			m.hasTarget = false
		}
		if g.turn-m.lastTeleportTurn >= mindflyerTeleportTurns {
			if g.teleportMindflyer(m) {
				return
			}
		}
		if !m.hasTarget || m.target == (pos{x: m.x, y: m.y}) {
			target, ok := g.randomWanderTargetAround(pos{x: m.x, y: m.y}, mindflyerWanderRadius)
			if !ok {
				return
			}
			m.target = target
			m.hasTarget = true
		}
		g.moveMonsterTowardTarget(m, playerPos, func() { g.mindflyerDrain(m) })
		return
	}

	if !m.pursuing {
		g.spawnMonsterFloater(m, "!", colorOrange)
		g.playSound(soundCueEnemyAlert)
		m.pursuing = true
	}
	m.target = playerPos
	m.hasTarget = true
	g.moveMonsterTowardTarget(m, playerPos, func() { g.mindflyerDrain(m) })
}

// actMindflyerFlee moves the Mindflyer one step away from the player during
// its post-drain retreat.
func (g *Game) actMindflyerFlee(m *monster, playerPos pos) {
	step, ok := g.stepAwayFrom(m, playerPos)
	if !ok {
		return
	}
	g.moveMonsterTo(m, step)
}

// mindflyerDrain steals one ability point from the player and sends the
// Mindflyer fading to a distant cell before it avoids the player for
// mindflyerFleeTurns turns.
func (g *Game) mindflyerDrain(m *monster) {
	g.drainPlayerAbility(1)
	m.fleeUntil = g.turn + mindflyerFleeTurns
	g.teleportMindflyer(m)
}

// actLurker performs one due action for the Lurker. It pursues the player like
// a regular monster, but after each attack it walks around to a different,
// randomly chosen side of the player before attacking again. Status floaters
// are suppressed while hidden so they do not reveal its position.
func (g *Game) actLurker(m *monster) {
	if g.player == nil {
		return
	}
	playerPos := pos{x: g.player.X, y: g.player.Y}
	if !g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y) {
		if m.pursuing {
			if g.monsterVisible(m) {
				g.spawnMonsterFloater(m, "?", colorOrange)
				g.playSound(soundCueEnemyLostTarget)
			}
			m.pursuing = false
			m.hasTarget = false
		}
		m.repositioning = false
		m.repositionDir = pos{}
		if !m.hasTarget || m.target == (pos{x: m.x, y: m.y}) {
			target, ok := g.randomWanderTarget(pos{x: m.x, y: m.y})
			if !ok {
				return
			}
			m.target = target
			m.hasTarget = true
		}
		step, ok := g.nextStep(pos{x: m.x, y: m.y}, m.target)
		if !ok || !g.monsterCanEnter(step.x, step.y) {
			m.hasTarget = false
			return
		}
		g.moveMonsterTo(m, step)
		return
	}

	if !m.pursuing {
		if g.monsterVisible(m) {
			g.spawnMonsterFloater(m, "!", colorOrange)
			g.playSound(soundCueEnemyAlert)
		}
		m.pursuing = true
	}
	m.target = playerPos
	m.hasTarget = true

	if m.repositioning && g.actLurkerReposition(m, playerPos) {
		return
	}

	g.moveMonsterTowardTarget(m, playerPos, func() {
		g.attackPlayer(m)
		dx, dy := playerPos.x-m.x, playerPos.y-m.y
		m.lastAttackDir = pos{x: -dx, y: -dy}
		m.repositioning = true
		m.repositionDir = pos{}
		m.hasTarget = false
	})
}

// actLurkerReposition takes one step toward the adjacent tile on the Lurker's
// chosen side of the player. It reports whether it consumed the action
// moving; when the Lurker has reached the new side, or no alternate side is
// available, it clears the reposition state so the next action can attack.
func (g *Game) actLurkerReposition(m *monster, playerPos pos) bool {
	current := pos{x: m.x, y: m.y}
	target := pos{x: playerPos.x + m.repositionDir.x, y: playerPos.y + m.repositionDir.y}
	if m.repositionDir == (pos{}) || !g.monsterCanEnter(target.x, target.y) {
		dir, ok := g.lurkerRepositionDir(m, playerPos)
		if !ok {
			m.repositioning = false
			m.repositionDir = pos{}
			return false
		}
		m.repositionDir = dir
		target = pos{x: playerPos.x + dir.x, y: playerPos.y + dir.y}
	}
	if current == target {
		m.repositioning = false
		m.repositionDir = pos{}
		return false
	}
	step, ok := g.nextStep(current, target)
	if !ok || !g.monsterCanEnter(step.x, step.y) {
		m.repositioning = false
		m.repositionDir = pos{}
		return false
	}
	g.moveMonsterTo(m, step)
	if step == target {
		m.repositioning = false
		m.repositionDir = pos{}
	}
	return true
}

// lurkerRepositionDir picks a random cardinal side of the player different
// from the Lurker's last attack side whose adjacent tile is free, walkable and
// reachable. It returns false if no such side exists.
func (g *Game) lurkerRepositionDir(m *monster, playerPos pos) (pos, bool) {
	current := pos{x: m.x, y: m.y}
	candidates := make([]pos, 0, len(cardinalSteps)-1)
	for _, d := range cardinalSteps {
		if d == m.lastAttackDir {
			continue
		}
		target := pos{x: playerPos.x + d.x, y: playerPos.y + d.y}
		if !g.monsterCanEnter(target.x, target.y) {
			continue
		}
		if current != target {
			if _, ok := g.nextStep(current, target); !ok {
				continue
			}
		}
		candidates = append(candidates, d)
	}
	if len(candidates) == 0 {
		return pos{}, false
	}
	if g.rng == nil {
		return candidates[0], true
	}
	return candidates[g.rng.Intn(len(candidates))], true
}

// actCaustic performs one due action for the Caustic. While the player is in
// sight it closes in until it is causticShotRange tiles away on the same row
// or column and fires on its cooldown, never backing away if the player closes
// the distance. Otherwise it awaits for causticAwaitTurns and then walks to a
// random nearby cell.
func (g *Game) actCaustic(m *monster) {
	if g.player == nil {
		return
	}
	playerPos := pos{x: g.player.X, y: g.player.Y}
	if g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y) {
		if !m.pursuing {
			g.spawnMonsterFloater(m, "!", colorOrange)
			g.playSound(soundCueEnemyAlert)
			m.pursuing = true
		}
		g.actCausticPursuit(m, playerPos)
		return
	}

	if m.pursuing {
		g.spawnMonsterFloater(m, "?", colorOrange)
		g.playSound(soundCueEnemyLostTarget)
		m.pursuing = false
		m.hasTarget = false
		m.nextWanderTurn = g.turn + causticAwaitTurns
	}

	if !m.hasTarget && g.turn < m.nextWanderTurn {
		return
	}
	if !m.hasTarget {
		target, ok := g.randomWanderTargetAround(pos{x: m.x, y: m.y}, causticWanderRadius)
		if !ok {
			m.nextWanderTurn = g.turn + causticAwaitTurns
			return
		}
		m.target = target
		m.hasTarget = true
	}

	current := pos{x: m.x, y: m.y}
	if current == m.target {
		m.hasTarget = false
		m.nextWanderTurn = g.turn + causticAwaitTurns
		return
	}

	step, ok := g.nextStep(current, m.target)
	if !ok || !g.monsterCanEnter(step.x, step.y) {
		m.hasTarget = false
		m.nextWanderTurn = g.turn + causticAwaitTurns
		return
	}
	g.moveMonsterTo(m, step)
	if step == m.target {
		m.hasTarget = false
		m.nextWanderTurn = g.turn + causticAwaitTurns
	}
}

// actCausticPursuit moves the Caustic toward the player while further than
// its shot range or not aligned on the same row or column, then fires the
// projectile along a cardinal direction whenever the cooldown allows. It
// deliberately never steps away when the player gets closer than shot range.
func (g *Game) actCausticPursuit(m *monster, playerPos pos) {
	dx := playerPos.x - m.x
	dy := playerPos.y - m.y
	dist := abs(dx) + abs(dy)
	aligned := dx == 0 || dy == 0
	if dist > causticShotRange || !aligned {
		step, ok := g.nextStep(pos{x: m.x, y: m.y}, playerPos)
		if !ok || !g.monsterCanEnter(step.x, step.y) {
			return
		}
		g.moveMonsterTo(m, step)
		return
	}
	if g.turn < m.nextShotTurn {
		return
	}
	g.causticFire(m, playerPos)
}

// causticFire launches a projectile along a cardinal direction toward
// playerPos. Damage resolves at the first blocker along the line: another
// monster takes the hit instead of the player, and walls stop the shot
// harmlessly. The projectile animation flies from the Caustic to the impact
// cell.
func (g *Game) causticFire(m *monster, playerPos pos) {
	from := pos{x: m.x, y: m.y}
	impact, hitMonster, hitPlayer := g.projectileImpact(m, playerPos)
	m.nextShotTurn = g.turn + causticShotCooldownTurns
	g.projectiles = append(g.projectiles, newProjectile(from, impact, m.color))
	g.playSound(soundCueCausticFire)

	switch {
	case hitMonster != nil:
		// The shot resolves during advanceTurn, so it belongs to the current
		// (already incremented) turn rather than the upcoming one.
		g.attackMonsterOnTurn(hitMonster, g.turn)
	case hitPlayer:
		g.attackPlayer(m)
	default:
		g.playSound(soundCueProjectileHitWall)
	}
}

// projectileImpact traces a shot from m toward target and returns the impact
// cell and any monster or player hit. The first opaque tile or monster stops
// the shot; the firing monster does not block its own projectile.
func (g *Game) projectileImpact(m *monster, target pos) (pos, *monster, bool) {
	from := pos{x: m.x, y: m.y}
	impact := target
	for _, cell := range lineCells(from, target) {
		if tile, ok := g.tileAt(cell.x, cell.y); !ok || !tile.IsTransparent {
			return cell, nil, false
		}
		if other := g.monsterAt(cell.x, cell.y); other != nil && other != m {
			return cell, other, false
		}
		if cell == target {
			return cell, nil, true
		}
	}
	return impact, nil, false
}

// lineCells returns the cells a Bresenham line passes through from from to
// to, excluding from and including to.
func lineCells(from, to pos) []pos {
	dx := abs(to.x - from.x)
	dy := abs(to.y - from.y)
	sx := -1
	if from.x < to.x {
		sx = 1
	}
	sy := -1
	if from.y < to.y {
		sy = 1
	}

	x, y := from.x, from.y
	err := dx - dy
	var cells []pos
	for x != to.x || y != to.y {
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x += sx
		}
		if e2 < dx {
			err += dx
			y += sy
		}
		cells = append(cells, pos{x: x, y: y})
	}
	return cells
}

// Death cause values recorded in Game.deathCause.
const (
	deathCauseSuicide = "suicide"
	deathCauseMonster = "monster"
	deathCauseAcid    = "acid"
	deathCauseHazard  = "hazard"
)

// damageSource identifies what damaged the player so a lethal hit records the
// matching death cause.
type damageSource int

const (
	damageSourceMonster damageSource = iota
	damageSourceAcid
	damageSourceHazard
)

// attackPlayer applies one monster hit to the player on the current turn:
// 1 HP damage, a floating red "1" and a bright-red bloodied state for
// bloodiedTurns. Reaching zero HP ends the run via the death scene with the
// attacking monster as the death cause.
func (g *Game) attackPlayer(attacker *monster) {
	g.attackPlayerOnTurn(g.turn, damageSourceMonster, attacker)
}

// attackPlayerOnTurn applies a hit from source attributed to hitTurn, so
// callers that resolve damage before advanceTurn's increment can mark the
// upcoming turn instead.
func (g *Game) attackPlayerOnTurn(hitTurn int, source damageSource, attacker *monster) {
	if g.player == nil || g.player.dead {
		return
	}
	g.player.HP--
	if g.player.HP == 1 {
		g.triggerLowHealthFlash()
	}
	g.playSound(soundCueHurt)
	if !g.bloodDisabled {
		g.player.bloodiedUntil = hitTurn + bloodiedTurns
	}
	g.spawnFloater(g.player.X, g.player.Y, "1", g.bloodBrightColor())
	if g.player.HP <= 0 {
		g.recordDeathCause(source, attacker)
		g.killPlayer()
	}
}

// recordDeathCause stores the cause and, for monster kills, the monster's
// configured name.
func (g *Game) recordDeathCause(source damageSource, attacker *monster) {
	if g.deathCause != "" {
		return
	}
	switch source {
	case damageSourceMonster:
		g.deathCause = deathCauseMonster
		g.deathMonster = ""
		if attacker != nil {
			g.deathMonster = attacker.def.Name
		}
	case damageSourceAcid:
		g.deathCause = deathCauseAcid
		g.deathMonster = ""
	case damageSourceHazard:
		g.deathCause = deathCauseHazard
		g.deathMonster = ""
	}
}

// drainPlayerAbility removes n ability points from the player, floored at
// zero. It shows a floating "-n" indicator in the ability color and cannot
// kill the player. It reports how many points were actually drained.
func (g *Game) drainPlayerAbility(n int) int {
	if g.player == nil || g.player.dead || n <= 0 || g.player.AP <= 0 {
		return 0
	}
	drained := min(n, g.player.AP)
	g.player.AP -= drained
	g.playSound(soundCueAbilityDenied)
	g.spawnFloater(g.player.X, g.player.Y, "-"+strconv.Itoa(drained), g.themeColors[themeAbility])
	return drained
}

// killPlayer ends the run: the player's sprite settles on its tile, turns into
// a blood-red corpse glyph and the death screen replaces the play scene.
func (g *Game) killPlayer() {
	if g.deathCause == "" {
		g.deathCause = deathCauseSuicide
		g.deathMonster = ""
	}
	g.cancelTravelFade()
	g.clearPendingInput()
	g.lowHealthFlashFor = 0
	if g.player != nil && !g.player.dead {
		g.playSound(soundCuePlayerDeath)
		g.playMusic(musicCueDeath)
		g.player.HP = 0
		g.player.Glyph = corpseGlyph
		g.player.dead = true
		// Stop any in-flight slide, bump or teleport so the corpse rests on
		// its logical tile instead of mid-animation.
		g.player.stop()
	}
	g.deathElapsed = 0
	g.scene = sceneDeath
}

// monsterCanEnter reports whether a monster may step into (x, y): the cell
// must be walkable and free of other monsters and the player.
func (g *Game) monsterCanEnter(x, y int) bool {
	tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsWalkable {
		return false
	}
	if g.monsterAt(x, y) != nil {
		return false
	}
	if g.player != nil && g.player.X == x && g.player.Y == y {
		return false
	}
	return true
}

// randomWanderTarget picks a random walkable cell other than the monster's
// current cell, the player's cell, and cells occupied by other monsters.
func (g *Game) randomWanderTarget(from pos) (pos, bool) {
	return g.randomWanderTargetAround(from, -1)
}

// randomWanderTargetAround picks a random free walkable cell within radius
// tiles of from in both axes. A negative radius searches the whole map.
func (g *Game) randomWanderTargetAround(from pos, radius int) (pos, bool) {
	if g.rng == nil || g.gameMap == nil {
		return pos{}, false
	}

	var reachable map[pos]bool
	if radius >= 0 {
		reachable = g.reachableFrom(from)
	}

	var cells []pos
	g.forEachFreeWalkableCell(from, func(p pos) {
		if radius >= 0 && (abs(p.x-from.x) > radius || abs(p.y-from.y) > radius) {
			return
		}
		if radius >= 0 && !reachable[p] {
			return
		}
		cells = append(cells, p)
	})
	if len(cells) == 0 {
		return pos{}, false
	}
	return cells[g.rng.Intn(len(cells))], true
}

// forEachFreeWalkableCell calls fn for every walkable map cell other than from
// that is free of the player and other monsters, in row-major grid order.
func (g *Game) forEachFreeWalkableCell(from pos, fn func(pos)) {
	gridCells(g.gameMap, func(x, y int, key rune) {
		tile, ok := g.tiles.LookupRune(key)
		if !ok || !tile.IsWalkable {
			return
		}
		p := pos{x: x, y: y}
		if p == from {
			return
		}
		if g.player != nil && p == (pos{x: g.player.X, y: g.player.Y}) {
			return
		}
		if g.monsterAt(x, y) != nil {
			return
		}
		fn(p)
	})
}

// hasWalkablePath reports whether a four-directional path of walkable tiles
// connects from to to, ignoring other monsters. Non-walkable tiles (including
// transparent barriers) block the route.
func (g *Game) hasWalkablePath(from, to pos) bool {
	if from == to {
		return true
	}
	visited := map[pos]bool{from: true}
	queue := []pos{from}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range cardinalSteps {
			next := pos{x: cur.x + d.x, y: cur.y + d.y}
			if visited[next] {
				continue
			}
			tile, ok := g.tileAt(next.x, next.y)
			if !ok || !tile.IsWalkable {
				continue
			}
			if next == to {
				return true
			}
			visited[next] = true
			queue = append(queue, next)
		}
	}
	return false
}

// reachableFrom returns every cell reachable from from by a four-directional
// walk over cells a monster may enter. It performs one BFS, used when selecting
// wander targets so each candidate does not need its own path search.
func (g *Game) reachableFrom(from pos) map[pos]bool {
	visited := map[pos]bool{from: true}
	queue := []pos{from}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range cardinalSteps {
			next := pos{x: cur.x + d.x, y: cur.y + d.y}
			if visited[next] || !g.monsterCanEnter(next.x, next.y) {
				continue
			}
			visited[next] = true
			queue = append(queue, next)
		}
	}
	return visited
}

// teleportMindflyer moves a Mindflyer to a random far-away free walkable cell
// and starts its teleport fade animation. It reports whether a destination
// was found.
func (g *Game) teleportMindflyer(m *monster) bool {
	from := pos{x: m.x, y: m.y}
	target, ok := g.randomMindflyerTeleportTarget(from)
	if !ok {
		return false
	}

	g.teleportMonster(m, target)
	return true
}

// teleportMonster moves m to target immediately and starts its teleport fade
// animation, updating map occupancy and clearing any pursuit state.
func (g *Game) teleportMonster(m *monster, target pos) {
	from := pos{x: m.x, y: m.y}
	delete(g.monsterPos, from)
	m.teleportFromX, m.teleportFromY = from.x, from.y
	m.x, m.y = target.x, target.y
	g.monsterPos[target] = m

	m.animating = false
	m.bumping = false
	m.elapsed = 0
	m.bumpElapsed = 0
	m.teleportElapsed = 0
	m.teleporting = true

	m.hasTarget = false
	m.lastTeleportTurn = g.turn
	g.playSound(soundCueMonsterTeleport)
}

// randomMindflyerTeleportTarget picks a free walkable cell at least
// mindflyerTeleportMinDistance Manhattan tiles from from. If the map has no
// such cell it falls back to the farthest available cells.
func (g *Game) randomMindflyerTeleportTarget(from pos) (pos, bool) {
	return g.randomDistantFreeCell(from, from, mindflyerTeleportMinDistance)
}

// randomDistantFreeCell picks a random free walkable cell (other than from)
// at least minDist Manhattan tiles from center. When no cell is far enough it
// falls back to the cells farthest from center.
func (g *Game) randomDistantFreeCell(from, center pos, minDist int) (pos, bool) {
	if g.rng == nil || g.gameMap == nil {
		return pos{}, false
	}

	var distant, all []pos
	maxDist := -1
	g.forEachFreeWalkableCell(from, func(p pos) {
		dist := abs(p.x-center.x) + abs(p.y-center.y)
		all = append(all, p)
		if dist >= minDist {
			distant = append(distant, p)
		}
		if dist > maxDist {
			maxDist = dist
		}
	})

	if len(distant) > 0 {
		return distant[g.rng.Intn(len(distant))], true
	}
	if len(all) == 0 {
		return pos{}, false
	}

	var farthest []pos
	for _, p := range all {
		if abs(p.x-center.x)+abs(p.y-center.y) == maxDist {
			farthest = append(farthest, p)
		}
	}
	return farthest[g.rng.Intn(len(farthest))], true
}

// nextStep returns the first cell of a shortest four-directional path from
// from to goal, routing around walls and monsters. The goal cell itself may
// be occupied by the player, since that is the chase target.
func (g *Game) nextStep(from, goal pos) (pos, bool) {
	if from == goal {
		return pos{}, false
	}

	first := make(map[pos]pos)
	visited := map[pos]bool{from: true}
	queue := make([]pos, 0, 32)
	queue = append(queue, from)

	for head := 0; head < len(queue); head++ {
		cur := queue[head]

		for _, d := range cardinalSteps {
			next := pos{x: cur.x + d.x, y: cur.y + d.y}
			if visited[next] {
				continue
			}
			if next == goal {
				if cur == from {
					return next, true
				}
				return first[cur], true
			}
			if !g.monsterCanEnter(next.x, next.y) {
				continue
			}
			visited[next] = true
			if cur == from {
				first[next] = next
			} else {
				first[next] = first[cur]
			}
			queue = append(queue, next)
		}
	}

	return pos{}, false
}
