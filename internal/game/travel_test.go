package game

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

const testMapWidth = 48

// writeTestMap writes a minimal 48x27 map with one floor row containing the
// given cells and optional elevators, returning its path.
func writeTestMap(t *testing.T, dir, name, floor string, elevators map[string]string) string {
	t.Helper()

	rows := make([]string, viewportRows)
	for y := range rows {
		rows[y] = strings.Repeat("#", testMapWidth)
	}
	rows[1] = "#" + floor
	if len([]rune(rows[1])) < testMapWidth {
		rows[1] += strings.Repeat("#", testMapWidth-len([]rune(rows[1])))
	}
	rows[1] = string([]rune(rows[1])[:testMapWidth])

	var b strings.Builder
	fmt.Fprintf(&b, "name = %q\n\ngrid = [\n", name)
	for _, row := range rows {
		fmt.Fprintf(&b, "\t%q,\n", row)
	}
	b.WriteString("]\n")
	if len(elevators) > 0 {
		b.WriteString("\n[elevators]\n")
		for from, to := range elevators {
			fmt.Fprintf(&b, "%q = %q\n", from, to)
		}
	}

	filename := name
	if !strings.HasSuffix(filename, ".toml") {
		filename += ".toml"
	}
	path := filepath.Join(dir, filename)
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatalf("writing test map: %v", err)
	}
	return path
}

func loadTestMap(t *testing.T, path string) *config.Map {
	t.Helper()
	m, err := config.LoadMap(path)
	if err != nil {
		t.Fatalf("LoadMap(%q): %v", path, err)
	}
	return m
}

func TestSpaceOnExitTravelsToNextMap(t *testing.T) {
	dir := t.TempDir()
	writeTestMap(t, dir, "next", ".<..", nil)
	path := writeTestMap(t, dir, "first", ".<.>", map[string]string{">": "next"})

	m := loadTestMap(t, path)
	player := &Player{
		Name: "Shub-1", X: 4, Y: 1, HP: 2, MaxHP: 5, AP: 2, MaxAP: 3,
		speed: moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := &Game{
		scene:       scenePlaying,
		tiles:       testTiles(t),
		gameMap:     m,
		player:      player,
		rng:         rand.New(rand.NewSource(1)),
		monsterPos:  map[pos]*monster{{x: 1, y: 1}: {}},
		monsters:    []*monster{{}},
		projectiles: []*projectile{{}},
		floaters:    []*floater{{}},
		bloody:      map[pos]bool{{x: 1, y: 1}: true},
		corpses:     map[pos]bool{{x: 1, y: 1}: true},
		visited:     map[pos]bool{{x: 1, y: 1}: true},
	}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on exit reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want playing", g.scene)
	}
	if g.gameMap.Name != "next" {
		t.Fatalf("map = %q, want next", g.gameMap.Name)
	}
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("spawn = (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
	if g.player.Name != "Shub-1" || g.player.HP != 2 || g.player.AP != 2 {
		t.Fatalf("player state not preserved: %+v", g.player)
	}
	if g.turn != 0 || len(g.monsters) != 0 || len(g.projectiles) != 0 || len(g.floaters) != 0 ||
		len(g.bloody) != 0 || len(g.corpses) != 0 || g.preyVision {
		t.Fatalf("world state was not reset after travel")
	}
	if !g.visited[pos{x: 2, y: 1}] || len(g.visited) != 1 {
		t.Fatalf("visited = %v, want only the new spawn", g.visited)
	}
}

func TestSpaceOnExitLoadsRelativeMapWithExtension(t *testing.T) {
	dir := t.TempDir()
	writeTestMap(t, dir, "second.toml", "..<.", nil)
	path := writeTestMap(t, dir, "first", ".<.>", map[string]string{">": "second.toml"})

	g := &Game{
		scene:   scenePlaying,
		tiles:   testTiles(t),
		gameMap: loadTestMap(t, path),
		player: &Player{
			X: 4, Y: 1,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.handleKey(sdl.K_SPACE)
	if g.gameMap.Name != "second.toml" {
		t.Fatalf("map = %q, want second.toml", g.gameMap.Name)
	}
}

func TestSpaceOnFinalExitShowsWinScene(t *testing.T) {
	dir := t.TempDir()
	path := writeTestMap(t, dir, "final", ".<.>", map[string]string{">": "win"})

	g := &Game{
		scene:   scenePlaying,
		tiles:   testTiles(t),
		gameMap: loadTestMap(t, path),
		player: &Player{
			X: 4, Y: 1,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.handleKey(sdl.K_SPACE)
	if g.scene != sceneWin {
		t.Fatalf("scene = %v, want win", g.scene)
	}
	if g.winElapsed != 0 {
		t.Fatalf("win elapsed = %v, want 0", g.winElapsed)
	}
}
