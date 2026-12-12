package game

import (
	"testing"

	"lab47v1/internal/config"
)

func TestParseHudMode(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want hudMode
	}{
		{name: "centered explicit", in: "centered", want: hudCentered},
		{name: "split", in: "split", want: hudSplit},
		{name: "health centered", in: "health_centered", want: hudHealthCentered},
		{name: "empty defaults to centered", in: "", want: hudCentered},
		{name: "unknown defaults to centered", in: "sideways", want: hudCentered},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseHudMode(tt.in); got != tt.want {
				t.Errorf("parseHudMode(%q) = %v, want %v", tt.in, got, tt.want)
			}
		})
	}
}

func TestHudBarWidth(t *testing.T) {
	g := &Game{cfg: &config.Config{OptionHudCurrentOnly: true}}
	if got := g.hudBarWidth(3, 5); got != 3 {
		t.Errorf("current-only width = %d, want 3", got)
	}

	g.cfg.OptionHudCurrentOnly = false
	if got := g.hudBarWidth(3, 5); got != 5 {
		t.Errorf("full width = %d, want 5", got)
	}
}
