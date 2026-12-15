package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Tile describes how a single map cell is rendered and behaves.
type Tile struct {
	ID            string `toml:"id"`
	Name          string `toml:"name"`
	Glyph         string `toml:"glyph"`
	IsWalkable    bool   `toml:"is_walkable"`
	IsTransparent bool   `toml:"is_transparent"`
	IsTerminal    bool   `toml:"is_terminal"`
	IsHazardous   bool   `toml:"is_hazardous"`
	DestroysInto  string `toml:"destroys_into"`
	Fg            string `toml:"fg"`
	Bg            string `toml:"bg"`
}

// TileSet is the collection of tile definitions keyed by their map glyph.
type TileSet struct {
	tiles  map[string]Tile
	byRune map[rune]Tile
	byID   map[string]string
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

	ts := &TileSet{
		tiles:  raw.Tile,
		byRune: make(map[rune]Tile, len(raw.Tile)),
		byID:   make(map[string]string, len(raw.Tile)),
	}
	for key, tile := range raw.Tile {
		if runes := []rune(key); len(runes) == 1 {
			ts.byRune[runes[0]] = tile
		}
		if tile.ID == "" {
			continue
		}
		if existing, ok := ts.byID[tile.ID]; ok {
			return nil, fmt.Errorf("tiles file %q: duplicate tile id %q on %q and %q", path, tile.ID, existing, key)
		}
		ts.byID[tile.ID] = key
	}
	for key, tile := range raw.Tile {
		if tile.DestroysInto == "" {
			continue
		}
		if _, ok := ts.byID[tile.DestroysInto]; !ok {
			return nil, fmt.Errorf("tiles file %q: tile %q destroys_into unknown tile id %q", path, key, tile.DestroysInto)
		}
	}

	return ts, nil
}

// Lookup returns the tile definition for key and whether it exists.
func (ts *TileSet) Lookup(key string) (Tile, bool) {
	t, ok := ts.tiles[key]
	return t, ok
}

// LookupRune returns the tile definition for a single-rune map glyph and
// whether it exists.
func (ts *TileSet) LookupRune(key rune) (Tile, bool) {
	t, ok := ts.byRune[key]
	return t, ok
}

// ByID returns the tile definition with the given id and its map glyph key.
func (ts *TileSet) ByID(id string) (Tile, string, bool) {
	key, ok := ts.byID[id]
	if !ok {
		return Tile{}, "", false
	}
	tile, ok := ts.tiles[key]
	if !ok {
		return Tile{}, "", false
	}
	return tile, key, true
}

// Len returns the number of defined tiles.
func (ts *TileSet) Len() int {
	return len(ts.tiles)
}
