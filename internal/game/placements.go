package game

import "github.com/CodeMonkey80s/GoShubNiggurath/internal/config"

// floorGlyph is the walkable floor tile that replaces monster spawn markers
// once the monster has been placed.
const floorGlyph = '.'

// mapMonsterSpawn is one preplaced monster resolved from a map grid cell.
type mapMonsterSpawn struct {
	def config.Monster
	x   int
	y   int
}

// resolveMapMonsterSpawns finds every map cell whose glyph matches a monster
// definition and replaces that marker with floor so the cell is normal
// walkable floor after the monster moves.
func resolveMapMonsterSpawns(gameMap *config.Map, monsters *config.MonsterSet) []mapMonsterSpawn {
	if gameMap == nil || monsters == nil {
		return nil
	}

	var spawns []mapMonsterSpawn
	for y, row := range gameMap.Grid {
		runes := []rune(row)
		changed := false
		for x, glyph := range runes {
			def, ok := monsters.ByGlyph(string(glyph))
			if !ok {
				continue
			}
			spawns = append(spawns, mapMonsterSpawn{def: def, x: x, y: y})
			runes[x] = floorGlyph
			changed = true
		}
		if changed {
			gameMap.Grid[y] = string(runes)
		}
	}
	return spawns
}

// spawnMapMonsters places all resolved preplaced monster definitions on their
// map cells.
func (g *Game) spawnMapMonsters(spawns []mapMonsterSpawn) {
	for _, spawn := range spawns {
		g.spawnMonster(spawn.def, spawn.x, spawn.y)
	}
}
