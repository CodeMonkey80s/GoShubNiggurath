package game

import (
	"fmt"
	"unsafe"

	"github.com/veandco/go-sdl2/img"
	"github.com/veandco/go-sdl2/sdl"
)

// Font is a bitmap font atlas: a single texture of 8x8 glyphs laid out in
// CP437 order (256 glyphs, 32 columns wide), pre-scaled by an integer factor
// so glyphs can be blitted 1:1 without relying on SDL scaling.
type Font struct {
	texture               *sdl.Texture
	cellWidth, cellHeight int32
	cols                  int32
}

// loadFont loads the bitmap font image, validates its layout, makes the black
// background transparent and pre-scales it by scale so rendering is always a
// 1:1 copy.
func loadFont(renderer *sdl.Renderer, path string, scale int32) (*Font, error) {
	if scale <= 0 {
		return nil, fmt.Errorf("loading font image %q: scale %d must be positive", path, scale)
	}
	surface, err := img.Load(path)
	if err != nil {
		return nil, fmt.Errorf("loading font image %q: %w", path, err)
	}
	defer surface.Free()

	if surface.W != fontCols*glyphWidth || surface.H != fontRows*glyphHeight {
		return nil, fmt.Errorf(
			"invalid bitmap font %q: got %dx%d, want %dx%d (%dx%d glyphs of %dx%d pixels)",
			path, surface.W, surface.H,
			fontCols*glyphWidth, fontRows*glyphHeight,
			fontCols, fontRows, glyphWidth, glyphHeight,
		)
	}

	rgba, err := surface.ConvertFormat(sdl.PIXELFORMAT_ARGB8888, 0)
	if err != nil {
		return nil, fmt.Errorf("converting font format: %w", err)
	}
	defer rgba.Free()

	srcW := int(rgba.W)
	srcH := int(rgba.H)
	s := int(scale)

	dstW := srcW * s
	dstH := srcH * s
	pixels := make([]byte, dstW*dstH*4)

	if err := rgba.Lock(); err != nil {
		return nil, fmt.Errorf("locking font surface: %w", err)
	}
	src := rgba.Pixels()
	for y := range srcH {
		for x := range srcW {
			// ARGB8888 is stored B,G,R,A in memory on little-endian.
			// The font is grayscale, so any channel indicates the glyph.
			opaque := src[(y*srcW+x)*4+2] > 0
			for dy := range s {
				for dx := range s {
					di := ((y*s+dy)*dstW + (x*s + dx)) * 4
					if opaque {
						pixels[di+0] = 255 // B
						pixels[di+1] = 255 // G
						pixels[di+2] = 255 // R
						pixels[di+3] = 255 // A
					}
				}
			}
		}
	}
	rgba.Unlock()

	texture, err := renderer.CreateTexture(sdl.PIXELFORMAT_ARGB8888, sdl.TEXTUREACCESS_STATIC, int32(dstW), int32(dstH))
	if err != nil {
		return nil, fmt.Errorf("creating font texture: %w", err)
	}

	if err := texture.Update(nil, unsafe.Pointer(&pixels[0]), dstW*4); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("updating font texture: %w", err)
	}

	if err := texture.SetBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		_ = texture.Destroy()
		return nil, fmt.Errorf("setting font blend mode: %w", err)
	}

	return &Font{
		texture:    texture,
		cellWidth:  glyphWidth * scale,
		cellHeight: glyphHeight * scale,
		cols:       fontCols,
	}, nil
}

// Destroy releases the underlying texture.
func (f *Font) Destroy() {
	if f.texture != nil {
		_ = f.texture.Destroy()
		f.texture = nil
	}
}

// srcRect returns the atlas rectangle for a rune and whether it exists.
func (f *Font) srcRect(r rune) (sdl.Rect, bool) {
	idx := glyphIndex(r)
	if idx < 0 {
		return sdl.Rect{}, false
	}
	col := int32(idx) % f.cols
	row := int32(idx) / f.cols
	return sdl.Rect{
		X: col * f.cellWidth,
		Y: row * f.cellHeight,
		W: f.cellWidth,
		H: f.cellHeight,
	}, true
}

// glyphIndex maps a rune to its cell index in the CP437-ordered atlas.
// ASCII characters map directly; the extended set is resolved via the
// glyphsCp437 table in glyphs.go.
func glyphIndex(r rune) int {
	if r < 128 {
		return int(r)
	}
	if idx, ok := glyphIndexByRune[r]; ok {
		return idx
	}
	return -1
}
