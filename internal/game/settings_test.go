package game

import (
	"io"
	"log/slog"
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestResolveSettingsAcceptsNamedColorsAndDefaults(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	empty := resolveSettings(&config.Config{}, logger)
	if empty.playerColor != colorWhite {
		t.Fatalf("playerColor = %+v, want white", empty.playerColor)
	}
	if empty.bloodBright != colorBloodyRed || empty.bloodDim != colorBloodDim {
		t.Fatalf("blood defaults = %+v / %+v", empty.bloodBright, empty.bloodDim)
	}
	if empty.overlayTint != defaultOverlayTint || empty.hudTint != defaultHudTint {
		t.Fatalf("tint defaults = %+v / %+v", empty.overlayTint, empty.hudTint)
	}
	if empty.themeColors[themePrimary] != colorWhite {
		t.Fatalf("theme default primary = %+v, want white", empty.themeColors[themePrimary])
	}
	if empty.lowHealthVignette {
		t.Fatal("lowHealthVignette should default to false when not configured")
	}

	named := resolveSettings(&config.Config{
		PlayerColor:       "red",
		BloodBright:       "  crimson ",
		ThemePrimary:      "blue",
		TitleTint:         "black",
		LowHealthVignette: true,
	}, logger)
	if named.playerColor != namedColors["red"] {
		t.Fatalf("playerColor = %+v, want red", named.playerColor)
	}
	if named.bloodBright != namedColors["crimson"] {
		t.Fatalf("bloodBright = %+v, want crimson", named.bloodBright)
	}
	if named.titleTint != namedColors["black"] {
		t.Fatalf("titleTint = %+v, want black", named.titleTint)
	}
	if named.themeColors[themePrimary] != namedColors["blue"] {
		t.Fatalf("theme primary = %+v, want blue", named.themeColors[themePrimary])
	}
	if !named.lowHealthVignette {
		t.Fatal("lowHealthVignette = false, want true")
	}
}
