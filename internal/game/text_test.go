package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"
)

func testResolveThemeColor() func(string) (sdl.Color, bool) {
	return func(name string) (sdl.Color, bool) {
		switch name {
		case themePrimary:
			return colorWhite, true
		case themeSecondary:
			return colorOrange, true
		case themeHealth:
			return colorBrightBlood, true
		default:
			return sdl.Color{}, false
		}
	}
}

func TestParseRichTextPlain(t *testing.T) {
	segs := parseRichText("hello", colorWhite, testResolveThemeColor())

	if len(segs) != 1 {
		t.Fatalf("segments = %d, want 1", len(segs))
	}
	if segs[0].text != "hello" || segs[0].color != colorWhite {
		t.Fatalf("segment = %+v, want {hello white}", segs[0])
	}
}

func TestParseRichTextColorTags(t *testing.T) {
	segs := parseRichText("{theme_primary}GoShub{theme_secondary}Shub", colorWhite, testResolveThemeColor())

	want := []richTextSegment{
		{color: colorWhite, text: "GoShub"},
		{color: colorOrange, text: "Shub"},
	}
	if len(segs) != len(want) {
		t.Fatalf("segments = %d, want %d", len(segs), len(want))
	}
	for i := range want {
		if segs[i] != want[i] {
			t.Errorf("segment %d = %+v, want %+v", i, segs[i], want[i])
		}
	}
}

func TestParseRichTextUnknownNameFallsBack(t *testing.T) {
	segs := parseRichText("{bogus}text", colorWhite, testResolveThemeColor())

	if len(segs) != 1 || segs[0].text != "text" || segs[0].color != colorWhite {
		t.Fatalf("unknown name did not fall back to default: %+v", segs)
	}
}

func TestParseRichTextUnterminatedTag(t *testing.T) {
	segs := parseRichText("a{b", colorWhite, testResolveThemeColor())

	if len(segs) != 1 || segs[0].text != "a{b" {
		t.Fatalf("unterminated tag parsed as %+v", segs)
	}
}

func TestParseRichTextEmptySegmentsDropped(t *testing.T) {
	segs := parseRichText("{theme_primary}{theme_secondary}x", colorWhite, testResolveThemeColor())

	if len(segs) != 1 || segs[0].text != "x" || segs[0].color != colorOrange {
		t.Fatalf("segments = %+v, want single orange x", segs)
	}
}
