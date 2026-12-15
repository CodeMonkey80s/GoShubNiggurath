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

	m.fromX, m.fromY = m.x, m.y
	m.x, m.y = step.x, step.y
	m.elapsed = 0
	m.animating = true
	delete(g.monsterPos, pos{x: m.fromX, y: m.fromY})
	g.monsterPos[pos{x: m.x, y: m.y}] = m
}

// attackPlayer applies one enemy hit to the player: 1 HP damage, a floating
// red "1", a bright-red bloodied state for bloodiedTurns and a permanent blood
// splatter on the player's tile. Reaching zero HP ends the run via the death
// scene.
func (g *Game) attackPlayer() {
	g.player.HP--
	if !g.bloodDisabled {
		g.player.bloodiedUntil = g.turn + bloodiedTurns
	}
	g.splashBlood(g.player.X, g.player.Y)
	g.spawnFloater(g.player.X, g.player.Y, "1", g.bloodBrightColor())
	if g.player.HP <= 0 {
		g.player.HP = 0
		g.splashBloodCross(g.player.X, g.player.Y)
		g.scene = sceneDeath
	}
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

	var cells []pos
	for y, line := range g.gameMap.Grid {
		for x, key := range []rune(line) {
			tile, ok := g.tiles.Lookup(string(key))
			if !ok || !tile.IsWalkable {
				continue
			}
			if radius >= 0 && (abs(x-from.x) > radius || abs(y-from.y) > radius) {
				continue
			}
			p := pos{x: x, y: y}
			if p == from {
				continue
			}
			if g.player != nil && p == (pos{x: g.player.X, y: g.player.Y}) {
				continue
			}
			if g.monsterAt(x, y) != nil {
				continue
			}
			if radius >= 0 {
				if _, reachable := g.nextStep(from, p); !reachable {
					continue
				}
			}
			cells = append(cells, p)
		}
	}
	if len(cells) == 0 {
		return pos{}, false
	}
	return cells[g.rng.Intn(len(cells))], true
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
	for y, line := range g.gameMap.Grid {
		for x, key := range []rune(line) {
			tile, ok := g.tiles.Lookup(string(key))
			if !ok || !tile.IsWalkable {
				continue
			}
			p := pos{x: x, y: y}
			if p == from {
				continue
			}
			if g.player != nil && p == (pos{x: g.player.X, y: g.player.Y}) {
				continue
			}
			if g.monsterAt(x, y) != nil {
				continue
			}
			dist := abs(x-from.x) + abs(y-from.y)
			all = append(all, p)
			if dist >= mindflyerTeleportMinDistance {
				distant = append(distant, p)
			}
			if dist > maxDist {
				maxDist = dist
			}
		}
	}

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
	queue := []pos{from}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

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
