package game

import (
	"math"
	"time"
)

// clamp01 clamps v to the [0, 1] interval.
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// lerp linearly interpolates between a and b by t.
func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

// advanceTimed advances elapsed by dt while active, clearing active once
// elapsed reaches duration.
func advanceTimed(elapsed *time.Duration, active *bool, dt, duration time.Duration) {
	if !*active {
		return
	}
	*elapsed += dt
	if *elapsed >= duration {
		*active = false
	}
}

// spriteMotion holds the shared slide, bump and teleport animation state of a
// player or monster sprite. Positions themselves stay on Player/monster and
// are passed into the render helpers.
type spriteMotion struct {
	fromX, fromY int
	elapsed      time.Duration
	speed        time.Duration
	animating    bool

	bumpDX, bumpDY int
	bumpElapsed    time.Duration
	bumpSpeed      time.Duration
	bumping        bool

	teleporting                  bool
	teleportFromX, teleportFromY int
	teleportElapsed              time.Duration
}

// moving reports whether a slide is still in progress.
func (s *spriteMotion) moving() bool {
	return s.animating
}

// bump starts the bump animation toward (dx, dy). The logical position is
// unchanged; only the rendered sprite pushes toward the obstacle and springs
// back to where it started.
func (s *spriteMotion) bump(dx, dy int) {
	s.bumpDX, s.bumpDY = dx, dy
	s.bumpElapsed = 0
	s.bumping = true
}

// update advances the slide, bump and teleport animations by dt.
func (s *spriteMotion) update(dt time.Duration) {
	advanceTimed(&s.elapsed, &s.animating, dt, s.speed)
	advanceTimed(&s.bumpElapsed, &s.bumping, dt, s.bumpSpeed)
	if s.teleporting {
		s.teleportElapsed += dt
		if s.teleportElapsed >= 2*teleportFadeDuration {
			s.teleporting = false
			s.teleportElapsed = 0
		}
	}
}

// stop cancels any in-flight slide, bump or teleport so the sprite rests on
// its logical tile instead of mid-animation.
func (s *spriteMotion) stop() {
	s.animating = false
	s.bumping = false
	s.teleporting = false
}

// resetAt clears the animation state and anchors both the slide and teleport
// origins at (x, y).
func (s *spriteMotion) resetAt(x, y int) {
	s.fromX, s.fromY = x, y
	s.elapsed = 0
	s.animating = false
	s.bumpDX, s.bumpDY = 0, 0
	s.bumpElapsed = 0
	s.bumping = false
	s.teleportFromX, s.teleportFromY = x, y
	s.teleportElapsed = 0
	s.teleporting = false
}

// renderPositionAt returns the sprite's position in tile space. It is
// interpolated between the origin and destination tiles during a slide and
// pushed toward the obstacle during a wall bump; otherwise it rests on the
// logical tile.
func (s *spriteMotion) renderPositionAt(x, y int) (float64, float64) {
	if s.teleporting {
		if s.teleportElapsed < teleportFadeDuration {
			return float64(s.teleportFromX), float64(s.teleportFromY)
		}
		return float64(x), float64(y)
	}

	if s.animating {
		t := clamp01(float64(s.elapsed) / float64(s.speed))
		return lerp(float64(s.fromX), float64(x), t),
			lerp(float64(s.fromY), float64(y), t)
	}

	if off := s.bumpOffset(); off != 0 {
		return float64(x) + float64(s.bumpDX)*off,
			float64(y) + float64(s.bumpDY)*off
	}

	return float64(x), float64(y)
}

// renderAlpha returns the sprite's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (s *spriteMotion) renderAlpha() uint8 {
	if !s.teleporting {
		return 255
	}
	if s.teleportElapsed < teleportFadeDuration {
		t := clamp01(float64(s.teleportElapsed) / float64(teleportFadeDuration))
		return uint8(math.Round(255 * (1 - t)))
	}
	t := clamp01(float64(s.teleportElapsed-teleportFadeDuration) / float64(teleportFadeDuration))
	return uint8(math.Round(255 * t))
}

// bumpOffset returns how far, in tile fractions, the sprite is displaced for
// the current bump phase.
func (s *spriteMotion) bumpOffset() float64 {
	return bumpDisplacement(s.bumping, s.bumpElapsed, s.bumpSpeed)
}

// bumpDisplacement returns how far, in tile fractions, a sprite is displaced
// for the current bump phase (a half sine wave).
func bumpDisplacement(bumping bool, bumpElapsed, bumpSpeed time.Duration) float64 {
	if !bumping {
		return 0
	}
	t := clamp01(float64(bumpElapsed) / float64(bumpSpeed))
	return bumpDistance * math.Sin(math.Pi*t)
}
