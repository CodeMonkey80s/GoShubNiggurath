package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	// frenzyExtendDuration is how long the eight tentacle arms take to reach
	// the surrounding tiles.
	frenzyExtendDuration = 100 * time.Millisecond
	// frenzyFadeDuration is how long the fully extended burst takes to fade.
	frenzyFadeDuration = 120 * time.Millisecond
	// frenzyDuration is the total lifetime of a Frenzy burst animation.
	frenzyDuration = frenzyExtendDuration + frenzyFadeDuration
	// frenzyTipGlyph is the bright tip leading each tentacle arm.
	frenzyTipGlyph = '*'
)

var colorFrenzy = sdl.Color{R: 255, G: 80, B: 80, A: 255}

// frenzyBurst is a short-lived visual effect showing Frenzy's eight tentacle
// arms lashing out simultaneously from the player to the eight surrounding
// neighbours. Its damage is resolved immediately on activation.
type frenzyBurst struct {
	x, y     int
	elapsed  time.Duration
	duration time.Duration
}

// newFrenzyBurst creates a Frenzy burst animation centred on from.
func newFrenzyBurst(from pos) *frenzyBurst {
	return &frenzyBurst{
		x:        from.x,
		y:        from.y,
		duration: frenzyDuration,
	}
}

// updateFrenzies advances Frenzy burst animations and drops finished ones.
func (g *Game) updateFrenzies(dt time.Duration) {
	g.frenzies = filterActive(g.frenzies, func(f *frenzyBurst) bool {
		f.elapsed += dt
		return f.elapsed < f.duration
	})
}

// drawFrenzy renders eight simultaneous arms as tentacles with bright tips,
// plus a brief semi-transparent red flash over the attacked cells. The arms
// extend outward over the first phase and fade in the second.
func (g *Game) drawFrenzy(f *frenzyBurst) error {
	if g.display.font == nil {
		return nil
	}

	extend := clamp01(float64(f.elapsed) / float64(frenzyExtendDuration))
	alpha := uint8(255)
	if f.elapsed >= frenzyExtendDuration {
		fade := clamp01(float64(f.elapsed-frenzyExtendDuration) / float64(frenzyFadeDuration))
		alpha = uint8(math.Round(255 * (1 - fade)))
	}
	flashAlpha := uint8(math.Round(70 * extend * float64(alpha) / 255))
	armAlpha := uint8(math.Round(float64(alpha) * extend))

	for _, d := range surroundSteps {
		nx := f.x + d.x
		ny := f.y + d.y

		if flashAlpha > 0 {
			flash := colorFrenzy
			flash.A = flashAlpha
			if err := g.fillBlendedRect(g.glyphDest(float64(nx), float64(ny)), flash); err != nil {
				return err
			}
		}

		if armAlpha > 0 {
			var glyph rune
			switch {
			case d.x == 0:
				glyph = '║'
			case d.y == 0:
				glyph = '═'
			case d.x*d.y < 0:
				glyph = '/'
			default:
				glyph = '\\'
			}
			if err := g.blitGlyphAlpha(g.glyphDest(float64(nx), float64(ny)), glyph, colorFrenzy, armAlpha); err != nil {
				return err
			}
		}

		if alpha == 0 {
			continue
		}
		tipX, tipY := float64(nx), float64(ny)
		if f.elapsed < frenzyExtendDuration {
			tipX = lerp(float64(f.x), float64(nx), extend)
			tipY = lerp(float64(f.y), float64(ny), extend)
		}
		if err := g.blitGlyphAlpha(g.glyphDest(tipX, tipY), frenzyTipGlyph, colorBrightAbility, alpha); err != nil {
			return err
		}
	}
	return nil
}
