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
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			// ARGB8888 is stored B,G,R,A in memory on little-endian.
			// The font is grayscale, so any channel indicates the glyph.
			opaque := src[(y*srcW+x)*4+2] > 0
			for dy := 0; dy < s; dy++ {
				for dx := 0; dx < s; dx++ {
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
// ASCII characters map directly; the extended set is resolved via cp437.
func glyphIndex(r rune) int {
	if r < 128 {
		return int(r)
	}
	if idx, ok := cp437[r]; ok {
		return idx
	}
	return -1
}

// cp437 maps the non-ASCII code points used by the unscii bitmap font to
// their CP437 glyph-cell index.
var cp437 = map[rune]int{
	// box drawing (light)
	'─': 0xC4, '│': 0xB3, '┌': 0xDA, '┐': 0xBF,
	'└': 0xC0, '┘': 0xD9, '├': 0xC3, '┤': 0xB4,
	'┬': 0xC2, '┴': 0xC1, '┼': 0xC5,
	// box drawing (double)
	'═': 0xCD, '║': 0xBA, '╔': 0xC9, '╗': 0xBB,
	'╚': 0xC8, '╝': 0xBC, '╠': 0xCC, '╣': 0xB9,
	'╦': 0xCB, '╩': 0xCA, '╬': 0xCE,
	// box drawing (single/double mixes)
	'╒': 0xD5, '╓': 0xD6, '╕': 0xB8, '╖': 0xB7,
	'╘': 0xD4, '╙': 0xD3, '╛': 0xBE, '╜': 0xBD,
	'╞': 0xC6, '╟': 0xC7, '╡': 0xB5, '╢': 0xB6,
	'╤': 0xD1, '╥': 0xD2, '╧': 0xCF, '╨': 0xD0,
	'╫': 0xD7, '╪': 0xD8,
	// block elements
	'█': 0xDB, '▀': 0xDF, '▄': 0xDC, '▌': 0xDD, '▐': 0xDE,
	// shades
	'░': 0xB0, '▒': 0xB1, '▓': 0xB2,
}
