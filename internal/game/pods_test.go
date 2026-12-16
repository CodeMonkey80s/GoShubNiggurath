package game

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"lab47v1/internal/config"
)

// testMonsters loads a small monster set for spawn tests.
func testMonsters(t *testing.T) *config.MonsterSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "monsters.toml")
	data := `
[monster."B"]
name = "Bloater"
hp = 3
speed = 100
fg = "#6a994e"
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test monsters: %v", err)
	}

	ms, err := config.LoadMonsters(path)
	if err != nil {
		t.Fatalf("loading test monsters: %v", err)
	}
	return ms
}

// newPodTestGame builds a Game on a small 5x3 grid: a pod at (1,1) and the
// player at (2,1).
func newPodTestGame(t *testing.T, pods []config.PodRule) *Game {
	t.Helper()

	gameMap := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#0..#",
			"#####",
		},
		Pods: pods,
	}

	g := &Game{
		tiles:       testTiles(t),
		gameMap:     gameMap,
		monsterDefs: testMonsters(t),
		player:      &Player{X: 2, Y: 1},
		rng:         rand.New(rand.NewSource(1)),
		monsterPos:  make(map[pos]*monster),
	}

	ps, err := newPodSystem(gameMap, g.monsterDefs, g.rng)
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	g.podSystem = ps
	return g
}

func TestNewPodSystemUnknownMonster(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{"0"},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Monsters: []config.MonsterSpawn{{Name: "Hound", Weight: 1}},
			Trigger:  &config.Trigger{},
		}},
	}

	if _, err := newPodSystem(gameMap, testMonsters(t), rand.New(rand.NewSource(1))); err == nil {
		t.Fatal("newPodSystem succeeded with unknown monster, want error")
	}
}

func TestNewPodSystemSelectsCount(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{"000"},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Count:    2,
			Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
			Trigger:  &config.Trigger{},
		}},
	}

	ps, err := newPodSystem(gameMap, testMonsters(t), rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	if len(ps.rules) != 1 {
		t.Fatalf("rules = %d, want 1", len(ps.rules))
	}
	if got := len(ps.rules[0].pods); got != 2 {
		t.Fatalf("pods = %d, want 2", got)
	}
}

func TestNewPodSystemCountZeroUsesAll(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{"000"},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Count:    0,
			Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
			Trigger:  &config.Trigger{},
		}},
	}

	ps, err := newPodSystem(gameMap, testMonsters(t), rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	if got := len(ps.rules[0].pods); got != 3 {
		t.Fatalf("pods = %d, want 3", got)
	}
}

func TestNewPodSystemSkipsNilTrigger(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{"000"},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
			Trigger:  nil,
		}},
	}

	ps, err := newPodSystem(gameMap, testMonsters(t), rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	if len(ps.rules) != 0 {
		t.Fatalf("rules = %d, want 0 (nil trigger never spawns)", len(ps.rules))
	}
}

func TestTickPodsSpawnsMonster(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    1,
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})

	g.advanceTurn()
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d after turn 1, want 1", len(g.monsters))
	}
	if got := g.monsters[0].def.Name; got != "Bloater" {
		t.Fatalf("spawned monster = %q, want Bloater", got)
	}

	// The pod is spent: a second turn must not spawn another monster.
	g.advanceTurn()
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d after turn 2, want 1", len(g.monsters))
	}
}

func TestTickPodsNeverSpawnsOnPlayer(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})
	g.player.X, g.player.Y = 1, 1

	g.advanceTurn()
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d, want 0 (pod must not spawn on player)", len(g.monsters))
	}
}

func TestTickPodsRespectsMaxAliveAcrossPods(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#0.0#",
			"#####",
		},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
			Trigger: &config.Trigger{
				Chance:   new(1.0),
				MaxAlive: 1,
			},
		}},
	}
	g := &Game{
		tiles:       testTiles(t),
		gameMap:     gameMap,
		monsterDefs: testMonsters(t),
		player:      &Player{X: 2, Y: 1, HP: 3},
		rng:         rand.New(rand.NewSource(1)),
		monsterPos:  make(map[pos]*monster),
	}
	ps, err := newPodSystem(gameMap, g.monsterDefs, g.rng)
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	g.podSystem = ps

	g.advanceTurn()
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d, want 1 (max_alive cap)", len(g.monsters))
	}
}

func TestTickPodsCooldown(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Trigger:  &config.Trigger{Chance: new(1.0), Cooldown: 2},
	}})

	g.advanceTurn() // turn 1: spawns
	if len(g.monsters) != 1 {
		t.Fatalf("monsters after turn 1 = %d, want 1", len(g.monsters))
	}
	g.removeMonster(g.monsters[0])

	g.advanceTurn() // turn 2: still cooling down
	if len(g.monsters) != 0 {
		t.Fatalf("monsters after turn 2 = %d, want 0 (cooldown)", len(g.monsters))
	}

	g.advanceTurn() // turn 3: cooldown elapsed
	if len(g.monsters) != 1 {
		t.Fatalf("monsters after turn 3 = %d, want 1", len(g.monsters))
	}
}

func TestHasLineOfSight(t *testing.T) {
	data := `
