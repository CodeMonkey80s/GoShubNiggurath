package game

const (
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
)

// cardinalSteps is the fixed order in which the AI tries neighbouring cells.
var cardinalSteps = [...]pos{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: -1, y: 0},
	{x: 1, y: 0},
}

// actMonster performs one due action for a monster. It switches its target to
// the player when it has line of sight, otherwise wanders toward a random
// walkable point. The Mindflyer wanders within a small area around itself and
// periodically teleports far away when not pursuing the player. It attacks
// when adjacent to the player and moves one step toward its target otherwise.
func (g *Game) actMonster(m *monster) {
	if g.player == nil || g.scene == sceneDeath {
		return
	}
	if m.teleporting {
		return
	}
	if m.def.Name == causticName {
		g.actCaustic(m)
		return
	}

	mindflyer := m.def.Name == mindflyerName
	playerPos := pos{x: g.player.X, y: g.player.Y}
	if g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y) {
		if !m.pursuing {
			g.spawnMonsterFloater(m, "!", colorOrange)
			m.pursuing = true
		}
		m.target = playerPos
		m.hasTarget = true
	} else {
		if m.pursuing {
			g.spawnMonsterFloater(m, "?", colorOrange)
			m.pursuing = false
			m.hasTarget = false
		}
		if mindflyer && g.turn-m.lastTeleportTurn >= mindflyerTeleportTurns {
			if g.teleportMindflyer(m) {
				return
			}
		}
		if !m.hasTarget || m.target == (pos{x: m.x, y: m.y}) {
			var (
				target pos
				ok     bool
			)
			if mindflyer {
				target, ok = g.randomWanderTargetAround(pos{x: m.x, y: m.y}, mindflyerWanderRadius)
			} else {
				target, ok = g.randomWanderTarget(pos{x: m.x, y: m.y})
			}
			if !ok {
				return
			}
			m.target = target
			m.hasTarget = true
		}
	}

	if m.target == playerPos {
		dx, dy := g.player.X-m.x, g.player.Y-m.y
		if abs(dx)+abs(dy) == 1 {
			m.bump(dx, dy)
			g.attackPlayer()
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

// actCaustic performs one due action for the Caustic. While the player is in
// sight it closes in until it is causticShotRange tiles away on the same row
// or column and fires on its cooldown, never backing away if the player closes
// the distance. Otherwise it awaits for causticAwaitTurns and then walks to a
// random nearby cell.
func (g *Game) actCaustic(m *monster) {
	playerPos := pos{x: g.player.X, y: g.player.Y}
	if g.hasLineOfSight(m.x, m.y, g.player.X, g.player.Y) {
		if !m.pursuing {
			g.spawnMonsterFloater(m, "!", colorOrange)
			m.pursuing = true
		}
		g.actCausticPursuit(m, playerPos)
		return
	}

	if m.pursuing {
		g.spawnMonsterFloater(m, "?", colorOrange)
		m.pursuing = false
		m.hasTarget = false
		m.nextWanderTurn = g.turn + causticAwaitTurns
	}

	if !m.hasTarget {
		if g.turn < m.nextWanderTurn {
			return
		}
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
	impact := playerPos
	var (
		hitMonster *monster
		hitPlayer  bool
	)
	for _, cell := range lineCells(from, playerPos) {
		if tile, ok := g.tileAt(cell.x, cell.y); !ok || !tile.IsTransparent {
			impact = cell
			break
		}
		if other := g.monsterAt(cell.x, cell.y); other != nil && other != m {
			impact = cell
			hitMonster = other
			break
		}
		if cell == playerPos {
			impact = cell
			hitPlayer = true
			break
		}
	}

	m.nextShotTurn = g.turn + causticShotCooldownTurns
	g.projectiles = append(g.projectiles, newProjectile(from, impact, m.color))

	switch {
	case hitMonster != nil:
		// The shot resolves during advanceTurn, so it belongs to the current
		// (already incremented) turn rather than the upcoming one.
		g.attackMonsterOnTurn(hitMonster, g.turn)
	case hitPlayer:
		g.attackPlayer()
	}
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

// attackPlayer applies one enemy hit to the player on the current turn: 1 HP
// damage, a floating red "1", a bright-red bloodied state for bloodiedTurns
// and a permanent blood splatter on the player's tile. Reaching zero HP ends
// the run via the death scene.
func (g *Game) attackPlayer() {
	g.attackPlayerOnTurn(g.turn)
}

// attackPlayerOnTurn applies an enemy hit attributed to hitTurn, so callers
// that resolve damage before advanceTurn's increment can mark the upcoming
// turn instead.
func (g *Game) attackPlayerOnTurn(hitTurn int) {
	g.player.HP--
	if !g.bloodDisabled {
		g.player.bloodiedUntil = hitTurn + bloodiedTurns
	}
	g.splashBlood(g.player.X, g.player.Y)
	g.spawnFloater(g.player.X, g.player.Y, "1", g.bloodBrightColor())
	if g.player.HP <= 0 {
		g.splashBloodCross(g.player.X, g.player.Y)
		g.killPlayer()
	}
}

// killPlayer ends the run: the player's sprite settles on its tile, turns into
// a blood-red corpse glyph and the death screen replaces the play scene. Blood
// splashing on death is handled by the caller so quitting via ESC leaves no
// splatter.
func (g *Game) killPlayer() {
	if g.player != nil {
		g.player.HP = 0
		g.player.Glyph = corpseGlyph
		g.player.dead = true
		// Stop any in-flight slide, bump or teleport so the corpse rests on
		// its logical tile instead of mid-animation.
		g.player.animating = false
		g.player.bumping = false
		g.player.teleporting = false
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
	gridCells(g.gameMap, func(x, y int, key rune) {
		tile, ok := g.tiles.LookupRune(key)
		if !ok || !tile.IsWalkable {
			return
		}
		if radius >= 0 && (abs(x-from.x) > radius || abs(y-from.y) > radius) {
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
	return true
}

// randomMindflyerTeleportTarget picks a free walkable cell at least
// mindflyerTeleportMinDistance Manhattan tiles from from. If the map has no
// such cell it falls back to the farthest available cells.
func (g *Game) randomMindflyerTeleportTarget(from pos) (pos, bool) {
	if g.rng == nil || g.gameMap == nil {
		return pos{}, false
	}

	var distant, all []pos
	maxDist := -1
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
		dist := abs(x-from.x) + abs(y-from.y)
		all = append(all, p)
		if dist >= mindflyerTeleportMinDistance {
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
		if abs(p.x-from.x)+abs(p.y-from.y) == maxDist {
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
