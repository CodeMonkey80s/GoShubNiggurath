package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func testMonsterSet(t *testing.T) *config.MonsterSet {
	t.Helper()
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	return monsters
}

func shoggothDef() config.Monster {
	return config.Monster{Glyph: "S", Name: shoggothName, HP: 6, Speed: 100}
}

func sloughDef() config.Monster {
	return config.Monster{Glyph: "s", Name: sloughName, HP: 2, Speed: 100}
}

func TestMonsterSpawnGlyphsBecomeFloor(t *testing.T) {
	tiles, err := config.LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("LoadTiles: %v", err)
	}
	monsters := testMonsterSet(t)
	gameMap := &config.Map{
		Name: "spawn-glyphs",
		Grid: []string{
			"###",
			"#Ss",
			"###",
		},
	}
	spawns := resolveMapMonsterSpawns(gameMap, monsters)
	if len(spawns) != 2 {
		t.Fatalf("spawns = %d, want 2", len(spawns))
	}
	if got := gameMap.Grid[1]; got != "#.." {
		t.Fatalf("grid row after resolving spawns = %q, want %q", got, "#..")
	}
	for _, glyph := range []rune{'S', 's'} {
		if _, ok := tiles.LookupRune(glyph); ok {
			t.Errorf("tiles.toml should not duplicate monster glyph %q", glyph)
		}
	}
	tile, ok := tiles.LookupRune(floorGlyph)
	if !ok || !tile.IsWalkable || !tile.IsTransparent {
		t.Fatalf("floor tile %q not walkable/transparent: %+v ok=%v", floorGlyph, tile, ok)
	}
}

