package game

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/veandco/go-sdl2/sdl"
)

func TestScenePlayingQuestionOpensHelp(t *testing.T) {
	tests := []struct {
		name string
		sym  sdl.Keycode
		mod  sdl.Keymod
	}{
		{name: "shift+slash", sym: sdl.K_SLASH, mod: sdl.KMOD_SHIFT},
		{name: "question key", sym: sdl.K_QUESTION, mod: 0},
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
				t.Fatal("help key reported quit")
			}
			if g.scene != sceneHelp {
				t.Fatalf("scene = %v, want help", g.scene)
			}
			if g.turn != 0 || g.player.AP != 1 {
				t.Fatalf("help key advanced game: turn=%d AP=%d, want 0, 1", g.turn, g.player.AP)
			}
		})
	}
}

func TestSceneHelpSpaceReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneHelp}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on help reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after space, want playing", g.scene)
	}
}

func TestSceneHelpEscapeReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneHelp}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape on help reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after escape, want playing", g.scene)
	}
}

func TestSceneHelpIgnoresOtherKeys(t *testing.T) {
	for _, key := range []sdl.Keycode{sdl.K_h, sdl.K_SLASH, sdl.K_j} {
		g := &Game{scene: sceneHelp}
		if g.handleKey(key) {
			t.Fatalf("key %v on help reported quit", key)
		}
		if g.scene != sceneHelp {
			t.Fatalf("key %v changed scene to %v, want help", key, g.scene)
		}
	}
}

func TestHelpKeybindingsFitViewport(t *testing.T) {
	entries := helpKeybindings(nil)
	if len(entries) == 0 {
		t.Fatal("help has no keybinding entries")
	}

	startRow := (viewportRows - len(entries)) / 2
	if last := startRow + len(entries) - 1; last >= viewportRows {
		t.Fatalf("help entries span rows %d..%d, past viewport rows %d", startRow, last, viewportRows)
	}

	for _, line := range entries {
		if line.key == "" {
			continue
		}
		if width := helpKeyColumn + 1 + utf8.RuneCountInString(line.description); width > viewportCols {
			t.Errorf("help line %q is %d columns wide, viewport is %d", line.key, width, viewportCols)
		}
	}

	if helpHeader != "keybindings" {
		t.Fatalf("help header = %q, want %q", helpHeader, "keybindings")
	}
	if width := utf8.RuneCountInString(helpHeader); width > viewportCols {
		t.Errorf("help header is %d columns wide, viewport is %d", width, viewportCols)
	}
}

func TestHelpKeybindingsIncludeControlsAndAbilities(t *testing.T) {
	entries := helpKeybindings(nil)
	got := make(map[string]string, len(entries))
	for _, line := range entries {
		if line.key != "" {
			got[line.key] = line.description
		}
	}

	for _, key := range []string{"?", "@", "#", "hjkl", "esc", "space", "b"} {
		if _, ok := got[key]; !ok {
			t.Errorf("help is missing %q binding", key)
		}
	}
	dashColumn := -1
	for id := range abilityCount {
		desc := abilityHelpDescriptions[id]
		if desc == "" {
			t.Errorf("ability %d has no help description", id)
			continue
		}
		col := strings.IndexRune(desc, '-')
		if col < 0 {
			t.Errorf("ability %d description %q has no dash separator", id, desc)
			continue
		}
		if dashColumn < 0 {
			dashColumn = col
		} else if col != dashColumn {
			t.Errorf("ability %d dash at column %d, want %d", id, col, dashColumn)
		}
	}
}

func TestHelpKeybindingsHideDisabledAbilities(t *testing.T) {
	p := &Player{}
	p.Abilities[abilityStomp] = true
	entries := helpKeybindings(p)

	for _, line := range entries {
		if line.key == abilityHelpKey(abilityMutate) {
			t.Fatalf("help includes disabled ability key %q", line.key)
		}
		if line.key == abilityHelpKey(abilityStomp) {
			return
		}
	}
	t.Fatal("help is missing enabled stomp key")
}

func TestSoundToggleKey(t *testing.T) {
	tests := []struct {
		name string
		sym  sdl.Keycode
		mod  sdl.Keymod
	}{
		{name: "shift+3", sym: sdl.K_3, mod: sdl.KMOD_SHIFT},
		{name: "hash key", sym: sdl.K_HASH, mod: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			audio := &recordingAudio{}
			g := &Game{
				scene: scenePlaying,
				player: &Player{
					X: 2, Y: 1, AP: 1, MaxAP: 3,
					speed: moveDuration, bumpSpeed: bumpDuration,
					energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
				},
				audio: audio,
			}

			if g.handleKeyMod(tc.sym, tc.mod) {
				t.Fatal("sound toggle reported quit")
			}
			if !g.soundMuted || !audio.muted {
				t.Fatalf("sound not muted: game=%v audio=%v", g.soundMuted, audio.muted)
			}
			if g.turn != 0 || g.player.AP != 1 {
				t.Fatalf("sound toggle advanced game: turn=%d AP=%d, want 0, 1", g.turn, g.player.AP)
			}

			g.playSound(soundCueWait)
			g.playMusic(musicCueWin)
			if len(audio.cues) != 0 || len(audio.musicCues) != 0 {
				t.Fatalf("muted audio played cues=%v music=%v", audio.cues, audio.musicCues)
			}

			if g.handleKeyMod(tc.sym, tc.mod) {
				t.Fatal("second sound toggle reported quit")
			}
			if g.soundMuted || audio.muted {
				t.Fatalf("sound still muted: game=%v audio=%v", g.soundMuted, audio.muted)
			}
		})
	}
}

func TestSoundToggleWorksOutsidePlay(t *testing.T) {
	for _, sc := range []scene{sceneTitle, sceneHelp, sceneHUDHelp, sceneExamine} {
		audio := &recordingAudio{}
		g := &Game{scene: sc, audio: audio}
		if g.handleKey(sdl.K_HASH) {
			t.Fatalf("hash on scene %v reported quit", sc)
		}
		if g.scene != sc || !g.soundMuted || !audio.muted {
			t.Fatalf("hash on scene %v: scene=%v muted=%v audio=%v", sc, g.scene, g.soundMuted, audio.muted)
		}
	}
}
