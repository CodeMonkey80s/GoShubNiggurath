package game

// cardinalSteps is the fixed order in which the AI tries neighbouring cells.
var cardinalSteps = [...]pos{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: -1, y: 0},
	{x: 1, y: 0},
}

// actMonster performs one due action for a monster. It switches its target to
// the player when it has line of sight, otherwise wanders toward a random
// walkable point. It attacks when adjacent to the player and moves one step
// toward its target otherwise.
func (g *Game) actMonster(m *monster) {
	if g.player == nil || g.scene == sceneDeath {
		return
	}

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
		if !m.hasTarget || m.target == (pos{x: m.x, y: m.y}) {
			target, ok := g.randomWanderTarget(pos{x: m.x, y: m.y})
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
	if g.rng == nil {
		return pos{}, false
	}

	var cells []pos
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
			cells = append(cells, p)
		}
	}
	if len(cells) == 0 {
		return pos{}, false
	}
	return cells[g.rng.Intn(len(cells))], true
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
