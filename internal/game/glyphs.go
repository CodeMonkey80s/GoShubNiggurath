package game

// glyphsCp437 maps the 256 indices of a 32x8 unscii/CP437 bitmap grid
// (row*32 + col) to their exact UTF-8 runes, including the graphic
// symbols for 0x01..0x1F and 0x7F.
var glyphsCp437 = [256]rune{
	// Row 0 (0x00 - 0x1F): Control graphics
	' ', '☺', '☻', '♥', '♦', '♣', '♠', '•', '◘', '○', '◙', '♂', '♀', '♪', '♫', '☼',
	'►', '◄', '↕', '‼', '¶', '§', '▬', '↨', '↑', '↓', '→', '←', '∟', '↔', '▲', '▼',

	// Row 1 (0x20 - 0x3F): Printable ASCII (symbols & digits)
	' ', '!', '"', '#', '$', '%', '&', '\'', '(', ')', '*', '+', ',', '-', '.', '/',
	'0', '1', '2', '3', '4', '5', '6', '7', '8', '9', ':', ';', '<', '=', '>', '?',

	// Row 2 (0x40 - 0x5F): Printable ASCII (uppercase)
	'@', 'A', 'B', 'C', 'D', 'E', 'F', 'G', 'H', 'I', 'J', 'K', 'L', 'M', 'N', 'O',
	'P', 'Q', 'R', 'S', 'T', 'U', 'V', 'W', 'X', 'Y', 'Z', '[', '\\', ']', '^', '_',

	// Row 3 (0x60 - 0x7F): Printable ASCII (lowercase) + DEL house symbol
	'`', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 'm', 'n', 'o',
	'p', 'q', 'r', 's', 't', 'u', 'v', 'w', 'x', 'y', 'z', '{', '|', '}', '~', '⌂',

	// Row 4 (0x80 - 0x9F): Extended Latin & currency
	'Ç', 'ü', 'é', 'â', 'ä', 'à', 'å', 'ç', 'ê', 'ë', 'è', 'ï', 'î', 'ì', 'Ä', 'Å',
	'É', 'æ', 'Æ', 'ô', 'ö', 'ò', 'û', 'ù', 'ÿ', 'Ö', 'Ü', '¢', '£', '¥', '₧', 'ƒ',

	// Row 5 (0xA0 - 0xBF): Accented letters, punctuation, shades & box-drawing start
	'á', 'í', 'ó', 'ú', 'ñ', 'Ñ', 'ª', 'º', '¿', '⌐', '¬', '½', '¼', '¡', '«', '»',
	'░', '▒', '▓', '│', '┤', '╡', '╢', '╖', '╕', '╣', '║', '╗', '╝', '╜', '╛', '┐',

	// Row 6 (0xC0 - 0xDF): Box-drawing & block elements
	'└', '┴', '┬', '├', '─', '┼', '╞', '╟', '╚', '╔', '╩', '╦', '╠', '═', '╬', '╧',
	'╨', '╤', '╥', '╙', '╘', '╒', '╓', '╫', '╪', '┘', '┌', '█', '▄', '▌', '▐', '▀',

	// Row 7 (0xE0 - 0xFF): Greek, math symbols, square & NBSP
	'α', 'ß', 'Γ', 'π', 'Σ', 'σ', 'µ', 'τ', 'Φ', 'Θ', 'Ω', 'δ', '∞', 'φ', 'ε', '∩',
	'≡', '±', '≥', '≤', '⌠', '⌡', '÷', '≈', '°', '∙', '·', '√', 'ⁿ', '²', '■', '\u00A0',
}

// firstRune returns the first rune of s, or fallback when s is empty.
func firstRune(s string, fallback rune) rune {
	for _, r := range s {
		return r
	}
	return fallback
}

// glyphIndexByRune is the reverse of glyphsCp437: it maps a rune back to its
// CP437 cell index in the bitmap atlas. It is derived from glyphsCp437 at
// package load so the forward and reverse tables can never drift out of sync.
var glyphIndexByRune = buildGlyphIndexByRune()

func buildGlyphIndexByRune() map[rune]int {
	m := make(map[rune]int, len(glyphsCp437))
	for idx, r := range glyphsCp437 {
		// Both index 0 and 0x20 hold a space; keeping the later (printable)
		// one is intentional and matches the direct ASCII mapping below.
		m[r] = idx
	}
	return m
}
