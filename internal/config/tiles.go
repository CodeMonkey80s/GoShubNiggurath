package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Tile describes how a single map cell is rendered and behaves.
type Tile struct {
	Name          string `toml:"name"`
	Glyph         string `toml:"glyph"`
	IsWalkable    bool   `toml:"is_walkable"`
	IsTransparent bool   `toml:"is_transparent"`
	Fg            string `toml:"fg"`
	Bg            string `toml:"bg"`
}

// TileSet is the collection of tile definitions keyed by their map glyph.
type TileSet struct {
	tiles map[string]Tile
}

// LoadTiles reads and decodes the tile definitions from a TOML file.
func LoadTiles(path string) (*TileSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading tiles file %q: %w", path, err)
	}

	var raw struct {
		Tile map[string]Tile `toml:"tile"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing tiles file %q: %w", path, err)
	}

	return &TileSet{tiles: raw.Tile}, nil
}

// Lookup returns the tile definition for key and whether it exists.
func (ts *TileSet) Lookup(key string) (Tile, bool) {
	t, ok := ts.tiles[key]
	return t, ok
}

// Len returns the number of defined tiles.
func (ts *TileSet) Len() int {
	return len(ts.tiles)
}
