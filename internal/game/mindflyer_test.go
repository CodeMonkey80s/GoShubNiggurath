package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func mindflyerDef() config.Monster {
	return config.Monster{Glyph: "F", Name: mindflyerName, HP: 2, Speed: 200}
}

func TestMindflyerConfigResolves(t *testing.T) {
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	mind, ok := monsters.ByName(mindflyerName)
	if !ok {
		t.Fatalf("ByName(%q) not found", mindflyerName)
	}
	if mind.Glyph != "F" || mind.HP != 2 || mind.Speed != 200 {
		t.Errorf("Mindflyer = %+v, want glyph F, hp 2, speed 200", mind)
	}
}

func TestMindflyerDrainsAPAndTeleportsAway(t *testing.T) {
	grid := make([]string, 20)
	wall := "################################"
	grid[0] = wall
	grid[len(grid)-1] = wall
	for y := 1; y < len(grid)-1; y++ {
		row := []rune("################################")
		for x := 1; x < len(row)-1; x++ {
			row[x] = '.'
		}
		grid[y] = string(row)
	}

	player := &Player{X: 1, Y: 1, HP: 3, AP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(mindflyerDef(), 2, 1)

	g.actMonster(m)
	if player.AP != 2 {
		t.Fatalf("player AP = %d after drain, want 2", player.AP)
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d after drain, want 3 (drain only)", player.HP)
	}
	if !m.teleporting {
		t.Fatal("Mindflyer did not teleport after draining")
	}
	if m.fleeUntil != g.turn+mindflyerFleeTurns {
		t.Fatalf("fleeUntil = %d, want %d", m.fleeUntil, g.turn+mindflyerFleeTurns)
	}
	if m.x == 2 && m.y == 1 {
		t.Fatal("Mindflyer did not move away after draining")
	}
	if len(g.floaters) < 2 || g.floaters[len(g.floaters)-1].text != "-1" {
		t.Fatalf("floaters = %+v, want a trailing \"-1\" drain indicator", g.floaters)
	}
}

func TestMindflyerDrainFloorsAtZeroAP(t *testing.T) {
	grid := make([]string, 20)
	wall := "################################"
	grid[0] = wall
	grid[len(grid)-1] = wall
	for y := 1; y < len(grid)-1; y++ {
		row := []rune("################################")
		for x := 1; x < len(row)-1; x++ {
			row[x] = '.'
		}
		grid[y] = string(row)
	}

	player := &Player{X: 1, Y: 1, HP: 3, AP: 0}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(mindflyerDef(), 2, 1)

	g.actMonster(m)
	if player.AP != 0 {
		t.Fatalf("player AP = %d after drain at zero, want 0", player.AP)
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d, want 3 (drain must not damage)", player.HP)
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want scenePlaying (drain must not kill)", g.scene)
	}
	if !m.teleporting {
		t.Fatal("Mindflyer should still fade after a fruitless drain")
	}
}

func TestMindflyerFleesWhileFleeWindowActive(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3, AP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(mindflyerDef(), 3, 1)
	m.fleeUntil = g.turn + mindflyerFleeTurns

	// The player is west; fleeing must move the Mindflyer east, away from them.
	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("fleeing Mindflyer moved to (%d,%d), want (4,1)", m.x, m.y)
	}
	if player.HP != 3 || player.AP != 3 {
		t.Fatalf("fleeing Mindflyer affected the player: HP=%d AP=%d", player.HP, player.AP)
	}
}
