package game

import (
	"github.com/veandco/go-sdl2/sdl"
)

const (
	// bloodiedTurns is how many game turns a bloodied entity stays bright red.
	bloodiedTurns = 3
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
// are disabled when blood visuals are turned off.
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
