package game

import "github.com/CodeMonkey80s/GoShubNiggurath/internal/config"

const (
	// sloughName identifies the Slough among the monster definitions.
	sloughName = "Slough"
	// sloughRecoilTurns is how many of its own actions a Slough spends
	// retreating away from the player after being hit to 1 HP.
	sloughRecoilTurns = 12
)

// actSloughRecoil spends one action stepping a wounded Slough away from the
// player. It reports whether the action was consumed; when no step increases
// distance (for example when cornered), it clears the recoil and returns false
// so the caller can run the Slough's normal chase behavior instead.
func (g *Game) actSloughRecoil(m *monster) bool {
	playerPos := pos{x: g.player.X, y: g.player.Y}
	step, ok := g.stepAwayFrom(m, playerPos)
	if !ok {
		m.recoilTurns = 0
		return false
	}
	before := abs(m.x-playerPos.x) + abs(m.y-playerPos.y)
	after := abs(step.x-playerPos.x) + abs(step.y-playerPos.y)
	if after <= before {
		m.recoilTurns = 0
		return false
	}

	g.moveMonsterTo(m, step)
	m.recoilTurns--
	if m.recoilTurns == 0 {
		m.pursuing = false
		m.hasTarget = false
	}
	return true
}

// sloughDef returns the configured Slough definition.
func (g *Game) sloughDef() (config.Monster, bool) {
	if g.monsterDefs == nil {
		return config.Monster{}, false
	}
	return g.monsterDefs.ByName(sloughName)
}
