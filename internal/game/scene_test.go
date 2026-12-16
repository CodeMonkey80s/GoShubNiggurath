package game

import (
	"math/rand"
	"testing"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

func TestSceneTitleSpaceFadesOutToPlaying(t *testing.T) {
	g := &Game{scene: sceneTitle}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on title reported quit")
	}
	if g.scene != sceneTitle {
		t.Fatalf("scene = %v immediately after space, want title fading out", g.scene)
	}
	g.update(titleFadeOut.duration / 2)
	if g.scene != sceneTitle {
		t.Fatalf("scene = %v mid fade-out, want title", g.scene)
	}
	g.update(titleFadeOut.duration / 2)
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after fade-out, want playing", g.scene)
	}
}

func TestSceneTitleIgnoresOtherKeys(t *testing.T) {
	g := &Game{scene: sceneTitle}

	if g.handleKey(sdl.K_LEFT) {
		t.Fatal("ignored key on title reported quit")
	}
	if g.scene != sceneTitle {
		t.Fatalf("scene = %v, want title", g.scene)
	}
}

func TestSceneTitleEscapeQuits(t *testing.T) {
	g := &Game{scene: sceneTitle}

	if !g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape on title did not quit")
	}
}

func TestTitleScreenAdvancesDuringTitleScene(t *testing.T) {
	g := &Game{scene: sceneTitle}

	g.update(titleFade.duration / 2)
	if g.titleElapsed != titleFade.duration/2 {
		t.Fatalf("title elapsed = %v, want %v", g.titleElapsed, titleFade.duration/2)
	}
}

func TestTitleScreenFadesFromBlackInSteps(t *testing.T) {
	if got := titleCoverAlpha(0); got != 255 {
		t.Fatalf("cover alpha at start = %d, want 255", got)
	}

	stepDuration := titleFade.duration / time.Duration(titleFade.steps)
	var prev uint8 = 255
	for step := 1; step <= titleFade.steps; step++ {
		elapsed := time.Duration(step) * stepDuration
		got := titleCoverAlpha(elapsed)
		want := uint8(255 - 255*step/titleFade.steps)
		if got != want {
			t.Fatalf("cover alpha at step %d = %d, want %d", step, got, want)
		}
		if got > prev {
			t.Fatalf("cover alpha increased at step %d: %d -> %d", step, prev, got)
		}
		prev = got
	}
	if got := titleCoverAlpha(titleFade.duration); got != 0 {
		t.Fatalf("cover alpha after fade = %d, want 0", got)
	}
}

func TestTitleCoverFadesOutInSteps(t *testing.T) {
	stepDuration := titleFadeOut.duration / time.Duration(titleFadeOut.steps)
	var prev uint8
	for step := 1; step <= titleFadeOut.steps; step++ {
		elapsed := time.Duration(step) * stepDuration
		got := titleFadeOut.alpha(elapsed)
		want := uint8(255 * step / titleFadeOut.steps)
		if got != want {
			t.Fatalf("fade-out alpha at step %d = %d, want %d", step, got, want)
		}
		if got < prev {
			t.Fatalf("fade-out alpha decreased at step %d: %d -> %d", step, prev, got)
		}
		prev = got
	}
	if got := titleFadeOut.alpha(titleFadeOut.duration); got != 255 {
		t.Fatalf("fade-out alpha after fade = %d, want 255", got)
	}
}

func TestScenePlayingSpaceConsumesCorpse(t *testing.T) {
	g := &Game{
		scene:   scenePlaying,
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player:  &Player{X: 2, Y: 1, AP: 1, MaxAP: 3, speed: moveDuration, bumpSpeed: bumpDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
		corpses: map[pos]bool{{x: 2, y: 1}: true},
	}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space during play reported quit")
	}
	if g.player.AP != 2 || g.hasCorpse(2, 1) || g.turn != 1 {
		t.Fatalf("AP = %d, corpse = %v, turn = %d; want 2, false, 1", g.player.AP, g.hasCorpse(2, 1), g.turn)
	}
}

