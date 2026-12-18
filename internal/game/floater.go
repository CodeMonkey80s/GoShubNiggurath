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
	if math.IsNaN(size) || math.IsInf(size, 0) || size <= 0 {
		size = defaultIndicatorSize
	}
	if size > 1 {
		size = 1
	}
	scale := min(max(int32(math.Round(float64(baseScale)*size)), 1), baseScale)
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
	g.floaters = filterActive(g.floaters, func(f *floater) bool {
		f.age += dt
		return f.age < f.life
	})
}

// floaterDest computes the destination rectangle for a floater in pixels:
// horizontally centered over the tile the indicator belongs to, starting
// directly above that tile and rising with its animation progress. The width
// grows with the number of glyphs in the floater text.
func (g *Game) floaterDest(f *floater, indicator *Font) sdl.Rect {
	t := clamp01(float64(f.age) / float64(f.life))

	x, y := f.x, f.y
	if f.anchor != nil {
		x, y = f.anchor.renderPosition()
	}
	y -= floaterRise * t

	tileW := float64(g.display.font.cellWidth)
	tileH := float64(g.display.font.cellHeight)
	glyphs := max(len([]rune(f.text)), 1)
	indW := float64(indicator.cellWidth)
	indH := float64(indicator.cellHeight)
	width := indicator.cellWidth * int32(glyphs)

	return sdl.Rect{
		X: int32(math.Round((x+0.5)*tileW - indW*float64(glyphs)/2)),
		Y: int32(math.Round(y*tileH - indH)),
		W: width,
		H: indicator.cellHeight,
	}
}

// drawFloater renders a floater at its current risen position with fading
// alpha, drawing every glyph in its text left to right.
func (g *Game) drawFloater(f *floater) error {
	indicator := g.indicatorGlyphFont()
	if indicator == nil {
		return nil
	}

	t := clamp01(float64(f.age) / float64(f.life))
	alpha := uint8(255 * (1 - t))
	dest := g.floaterDest(f, indicator)

	runes := []rune(f.text)
	if len(runes) == 0 {
		runes = []rune{'?'}
	}
	for i, r := range runes {
		glyphDest := dest
		glyphDest.X += int32(i) * indicator.cellWidth
		if err := g.blitGlyphAlphaFrom(indicator, glyphDest, r, f.color, alpha); err != nil {
			return err
		}
	}
	return nil
}
