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

func TestTickPodsSpawnsMonsterAfterChargeDelay(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    1,
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})

	g.advanceTurn() // turn 1: starts charging, no spawn yet
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d after turn 1, want 0 while charging", len(g.monsters))
	}
	pod := g.livePodAt(1, 1)
	if pod == nil || !pod.hasMonster {
		t.Fatalf("pod = %+v, want charged with a monster", pod)
	}

	for turn := 2; turn <= podChargeTurns; turn++ {
		g.advanceTurn()
		if len(g.monsters) != 0 {
			t.Fatalf("monsters = %d after turn %d, want 0 before charge completes", len(g.monsters), turn)
		}
	}

	g.advanceTurn() // turn 5: spawns after four waiting turns
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d after turn %d, want 1", len(g.monsters), g.turn)
	}
	if got := g.monsters[0].def.Name; got != "Bloater" {
		t.Fatalf("spawned monster = %q, want Bloater", got)
	}

	// The pod is spent: it must stay empty and not spawn another monster.
	g.advanceTurn()
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d after spent pod turn, want 1", len(g.monsters))
	}
	if pod.hasMonster {
		t.Fatal("spent pod should not hold another monster")
	}
}

func TestTickPodsChargeContinuesOutOfRange(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    1,
		Trigger:  &config.Trigger{Chance: new(1.0), Range: 2},
	}})

	g.advanceTurn() // turn 1: player is adjacent, charging starts
	if !g.podContainsMonster(1, 1) {
		t.Fatal("pod did not start charging in range")
	}

	g.player.X, g.player.Y = 10, 10 // leave trigger range
	for range podChargeTurns - 1 {
		g.advanceTurn()
	}
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d before charge completes, want 0", len(g.monsters))
	}

	g.advanceTurn()
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d after charge completes out of range, want 1", len(g.monsters))
	}
}