func TestPanopticonBossPlacements(t *testing.T) {
	gameMap, err := config.LoadMap("../../world/maps/05-Panopticon.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	monsters := testMonsterSet(t)
	spawns := resolveMapMonsterSpawns(gameMap, monsters)

	want := map[[2]int]string{
		{22, 11}: shoggothName,
		{20, 10}: sloughName,
		{24, 10}: sloughName,
		{20, 12}: sloughName,
		{24, 12}: sloughName,
	}

	g := &Game{gameMap: gameMap, monsterPos: make(map[pos]*monster)}
	g.spawnMapMonsters(spawns)
	if len(g.monsters) != len(spawns) {
		t.Fatalf("live monsters = %d, want %d", len(g.monsters), len(spawns))
	}
	bossCount := 0
	for _, spawn := range spawns {
		kind := spawn.def.Kind()
		if kind != config.BehaviorShoggoth && kind != config.BehaviorSlough {
			continue
		}
		bossCount++
		at := [2]int{spawn.x, spawn.y}
		wantName, ok := want[at]
		if !ok {
			t.Errorf("unexpected boss placement (%d,%d)", spawn.x, spawn.y)
			continue
		}
		if spawn.def.Name != wantName {
			t.Errorf("boss at (%d,%d) = %q, want %q", spawn.x, spawn.y, spawn.def.Name, wantName)
		}
		placed := g.monsterAt(spawn.x, spawn.y)
		if placed == nil || placed.def.Name != wantName {
			t.Errorf("live boss at (%d,%d) = %+v, want %q", spawn.x, spawn.y, placed, wantName)
		}
		if placed != nil {
			if wantName == shoggothName && (placed.hp != 6 || placed.def.Speed != 100) {
				t.Errorf("Shoggoth hp/speed = %d/%d, want 6/100", placed.hp, placed.def.Speed)
			}
			if wantName == sloughName && (placed.hp != 2 || placed.def.Speed != 100) {
				t.Errorf("Slough hp/speed = %d/%d, want 2/100", placed.hp, placed.def.Speed)
			}
		}
	}
	if bossCount != len(want) {
		t.Fatalf("boss spawns = %d, want %d", bossCount, len(want))
	}
}

func TestShoggothSpawnsSloughEveryTurnUntilSevenAlive(t *testing.T) {
	grid := []string{
		"#############",
		"#...........#",
		"#...........#",
		"#############",
	}
	player := &Player{X: 11, Y: 2, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.monsterDefs = testMonsterSet(t)
	m := g.spawnMonster(shoggothDef(), 6, 1)

	// Six pre-placed Sloughs leave room for exactly one spawned Slough.
	for _, p := range []pos{{1, 1}, {2, 1}, {3, 1}, {1, 2}, {2, 2}, {3, 2}} {
		g.spawnMonster(sloughDef(), p.x, p.y)
	}

	from := pos{x: m.x, y: m.y}
	g.actMonster(m)
	if got := g.sloughCount(); got != 7 {
		t.Fatalf("Slough count after spawn = %d, want 7", got)
	}
	if m.x != from.x || m.y != from.y {
		t.Fatalf("Shoggoth moved to (%d,%d) while spawning, want (%d,%d)", m.x, m.y, from.x, from.y)
	}

	// At the cap the Shoggoth no longer spawns and may move instead.
	g.actMonster(m)
	if got := g.sloughCount(); got != 7 {
		t.Fatalf("Slough count above cap = %d, want 7", got)
	}
}

func TestShoggothDoesNotSpawnWhenAllCardinalsOccupied(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#.....#",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.monsterDefs = testMonsterSet(t)
	m := g.spawnMonster(shoggothDef(), 3, 2)
	for _, p := range []pos{{3, 1}, {3, 3}, {2, 2}, {4, 2}} {
		g.spawnMonster(sloughDef(), p.x, p.y)
	}

	g.actMonster(m)
	if got := g.sloughCount(); got != 4 {
		t.Fatalf("Slough count = %d, want 4 with no spawn", got)
	}
	if m.x != 3 || m.y != 2 {
		t.Fatalf("Shoggoth moved to (%d,%d), want it blocked at (3,2)", m.x, m.y)
	}
}

func TestShoggothKeepsAwayFromPlayerInsteadOfAttacking(t *testing.T) {
	grid := []string{
		"####################",
		"#..................#",
		"#..................#",
		"#..................#",
		"####################",
	}
	player := &Player{X: 1, Y: 2, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.monsterDefs = testMonsterSet(t)
	m := g.spawnMonster(shoggothDef(), 4, 2)
	// Fill the Slough cap so the Shoggoth moves instead of spawning.
	for x := 11; x <= 17; x++ {
		g.spawnMonster(sloughDef(), x, 1)
	}

	before := abs(m.x-player.X) + abs(m.y-player.Y)
	g.actMonster(m)
	after := abs(m.x-player.X) + abs(m.y-player.Y)
	if after <= before {
		t.Fatalf("Shoggoth distance from player = %d, want greater than %d", after, before)
	}
	if player.HP != 5 {
		t.Fatalf("Shoggoth damaged player: HP = %d, want 5", player.HP)
	}
}

func TestShoggothRegeneratesOneHPEveryTwoTurns(t *testing.T) {
	grid := []string{
		"##########",
		"#........#",
		"##########",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 8, 1)
	m.hp = 3

	g.advanceTurn()
	if m.hp != 3 {
		t.Fatalf("HP after 1 turn = %d, want 3", m.hp)
	}
	g.advanceTurn()
	if m.hp != 4 {
		t.Fatalf("HP after 2 turns = %d, want 4", m.hp)
	}
	g.advanceTurn()
	g.advanceTurn()
	if m.hp != 5 {
		t.Fatalf("HP after 4 turns = %d, want 5", m.hp)
	}
}

func TestShoggothRegenerationClearsBloodiedState(t *testing.T) {
	grid := []string{
		"##########",
		"#........#",
		"##########",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 8, 1)
	m.hp = 1
	m.regenCounter = 1
	m.bloodiedUntil = 3
	g.turn = 1

	g.advanceTurn() // turn 2? initially 0 -> advance sets turn 1; regenCounter 2 -> heal
	if m.hp != 2 {
		t.Fatalf("HP after regeneration = %d, want 2", m.hp)
	}
	if m.bloodiedUntil != 0 {
		t.Fatalf("bloodiedUntil = %d after regeneration, want 0", m.bloodiedUntil)
	}
}

func TestShoggothStunPausesRegeneration(t *testing.T) {
	grid := []string{
		"##########",
		"#........#",
		"##########",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 8, 1)
	m.hp = 3
	m.regenCounter = 1
	m.stunnedTurns = 2

	g.advanceTurn()
	g.advanceTurn()
	if m.hp != 3 {
		t.Fatalf("HP during stun = %d, want 3", m.hp)
	}
	if m.regenCounter != 1 {
		t.Fatalf("regen counter during stun = %d, want paused at 1", m.regenCounter)
	}

	g.advanceTurn()
	if m.hp != 4 {
		t.Fatalf("HP after stun + one turn = %d, want 4", m.hp)
	}
}

func TestShoggothConfusionDoesNotPauseRegeneration(t *testing.T) {
	grid := []string{
		"##########",
		"#........#",
		"##########",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 8, 1)
	m.hp = 3
	m.regenCounter = 1
	m.confusedTurns = 5

	g.advanceTurn()
	if m.hp != 4 {
		t.Fatalf("HP while confused = %d, want 4", m.hp)
	}
	if m.regenCounter != 0 {
		t.Fatalf("regen counter while confused = %d, want reset after heal", m.regenCounter)
	}
}

func TestShoggothTeleportsAwayAtTwoHP(t *testing.T) {
	grid := []string{
		"##############################",
		"#............................#",
		"#............................#",
		"#............................#",
		"##############################",
	}
	player := &Player{X: 1, Y: 2, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 3, 2)
	m.hp = 2

	from := pos{x: m.x, y: m.y}
	g.actMonster(m)
	if !m.teleporting {
		t.Fatal("Shoggoth did not teleport at 2 HP")
	}
	dist := abs(m.x-player.X) + abs(m.y-player.Y)
	if dist < shoggothTeleportMinDistance {
		t.Fatalf("teleport distance from player = %d, want at least %d", dist, shoggothTeleportMinDistance)
	}
	if g.monsterAt(from.x, from.y) != nil {
		t.Fatal("old Shoggoth cell still occupied after teleport")
	}
	if g.monsterAt(m.x, m.y) != m {
		t.Fatal("new Shoggoth cell not occupied after teleport")
	}
}

func TestShoggothDoesNotTeleportAboveTwoHP(t *testing.T) {
	grid := []string{
		"##############################",
		"#............................#",
		"#............................#",
		"#............................#",
		"##############################",
	}
	player := &Player{X: 1, Y: 2, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(shoggothDef(), 3, 2)
	m.hp = 3

	g.actMonster(m)
	if m.teleporting {
		t.Fatal("Shoggoth teleported above the HP threshold")
	}
}

func TestSloughLeavesNoCorpseButKeepsDeathSound(t *testing.T) {
	audio := &recordingAudio{}
	g := newAudioTestGame(t, audio)
	m := g.spawnMonster(sloughDef(), 3, 1)

	g.killMonster(m)

	wantSingleCue(t, audio, soundCueEnemyDeath)
	if g.corpseCount(3, 1) != 0 {
		t.Fatal("Slough left a corpse")
	}
	if !m.dead {
		t.Fatal("Slough not marked dead after removal")
	}
}
