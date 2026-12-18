package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestMonsterPursuitAndLossIndicators(t *testing.T) {
	// Central wall allows line of sight on the left column but blocks it across
	// the wall.
	grid := []string{
		"#######",
		"#.....#",
		"#.###.#",
		"#.###.#",
		"#.###.#",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 5)

	if !g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: monster should see the player")
	}

	g.actMonster(m)
	if !m.pursuing {
		t.Fatal("monster should switch to pursuing after seeing the player")
	}
	if len(g.floaters) != 1 || g.floaters[0].text != "!" || g.floaters[0].color != colorOrange {
		t.Fatalf("floaters = %+v, want orange \"!\" indicator", g.floaters)
	}

	// Seeing the player again on the next action must not repeat the mark.
	g.actMonster(m)
	if len(g.floaters) != 1 {
		t.Fatalf("floaters = %d after repeated sight, want 1", len(g.floaters))
	}

	// Move the player behind the wall so line of sight breaks.
	player.X, player.Y = 3, 1
	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: wall should block line of sight")
	}

	g.actMonster(m)
	if m.pursuing {
		t.Fatal("monster should stop pursuing after losing line of sight")
	}
	if len(g.floaters) != 2 || g.floaters[1].text != "?" || g.floaters[1].color != colorOrange {
		t.Fatalf("floaters = %+v, want orange \"?\" indicator", g.floaters)
	}
	if !m.hasTarget || m.target == (pos{x: player.X, y: player.Y}) {
		t.Fatalf("monster should resume wandering to a random target, got %+v", m.target)
	}
}
