package game

import "testing"

// TestGlyphIndexRoundTrip ensures every rune defined in glyphsCp437 resolves
// to a cell index whose glyph is that same rune. This guarantees that any
// character copied from the glyphsCp437 table into a map will be rendered
// (never falling back to '?').
func TestGlyphIndexRoundTrip(t *testing.T) {
	for idx, r := range glyphsCp437 {
		got := glyphIndex(r)
		if got < 0 {
			t.Errorf("glyphIndex(%q) at cp437 index 0x%02X returned -1, want a valid cell", r, idx)
			continue
		}
		if glyphsCp437[got] != r {
			t.Errorf("glyphIndex(%q) at cp437 index 0x%02X returned 0x%02X (%q), want a cell holding the same rune",
				r, idx, got, glyphsCp437[got])
		}
	}
}

// TestGlyphIndexUnknownRune ensures runes absent from the atlas report no cell.
func TestGlyphIndexUnknownRune(t *testing.T) {
	if got := glyphIndex('☃'); got != -1 {
		t.Errorf("glyphIndex('☃') = %d, want -1", got)
	}
	if got := glyphIndex('你'); got != -1 {
		t.Errorf("glyphIndex('你') = %d, want -1", got)
	}
}

// TestGlyphIndexASCII ensures ASCII code points map directly to their index.
func TestGlyphIndexASCII(t *testing.T) {
	if got := glyphIndex('@'); got != 0x40 {
		t.Errorf("glyphIndex('@') = %d, want 0x40", got)
	}
	if got := glyphIndex('0'); got != 0x30 {
		t.Errorf("glyphIndex('0') = %d, want 0x30", got)
	}
}
