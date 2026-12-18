package game

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func validationTestMap(row1 string, elevators map[string]string) *config.Map {
	rows := make([]string, viewportRows)
	for i := range rows {
		rows[i] = strings.Repeat("#", viewportCols)
	}
	runes := []rune(row1)
	if len(runes) < viewportCols {
		row1 += strings.Repeat("#", viewportCols-len(runes))
	} else {
		row1 = string(runes[:viewportCols])
	}
	rows[1] = row1
	return &config.Map{Name: "test", Grid: rows, Elevators: elevators}
}

func TestValidateMapRejectsUnknownGlyph(t *testing.T) {
	m := validationTestMap(".<.X>", map[string]string{">": "win"})
	if err := validateMap(m, testTiles(t), nil); err == nil || !strings.Contains(err.Error(), "unknown glyph") {
		t.Fatalf("validateMap error = %v, want unknown glyph", err)
	}
}

func TestValidateMapRejectsUnreachableExit(t *testing.T) {
	m := validationTestMap(".<D>", map[string]string{">": "win"})
	if err := validateMap(m, testTiles(t), nil); err == nil || !strings.Contains(err.Error(), "not reachable") {
		t.Fatalf("validateMap error = %v, want unreachable exit", err)
	}
}

func TestValidateMapAcceptsReachableExit(t *testing.T) {
	m := validationTestMap(".<..>", map[string]string{">": "win"})
	if err := validateMap(m, testTiles(t), nil); err != nil {
		t.Fatalf("validateMap: %v", err)
	}
}

func TestValidateMapRejectsRuntimeTerminalError(t *testing.T) {
	m := validationTestMap(".<..>", map[string]string{">": "win"})
	m.Terminals = []config.Terminal{{X: 2, Y: 1, TX: 3, TY: 1, HP: 1}}
	if err := validateMap(m, testTiles(t), nil); err == nil || !strings.Contains(err.Error(), "not a terminal tile") {
		t.Fatalf("validateMap error = %v, want terminal tile error", err)
	}
}

func TestShippedMapsValidate(t *testing.T) {
	tiles, err := config.LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("LoadTiles: %v", err)
	}
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	paths, err := filepath.Glob("../../world/maps/*.toml")
	if err != nil {
		t.Fatalf("Glob maps: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no shipped maps found")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			m, err := config.LoadMap(path)
			if err != nil {
				t.Fatalf("LoadMap: %v", err)
			}
			if err := validateMap(m, tiles, monsters); err != nil {
				t.Fatalf("validateMap: %v", err)
			}
		})
	}
}
