package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func houndDef() config.Monster {
	return config.Monster{Glyph: "H", Name: houndName, HP: 1, Speed: 200}
}

func TestHoundConfigResolves(t *testing.T) {
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	hound, ok := monsters.ByName(houndName)
	if !ok {
		t.Fatalf("ByName(%q) not found", houndName)
	}
	if hound.Glyph != "H" || hound.HP != 1 || hound.Speed != 200 {
		t.Errorf("Hound = %+v, want glyph H, hp 1, speed 200", hound)
	}
}

func TestHoundAttacksPlayerWhenNoCorpses(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(houndDef(), 1, 1)

	g.actMonster(m)
	if m.x != 2 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (2,1) toward player", m.x, m.y)
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d after approach, want 3", player.HP)
	}

	g.actMonster(m)
	if player.HP != 2 {
		t.Fatalf("player HP = %d after attack, want 2", player.HP)
	}
	if !m.bumping {
		t.Fatal("Hound attack did not start a bump animation")
	}
}

func TestHoundEatsCorpseAndFlees(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{{x: 5, y: 1}: 1}
	m := g.spawnMonster(houndDef(), 3, 1)

	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (4,1) toward corpse", m.x, m.y)
	}
	if g.corpseCount(5, 1) != 1 {
		t.Fatal("corpse eaten before the Hound reached it")
	}

	g.actMonster(m)
	if m.x != 5 || m.y != 1 {
		t.Fatalf("Hound at (%d,%d), want (5,1) on the corpse", m.x, m.y)
	}
	if g.corpseCount(5, 1) != 0 {
		t.Fatal("corpse not eaten after the Hound reached it")
	}
	if m.fleeUntil != g.turn+houndFleeTurns {
		t.Fatalf("fleeUntil = %d, want %d", m.fleeUntil, g.turn+houndFleeTurns)
	}
}

func TestHoundDoesNotEnterCorpseTileOccupiedByMonster(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{{x: 5, y: 1}: 1}
	zombie := g.spawnMonster(config.Monster{Glyph: "Z", Name: zombieName, HP: 2, Speed: 0}, 5, 1)
	m := g.spawnMonster(houndDef(), 4, 1)

	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (4,1) while the corpse tile is occupied", m.x, m.y)
	}
	if g.monsterAt(5, 1) != zombie {
		t.Fatal("Hound overwrote the Zombie's occupancy on the corpse tile")
	}
	if g.monsterAt(4, 1) != m {
		t.Fatal("Hound occupancy not recorded at its own tile")
	}
	if g.corpseCount(5, 1) != 1 {
		t.Fatal("Hound ate the corpse while blocked from entering its tile")
	}
}

func TestHoundDoesNotEnterCorpseTileOccupiedByPlayer(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 5, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{{x: 5, y: 1}: 1}
	m := g.spawnMonster(houndDef(), 4, 1)

	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (4,1) while the player occupies the corpse tile", m.x, m.y)
	}
	if g.corpseCount(5, 1) != 1 {
		t.Fatal("Hound ate the corpse while blocked by the player")
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d, want 3", player.HP)
	}
}

func TestHoundFleesFromPlayerAfterEating(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(houndDef(), 3, 1)
	m.fleeUntil = g.turn + houndFleeTurns

	// The player is west; fleeing must move the Hound east, away from them.
	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("fleeing Hound moved to (%d,%d), want (4,1) away from player", m.x, m.y)
	}
	if player.HP != 3 {
		t.Fatalf("fleeing Hound damaged the player: HP = %d", player.HP)
	}
}

func TestHoundIgnoresCorpseWhileFleeing(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{{x: 5, y: 1}: 1}
	m := g.spawnMonster(houndDef(), 3, 1)
	m.fleeUntil = g.turn + houndFleeTurns

	// Corpse is east (x=5), player west (x=1): fleeing wins over eating.
	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("fleeing Hound moved to (%d,%d), want (4,1)", m.x, m.y)
	}
	if g.corpseCount(5, 1) != 1 {
		t.Fatal("fleeing Hound should not have eaten the corpse")
	}
}

func TestHoundMovesTowardNearestCorpse(t *testing.T) {
	grid := []string{
		"#########",
		"#.......#",
		"#########",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{
		{x: 7, y: 1}: 1, // far
		{x: 5, y: 1}: 1, // near
	}
	m := g.spawnMonster(houndDef(), 3, 1)

	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (4,1) toward nearest corpse at (5,1)", m.x, m.y)
	}
}

func TestHoundSkipsUnreachableCorpseForReachableOne(t *testing.T) {
	grid := []string{
		"##########",
		"#...#....#",
		"##########",
	}
	player := &Player{X: 8, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	// The corpse at (3,1) is closer in Manhattan distance (tie broken
	// left-to-right) but lies across a wall; the corpse at (7,1) is reachable.
	g.corpses = map[pos]int{
		{x: 3, y: 1}: 1,
		{x: 7, y: 1}: 1,
	}
	m := g.spawnMonster(houndDef(), 5, 1)

	g.actMonster(m)
	if m.x != 6 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (6,1) toward the reachable corpse at (7,1)", m.x, m.y)
	}
}

func TestHoundHuntsPlayerWhenCorpseIsUnreachable(t *testing.T) {
	grid := []string{
		"##########",
		"#...#....#",
		"##########",
	}
	player := &Player{X: 8, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.corpses = map[pos]int{{x: 2, y: 1}: 1}
	m := g.spawnMonster(houndDef(), 5, 1)

	g.actMonster(m)
	if m.x != 6 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (6,1) hunting the player instead of stalling on an unreachable corpse", m.x, m.y)
	}
}

func TestHoundResumesHuntingAfterFleeWindow(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.turn = 20
	m := g.spawnMonster(houndDef(), 3, 1)
	m.fleeUntil = g.turn // flee window just expired

	// No corpses remain, so the Hound hunts the player again.
	g.actMonster(m)
	if m.x != 2 || m.y != 1 {
		t.Fatalf("Hound moved to (%d,%d), want (2,1) toward player", m.x, m.y)
	}
}
