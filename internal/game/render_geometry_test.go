package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestComputeScale(t *testing.T) {
	cases := []struct {
		width  int32
		height int32
		want   int32
	}{
		{width: 1920, height: 1080, want: 5},
		{width: 1600, height: 900, want: 4},
		{width: 768, height: 432, want: 2},
		{width: 384, height: 216, want: 1},
		{width: 100, height: 100, want: 1},
	}
	for _, tc := range cases {
		cfg := &config.Config{ResolutionWidth: tc.width, ResolutionHeight: tc.height}
		if got := computeScale(cfg); got != tc.want {
			t.Errorf("computeScale(%dx%d) = %d, want %d", tc.width, tc.height, got, tc.want)
		}
	}
}

func TestGlyphDestRoundsFractionalTileCoordinates(t *testing.T) {
	g := &Game{display: display{font: &Font{cellWidth: 40, cellHeight: 24}}}
	cases := []struct {
		fx, fy float64
		want   sdl.Rect
	}{
		{fx: 0, fy: 0, want: sdl.Rect{X: 0, Y: 0, W: 40, H: 24}},
		{fx: 1, fy: 2, want: sdl.Rect{X: 40, Y: 48, W: 40, H: 24}},
		{fx: 1.5, fy: 2.5, want: sdl.Rect{X: 60, Y: 60, W: 40, H: 24}},
		{fx: 0.49, fy: 0.51, want: sdl.Rect{X: 20, Y: 12, W: 40, H: 24}},
	}
	for _, tc := range cases {
		if got := g.glyphDest(tc.fx, tc.fy); got != tc.want {
			t.Errorf("glyphDest(%v, %v) = %+v, want %+v", tc.fx, tc.fy, got, tc.want)
		}
	}
}