[tile."#"]
is_transparent = false

[tile."."]
is_transparent = true

[tile."0"]
is_transparent = true
`
	path := filepath.Join(t.TempDir(), "tiles.toml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test tiles: %v", err)
	}
	tiles, err := config.LoadTiles(path)
	if err != nil {
		t.Fatalf("loading test tiles: %v", err)
	}

	blocked := &Game{
		tiles:   tiles,
		gameMap: &config.Map{Grid: []string{"#####", "#0#.#", "#####"}},
	}
	if blocked.hasLineOfSight(1, 1, 3, 1) {
		t.Error("line of sight through a wall should be blocked")
	}

	open := &Game{
		tiles:   tiles,
		gameMap: &config.Map{Grid: []string{"#####", "#0..#", "#####"}},
	}
	if !open.hasLineOfSight(1, 1, 3, 1) {
		t.Error("open line should have sight")
	}
}

func TestAttackMonster(t *testing.T) {
	g := &Game{monsterPos: make(map[pos]*monster)}
	def := config.Monster{Glyph: "B", Name: "Bloater", HP: 2}
	m := g.spawnMonster(def, 1, 1)

	g.attackMonster(m)
	if m.hp != 1 {
		t.Fatalf("hp = %d after one hit, want 1", m.hp)
	}
	if m.hitFor != hitFlashDuration {
		t.Fatalf("hitFor = %v, want %v", m.hitFor, hitFlashDuration)
	}
	if len(g.floaters) != 1 {
		t.Fatalf("floaters = %d, want 1", len(g.floaters))
	}
	if g.monsterAt(1, 1) != m {
		t.Fatal("monster should still be alive after one hit")
	}

	g.attackMonster(m)
	if g.monsterAt(1, 1) != nil {
		t.Fatal("monster should be removed when hp reaches 0")
	}
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d, want 0", len(g.monsters))
	}
}

func TestPickMonsterUsesWeights(t *testing.T) {
	rule := &spawnRule{
		monsters: []monsterChoice{
			{def: config.Monster{Name: "Bloater"}, weight: 75},
			{def: config.Monster{Name: "Mindflyer"}, weight: 15},
			{def: config.Monster{Name: "Caustic"}, weight: 10},
		},
		totalWeight: 100,
	}
	rng := rand.New(rand.NewSource(1))
	counts := make(map[string]int)
	const draws = 10000
	for range draws {
		counts[rule.pickMonster(rng).Name]++
	}

	if counts["Bloater"] < 7000 || counts["Bloater"] > 8000 {
		t.Errorf("Bloater drawn %d times, want about 7500", counts["Bloater"])
	}
	if counts["Mindflyer"] < 1000 || counts["Mindflyer"] > 2000 {
		t.Errorf("Mindflyer drawn %d times, want about 1500", counts["Mindflyer"])
	}
	if counts["Caustic"] < 600 || counts["Caustic"] > 1400 {
		t.Errorf("Caustic drawn %d times, want about 1000", counts["Caustic"])
	}
}

// TestRealWorldResolves loads the shipped map and monsters and ensures every
// pod's monster reference resolves.
func TestRealWorldResolves(t *testing.T) {
	gameMap, err := config.LoadMap("../../world/maps/drowned-office.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	if _, err := newPodSystem(gameMap, monsters, rand.New(rand.NewSource(1))); err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
}

func TestAdvanceTurnEnergy(t *testing.T) {
	fast := &monster{def: config.Monster{Speed: 200}, energy: newTurnMeter(200)}
	normal := &monster{def: config.Monster{Speed: 100}, energy: newTurnMeter(100)}
	slow := &monster{def: config.Monster{Speed: 50}, energy: newTurnMeter(50)}
	player := &Player{energy: newTurnMeter(playerSpeed)}

	g := &Game{player: player, monsters: []*monster{fast, normal, slow}}

	g.advanceTurn() // turn 1
	// fast gains 200 -> acts twice -> 0; normal acts once -> 0; slow gains 50.
	if fast.energy.amount != 0 || normal.energy.amount != 0 || slow.energy.amount != 50 {
		t.Fatalf("after 1 turn: fast=%d normal=%d slow=%d, want 0/0/50",
			fast.energy.amount, normal.energy.amount, slow.energy.amount)
	}
	if !player.energy.ready() {
		t.Fatal("player should be ready after gaining Normal speed")
	}

	g.advanceTurn() // turn 2
	if slow.energy.amount != 0 {
		t.Fatalf("slow energy after 2 turns = %d, want 0", slow.energy.amount)
	}
}
