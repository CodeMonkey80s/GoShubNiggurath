package game

const (
	// houndName identifies the Hound among the monster definitions.
	houndName = "Hound"
	// houndFleeTurns is how many game turns a Hound avoids the player after
	// eating a corpse.
	houndFleeTurns = 10
)

// actHound performs one due action for the Hound. It prefers food over
// fighting: while any corpse lies on the map it heads for the nearest one and
// eats it, then keeps clear of the player for houndFleeTurns turns. Only when
// the map holds no corpses does it hunt and attack the player.
func (g *Game) actHound(m *monster) {
	playerPos := pos{x: g.player.X, y: g.player.Y}

	// After a meal the Hound retreats until the flee window closes.
	if g.turn < m.fleeUntil {
		g.actHoundFlee(m, playerPos)
		return
	}

	if target, ok := g.nearestReachableCorpse(pos{x: m.x, y: m.y}); ok {
		g.actHoundSeek(m, target)
		return
	}

	g.actHoundHunt(m, playerPos)
}

// actHoundFlee moves the Hound one step away from the player, choosing the
// step that maximizes distance from them.
func (g *Game) actHoundFlee(m *monster, playerPos pos) {
	step, ok := g.stepAwayFrom(m, playerPos)
	if !ok {
		return
	}
	g.moveMonsterTo(m, step)
}

// actHoundSeek steps the Hound toward a corpse and eats it once adjacent.
func (g *Game) actHoundSeek(m *monster, target pos) {
	dx, dy := target.x-m.x, target.y-m.y
	if dx == 0 && dy == 0 {
		g.houndEat(m, target)
		return
	}
	if abs(dx)+abs(dy) == 1 {
		if !g.monsterCanEnter(target.x, target.y) {
			return
		}
		g.moveMonsterTo(m, target)
		g.houndEat(m, target)
		return
	}
	step, ok := g.nextStep(pos{x: m.x, y: m.y}, target)
	if !ok || !g.monsterCanEnter(step.x, step.y) {
		return
	}
	g.moveMonsterTo(m, step)
}

// actHoundHunt chases the player and attacks when adjacent.
func (g *Game) actHoundHunt(m *monster, playerPos pos) {
	dx, dy := playerPos.x-m.x, playerPos.y-m.y
	if abs(dx)+abs(dy) == 1 {
		m.bump(dx, dy)
		g.attackPlayer(m)
		return
	}
	step, ok := g.nextStep(pos{x: m.x, y: m.y}, playerPos)
	if !ok || !g.monsterCanEnter(step.x, step.y) {
		return
	}
	g.moveMonsterTo(m, step)
}

// houndEat consumes one corpse from the tile and sends the Hound running from
// the player for houndFleeTurns turns.
func (g *Game) houndEat(m *monster, at pos) {
	n := g.corpseCount(at.x, at.y)
	if n <= 0 {
		return
	}
	if n == 1 {
		delete(g.corpses, at)
	} else {
		g.corpses[at] = n - 1
	}
	m.fleeUntil = g.turn + houndFleeTurns
	g.playSound(soundCueConsumeCorpse)
	g.spawnFloater(at.x, at.y, string(corpseGlyph), g.bloodBrightColor())
}

// nearestReachableCorpse returns the corpse cell nearest to from by Manhattan
// distance that the Hound can path to, or false when none is reachable. Ties
// break toward the top-left.
func (g *Game) nearestReachableCorpse(from pos) (pos, bool) {
	var best pos
	found := false
	bestDist := 0
	for p, count := range g.corpses {
		if count <= 0 {
			continue
		}
		if p != from {
			if _, ok := g.nextStep(from, p); !ok {
				continue
			}
		}
		dist := abs(p.x-from.x) + abs(p.y-from.y)
		closer := dist < bestDist
		tie := dist == bestDist && (p.x < best.x || (p.x == best.x && p.y < best.y))
		if !found || closer || tie {
			best, found, bestDist = p, true, dist
		}
	}
	return best, found
}

// stepAwayFrom returns the cardinal step from m that maximizes Manhattan
// distance from target, choosing among cells the monster may enter. Ties
// break toward the first candidate in cardinal order.
func (g *Game) stepAwayFrom(m *monster, target pos) (pos, bool) {
	var best pos
	found := false
	bestDist := -1
	for _, d := range cardinalSteps {
		step := pos{x: m.x + d.x, y: m.y + d.y}
		if !g.monsterCanEnter(step.x, step.y) {
			continue
		}
		dist := abs(step.x-target.x) + abs(step.y-target.y)
		if !found || dist > bestDist {
			best, found, bestDist = step, true, dist
		}
	}
	return best, found
}
