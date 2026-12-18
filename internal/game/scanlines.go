package game

import (
	"fmt"
	"math"
	"unsafe"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// defaultScanlineTint is used when scanlines are enabled but no tint is set:
// 42% black, a classic CRT look.
var defaultScanlineTint = sdl.Color{R: 0, G: 0, B: 0, A: 107}

// scanlineColor resolves the configured scanline tint.
func scanlineColor(cfg *config.Config) (sdl.Color, error) {
	if cfg.ScanlinesTint == "" {
		return defaultScanlineTint, nil
	}
	c, err := parseHexColorRGBA(cfg.ScanlinesTint)
	if err != nil {
		return sdl.Color{}, fmt.Errorf("invalid scanlines_tint: %w", err)
	}
	return c, nil
}

// createGlassOverlay builds a full-window overlay texture: a darkened line
// every third row and, optionally, a radial vignette, for a retro CRT look.
// The tint's alpha sets the scanline strength.
func createGlassOverlay(renderer *sdl.Renderer, w, h int32, tint sdl.Color, vignette bool) (*sdl.Texture, error) {
	pixels := make([]byte, int(w)*int(h)*4)
	scan := float64(tint.A) / 255.0

	for y := range h {
		rowScan := 0.0
		if y%3 == 0 {
			rowScan = scan
		}
		dy := (float64(y) - float64(h)/2) / (float64(h) / 2)
		for x := range w {
			alpha := rowScan
			if vignette {
				dx := (float64(x) - float64(w)/2) / (float64(w) / 2)
				vig := smoothstep((math.Sqrt(dx*dx+dy*dy) - 0.55) / 0.75)
				vig *= vig * 0.85
				alpha = rowScan + vig*(1-rowScan)
			}
			i := (int(y)*int(w) + int(x)) * 4
			// ARGB8888 is stored B,G,R,A in memory on little-endian.
			pixels[i+0] = tint.B
			pixels[i+1] = tint.G
			pixels[i+2] = tint.R
			pixels[i+3] = clampByte(alpha)
		}
	}

	texture, err := renderer.CreateTexture(sdl.PIXELFORMAT_ARGB8888, sdl.TEXTUREACCESS_STATIC, w, h)
	if err != nil {
		return nil, fmt.Errorf("creating CRT overlay texture: %w", err)
	}

	if err := texture.Update(nil, unsafe.Pointer(&pixels[0]), int(w)*4); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("updating CRT overlay texture: %w", err)
	}

	if err := texture.SetBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("setting CRT overlay blend mode: %w", err)
	}

	return texture, nil
}

// smoothstep is the classic Hermite interpolation clamped to [0, 1].
func smoothstep(t float64) float64 {
	switch {
	case t < 0:
		return 0
	case t > 1:
		return 1
	default:
		return t * t * (3 - 2*t)
	}
}

// clampByte converts a [0, 1] value to a byte.
func clampByte(v float64) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 1:
		return 255
	default:
		return uint8(v*255 + 0.5)
	}
}
