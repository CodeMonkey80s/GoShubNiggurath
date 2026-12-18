package game

import "github.com/CodeMonkey80s/GoShubNiggurath/internal/config"

// tileAtMap returns the tile definition for the cell (x, y) of m and whether
// the cell is inside the map.
func tileAtMap(m *config.Map, tiles *config.TileSet, x, y int) (config.Tile, bool) {
	if m == nil || tiles == nil {
		return config.Tile{}, false
	}
	key, ok := m.RuneAt(x, y)
	if !ok {
		return config.Tile{}, false
	}
	tile, ok := tiles.LookupRune(key)
	return tile, ok
}

// gridCells calls fn for every cell of m with its coordinates and glyph rune.
func gridCells(m *config.Map, fn func(x, y int, key rune)) {
	if m == nil {
		return
	}
	for y, line := range m.Grid {
		x := 0
		for _, key := range line {
			fn(x, y, key)
			x++
		}
	}
}
