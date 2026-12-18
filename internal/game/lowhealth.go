package game

import (
	"fmt"
	"math"
	"time"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"
)

const (
	// lowHealthFlashDuration is how long the red edge vignette stays visible
	// after the player's health drops to 1 HP.
	lowHealthFlashDuration = 300 * time.Millisecond

	// lowHealthVignetteMaxAlpha is the peak opacity of the vignette at the
	// screen edges. The center of the screen stays untinted.
	lowHealthVignetteMaxAlpha = 150

	// lowHealthVignetteInnerRadius is the normalized radial distance from the
	// screen center where the vignette starts to fade in: 0 is the center,
	// 1 is the midpoint of each edge and the corners are about 1.414.
	lowHealthVignetteInnerRadius = 0.65
)

// colorLowHealthVignette is the red tint of the low-health warning.
var colorLowHealthVignette = sdl.Color{R: 230, G: 20, B: 20, A: 255}

// lowHealthVignetteAlpha returns the vignette opacity for the remaining flash
// time. It starts at max and fades out quadratically.
func lowHealthVignetteAlpha(remaining time.Duration) uint8 {
	if remaining <= 0 {
		return 0
	}
	if remaining >= lowHealthFlashDuration {
		return lowHealthVignetteMaxAlpha
	}
	progress := float64(remaining) / float64(lowHealthFlashDuration)
	return clampByte(float64(lowHealthVignetteMaxAlpha) * progress * progress / 255)
}

// triggerLowHealthFlash starts the red edge vignette pulse when enabled.
func (g *Game) triggerLowHealthFlash() {
	if !g.lowHealthVignette {
		return
	}
	g.lowHealthFlashFor = lowHealthFlashDuration
}

// updateLowHealthFlash advances the low-health vignette timer by dt.
func (g *Game) updateLowHealthFlash(dt time.Duration) {
	if g.lowHealthFlashFor <= 0 {
		return
	}
	g.lowHealthFlashFor -= dt
	if g.lowHealthFlashFor < 0 {
		g.lowHealthFlashFor = 0
	}
}

// createLowHealthVignette builds a full-screen radial vignette texture whose
// alpha rises from zero in the center to maxAlpha at the edges.
func createLowHealthVignette(renderer *sdl.Renderer, w, h int32, color sdl.Color, maxAlpha uint8) (*sdl.Texture, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("creating low-health vignette: invalid size %dx%d", w, h)
	}

	pixels := make([]byte, int(w)*int(h)*4)
	halfW := float64(w) / 2
	halfH := float64(h) / 2
	fadeWidth := 1 - lowHealthVignetteInnerRadius

	for y := range h {
		dy := (float64(y) - halfH) / halfH
		for x := range w {
			dx := (float64(x) - halfW) / halfW
			radius := math.Hypot(dx, dy)
			factor := smoothstep((radius - lowHealthVignetteInnerRadius) / fadeWidth)
			alpha := clampByte(factor * float64(maxAlpha) / 255)

			i := (int(y)*int(w) + int(x)) * 4
			// ARGB8888 is stored B,G,R,A in memory on little-endian.
			pixels[i+0] = color.B
			pixels[i+1] = color.G
			pixels[i+2] = color.R
			pixels[i+3] = alpha
		}
	}

	texture, err := renderer.CreateTexture(sdl.PIXELFORMAT_ARGB8888, sdl.TEXTUREACCESS_STATIC, w, h)
	if err != nil {
		return nil, fmt.Errorf("creating low-health vignette texture: %w", err)
	}

	if err := texture.Update(nil, unsafe.Pointer(&pixels[0]), int(w)*4); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("updating low-health vignette texture: %w", err)
	}

	if err := texture.SetBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("setting low-health vignette blend mode: %w", err)
	}

	return texture, nil
}

// drawLowHealthVignette renders the short red edge pulse over the play scene.
func (g *Game) drawLowHealthVignette() error {
	if g.lowHealthFlashFor <= 0 || g.display.lowHealthVignette == nil {
		return nil
	}
	alpha := lowHealthVignetteAlpha(g.lowHealthFlashFor)
	if alpha == 0 {
		return nil
	}

	if err := g.display.lowHealthVignette.SetAlphaMod(alpha); err != nil {
		return fmt.Errorf("setting low-health vignette alpha: %w", err)
	}
	dst := sdl.Rect{W: g.cfg.ResolutionWidth, H: g.cfg.ResolutionHeight}
	if err := g.display.renderer.Copy(g.display.lowHealthVignette, nil, &dst); err != nil {
		return fmt.Errorf("drawing low-health vignette: %w", err)
	}
	return nil
}
