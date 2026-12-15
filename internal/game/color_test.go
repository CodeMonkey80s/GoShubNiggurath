package game

import (
	"io"
	"log/slog"
	"testing"

	"github.com/veandco/go-sdl2/sdl"
)

func TestParseHexColorRGBA(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want sdl.Color
	}{
		{name: "rgb hex", in: "#ff0000", want: sdl.Color{R: 255, G: 0, B: 0, A: 255}},
		{name: "rgba hex", in: "#ff0000f0", want: sdl.Color{R: 255, G: 0, B: 0, A: 240}},
		{name: "rgb hex without hash", in: "00ff00", want: sdl.Color{R: 0, G: 255, B: 0, A: 255}},
		{name: "named color", in: "Red", want: sdl.Color{R: 255, G: 0, B: 0, A: 255}},
		{name: "named color with spaces", in: "  rebeccapurple ", want: sdl.Color{R: 102, G: 51, B: 153, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseHexColorRGBA(tt.in)
			if err != nil {
				t.Fatalf("parseHexColorRGBA(%q) error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Fatalf("parseHexColorRGBA(%q) = %+v, want %+v", tt.in, got, tt.want)
			}
		})
	}
}

func TestParseHexColorRGBAInvalid(t *testing.T) {
	for _, in := range []string{"", "#fff", "#ff00000", "notacolor", "#gggggg"} {
		if _, err := parseHexColorRGBA(in); err == nil {
			t.Fatalf("parseHexColorRGBA(%q) succeeded, want error", in)
		}
	}
}

func TestResolveTint(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	fallback := sdl.Color{R: 1, G: 2, B: 3, A: 4}

	if got := resolveTint(logger, "", fallback, "tint"); got != fallback {
		t.Fatalf("empty tint = %+v, want fallback %+v", got, fallback)
	}

	invalid := resolveTint(logger, "notacolor", fallback, "tint")
	if invalid != fallback {
		t.Fatalf("invalid tint = %+v, want fallback %+v", invalid, fallback)
	}

	want := sdl.Color{R: 255, G: 0, B: 0, A: 240}
	if got := resolveTint(logger, "#ff0000f0", fallback, "tint"); got != want {
		t.Fatalf("configured tint = %+v, want %+v", got, want)
	}
}
