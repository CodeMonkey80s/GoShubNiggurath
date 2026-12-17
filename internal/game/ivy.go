package game

import (
	"fmt"

	"lab47v1/internal/config"
)

const (
	ivyBlueName  = "Ivy (Blue)"
	ivyRedName   = "Ivy (Red)"
	ivyBlueGlyph = "i"
	ivyRedGlyph  = "I"

	// ivyChargeTurns is the number of visible turns an Ivy spends charging
	// before firing. Losing sight pauses this countdown without resetting it.
	ivyChargeTurns = 2
	// ivyBluePlayerStunTurns is how many player actions a Blue Ivy shot skips.
	ivyBluePlayerStunTurns = 2
	// ivyBlueMonsterStunTurns is how many upcoming monster turns a Blue Ivy
	// shot skips when it hits another monster.
	ivyBlueMonsterStunTurns = 4
)

// ivySpawn is one resolved, preplaced Ivy on a map.
type ivySpawn struct {
	def config.Monster
	x   int
	y   int
}

// resolveIvySpawns resolves the map's lowercase Blue and uppercase Red Ivy
// glyphs against their monster definitions.
func resolveIvySpawns(gameMap *config.Map, monsters *config.MonsterSet) ([]ivySpawn, error) {
	if gameMap == nil {
		return nil, nil
	}

	var spawns []ivySpawn
	for y, row := range gameMap.Grid {
		for x, glyph := range []rune(row) {
			if glyph != 'i' && glyph != 'I' {
				continue
			}
			if monsters == nil {
				return nil, fmt.Errorf("map %q: monster set is nil", gameMap.Name)
			}
			def, ok := monsters.ByGlyph(string(glyph))
			if !ok {
				return nil, fmt.Errorf("map %q: Ivy at (%d,%d) references unknown monster glyph %q", gameMap.Name, x, y, glyph)
			}
			spawns = append(spawns, ivySpawn{def: def, x: x, y: y})
		}
	}
	return spawns, nil
}

// spawnIvies places all resolved Ivy definitions on their map cells.
func (g *Game) spawnIvies(spawns []ivySpawn) {
	for _, spawn := range spawns {
		g.spawnMonster(spawn.def, spawn.x, spawn.y)
	}
}

func isIvy(m *monster) bool {
	if m == nil {
		return false
	}
	k := m.def.Kind()
	return k == config.BehaviorBlueIvy || k == config.BehaviorRedIvy
}

// actIvy performs one due action for a static Ivy. Only a player on the same
// row or column with clear line of sight can be targeted. The two-turn charge
// pauses while that sight is broken and resumes when it is restored.
func (g *Game) actIvy(m *monster) {
	playerPos := pos{x: g.player.X, y: g.player.Y}
	aligned := m.x == playerPos.x || m.y == playerPos.y
	if !aligned || !g.hasLineOfSight(m.x, m.y, playerPos.x, playerPos.y) {
		if m.pursuing {
			g.spawnMonsterFloater(m, "?", colorOrange)
			g.playSound(soundCueEnemyLostTarget)
			m.pursuing = false
		}
		return
	}

	if !m.pursuing {
		g.spawnMonsterFloater(m, "!", colorOrange)
		g.playSound(soundCueEnemyAlert)
		m.pursuing = true
	}
	if m.ivyCharge < ivyChargeTurns {
		if m.ivyCharge == 0 {
			g.playSound(soundCueIvyCharge)
		}
		m.ivyCharge++
		return
	}
	g.ivyFire(m, playerPos)
}

// ivyFire launches a cardinal projectile. The first monster in its path takes
// the hit instead of the player: Blue stuns, while Red deals one point of
// damage. A wall stops the shot harmlessly.
func (g *Game) ivyFire(m *monster, playerPos pos) {
	from := pos{x: m.x, y: m.y}
	impact, hitMonster, hitPlayer := g.projectileImpact(m, playerPos)
	m.ivyCharge = 0
	g.projectiles = append(g.projectiles, newProjectile(from, impact, m.color))

	blue := m.def.Kind() == config.BehaviorBlueIvy
	if blue {
		g.playSound(soundCueIvyFireBlue)
	} else {
		g.playSound(soundCueIvyFireRed)
	}
	switch {
	case hitMonster != nil:
		if blue {
			stunMonster(hitMonster, ivyBlueMonsterStunTurns)
			g.playSound(soundCueEnemyStun)
		} else {
			g.attackMonsterOnTurn(hitMonster, g.turn)
		}
	case hitPlayer:
		if blue {
			g.stunPlayer(ivyBluePlayerStunTurns)
		} else {
			g.attackPlayer(m)
		}
	default:
		g.playSound(soundCueProjectileHitWall)
	}
}
