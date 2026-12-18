package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestZombieAndBloaterChaseAndAttackInLineOfSight(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	defs := []config.Monster{
		{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 50},
		{Glyph: "B", Name: "Bloater", HP: 3, Speed: 50},
	}

	for _, def := range defs {
		t.Run(def.Name, func(t *testing.T) {
			player := &Player{X: 3, Y: 1, HP: 3, MaxHP: 5}
			g := newAITestGame(t, grid, player)
			g.scene = scenePlaying
			m := g.spawnMonster(def, 1, 1)

			g.actMonster(m)
			if !m.pursuing {
				t.Fatal("monster did not start pursuing the player in line of sight")
			}
			if m.target != (pos{x: 3, y: 1}) {
				t.Fatalf("target = %+v, want player at (3, 1)", m.target)
			}
			if m.x != 2 || m.y != 1 {
				t.Fatalf("monster moved to (%d, %d), want (2, 1)", m.x, m.y)
			}

			g.actMonster(m)
			if player.HP != 2 {
				t.Fatalf("player HP = %d after hit, want 2", player.HP)
			}
			if !m.bumping {
				t.Fatal("monster attack did not start a bump animation")
			}
		})
	}
}

func TestZombieFollowsWalkableRouteWithoutLineOfSight(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#.#.#",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 50}, 1, 3)

	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: wall should block line of sight")
	}

	startDist := abs(m.x-player.X) + abs(m.y-player.Y)
	g.actMonster(m)
	if !m.pursuing {
		t.Fatal("Zombie did not pursue despite a walkable path to the player")
	}
	if m.target != (pos{x: player.X, y: player.Y}) {
		t.Fatalf("target = %+v, want player at (%d, %d)", m.target, player.X, player.Y)
	}
	if m.x == 1 && m.y == 3 {
		t.Fatal("Zombie did not move toward the player")
	}
	if dist := abs(m.x-player.X) + abs(m.y-player.Y); dist >= startDist {
		t.Fatalf("distance to player = %d, want less than %d", dist, startDist)
	}
}

func TestZombieTransparentBarrierBlocksPath(t *testing.T) {
	grid := []string{
		"########",
		"#....D.#",
		"#....D.#",
		"#....D.#",
		"########",
	}
	player := &Player{X: 6, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 50}, 1, 1)

	if !g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: transparent barrier should allow line of sight")
	}
	if g.hasWalkablePath(pos{x: m.x, y: m.y}, pos{x: player.X, y: player.Y}) {
		t.Fatal("test setup: non-walkable barrier should block the path")
	}

	g.actMonster(m)
	if m.pursuing {
		t.Fatal("Zombie pursued even though no walkable path reaches the player")
	}
	if m.target == (pos{x: player.X, y: player.Y}) {
		t.Fatal("Zombie targeted the player across a blocked path")
	}
	if m.x > 4 {
		t.Fatalf("Zombie crossed the barrier to (%d, %d)", m.x, m.y)
	}
}

func TestBloaterWandersWithoutLineOfSight(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"###.#",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 3, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 3, Speed: 50}, 1, 1)
	m.target = pos{x: 3, y: 1}
	m.hasTarget = true

	g.actMonster(m)
	if m.pursuing {
		t.Fatal("Bloater pursued without line of sight")
	}
	if m.x != 2 || m.y != 1 {
		t.Fatalf("monster moved to (%d, %d), want one step toward target at (2, 1)", m.x, m.y)
	}
	if player.HP != 3 {
		t.Fatalf("wandering monster damaged the player: HP = %d", player.HP)
	}
}
