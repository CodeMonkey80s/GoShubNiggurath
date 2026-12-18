package game

import "github.com/CodeMonkey80s/GoShubNiggurath/internal/config"

const (
	// shoggothName identifies the Shoggoth among the monster definitions.
	shoggothName = "Shoggoth"
	// shoggothMaxSloughs is the maximum number of living Sloughs on the map,
	// including pre-placed ones.
	shoggothMaxSloughs = 7
	// shoggothRegenTurns is how many turns pass between Shoggoth heals.
	shoggothRegenTurns = 2
	// shoggothTeleportHP is the HP threshold at which Shoggoth teleports away
	// from the player.
	shoggothTeleportHP = 2
	// shoggothTeleportMinDistance is the minimum Manhattan distance from the
	// player for a Shoggoth teleport destination.
	shoggothTeleportMinDistance = 10
)

// tickMonsterRegen advances time-based regeneration for monsters that have it.
// It is called once per game turn for each non-stunned monster.
func (g *Game) tickMonsterRegen(m *monster) {
	if m.def.Kind() != config.BehaviorShoggoth {
		return
	}
	m.regenCounter++
	if m.regenCounter < shoggothRegenTurns {
		return
	}
	m.regenCounter = 0
	if m.hp < m.def.HP {
		m.hp++
		if m.hp > 1 {
			m.bloodiedUntil = 0
		}
	}
}

// actShoggoth performs one due action for the Shoggoth. It teleports away when
// badly hurt, otherwise spawns a Slough on a free adjacent cell while below
// the cap, and otherwise keeps its distance from the player.
func (g *Game) actShoggoth(m *monster) {
	playerPos := pos{x: g.player.X, y: g.player.Y}

	if m.hp <= shoggothTeleportHP && g.teleportShoggoth(m) {
		return
	}

	if g.sloughCount() < shoggothMaxSloughs {
		if cell, ok := g.freeCardinalNeighbour(m); ok {
			if def, ok := g.sloughDef(); ok {
				g.spawnMonster(def, cell.x, cell.y)
				return
			}
		}
	}

	step, ok := g.stepAwayFrom(m, playerPos)
	if !ok {
		return
	}
	g.moveMonsterTo(m, step)
}

// sloughCount returns the number of living Sloughs on the map.
func (g *Game) sloughCount() int {
	count := 0
	for _, m := range g.monsters {
		if !m.dead && m.def.Kind() == config.BehaviorSlough {
			count++
		}
	}
	return count
}

// freeCardinalNeighbour returns the first free, walkable cardinal neighbour of
// m in standard cardinal order.
func (g *Game) freeCardinalNeighbour(m *monster) (pos, bool) {
	for _, d := range cardinalSteps {
		p := pos{x: m.x + d.x, y: m.y + d.y}
		if g.monsterCanEnter(p.x, p.y) {
			return p, true
		}
	}
	return pos{}, false
}

// teleportShoggoth moves the Shoggoth to a random free walkable cell at least
// shoggothTeleportMinDistance Manhattan tiles from the player.
func (g *Game) teleportShoggoth(m *monster) bool {
	target, ok := g.randomShoggothTeleportTarget(pos{x: m.x, y: m.y})
	if !ok {
		return false
	}
	g.teleportMonster(m, target)
	return true
}

// randomShoggothTeleportTarget picks a free walkable cell at least
// shoggothTeleportMinDistance Manhattan tiles from the player. If the map has
// no such cell it falls back to the farthest available cells from the player.
func (g *Game) randomShoggothTeleportTarget(from pos) (pos, bool) {
	if g.player == nil {
		return pos{}, false
	}
	playerPos := pos{x: g.player.X, y: g.player.Y}
	return g.randomDistantFreeCell(from, playerPos, shoggothTeleportMinDistance)
}
