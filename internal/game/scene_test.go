package game

import (
	"math/rand"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

func TestSceneTitleSpaceStartsPlaying(t *testing.T) {
	g := &Game{scene: sceneTitle}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on title reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want playing", g.scene)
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
	if g.player.HP != 5 || g.player.AP != 0 || g.turn != 1 {
		t.Fatalf("HP = %d, AP = %d, turn = %d; want 5, 0, 1",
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
	if g.player.X != 3 || g.player.Y != 1 || g.player.AP != 1 || g.turn != 1 {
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
	if g.deathElapsed >= deathScreenDelay {
		t.Fatalf("death screen visible immediately: elapsed = %v, delay = %v", g.deathElapsed, deathScreenDelay)
	}

	g.update(deathScreenDelay / 2)
	if g.deathElapsed >= deathScreenDelay {
		t.Fatalf("death screen visible halfway through delay: elapsed = %v, delay = %v", g.deathElapsed, deathScreenDelay)
	}

	g.update(deathScreenDelay / 2)
	if g.deathElapsed < deathScreenDelay {
		t.Fatalf("death screen still hidden after delay: elapsed = %v, delay = %v", g.deathElapsed, deathScreenDelay)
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
		abilityKeys[abilityBleat],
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
