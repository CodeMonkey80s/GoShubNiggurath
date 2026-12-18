package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestNewWorldInitializesSimulationWithoutSDL(t *testing.T) {
	gameMap := &config.Map{
		Name: "headless",
		Grid: []string{
			"#####",
			"#.<.#",
			"#####",
		},
	}
	player := &Player{
		X: 2, Y: 1, HP: 3, MaxHP: 3, AP: 1, MaxAP: 3,
		speed: moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}

	g, err := newWorld(nil, &config.Config{}, testTiles(t), gameMap, nil, player, 42, gameSettings{})
	if err != nil {
		t.Fatalf("newWorld: %v", err)
	}
	if g.gameMap != gameMap || g.player != player {
		t.Fatal("newWorld did not retain map/player")
	}
	if g.scene != sceneTitle {
		t.Fatalf("scene = %v, want title", g.scene)
	}
	if g.rng == nil || g.monsterPos == nil || g.corpses == nil {
		t.Fatal("newWorld left simulation state uninitialized")
	}
	if g.podSystem == nil {
		t.Fatal("newWorld did not initialize pod system")
	}
}
