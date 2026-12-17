package game

import (
	"strings"
	"testing"

	"lab47v1/internal/config"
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
