package game

import (
	"strings"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestScenePlayingAtOpensHUDHelp(t *testing.T) {
	tests := []struct {
		name string
		sym  sdl.Keycode
		mod  sdl.Keymod
	}{
		{name: "at key", sym: sdl.K_AT, mod: 0},
		{name: "shift+2", sym: sdl.K_2, mod: sdl.KMOD_SHIFT},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := &Game{
				scene: scenePlaying,
				player: &Player{
					X: 2, Y: 1, AP: 1, MaxAP: 3,
					speed: moveDuration, bumpSpeed: bumpDuration,
					energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
				},
			}

			if g.handleKeyMod(tc.sym, tc.mod) {
				t.Fatal("HUD help key reported quit")
			}
			if g.scene != sceneHUDHelp {
				t.Fatalf("scene = %v, want HUD help", g.scene)
			}
			if g.turn != 0 || g.player.AP != 1 {
				t.Fatalf("HUD help key advanced game: turn=%d AP=%d, want 0, 1", g.turn, g.player.AP)
			}
		})
	}
}

func TestSceneHUDHelpSpaceReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneHUDHelp}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on HUD help reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after space, want playing", g.scene)
	}
}

func TestSceneHUDHelpEscapeReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneHUDHelp}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape on HUD help reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after escape, want playing", g.scene)
	}
}

func TestSceneHUDHelpIgnoresOtherKeys(t *testing.T) {
	for _, key := range []sdl.Keycode{sdl.K_h, sdl.K_AT, sdl.K_j} {
		g := &Game{scene: sceneHUDHelp}
		if g.handleKey(key) {
			t.Fatalf("key %v on HUD help reported quit", key)
		}
		if g.scene != sceneHUDHelp {
			t.Fatalf("key %v changed scene to %v, want HUD help", key, g.scene)
		}
	}
}

func TestStartingHUDPlayerMatchesInitialState(t *testing.T) {
	p := startingHUDPlayer(nil)
	if p.HP != initialHP || p.MaxHP != initialMaxHP || p.AP != initialAP || p.MaxAP != initialMaxAP {
		t.Fatalf("starting HUD player = HP %d/%d AP %d/%d, want %d/%d %d/%d",
			p.HP, p.MaxHP, p.AP, p.MaxAP, initialHP, initialMaxHP, initialAP, initialMaxAP)
	}
	for id := range abilityCount {
		if !p.Abilities[id] {
			t.Errorf("starting HUD player missing ability %d", id)
		}
	}

	configured := startingHUDPlayer(&config.Config{PlayerHP: 7, PlayerAP: 4})
	if configured.HP != 7 || configured.MaxHP != 7 || configured.AP != 4 || configured.MaxAP != 4 {
		t.Fatalf("configured HUD player = HP %d/%d AP %d/%d, want 7/7 4/4",
			configured.HP, configured.MaxHP, configured.AP, configured.MaxAP)
	}
}

func TestHUDHelpLegendExplainsValuesAndAbilities(t *testing.T) {
	legend := hudHelpLegendLines(nil)
	joined := strings.Join(legend, "\n")

	for _, want := range []string{
		"current HP", "max HP", "current AP", "max AP",
		"bright letter", "dim letter",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("HUD legend missing %q", want)
		}
	}

	for id := range abilityCount {
		key := string(abilityGlyph(id))
		desc := abilityHelpDescriptions[id]
		found := false
		for _, line := range legend {
			if strings.Contains(line, "{"+themeAbility) && strings.Contains(line, key+"{theme_primary}") &&
				strings.Contains(line, desc) {
				found = true
				break
			}
			if strings.Contains(line, "{"+themeAbilityShade) && strings.Contains(line, key+"{theme_primary}") &&
				strings.Contains(line, desc) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("HUD legend missing ability %q with description %q", key, desc)
		}
	}
}

func TestHUDHelpLayoutFitsViewport(t *testing.T) {
	g := &Game{}
	legend := hudHelpLegendLines(nil)
	startRow := (viewportRows - len(legend)) / 2
	if last := startRow + len(legend) - 1; last >= viewportRows {
		t.Fatalf("HUD legend spans rows %d..%d, past viewport rows %d", startRow, last, viewportRows)
	}
	if startRow <= hudHelpSampleRow {
		t.Fatalf("HUD legend starts at row %d, overlapping sample HUD row %d", startRow, hudHelpSampleRow)
	}
	for _, line := range legend {
		if width := g.richTextWidth(line); width > viewportCols {
			t.Errorf("HUD legend line %q is %d columns wide, viewport is %d", line, width, viewportCols)
		}
	}
}
