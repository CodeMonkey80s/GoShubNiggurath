package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	// beamExtendDuration is how long the beam takes to travel from the
	// player to its endpoint.
	beamExtendDuration = 220 * time.Millisecond
	// beamFadeDuration is how long the fully extended beam takes to fade out.
	beamFadeDuration = 120 * time.Millisecond
	// beamDuration is the total lifetime of a beam animation.
	beamDuration = beamExtendDuration + beamFadeDuration
	// beamHeadGlyph is the bright pulse that leads each beam outward.
	beamHeadGlyph = '•'
)

// beam is a short-lived visual effect showing an ability ray from one tile to
// another in a cardinal direction. Its gameplay effect is resolved immediately
// on activation.
type beam struct {
	fromX, fromY int
	toX, toY     int
	elapsed      time.Duration
	duration     time.Duration
	color        sdl.Color
}

// newBeam creates a beam animation from from to to.
func newBeam(from, to pos, color sdl.Color) *beam {
	return &beam{
		fromX:    from.x,
		fromY:    from.y,
		toX:      to.x,
		toY:      to.y,
		duration: beamDuration,
		color:    color,
	}
}

// length returns the number of tiles the beam covers, excluding its origin.
func (b *beam) length() int {
	return abs(b.toX-b.fromX) + abs(b.toY-b.fromY)
}

// updateBeams advances beam animations and drops finished ones.
func (g *Game) updateBeams(dt time.Duration) {
	g.beams = filterActive(g.beams, func(b *beam) bool {
		b.elapsed += dt
		return b.elapsed < b.duration
	})
}

// drawBeam renders the beam as a line of glyphs that extends outward from the
// player behind a bright head, then fades out as a whole.
func (g *Game) drawBeam(b *beam) error {
	if g.display.font == nil {
		return nil
	}
	length := b.length()
	if length <= 0 {
		return nil
	}

	stepX, stepY := 0, 0
	if dx := b.toX - b.fromX; dx != 0 {
		if dx > 0 {
			stepX = 1
		} else {
			stepX = -1
		}
	} else if dy := b.toY - b.fromY; dy != 0 {
		if dy > 0 {
			stepY = 1
		} else {
			stepY = -1
		}
	}

	glyph := '─'
	if stepX == 0 {
		glyph = '│'
	}

	shape := clamp01(float64(b.elapsed) / float64(beamExtendDuration))
	reached := length
	alpha := uint8(255)
	if b.elapsed < beamExtendDuration {
		reached = int(math.Ceil(shape * float64(length)))
	} else {
		fade := clamp01(float64(b.elapsed-beamExtendDuration) / float64(beamFadeDuration))
		alpha = uint8(math.Round(255 * (1 - fade)))
	}
	reached = min(max(reached, 0), length)

	for i := 1; i <= reached; i++ {
		x := b.fromX + stepX*i
		y := b.fromY + stepY*i
		if err := g.blitGlyphAlpha(g.glyphDest(float64(x), float64(y)), glyph, b.color, alpha); err != nil {
			return err
		}
	}

	if b.elapsed < beamExtendDuration && shape > 0 {
		hx := lerp(float64(b.fromX), float64(b.toX), shape)
		hy := lerp(float64(b.fromY), float64(b.toY), shape)
		return g.blitGlyphAlpha(g.glyphDest(hx, hy), beamHeadGlyph, b.color, 255)
	}
	return nil
}
