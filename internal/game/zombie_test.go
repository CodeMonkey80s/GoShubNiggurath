package game

import (
	"testing"

	"lab47v1/internal/config"
)

func TestZombieHasSameAIAsBloater(t *testing.T) {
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

func TestZombieWandersLikeBloaterWhenPlayerNotVisible(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"###.#",
		"#...#",
		"#####",
	}
	defs := []config.Monster{
		{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 50},
		{Glyph: "B", Name: "Bloater", HP: 3, Speed: 50},
	}

	for _, def := range defs {
		t.Run(def.Name, func(t *testing.T) {
			player := &Player{X: 3, Y: 3, HP: 3}
			g := newAITestGame(t, grid, player)
			g.scene = scenePlaying
			m := g.spawnMonster(def, 1, 1)
			m.target = pos{x: 3, y: 1}
			m.hasTarget = true

			g.actMonster(m)
			if m.x != 2 || m.y != 1 {
				t.Fatalf("monster moved to (%d, %d), want one step toward target at (2, 1)", m.x, m.y)
			}
			if player.HP != 3 {
				t.Fatalf("wandering monster damaged the player: HP = %d", player.HP)
			}
		})
	}
}
