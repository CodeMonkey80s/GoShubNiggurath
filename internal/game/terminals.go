package game

import (
	"fmt"

	"lab47v1/internal/config"
)

// terminal is a live destructible terminal in the current map. Each bump by
// the player removes one HP; at zero HP the terminal tile and its linked
// target tile both change into their destroys_into tiles.
type terminal struct {
	x, y   int
	tx, ty int
	hp     int
}

// buildTerminals validates the map's terminal declarations against the tile
// set and creates the live terminal state for the map.
func buildTerminals(m *config.Map, tiles *config.TileSet) ([]*terminal, error) {
	if m == nil || tiles == nil {
		return nil, nil
	}

	if err := config.ValidateTerminals(m); err != nil {
		return nil, err
	}

	seen := make(map[pos]bool, len(m.Terminals))
	terminals := make([]*terminal, 0, len(m.Terminals))
	for i, cfg := range m.Terminals {
		at := pos{x: cfg.X, y: cfg.Y}
		if seen[at] {
			return nil, fmt.Errorf("map %q: terminals[%d] duplicates terminal at (%d, %d)", m.Name, i, cfg.X, cfg.Y)
		}
		seen[at] = true

		tile, ok := tileAtMap(m, tiles, cfg.X, cfg.Y)
		if !ok {
			return nil, fmt.Errorf("map %q: terminals[%d] cell (%d, %d) is not a defined tile", m.Name, i, cfg.X, cfg.Y)
		}
		if !tile.IsTerminal {
			return nil, fmt.Errorf("map %q: terminals[%d] cell (%d, %d) is not a terminal tile", m.Name, i, cfg.X, cfg.Y)
		}
		if tile.DestroysInto == "" {
			return nil, fmt.Errorf("map %q: terminals[%d] cell (%d, %d) tile has no destroys_into", m.Name, i, cfg.X, cfg.Y)
		}
		if _, _, ok := tiles.ByID(tile.DestroysInto); !ok {
			return nil, fmt.Errorf("map %q: terminals[%d] cell (%d, %d) destroys_into unknown tile id %q", m.Name, i, cfg.X, cfg.Y, tile.DestroysInto)
		}

		target, ok := tileAtMap(m, tiles, cfg.TX, cfg.TY)
		if !ok {
			return nil, fmt.Errorf("map %q: terminals[%d] target cell (%d, %d) is not a defined tile", m.Name, i, cfg.TX, cfg.TY)
		}
		if target.DestroysInto == "" {
			return nil, fmt.Errorf("map %q: terminals[%d] target cell (%d, %d) tile has no destroys_into", m.Name, i, cfg.TX, cfg.TY)
		}
		if _, _, ok := tiles.ByID(target.DestroysInto); !ok {
			return nil, fmt.Errorf("map %q: terminals[%d] target cell (%d, %d) destroys_into unknown tile id %q", m.Name, i, cfg.TX, cfg.TY, target.DestroysInto)
		}

		terminals = append(terminals, &terminal{
			x:  cfg.X,
			y:  cfg.Y,
			tx: cfg.TX,
			ty: cfg.TY,
			hp: cfg.HP,
		})
	}

	return terminals, nil
}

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

// terminalAt returns the live terminal at (x, y), or nil.
func (g *Game) terminalAt(x, y int) *terminal {
	for _, t := range g.terminals {
		if t.x == x && t.y == y {
			return t
		}
	}
	return nil
}

// damageTerminal applies one bump's worth of damage to t and destroys the
// terminal and its linked target tile when HP reaches zero.
func (g *Game) damageTerminal(t *terminal) {
	t.hp--
	g.spawnFloater(t.x, t.y, "1", g.bloodBrightColor())
	if t.hp > 0 {
		return
	}
	g.replaceTileWithDestroyed(t.x, t.y)
	g.replaceTileWithDestroyed(t.tx, t.ty)
}

// replaceTileWithDestroyed changes the cell (x, y) to the tile referenced by
// its current tile's destroys_into id. Cells without a destroys_into tile are
// left unchanged.
func (g *Game) replaceTileWithDestroyed(x, y int) {
	tile, ok := g.tileAt(x, y)
	if !ok || tile.DestroysInto == "" {
		return
	}
	_, key, ok := g.tiles.ByID(tile.DestroysInto)
	if !ok {
		return
	}
	g.setTileKey(x, y, key)
}

// setTileKey replaces the map glyph key of the cell (x, y).
func (g *Game) setTileKey(x, y int, key string) {
	if g.gameMap == nil || y < 0 || y >= len(g.gameMap.Grid) {
		return
	}
	row := []rune(g.gameMap.Grid[y])
	if x < 0 || x >= len(row) {
		return
	}
	keyRunes := []rune(key)
	if len(keyRunes) == 0 {
		return
	}
	row[x] = keyRunes[0]
	g.gameMap.Grid[y] = string(row)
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
