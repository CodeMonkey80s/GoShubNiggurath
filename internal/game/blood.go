package game

import (
	"strings"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	// bloodiedTurns is how many game turns a bloodied entity stays bright red.
	bloodiedTurns = 3
	// corpseGlyph marks a tile holding a dead monster.
	corpseGlyph = '%'
)

// colorBloodyRed is the default bright blood color, also used for floating
// damage numbers and hit flashes. colorBloodDim is the default bloodied tile
// background.
var (
	colorBloodyRed = sdl.Color{R: 201, G: 32, B: 39, A: 255}
	colorBloodDim  = sdl.Color{R: 68, G: 0, B: 0, A: 255}
)

// isBloodied reports whether an entity whose bloodied timer expires at
// untilTurn is still bright red on the current game turn. Bloodied entities
// are disabled when blood splashing is turned off.
func (g *Game) isBloodied(untilTurn int) bool {
	if g.bloodDisabled {
		return false
	}
	return g.turn < untilTurn
}

// bloodBrightColor returns the configured bright blood color, falling back to
// the default when the game was not configured (e.g. in tests).
func (g *Game) bloodBrightColor() sdl.Color {
	if g.bloodBright.A == 0 {
		return colorBloodyRed
	}
	return g.bloodBright
}

// bloodDimColor returns the configured dim blood color, falling back to the
// default when the game was not configured.
func (g *Game) bloodDimColor() sdl.Color {
	if g.bloodDim.A == 0 {
		return colorBloodDim
	}
	return g.bloodDim
}

// isBloody reports whether the cell (x, y) is splattered with blood.
func (g *Game) isBloody(x, y int) bool {
	return g.bloody[pos{x: x, y: y}]
}

// splashBlood permanently marks an in-bounds tile as bloody. It is a no-op
// when blood splashing is disabled.
func (g *Game) splashBlood(x, y int) {
	if g.bloodDisabled {
		return
	}
	if _, ok := g.tileAt(x, y); !ok {
		return
	}
	if g.bloody == nil {
		g.bloody = make(map[pos]bool)
	}
	g.bloody[pos{x: x, y: y}] = true
}

// defaultBloodSplashDirections are the cardinals splashed around a tile when
// blood_splash is omitted: north, south, east, west.
var defaultBloodSplashDirections = []pos{
	{x: 0, y: -1},
	{x: 0, y: 1},
	{x: 1, y: 0},
	{x: -1, y: 0},
}

// parseBloodSplash converts a direction string such as "NSEW" into neighbour
// offsets. Unknown characters are returned for logging.
func parseBloodSplash(spec string) ([]pos, []rune) {
	offsets := make([]pos, 0, len(spec))
	invalid := make([]rune, 0)
	seen := make(map[pos]bool)

	for _, r := range strings.ToUpper(spec) {
		var d pos
		switch r {
		case 'N':
			d = pos{x: 0, y: -1}
		case 'S':
			d = pos{x: 0, y: 1}
		case 'E':
			d = pos{x: 1, y: 0}
		case 'W':
			d = pos{x: -1, y: 0}
		case ' ', '\t', ',':
			continue
		default:
			invalid = append(invalid, r)
			continue
		}
		if seen[d] {
			continue
		}
		seen[d] = true
		offsets = append(offsets, d)
	}

	return offsets, invalid
}

// bloodSplashOffsets returns the configured cardinal neighbours around a
// splashed tile, defaulting to NSEW when not configured.
func (g *Game) bloodSplashOffsets() []pos {
	if g.bloodSplash == nil {
		return defaultBloodSplashDirections
	}
	return g.bloodSplash
}

// splashBloodCross splashes blood on (x, y) and the configured cardinal
// neighbours around it.
func (g *Game) splashBloodCross(x, y int) {
	if g.bloodDisabled {
		return
	}
	g.splashBlood(x, y)
	for _, d := range g.bloodSplashOffsets() {
		g.splashBlood(x+d.x, y+d.y)
	}
}

// corpseBackgroundColor returns the background for a corpse tile: dim blood
// normally, or the tile's normal background when blood is disabled.
func (g *Game) corpseBackgroundColor(x, y int) sdl.Color {
	if !g.bloodDisabled {
		return g.bloodDimColor()
	}
	if tile, ok := g.tileAt(x, y); ok {
		return g.tileColor(tile.Bg, colorBlack)
	}
	return colorBlack
}

// placeCorpse marks an in-bounds tile as holding a monster corpse.
func (g *Game) placeCorpse(x, y int) {
	if _, ok := g.tileAt(x, y); !ok {
		return
	}
	if g.corpses == nil {
		g.corpses = make(map[pos]bool)
	}
	g.corpses[pos{x: x, y: y}] = true
}

// hasCorpse reports whether a monster corpse lies on the cell (x, y).
func (g *Game) hasCorpse(x, y int) bool {
	return g.corpses[pos{x: x, y: y}]
}
