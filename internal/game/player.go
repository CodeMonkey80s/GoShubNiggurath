package game

import (
	"fmt"
	"time"

	"lab47v1/internal/config"
)

const (
	// spawnGlyph marks the map cell the player starts on.
	spawnGlyph = '<'
	// moveDuration is how long the player takes to slide from one tile to the
	// next. Short enough to feel responsive, long enough to read as motion.
	moveDuration = 90 * time.Millisecond
)

// Player is the character controlled by the user.
type Player struct {
	Name  string
	Glyph rune
	X, Y  int

	// Animation state. X/Y always hold the destination tile; the sprite is
	// interpolated from (fromX, fromY) to (X, Y) over speed.
	fromX, fromY int
	elapsed      time.Duration
	speed        time.Duration
	animating    bool
}

// NewPlayer creates the player and places it on the map cell holding the
// spawn glyph. The map must contain exactly one spawn glyph.
func NewPlayer(m *config.Map) (*Player, error) {
	p := &Player{Name: "shub niggurath", Glyph: '@', speed: moveDuration}

	found := false
	for y, line := range m.Grid {
		for x, key := range []rune(line) {
			if key != spawnGlyph {
				continue
			}
			if found {
				return nil, fmt.Errorf("invalid map %q: more than one spawn glyph %q", m.Name, spawnGlyph)
			}
			p.X, p.Y = x, y
			p.fromX, p.fromY = x, y
			found = true
		}
	}

	if !found {
		return nil, fmt.Errorf("invalid map %q: no spawn glyph %q", m.Name, spawnGlyph)
	}

	return p, nil
}

// moving reports whether a slide is still in progress.
func (p *Player) moving() bool {
	return p.animating
}

// update advances the slide animation by dt.
func (p *Player) update(dt time.Duration) {
	if !p.animating {
		return
	}
	p.elapsed += dt
	if p.elapsed >= p.speed {
		p.animating = false
	}
}

// renderPosition returns the player's position in tile space, interpolated
// between the origin and destination tiles while a slide is in progress.
func (p *Player) renderPosition() (float64, float64) {
	if !p.moving() {
		return float64(p.X), float64(p.Y)
	}

	t := float64(p.elapsed) / float64(p.speed)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	return float64(p.fromX) + float64(p.X-p.fromX)*t,
		float64(p.fromY) + float64(p.Y-p.fromY)*t
}

// tileAt returns the raw map key, its tile definition and whether the cell is
// inside the map.
func (g *Game) tileAt(x, y int) (rune, config.Tile, bool) {
	if y < 0 || y >= len(g.gameMap.Grid) {
		return 0, config.Tile{}, false
	}

	row := []rune(g.gameMap.Grid[y])
	if x < 0 || x >= len(row) {
		return 0, config.Tile{}, false
	}

	key := row[x]
	tile, ok := g.tiles.Lookup(string(key))
	return key, tile, ok
}

// movePlayer attempts to move the player by the given offset. Movement is
// blocked when a slide is already in progress, when the destination is outside
// the map, or when the destination tile is not passable. The logical position
// is committed immediately so collisions never observe an in-between state.
func (g *Game) movePlayer(dx, dy int) {
	if g.player.moving() {
		return
	}

	x, y := g.player.X+dx, g.player.Y+dy

	_, tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsWalkable {
		return
	}

	g.player.fromX, g.player.fromY = g.player.X, g.player.Y
	g.player.X, g.player.Y = x, y
	g.player.elapsed = 0
	g.player.animating = true
}
