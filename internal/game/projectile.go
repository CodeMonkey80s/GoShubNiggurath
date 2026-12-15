package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	// causticProjectileGlyph is the bullet glyph fired by a Caustic.
	causticProjectileGlyph = '•'
	// causticProjectileDuration is how long the projectile flight animation
	// lasts from launch to impact.
	causticProjectileDuration = 180 * time.Millisecond
)

// projectile is a short-lived projectile animation. Its damage is resolved
// when the shot is fired, matching the game's other logical-first animations.
type projectile struct {
	fromX, fromY int
	toX, toY     int
	elapsed      time.Duration
	duration     time.Duration
	glyph        rune
	color        sdl.Color
}

// newProjectile creates a projectile animation from from to to.
func newProjectile(from, to pos, color sdl.Color) *projectile {
	return &projectile{
		fromX:    from.x,
		fromY:    from.y,
		toX:      to.x,
		toY:      to.y,
		duration: causticProjectileDuration,
		glyph:    causticProjectileGlyph,
		color:    color,
	}
}

// renderPosition returns the projectile's interpolated position in tile space.
func (p *projectile) renderPosition() (float64, float64) {
	t := 1.0
	if p.duration > 0 {
		t = float64(p.elapsed) / float64(p.duration)
	}
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	return float64(p.fromX) + float64(p.toX-p.fromX)*t,
		float64(p.fromY) + float64(p.toY-p.fromY)*t
}

// updateProjectiles advances projectile flight animations and drops finished
// ones.
func (g *Game) updateProjectiles(dt time.Duration) {
	alive := g.projectiles[:0]
	for _, p := range g.projectiles {
		p.elapsed += dt
		if p.elapsed < p.duration {
			alive = append(alive, p)
		}
	}
	g.projectiles = alive
}

// drawProjectile renders a projectile at its interpolated tile position
// without filling a background, like the player and moving monsters.
func (g *Game) drawProjectile(p *projectile) error {
	fx, fy := p.renderPosition()
	dest := sdl.Rect{
		X: int32(math.Round(fx * float64(g.font.cellWidth))),
		Y: int32(math.Round(fy * float64(g.font.cellHeight))),
		W: g.font.cellWidth,
		H: g.font.cellHeight,
	}
	return g.blitGlyph(dest, p.glyph, p.color)
}