func TestScenePlayingRegenerateKeyActivatesAbility(t *testing.T) {
	g := &Game{
		scene: scenePlaying,
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	if g.handleKey(sdl.K_r) {
		t.Fatal("r during play reported quit")
	}
	if g.player.HP != 5 || g.player.AP != 2 || g.turn != 1 {
		t.Fatalf("HP = %d, AP = %d, turn = %d; want 5, 2, 1",
			g.player.HP, g.player.AP, g.turn)
	}
}

func TestScenePlayingPreyKeyActivatesVision(t *testing.T) {
	g := &Game{
		scene: scenePlaying,
		player: &Player{
			X: 2, Y: 1, AP: 2, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityPrey: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	if g.handleKey(sdl.K_p) {
		t.Fatal("p during play reported quit")
	}
	if !g.preyVision || g.player.AP != 1 || g.turn != 1 {
		t.Fatalf("vision = %v, AP = %d, turn = %d; want true, 1, 1",
			g.preyVision, g.player.AP, g.turn)
	}
}

func TestScenePlayingSpaceExitsPreyVisionWithoutConsumingCorpse(t *testing.T) {
	g := &Game{
		scene: scenePlaying,
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		preyVision: true,
		corpses:    map[pos]bool{{x: 2, y: 1}: true},
	}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space during prey vision reported quit")
	}
	if g.preyVision {
		t.Fatal("space did not exit prey vision")
	}
	if g.player.AP != 1 || !g.hasCorpse(2, 1) || g.turn != 0 {
		t.Fatalf("AP = %d, corpse = %v, turn = %d; want 1, true, 0",
			g.player.AP, g.hasCorpse(2, 1), g.turn)
	}
}

func TestScenePlayingTeleportKeyTeleportsImmediately(t *testing.T) {
	g := &Game{
		scene:   scenePlaying,
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		rng:     rand.New(rand.NewSource(1)),
		visited: map[pos]bool{{x: 3, y: 1}: true},
		player: &Player{
			X: 2, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	if g.handleKey(sdl.K_t) {
		t.Fatal("t during play reported quit")
	}
	if g.player.X != 3 || g.player.Y != 1 || g.player.AP != 2 || g.turn != 1 {
		t.Fatalf("t did not teleport: pos=(%d,%d) AP=%d turn=%d",
			g.player.X, g.player.Y, g.player.AP, g.turn)
	}
}

func TestScenePlayingMutateKeyActivatesAbility(t *testing.T) {
	g := &Game{
		scene: scenePlaying,
		player: &Player{
			X: 2, Y: 1, HP: 3, MaxHP: 3, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityMutate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	if g.handleKey(sdl.K_m) {
		t.Fatal("m during play reported quit")
	}
	if g.player.MaxHP != 4 || g.player.MaxAP != 4 || g.player.AP != 0 || g.turn != 1 {
		t.Fatalf("MaxHP = %d, MaxAP = %d, AP = %d, turn = %d; want 4, 4, 0, 1",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}
}

func TestScenePlayingEscapeGoesToDeath(t *testing.T) {
	g := &Game{scene: scenePlaying}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape during play reported quit")
	}
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want death", g.scene)
	}
}

func TestScenePlayingEscapeLeavesCorpse(t *testing.T) {
	player := &Player{X: 2, Y: 1, HP: 3, Glyph: '@', animating: true}
	g := &Game{scene: scenePlaying, player: player}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape during play reported quit")
	}
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want death", g.scene)
	}
	if !player.dead || player.Glyph != corpseGlyph {
		t.Fatalf("player not left as corpse: dead=%v glyph=%q", player.dead, player.Glyph)
	}
	if player.animating {
		t.Fatal("dead player is still animating")
	}
}

func TestKillPlayerDelaysDeathScreen(t *testing.T) {
	g := &Game{
		scene:  scenePlaying,
		player: &Player{X: 2, Y: 1, HP: 1, Glyph: '@', animating: true},
	}

	g.killPlayer()
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want death", g.scene)
	}
	delay := deathOverlay.delay
	if g.deathElapsed >= delay {
		t.Fatalf("death screen visible immediately: elapsed = %v, delay = %v", g.deathElapsed, delay)
	}

	g.update(delay / 2)
	if g.deathElapsed >= delay {
		t.Fatalf("death screen visible halfway through delay: elapsed = %v, delay = %v", g.deathElapsed, delay)
	}

	g.update(delay / 2)
	if g.deathElapsed < delay {
		t.Fatalf("death screen still hidden after delay: elapsed = %v, delay = %v", g.deathElapsed, delay)
	}
}

func TestWinScreenAdvancesDuringWinScene(t *testing.T) {
	g := &Game{scene: sceneWin}

	g.update(winOverlay.delay / 2)
	if g.winElapsed != winOverlay.delay/2 {
		t.Fatalf("win elapsed = %v, want %v", g.winElapsed, winOverlay.delay/2)
	}
}

func TestEndScreenTintFadesInSteps(t *testing.T) {
	screens := []struct {
		name    string
		overlay typingOverlay
	}{
		{name: "death", overlay: deathOverlay},
		{name: "win", overlay: winOverlay},
	}
	for _, screen := range screens {
		t.Run(screen.name, func(t *testing.T) {
			const target uint8 = 240
			o := screen.overlay
			if got := o.tintAlpha(0, target); got != 0 {
				t.Fatalf("tint alpha at start = %d, want 0", got)
			}
			if got := o.tintAlpha(o.delay, target); got != 0 {
				t.Fatalf("tint alpha at end of delay = %d, want 0", got)
			}

			stepDuration := o.tintFadeDuration / time.Duration(o.tintFadeSteps)
			var prev uint8
			for step := 1; step <= o.tintFadeSteps; step++ {
				elapsed := o.delay + time.Duration(step)*stepDuration
				got := o.tintAlpha(elapsed, target)
				want := uint8(int(target) * step / o.tintFadeSteps)
				if got != want {
					t.Fatalf("tint alpha at step %d = %d, want %d", step, got, want)
				}
				if got < prev {
					t.Fatalf("tint alpha decreased at step %d: %d -> %d", step, prev, got)
				}
				prev = got
			}
			if got := o.tintAlpha(o.typingStart(), target); got != target {
				t.Fatalf("tint alpha after fade = %d, want %d", got, target)
			}
		})
	}
}

func TestEndScreenTypingRevealsCharactersOverTime(t *testing.T) {
	screens := []struct {
		name    string
		overlay typingOverlay
		text    string
	}{
		{name: "death", overlay: deathOverlay, text: deathText},
		{name: "win", overlay: winOverlay, text: winText},
	}
	for _, screen := range screens {
		t.Run(screen.name, func(t *testing.T) {
			o := screen.overlay
			text := screen.text
			start := o.typingStart()
			if got := o.typedCount(start, text); got != 0 {
				t.Fatalf("typed count at typing start = %d, want 0", got)
			}
			for i := 1; i <= len(text); i++ {
				before := start + time.Duration(i)*o.typeInterval - time.Millisecond
				if got := o.typedCount(before, text); got != i-1 {
					t.Fatalf("typed count just before character %d = %d, want %d", i, got, i-1)
				}
				at := start + time.Duration(i)*o.typeInterval
				if got := o.typedCount(at, text); got != i {
					t.Fatalf("typed count at character %d = %d, want %d", i, got, i)
				}
			}
			later := start + time.Duration(len(text)+5)*o.typeInterval
			if got := o.typedCount(later, text); got != len(text) {
				t.Fatalf("typed count after typing done = %d, want %d", got, len(text))
			}
		})
	}
}

func TestEndScreenCursorBlinksThreeTimesThenStops(t *testing.T) {
	screens := []struct {
		name    string
		overlay typingOverlay
		text    string
	}{
		{name: "death", overlay: deathOverlay, text: deathText},
		{name: "win", overlay: winOverlay, text: winText},
	}
	for _, screen := range screens {
		t.Run(screen.name, func(t *testing.T) {
			o := screen.overlay
			text := screen.text
			typingDone := o.typingDone(text)
			if !o.cursorVisible(typingDone, text) {
				t.Fatal("cursor hidden when typing completes")
			}
			for blink := range o.cursorBlinkCount {
				off := typingDone + time.Duration(2*blink+1)*o.cursorBlinkInterval
				if o.cursorVisible(off, text) {
					t.Fatalf("cursor visible during blink %d off phase", blink+1)
				}
				on := typingDone + time.Duration(2*blink+2)*o.cursorBlinkInterval
				if !o.cursorVisible(on, text) {
					t.Fatalf("cursor hidden after blink %d on phase", blink+1)
				}
			}
			settled := typingDone + time.Duration(2*o.cursorBlinkCount+3)*o.cursorBlinkInterval
			if !o.cursorVisible(settled, text) {
				t.Fatal("cursor hidden after blink sequence stopped")
			}
		})
	}
}

func TestAbilityForKeyMatchesHudKeys(t *testing.T) {
	for id, key := range abilityKeys {
		got, ok := abilityForKey(sdl.Keycode(key))
		if !ok || got != id {
			t.Fatalf("abilityForKey(%q) = %d, %v; want %d, true", key, got, ok, id)
		}
	}
	if _, ok := abilityForKey(sdl.K_z); ok {
		t.Fatal("unbound key matched an ability")
	}
}

func TestScenePlayingUnimplementedAbilityKeysAreIgnored(t *testing.T) {
	g := &Game{scene: scenePlaying}
	for _, key := range []rune{
		abilityKeys[abilityFrenzy],
	} {
		if g.handleKey(sdl.Keycode(key)) {
			t.Fatalf("ability key %q reported quit", key)
		}
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want playing", g.scene)
	}
}

func TestSceneDeathAnyKeyQuits(t *testing.T) {
	for _, key := range []sdl.Keycode{sdl.K_ESCAPE, sdl.K_SPACE, sdl.K_j, sdl.K_a, sdl.K_RETURN} {
		g := &Game{scene: sceneDeath}
		if !g.handleKey(key) {
			t.Fatalf("key %v on death did not quit", key)
		}
	}
}

func TestSceneWinAnyKeyQuits(t *testing.T) {
	for _, key := range []sdl.Keycode{sdl.K_ESCAPE, sdl.K_SPACE, sdl.K_j, sdl.K_a, sdl.K_RETURN} {
		g := &Game{scene: sceneWin}
		if !g.handleKey(key) {
			t.Fatalf("key %v on win did not quit", key)
		}
	}
}
