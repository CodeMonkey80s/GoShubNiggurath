package game

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

func bleatTestTiles(t *testing.T) *config.TileSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	data := `
[tile."#"]
is_walkable = false
is_transparent = false

[tile."."]
is_walkable = true
is_transparent = true

[tile."T"]
is_walkable = false
is_transparent = true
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

func newBleatTestGame(t *testing.T, grid []string, px, py int) (*Game, *Player) {
	t.Helper()

	player := &Player{
		X: px, Y: py, HP: 5, MaxHP: 5, AP: 3, MaxAP: 3,
		Abilities: [abilityCount]bool{abilityBleat: true},
		speed:     moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := &Game{
		tiles:      bleatTestTiles(t),
		gameMap:    &config.Map{Name: "bleat-test", Grid: grid},
		player:     player,
		rng:        rand.New(rand.NewSource(1)),
		monsterPos: make(map[pos]*monster),
		scene:      scenePlaying,
	}
	return g, player
}

func TestBleatKeyConfusesEnemiesAlongCardinalBeamsAndSpendsAP(t *testing.T) {
	grid := []string{
		"#########",
		"#.......#",
		"#.......#",
		"#.......#",
		"#.......#",
		"#.......#",
		"#.......#",
		"#.......#",
		"#########",
	}
	g, player := newBleatTestGame(t, grid, 4, 4)
	def := config.Monster{Glyph: "B", HP: 3, Speed: 0}
	northNear := g.spawnMonster(def, 4, 3)
	northFar := g.spawnMonster(def, 4, 1)
	south := g.spawnMonster(def, 4, 6)
	westNear := g.spawnMonster(def, 2, 4)
	westFar := g.spawnMonster(def, 1, 4)
	east := g.spawnMonster(def, 6, 4)
	diagonal := g.spawnMonster(def, 3, 3)
	northNear.pursuing = true
	northNear.hasTarget = true

	if g.handleKey(sdl.Keycode(abilityKeys[abilityBleat])) {
		t.Fatal("bleat key reported quit")
	}

	if player.AP != 2 || g.turn != 1 {
		t.Fatalf("AP = %d, turn = %d; want 2, 1", player.AP, g.turn)
	}
	for _, m := range []*monster{northNear, northFar, south, westNear, westFar, east} {
		if !m.confused() {
			t.Errorf("monster at (%d, %d) is not confused", m.x, m.y)
		}
		if m.confusedTurns != bleatConfuseTurns-1 {
			t.Errorf("monster at (%d, %d) confusedTurns = %d, want %d",
				m.x, m.y, m.confusedTurns, bleatConfuseTurns-1)
		}
	}
	if northNear.pursuing || northNear.hasTarget {
		t.Fatal("confusion did not clear the monster's pursuit state")
	}
	if diagonal.confused() {
		t.Fatal("bleat confused a monster outside its cardinal beams")
	}

	if len(g.beams) != 4 {
		t.Fatalf("beams = %d, want 4", len(g.beams))
	}
	wantEndpoints := map[pos]bool{
		{x: 4, y: 1}: true,
		{x: 4, y: 7}: true,
		{x: 1, y: 4}: true,
		{x: 7, y: 4}: true,
	}
	for _, b := range g.beams {
		if b.fromX != 4 || b.fromY != 4 {
			t.Errorf("beam starts at (%d, %d), want (4, 4)", b.fromX, b.fromY)
		}
		end := pos{x: b.toX, y: b.toY}
		if !wantEndpoints[end] {
			t.Errorf("unexpected beam endpoint %+v", end)
		}
		delete(wantEndpoints, end)
	}
	if len(wantEndpoints) != 0 {
		t.Errorf("missing beam endpoints: %v", wantEndpoints)
	}
}

func TestBleatStopsOnNonWalkableTransparentTile(t *testing.T) {
	grid := []string{
		".......",
		"...T...",
		".......",
		".......",
		".......",
		".......",
		".......",
	}
	g, _ := newBleatTestGame(t, grid, 3, 3)
	def := config.Monster{Glyph: "B", HP: 3, Speed: 0}
	before := g.spawnMonster(def, 3, 2)
	after := g.spawnMonster(def, 3, 0)

	g.bleatPlayer()

	if !before.confused() {
		t.Fatal("monster before the non-walkable tile was not confused")
	}
	if after.confused() {
		t.Fatal("beam passed through a non-walkable tile and confused a monster beyond it")
	}
	if len(g.beams) != 4 {
		t.Fatalf("beams = %d, want 4", len(g.beams))
	}
	for _, b := range g.beams {
		if b.toX == 3 && b.toY < 3 {
			if b.toX != 3 || b.toY != 2 {
				t.Fatalf("north beam ends at (%d, %d), want (3, 2)", b.toX, b.toY)
			}
			return
		}
	}
	t.Fatal("no north beam found")
}

func TestBleatConfusionExpiresAfterFiveTurns(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, player := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)

	g.bleatPlayer()
	if !m.confused() {
		t.Fatal("monster was not confused by bleat")
	}
	if m.confusedTurns != bleatConfuseTurns-1 {
		t.Fatalf("confusedTurns = %d, want %d", m.confusedTurns, bleatConfuseTurns-1)
	}
	if player.HP != 5 {
		t.Fatalf("player HP = %d after bleat, want 5 (confused monster must not attack)", player.HP)
	}

	for i := range bleatConfuseTurns - 1 {
		if m.confusedTurns != bleatConfuseTurns-1-i {
			t.Fatalf("before turn %d: confusedTurns = %d, want %d",
				g.turn+1, m.confusedTurns, bleatConfuseTurns-1-i)
		}
		g.advanceTurn()
		if player.HP != 5 {
			t.Fatalf("player HP = %d during confusion on turn %d, want 5", player.HP, g.turn)
		}
	}
	if m.confused() {
		t.Fatal("monster is still confused after five turns")
	}

	g.advanceTurn()
	if player.HP != 4 {
		t.Fatalf("player HP = %d after confusion expired, want 4 (monster should attack)", player.HP)
	}
}

func TestBleatRefreshesConfusionDuration(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, _ := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)

	g.bleatPlayer() // one confused turn elapsed
	g.advanceTurn() // two
	g.bleatPlayer() // refreshed: one confused turn elapsed again

	if m.confusedTurns != bleatConfuseTurns-1 {
		t.Fatalf("confusedTurns = %d after refresh, want %d", m.confusedTurns, bleatConfuseTurns-1)
	}
}

func TestBleatRequiresAbilityPointAndEnabledAbility(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, player := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)

	player.AP = 0
	g.bleatPlayer()
	if m.confused() || len(g.beams) != 0 || g.turn != 0 {
		t.Fatalf("bleat succeeded without AP: confused=%v beams=%d turn=%d",
			m.confused(), len(g.beams), g.turn)
	}

	player.AP = 3
	player.Abilities[abilityBleat] = false
	g.bleatPlayer()
	if m.confused() || len(g.beams) != 0 || g.turn != 0 {
		t.Fatalf("disabled bleat succeeded: confused=%v beams=%d turn=%d",
			m.confused(), len(g.beams), g.turn)
	}
}

func TestConfusedMonsterMostlyWaitsAndWandersWithoutAttacking(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#.....#",
		"#.....#",
		"#.....#",
		"#.....#",
		"#######",
	}
	g, player := newBleatTestGame(t, grid, 1, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)
	m.confuse()

	moves, waits := 0, 0
	for range 400 {
		ox, oy := m.x, m.y
		g.actMonster(m)
		if m.x != ox || m.y != oy {
			moves++
		} else {
			waits++
		}
		if player.HP != 5 {
			t.Fatalf("confused monster damaged the player: HP = %d", player.HP)
		}
	}
	if moves == 0 {
		t.Fatal("confused monster never wandered")
	}
	if waits == 0 {
		t.Fatal("confused monster never waited")
	}
	if waits <= moves {
		t.Fatalf("confused monster waits=%d moves=%d, want mostly waiting", waits, moves)
	}
}

func TestBeamAnimationExpires(t *testing.T) {
	grid := []string{
		".....",
		".....",
		".....",
		".....",
		".....",
	}
	g, _ := newBleatTestGame(t, grid, 2, 2)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 0}, 2, 1)

	g.bleatPlayer()
	if !m.confused() {
		t.Fatal("test setup: monster was not confused")
	}
	if len(g.beams) != 4 {
		t.Fatalf("beams = %d after cast, want 4", len(g.beams))
	}
	g.update(beamExtendDuration)
	if len(g.beams) != 4 {
		t.Fatalf("beams = %d while extending, want 4", len(g.beams))
	}
	g.update(beamFadeDuration)
	if len(g.beams) != 0 {
		t.Fatalf("beams = %d after animation expired, want 0", len(g.beams))
	}
}
