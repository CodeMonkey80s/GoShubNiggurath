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

// motionPose is the shared snapshot used to compute the rendered position and
// opacity of a player or monster sprite.
type motionPose struct {
	fromX, fromY int
	x, y         int

	elapsed   time.Duration
	speed     time.Duration
	animating bool

	bumpDX, bumpDY int
	bumpElapsed    time.Duration
	bumpSpeed      time.Duration
	bumping        bool

	teleporting                  bool
	teleportFromX, teleportFromY int
	teleportElapsed              time.Duration
}

// poseAt snapshots the sprite's animation state for shared motion math.
func (s *spriteMotion) poseAt(x, y int) motionPose {
	return motionPose{
		fromX: s.fromX, fromY: s.fromY, x: x, y: y,
		elapsed: s.elapsed, speed: s.speed, animating: s.animating,
		bumpDX: s.bumpDX, bumpDY: s.bumpDY,
		bumpElapsed: s.bumpElapsed, bumpSpeed: s.bumpSpeed, bumping: s.bumping,
		teleporting:     s.teleporting,
		teleportFromX:   s.teleportFromX,
		teleportFromY:   s.teleportFromY,
		teleportElapsed: s.teleportElapsed,
	}
}

// renderPositionAt returns the sprite's position in tile space. It is
// interpolated between the origin and destination tiles during a slide and
// pushed toward the obstacle during a wall bump; otherwise it rests on the
// logical tile.
func (s *spriteMotion) renderPositionAt(x, y int) (float64, float64) {
	return s.poseAt(x, y).renderPosition()
}

// renderPosition returns the sprite's interpolated position in tile space.
func (p motionPose) renderPosition() (float64, float64) {
	if p.teleporting {
		if p.teleportElapsed < teleportFadeDuration {
			return float64(p.teleportFromX), float64(p.teleportFromY)
		}
		return float64(p.x), float64(p.y)
	}

	if p.animating {
		t := clamp01(float64(p.elapsed) / float64(p.speed))
		return lerp(float64(p.fromX), float64(p.x), t),
			lerp(float64(p.fromY), float64(p.y), t)
	}

	if off := bumpDisplacement(p.bumping, p.bumpElapsed, p.bumpSpeed); off != 0 {
		return float64(p.x) + float64(p.bumpDX)*off,
			float64(p.y) + float64(p.bumpDY)*off
	}

	return float64(p.x), float64(p.y)
}

// renderAlpha returns the sprite's opacity, fading out at the origin then back
// in at the destination while teleporting.
func (p motionPose) renderAlpha() uint8 {
	if !p.teleporting {
		return 255
	}
	if p.teleportElapsed < teleportFadeDuration {
		t := clamp01(float64(p.teleportElapsed) / float64(teleportFadeDuration))
		return uint8(math.Round(255 * (1 - t)))
	}
	t := clamp01(float64(p.teleportElapsed-teleportFadeDuration) / float64(teleportFadeDuration))
	return uint8(math.Round(255 * t))
}

// renderAlpha returns the sprite's glyph opacity. It fades out at the origin
// then back in at the destination while teleporting, and is opaque otherwise.
func (s *spriteMotion) renderAlpha() uint8 {
	if !s.teleporting {
		return 255
	}
	return s.poseAt(0, 0).renderAlpha()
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