func TestTickPodsNeverSpawnsOnPlayer(t *testing.T) {
	g := newPodTestGame(t, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})
	g.player.X, g.player.Y = 1, 1

	for range podChargeTurns + 1 {
		g.advanceTurn()
	}
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d, want 0 (pod must not spawn on player)", len(g.monsters))
	}
	if !g.podContainsMonster(1, 1) {
		t.Fatal("blocked pod should keep its charged monster")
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

	for range podChargeTurns + 1 {
		g.advanceTurn()
	}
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

	g.advanceTurn() // turn 1: charge starts
	if len(g.monsters) != 0 {
		t.Fatalf("monsters after turn 1 = %d, want 0 (charging)", len(g.monsters))
	}
	for range podChargeTurns - 1 {
		g.advanceTurn()
	}
	g.advanceTurn() // turn 5: spawns
	if len(g.monsters) != 1 {
		t.Fatalf("monsters after turn %d = %d, want 1", g.turn, len(g.monsters))
	}
	g.removeMonster(g.monsters[0])

	g.advanceTurn() // turn 6: cooldown blocks starting the next charge
	if len(g.monsters) != 0 || g.podContainsMonster(1, 1) {
		t.Fatalf("monsters = %d, charged = %v; want 0, false during cooldown",
			len(g.monsters), g.podContainsMonster(1, 1))
	}

	g.advanceTurn() // turn 7: cooldown elapsed, next charge starts
	if !g.podContainsMonster(1, 1) {
		t.Fatal("pod did not start charging after cooldown elapsed")
	}
	for range podChargeTurns - 1 {
		g.advanceTurn()
	}
	g.advanceTurn() // turn 11: second monster spawns
	if len(g.monsters) != 1 {
		t.Fatalf("monsters after turn %d = %d, want 1", g.turn, len(g.monsters))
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
	gameMap, err := config.LoadMap("../../world/maps/03-Corridor.toml")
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

func podTestTiles(t *testing.T) *config.TileSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	data := `
[tile."#"]
is_walkable = false
is_transparent = false

[tile."."]
is_walkable = true
is_transparent = true

[tile."0"]
id = "pod"
glyph = "Θ"
is_walkable = false
is_transparent = true
is_pod = true
destroys_into = "pod_destroyed"
fg = "#4cc9f0"
bg = "#111111"

[tile."P"]
id = "pod_destroyed"
glyph = "%"
is_walkable = false
is_transparent = true
fg = "#266f80"
bg = "#111111"
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test tiles: %v", err)
	}
	tiles, err := config.LoadTiles(path)
	if err != nil {
		t.Fatalf("loading test tiles: %v", err)
	}
	return tiles
}

func newPodDestructionTestGame(t *testing.T, grid []string, pods []config.PodRule) (*Game, *Player) {
	t.Helper()

	player := &Player{
		X: 2, Y: 2, HP: 5, MaxHP: 5, AP: 3, MaxAP: 3,
		Abilities: [abilityCount]bool{abilityStomp: true},
		speed:     moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	gameMap := &config.Map{Name: "pod-test", Grid: grid, Pods: pods}
	g := &Game{
		tiles:       podTestTiles(t),
		gameMap:     gameMap,
		monsterDefs: testMonsters(t),
		player:      player,
		rng:         rand.New(rand.NewSource(1)),
		monsterPos:  make(map[pos]*monster),
		bloody:      make(map[pos]bool),
		corpses:     make(map[pos]int),
		scene:       scenePlaying,
	}
	ps, err := newPodSystem(gameMap, g.monsterDefs, g.rng)
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	g.podSystem = ps
	return g, player
}

func TestNewPodSystemStartsPodsEmpty(t *testing.T) {
	gameMap := &config.Map{
		Name: "test",
		Grid: []string{"0"},
		Pods: []config.PodRule{{
			Glyph:    "0",
			Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
			Total:    2,
			Trigger:  &config.Trigger{},
		}},
	}

	ps, err := newPodSystem(gameMap, testMonsters(t), rand.New(rand.NewSource(1)))
	if err != nil {
		t.Fatalf("newPodSystem: %v", err)
	}
	pod := ps.rules[0].pods[0]
	if pod.hasMonster || pod.monster.Name != "" {
		t.Fatalf("pod = %+v, want empty before trigger check", pod)
	}
	if pod.readyTurn != -1 {
		t.Fatalf("readyTurn = %d, want -1 for empty pod", pod.readyTurn)
	}
}

func TestBumpChargedPodKillsContainedMonsterAndGrantsAP(t *testing.T) {
	grid := []string{
		"#####",
		"#0..#",
		"#...#",
		"#####",
	}
	g, player := newPodDestructionTestGame(t, grid, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    2,
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})
	player.X, player.Y = 2, 1
	player.fromX, player.fromY = 2, 1
	player.AP = 1

	g.advanceTurn() // turn 1: pod starts charging
	if !g.podContainsMonster(1, 1) {
		t.Fatal("pod did not charge")
	}

	g.movePlayer(-1, 0)

	tile, ok := g.tileAt(1, 1)
	if !ok || tile.ID != "pod_destroyed" || tile.Glyph != "%" || tile.IsWalkable {
		t.Fatalf("destroyed pod tile = %+v ok=%v; want non-walkable %% pod_destroyed", tile, ok)
	}
	if pod := g.livePodAt(1, 1); pod != nil {
		t.Fatal("destroyed pod is still live")
	}
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d, want 0 (contained monster should be killed)", len(g.monsters))
	}
	if len(g.corpses) != 0 || len(g.bloody) != 0 {
		t.Fatalf("corpses = %v, bloody = %v; want no corpse or blood for contained monster", g.corpses, g.bloody)
	}
	if player.AP != 2 {
		t.Fatalf("AP = %d, want 2 (smashing charged pod grants +1 AP)", player.AP)
	}
	if g.turn != 2 {
		t.Fatalf("turn = %d, want 2 (smashing charged pod consumes a turn)", g.turn)
	}
}

func TestKillingMonsterOnPodLeavesNoCorpse(t *testing.T) {
	grid := []string{
		"#####",
		"#0..#",
		"#...#",
		"#####",
	}
	g, _ := newPodDestructionTestGame(t, grid, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    1,
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})
	m := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 1}, 1, 1)

	g.attackMonster(m)

	if g.monsterAt(1, 1) != nil {
		t.Fatal("dead monster still occupies the pod tile")
	}
	if g.hasCorpse(1, 1) {
		t.Fatal("killing a monster on a pod left a corpse on the pod tile")
	}
	if len(g.corpses) != 0 {
		t.Fatalf("corpses = %v, want none", g.corpses)
	}
}

func TestBumpEmptyPodIsFreeAndPreventsSpawn(t *testing.T) {
	grid := []string{
		"#####",
		"#0..#",
		"#...#",
		"#####",
	}
	g, player := newPodDestructionTestGame(t, grid, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Total:    1,
		Trigger:  &config.Trigger{Chance: new(1.0)},
	}})
	player.X, player.Y = 2, 1
	player.fromX, player.fromY = 2, 1
	player.AP = 1

	g.movePlayer(-1, 0)

	tile, ok := g.tileAt(1, 1)
	if !ok || tile.ID != "pod_destroyed" {
		t.Fatalf("destroyed pod tile = %+v ok=%v; want pod_destroyed", tile, ok)
	}
	if pod := g.livePodAt(1, 1); pod != nil {
		t.Fatal("destroyed pod is still live")
	}
	if player.AP != 1 {
		t.Fatalf("AP = %d, want 1 (empty pod yields no AP)", player.AP)
	}
	if g.turn != 0 {
		t.Fatalf("turn = %d, want 0 (smashing empty pod is free)", g.turn)
	}

	for range podChargeTurns + 1 {
		g.advanceTurn()
	}
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d, want 0 (destroyed pod must not spawn)", len(g.monsters))
	}
}

func TestStompDestroysAllAdjacentPods(t *testing.T) {
	grid := []string{
		"00000",
		"00000",
		"00.00",
		"00000",
		"00000",
	}
	g, player := newPodDestructionTestGame(t, grid, []config.PodRule{{
		Glyph:    "0",
		Monsters: []config.MonsterSpawn{{Name: "Bloater", Weight: 1}},
		Trigger:  &config.Trigger{Chance: new(0.0)},
	}})
	player.X, player.Y = 2, 2

	g.stompPlayer()

	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			tile, ok := g.tileAt(2+dx, 2+dy)
			if !ok || tile.ID != "pod_destroyed" {
				t.Errorf("neighbour (%d, %d) tile = %+v ok=%v; want pod_destroyed", 2+dx, 2+dy, tile, ok)
			}
		}
	}
	if tile, _ := g.tileAt(0, 0); tile.ID != "pod" {
		t.Fatalf("distant pod tile = %+v, want untouched pod", tile)
	}
}
