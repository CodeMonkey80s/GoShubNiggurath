package game

import (
	"fmt"

	"lab47v1/internal/config"
)

const (
	// shoggothName identifies the Shoggoth among the monster definitions.
	shoggothName = "Shoggoth"
	// sloughName identifies the Slough among the monster definitions.
	sloughName = "Slough"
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

// bossSpawn is one resolved, preplaced boss monster on a map.
type bossSpawn struct {
	def config.Monster
	x   int
	y   int
}

// resolveBossSpawns resolves the map's Shoggoth and Slough glyphs against
// their monster definitions.
func resolveBossSpawns(gameMap *config.Map, monsters *config.MonsterSet) ([]bossSpawn, error) {
	if gameMap == nil {
		return nil, nil
	}

	var spawns []bossSpawn
	for y, row := range gameMap.Grid {
		for x, glyph := range []rune(row) {
			if glyph != 'S' && glyph != 's' {
				continue
			}
			if monsters == nil {
				return nil, fmt.Errorf("map %q: monster set is nil", gameMap.Name)
			}
			def, ok := monsters.ByGlyph(string(glyph))
			if !ok {
				return nil, fmt.Errorf("map %q: boss at (%d,%d) references unknown monster glyph %q", gameMap.Name, x, y, glyph)
			}
			spawns = append(spawns, bossSpawn{def: def, x: x, y: y})
		}
	}
	return spawns, nil
}

// spawnBosses places all resolved preplaced boss definitions on their map
// cells.
func (g *Game) spawnBosses(spawns []bossSpawn) {
	for _, spawn := range spawns {
		g.spawnMonster(spawn.def, spawn.x, spawn.y)
	}
}

// tickMonsterRegen advances time-based regeneration for monsters that have it.
// It is called once per game turn for each non-stunned monster.
func (g *Game) tickMonsterRegen(m *monster) {
	if m.def.Name != shoggothName {
		return
	}
	m.regenCounter++
	if m.regenCounter < shoggothRegenTurns {
		return
	}
	m.regenCounter = 0
	if m.hp < m.def.HP {
		m.hp++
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
		if !m.dead && m.def.Name == sloughName {
			count++
		}
	}
	return count
}

// sloughDef returns the configured Slough definition.
func (g *Game) sloughDef() (config.Monster, bool) {
	if g.monsterDefs == nil {
		return config.Monster{}, false
	}
	return g.monsterDefs.ByName(sloughName)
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
	if g.rng == nil || g.gameMap == nil || g.player == nil {
		return pos{}, false
	}
	playerPos := pos{x: g.player.X, y: g.player.Y}

	var distant, all []pos
	maxDist := -1
	g.forEachFreeWalkableCell(from, func(p pos) {
		dist := abs(p.x-playerPos.x) + abs(p.y-playerPos.y)
		all = append(all, p)
		if dist >= shoggothTeleportMinDistance {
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
		if abs(p.x-playerPos.x)+abs(p.y-playerPos.y) == maxDist {
			farthest = append(farthest, p)
		}
	}
	return farthest[g.rng.Intn(len(farthest))], true
}
