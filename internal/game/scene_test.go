package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"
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

func TestScenePlayingEscapeGoesToDeath(t *testing.T) {
	g := &Game{scene: scenePlaying}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape during play reported quit")
	}
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want death", g.scene)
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
