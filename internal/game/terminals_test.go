package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func terminalTestTiles(t *testing.T) *config.TileSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	data := `
[tile."#"]
is_walkable = false
is_transparent = false

[tile."."]
is_walkable = true
is_transparent = true

[tile."Y"]
id = "terminal_enabled"
glyph = "¥"
is_walkable = false
is_transparent = true
is_terminal = true
destroys_into = "terminal_disabled"

[tile."%"]
id = "terminal_disabled"
glyph = "%"
is_walkable = false
is_transparent = true

[tile."D"]
glyph = "≡"
is_walkable = false
is_transparent = true
is_hazardous = true
destroys_into = "energy_barrier_disabled"

[tile."d"]
id = "energy_barrier_disabled"
glyph = "≡"
is_walkable = true
is_transparent = true
is_hazardous = false

[tile."h"]
is_walkable = true
is_transparent = true
is_hazardous = true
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

func newTerminalTestGame(t *testing.T, m *config.Map) *Game {
	t.Helper()

	tiles := terminalTestTiles(t)
	terminals, err := buildTerminals(m, tiles)
	if err != nil {
		t.Fatalf("buildTerminals: %v", err)
	}
	return &Game{
		tiles:     tiles,
		gameMap:   m,
		terminals: terminals,
		player: &Player{
			X: 1, Y: 1, HP: 3, MaxHP: 5,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}
}

func TestPlayerBumpsDestroyTerminalAndTargetTile(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#######",
			"#.Y...#",
			"#.....#",
			"#.D...#",
			"#######",
		},
		Terminals: []config.Terminal{{X: 2, Y: 1, TX: 2, TY: 3, HP: 2}},
	}
	g := newTerminalTestGame(t, m)

	g.movePlayer(1, 0)
	if g.terminalAt(2, 1).hp != 1 {
		t.Fatalf("terminal hp = %d, want 1", g.terminalAt(2, 1).hp)
	}
	if tile, ok := g.tileAt(2, 1); !ok || !tile.IsTerminal {
		t.Fatalf("terminal tile changed before reaching 0 hp: %+v ok=%v", tile, ok)
	}
	if g.player.X != 1 || g.player.Y != 1 || !g.player.bumping {
		t.Fatalf("bump moved player: pos=(%d,%d) bumping=%v", g.player.X, g.player.Y, g.player.bumping)
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}

	g.player.update(bumpDuration)
	g.movePlayer(1, 0)

	if g.terminalAt(2, 1).hp != 0 {
		t.Fatalf("terminal hp = %d, want 0", g.terminalAt(2, 1).hp)
	}
	if tile, ok := g.tileAt(2, 1); !ok || tile.ID != "terminal_disabled" {
		t.Fatalf("terminal tile = %+v ok=%v, want terminal_disabled", tile, ok)
	}
	if tile, ok := g.tileAt(2, 3); !ok || tile.ID != "energy_barrier_disabled" || !tile.IsWalkable {
		t.Fatalf("target tile = %+v ok=%v, want walkable energy_barrier_disabled", tile, ok)
	}
	if g.turn != 2 {
		t.Fatalf("turn = %d, want 2", g.turn)
	}
}

func TestHazardousBlockedTileDamagesPlayerOnBump(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.D.#",
			"#####",
		},
	}
	g := newTerminalTestGame(t, m)

	g.movePlayer(1, 0)
	if g.player.HP != 2 {
		t.Fatalf("HP = %d, want 2", g.player.HP)
	}
	if g.player.X != 1 || g.player.Y != 1 || !g.player.bumping {
		t.Fatalf("hazard bump moved player: pos=(%d,%d) bumping=%v", g.player.X, g.player.Y, g.player.bumping)
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
}

func TestHazardousWalkableTileDamagesPlayerOnEntry(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.h.#",
			"#####",
		},
	}
	g := newTerminalTestGame(t, m)

	g.movePlayer(1, 0)
	if g.player.HP != 2 {
		t.Fatalf("HP = %d, want 2", g.player.HP)
	}
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("player position = (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
}

func TestHazardHitBloodiesPlayerForThreeTurnsAfterAdvance(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.h.#",
			"#####",
		},
	}
	g := newTerminalTestGame(t, m)

	g.movePlayer(1, 0)
	if g.player.HP != 2 {
		t.Fatalf("HP = %d, want 2", g.player.HP)
	}
	firstTurn := g.turn // advanceTurn moved to turn 1
	if g.player.bloodiedUntil != firstTurn+bloodiedTurns {
		t.Fatalf("player bloodiedUntil = %d, want %d", g.player.bloodiedUntil, firstTurn+bloodiedTurns)
	}
	for turn := firstTurn; turn < firstTurn+bloodiedTurns; turn++ {
		g.turn = turn
		if !g.isBloodied(g.player.bloodiedUntil) {
			t.Fatalf("player not red on turn %d", turn)
		}
	}
	g.turn = firstTurn + bloodiedTurns
	if g.isBloodied(g.player.bloodiedUntil) {
		t.Fatalf("player still red on turn %d", g.turn)
	}
}

func TestLethalHazardDoesNotAdvanceTurn(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.h.#",
			"#####",
		},
	}
	g := newTerminalTestGame(t, m)
	g.player.HP = 1

	g.movePlayer(1, 0)
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want sceneDeath", g.scene)
	}
	if g.turn != 0 {
		t.Fatalf("turn = %d, want 0 after lethal hazard", g.turn)
	}
}

func TestBuildTerminalsRejectsInvalidReferences(t *testing.T) {
	tiles := terminalTestTiles(t)

	tests := map[string]*config.Map{
		"not a terminal cell": {
			Name: "test",
			Grid: []string{
				"#######",
				"#.Y...#",
				"#######",
			},
			Terminals: []config.Terminal{{X: 1, Y: 1, TX: 2, TY: 1, HP: 1}},
		},
		"target has no destroys_into": {
			Name: "test",
			Grid: []string{
				"#######",
				"#.Y...#",
				"#######",
			},
			Terminals: []config.Terminal{{X: 2, Y: 1, TX: 1, TY: 1, HP: 1}},
		},
		"target out of bounds": {
			Name: "test",
			Grid: []string{
				"#######",
				"#.Y...#",
				"#######",
			},
			Terminals: []config.Terminal{{X: 2, Y: 1, TX: 9, TY: 1, HP: 1}},
		},
	}

	for name, m := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := buildTerminals(m, tiles); err == nil {
				t.Fatal("buildTerminals succeeded, want error")
			}
		})
	}
}

func TestBuildTerminalsShippedDrownedOffice(t *testing.T) {
	tiles, err := config.LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("LoadTiles: %v", err)
	}
	m, err := config.LoadMap("../../world/maps/03-Corridor.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	terminals, err := buildTerminals(m, tiles)
	if err != nil {
		t.Fatalf("buildTerminals: %v", err)
	}
	if len(terminals) != 2 {
		t.Fatalf("terminals = %+v, want two terminals", terminals)
	}
	for i, terminal := range terminals {
		if terminal.hp != 3 {
			t.Errorf("terminals[%d].hp = %d, want 3", i, terminal.hp)
		}
	}
}

func TestBuildTerminalsShippedVivarium(t *testing.T) {
	tiles, err := config.LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("LoadTiles: %v", err)
	}
	m, err := config.LoadMap("../../world/maps/04-Vivarium.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if _, err := buildTerminals(m, tiles); err != nil {
		t.Fatalf("buildTerminals: %v", err)
	}

	want := []config.Terminal{
		{X: 10, Y: 13, TX: 21, TY: 14, HP: 4},
		{X: 38, Y: 13, TX: 27, TY: 9, HP: 4},
	}
	if len(m.Terminals) != len(want) {
		t.Fatalf("terminals = %+v, want %+v", m.Terminals, want)
	}
	for i := range want {
		if m.Terminals[i] != want[i] {
			t.Errorf("terminals[%d] = %+v, want %+v", i, m.Terminals[i], want[i])
		}
	}
}
