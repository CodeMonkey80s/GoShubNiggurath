package config

import (
	"os"
	"path/filepath"
	"testing"
)

func loadTilesFile(t *testing.T, data string) (*TileSet, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test tiles: %v", err)
	}
	return LoadTiles(path)
}

func TestLoadTilesRejectsDuplicateIDs(t *testing.T) {
	data := `
[tile."a"]
id = "same"

[tile."b"]
id = "same"
`
	if _, err := loadTilesFile(t, data); err == nil {
		t.Fatal("LoadTiles succeeded with duplicate tile ids, want error")
	}
}

func TestLoadTilesRejectsUnknownDestroysInto(t *testing.T) {
	data := `
[tile."a"]
destroys_into = "missing"
`
	if _, err := loadTilesFile(t, data); err == nil {
		t.Fatal("LoadTiles succeeded with unknown destroys_into, want error")
	}
}

func TestLoadTilesShippedConfig(t *testing.T) {
	ts, err := LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("LoadTiles: %v", err)
	}

	tests := []struct {
		id      string
		wantKey string
	}{
		{id: "terminal_enabled", wantKey: "Y"},
		{id: "terminal_disabled", wantKey: "%"},
		{id: "energy_barrier_disabled", wantKey: "d"},
	}
	for _, tt := range tests {
		tile, key, ok := ts.ByID(tt.id)
		if !ok {
			t.Errorf("ByID(%q) not found", tt.id)
			continue
		}
		if key != tt.wantKey {
			t.Errorf("ByID(%q) key = %q, want %q", tt.id, key, tt.wantKey)
		}
		if tile.ID != tt.id {
			t.Errorf("ByID(%q) tile.ID = %q, want %q", tt.id, tile.ID, tt.id)
		}
	}
}
