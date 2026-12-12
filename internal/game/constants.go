package game

// Fixed rendering dimensions. These are part of the game's design and are not
// configurable: the viewport is always 48x27 tiles and the bitmap font always
// uses 8x8 glyphs laid out in a 32x8 atlas in CP437 order.
const (
	viewportCols = 48
	viewportRows = 27

	glyphWidth  = 8
	glyphHeight = 8
	fontCols    = 32
	fontRows    = 8
)
