package game

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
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

// bleat sets the player's facing to dir and presses the Bleat key.
func bleat(g *Game, dir pos) bool {
	g.player.facing = dir
	return g.handleKey(sdl.Keycode(abilityKey(abilityBleat)))
}

func TestBleatFacingDirectionConfusesEnemiesAlongBeamAndSpendsAP(t *testing.T) {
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
	tests := []struct {
		name    string
		dir     pos
		perpHit pos
	}{
		{name: "facing west", dir: pos{x: -1, y: 0}, perpHit: pos{x: 4, y: 3}},
		{name: "facing south", dir: pos{x: 0, y: 1}, perpHit: pos{x: 5, y: 4}},
		{name: "facing north", dir: pos{x: 0, y: -1}, perpHit: pos{x: 5, y: 4}},
		{name: "facing east", dir: pos{x: 1, y: 0}, perpHit: pos{x: 4, y: 5}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g, player := newBleatTestGame(t, grid, 4, 4)
			def := config.Monster{Glyph: "B", HP: 3, Speed: 0}
			near := g.spawnMonster(def, 4+tc.dir.x, 4+tc.dir.y)
			far := g.spawnMonster(def, 4+2*tc.dir.x, 4+2*tc.dir.y)
			perpendicular := g.spawnMonster(def, tc.perpHit.x, tc.perpHit.y)
			near.pursuing = true
			near.hasTarget = true

			if bleat(g, tc.dir) {
				t.Fatal("bleat key reported quit")
			}

			if player.AP != 2 || g.turn != 1 {
				t.Fatalf("AP = %d, turn = %d; want 2, 1", player.AP, g.turn)
			}
			if player.X != 4 || player.Y != 4 {
				t.Fatalf("player moved to (%d, %d), want (4, 4)", player.X, player.Y)
			}
			for _, m := range []*monster{near, far} {
				if !m.confused() {
					t.Errorf("monster at (%d, %d) is not confused", m.x, m.y)
				}
				if m.confusedTurns != bleatConfuseTurns-1 {
					t.Errorf("monster at (%d, %d) confusedTurns = %d, want %d",
						m.x, m.y, m.confusedTurns, bleatConfuseTurns-1)
				}
			}
			if near.pursuing || near.hasTarget {
				t.Fatal("confusion did not clear the monster's pursuit state")
			}
			if perpendicular.confused() {
				t.Fatal("bleat confused a monster outside the requested beam")
			}

			if len(g.beams) != 1 {
				t.Fatalf("beams = %d, want 1", len(g.beams))
			}
			b := g.beams[0]
			if b.fromX != 4 || b.fromY != 4 {
				t.Errorf("beam starts at (%d, %d), want (4, 4)", b.fromX, b.fromY)
			}
			to := pos{x: 4 + 3*tc.dir.x, y: 4 + 3*tc.dir.y}
			if b.toX != to.x || b.toY != to.y {
				t.Errorf("beam ends at (%d, %d), want (%d, %d)", b.toX, b.toY, to.x, to.y)
			}
		})
	}
}

func TestBleatDeniesWithoutFacing(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, player := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 0}, 1, 1)

	if g.handleKey(sdl.Keycode(abilityKey(abilityBleat))) {
		t.Fatal("b reported quit")
	}
	if player.AP != 3 || g.turn != 0 || len(g.beams) != 0 || m.confused() {
		t.Fatalf("bleat fired without facing: AP=%d turn=%d beams=%d confused=%v",
			player.AP, g.turn, len(g.beams), m.confused())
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

	bleat(g, pos{x: 0, y: -1})

	if !before.confused() {
		t.Fatal("monster before the non-walkable tile was not confused")
	}
	if after.confused() {
		t.Fatal("beam passed through a non-walkable tile and confused a monster beyond it")
	}
	if len(g.beams) != 1 {
		t.Fatalf("beams = %d, want 1", len(g.beams))
	}
	if b := g.beams[0]; b.toX != 3 || b.toY != 2 {
		t.Fatalf("north beam ends at (%d, %d), want (3, 2)", b.toX, b.toY)
	}
}

func TestBleatConfusionExpiresAfterFiveTurns(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, player := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)

	bleat(g, pos{x: -1, y: 0})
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

func TestBleatConfusionDurationStacksOnRepeatedHits(t *testing.T) {
	grid := []string{
		"#####",
		"#.@.#",
		"#####",
	}
	g, _ := newBleatTestGame(t, grid, 2, 1)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)

	bleat(g, pos{x: -1, y: 0}) // one confused turn elapsed
	g.advanceTurn()            // another turn elapsed
	if m.confusedTurns != bleatConfuseTurns-2 {
		t.Fatalf("confusedTurns = %d after advancing, want %d", m.confusedTurns, bleatConfuseTurns-2)
	}

	bleat(g, pos{x: -1, y: 0}) // adds another bleatConfuseTurns and consumes a turn
	want := (bleatConfuseTurns - 2) + (bleatConfuseTurns - 1)
	if m.confusedTurns != want {
		t.Fatalf("confusedTurns = %d after second hit, want %d", m.confusedTurns, want)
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
	bleat(g, pos{x: -1, y: 0})
	if m.confused() || len(g.beams) != 0 || g.turn != 0 {
		t.Fatalf("bleat succeeded without AP: confused=%v beams=%d turn=%d",
			m.confused(), len(g.beams), g.turn)
	}

	player.AP = 3
	player.Abilities[abilityBleat] = false
	bleat(g, pos{x: -1, y: 0})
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

	bleat(g, pos{x: 0, y: -1})
	if !m.confused() {
		t.Fatal("test setup: monster was not confused")
	}
	if len(g.beams) != 1 {
		t.Fatalf("beams = %d after cast, want 1", len(g.beams))
	}
	g.update(beamExtendDuration)
	if len(g.beams) != 1 {
		t.Fatalf("beams = %d while extending, want 1", len(g.beams))
	}
	g.update(beamFadeDuration)
	if len(g.beams) != 0 {
		t.Fatalf("beams = %d after animation expired, want 0", len(g.beams))
	}
}
