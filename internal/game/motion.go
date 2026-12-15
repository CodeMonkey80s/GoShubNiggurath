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

// motionPose is the shared snapshot used to compute the rendered position and
// opacity of a player or monster sprite. Player and monster keep their fields
// directly so existing state layout and tests stay unchanged; this type only
// centralizes the interpolation math.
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

// bumpDisplacement returns how far, in tile fractions, a sprite is displaced
// for the current bump phase (a half sine wave).
func bumpDisplacement(bumping bool, bumpElapsed, bumpSpeed time.Duration) float64 {
	if !bumping {
		return 0
	}
	t := clamp01(float64(bumpElapsed) / float64(bumpSpeed))
	return bumpDistance * math.Sin(math.Pi*t)
}
