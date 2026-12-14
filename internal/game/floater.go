package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

// Floater animation: a damage number rises one tile and fades out over its
// lifetime.
const (
	floaterLife = 500 * time.Millisecond
	floaterRise = 1.0 // tiles risen over the full lifetime

	// defaultIndicatorSize is the indicator size as a fraction of a tile.
	defaultIndicatorSize = 0.6
)

// indicatorFontScale converts the configured indicator size into an integer
// glyph pixel scale. Snapping to whole font pixels keeps the bitmap glyphs
// crisp and free of scaling artifacts.
func indicatorFontScale(baseScale int32, size float64) int32 {
	if size <= 0 {
		size = defaultIndicatorSize
	}
	if size > 1 {
		size = 1
	}
	scale := int32(math.Round(float64(baseScale) * size))
	if scale < 1 {
		scale = 1
	}
	if scale > baseScale {
		scale = baseScale
	}
	return scale
}

// floater is a short-lived floating text (e.g. the "1" damage number) that
// rises from a monster and fades away.
type floater struct {
	text  string
	color sdl.Color
	x, y  float64 // start position in tile space
	// anchor, when set, makes the floater follow this monster's rendered
	// position instead of using the fixed x/y start position.
	anchor *monster
	age    time.Duration
	life   time.Duration
}

// spawnFloater adds a floating text above the given cell.
func (g *Game) spawnFloater(x, y int, text string, color sdl.Color) {
	g.floaters = append(g.floaters, &floater{
		text:  text,
		color: color,
		x:     float64(x),
		y:     float64(y),
		life:  floaterLife,
	})
}

// spawnMonsterFloater adds a floating text anchored above a monster so it
// stays over the monster even if the monster moves during the same turn.
func (g *Game) spawnMonsterFloater(m *monster, text string, color sdl.Color) {
	g.floaters = append(g.floaters, &floater{
		text:   text,
		color:  color,
		anchor: m,
		life:   floaterLife,
	})
}

// updateFloaters advances each floater and drops the expired ones.
func (g *Game) updateFloaters(dt time.Duration) {
	alive := g.floaters[:0]
	for _, f := range g.floaters {
		f.age += dt
		if f.age < f.life {
			alive = append(alive, f)
		}
	}
	g.floaters = alive
}

// floaterDest computes the destination rectangle for a floater in pixels:
// horizontally centered over the tile the indicator belongs to, starting
// directly above that tile and rising with its animation progress.
func (g *Game) floaterDest(f *floater, indicator *Font) sdl.Rect {
	t := float64(f.age) / float64(f.life)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}

	x, y := f.x, f.y
	if f.anchor != nil {
		x, y = f.anchor.renderPosition()
	}
	y -= floaterRise * t

	tileW := float64(g.font.cellWidth)
	tileH := float64(g.font.cellHeight)
	indW := float64(indicator.cellWidth)
	indH := float64(indicator.cellHeight)

	return sdl.Rect{
		X: int32(math.Round((x+0.5)*tileW - indW/2)),
		Y: int32(math.Round(y*tileH - indH)),
		W: indicator.cellWidth,
		H: indicator.cellHeight,
	}
}

// drawFloater renders a floater at its current risen position with fading
// alpha.
func (g *Game) drawFloater(f *floater) error {
	indicator := g.indicatorFont
	if indicator == nil {
		indicator = g.font
	}
	if indicator == nil {
		return nil
	}

	t := float64(f.age) / float64(f.life)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	alpha := uint8(255 * (1 - t))
	dest := g.floaterDest(f, indicator)

	r := '?'
	if f.text != "" {
		r = []rune(f.text)[0]
	}
	return g.blitGlyphAlphaFrom(indicator, dest, r, f.color, alpha)
}
