package game

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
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
		beams:       []*beam{{}},
		frenzies:    []*frenzyBurst{{}},
		floaters:    []*floater{{}},
		corpses:     map[pos]int{{x: 1, y: 1}: 1},
		acid:        map[pos]int{{x: 1, y: 1}: 5},
	}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on exit reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want playing", g.scene)
	}
	if g.gameMap.Name != "first" {
		t.Fatalf("map = %q immediately after space, want first", g.gameMap.Name)
	}
	if !g.player.teleporting {
		t.Fatal("exit travel fade was not started")
	}
	if alpha := g.player.renderAlpha(); alpha != 255 {
		t.Fatalf("alpha at fade start = %d, want 255", alpha)
	}
	if g.travelTarget != "next" {
		t.Fatalf("travel target = %q, want next", g.travelTarget)
	}

	g.update(mapFadeOut.duration / 2)
	if g.gameMap.Name != "first" {
		t.Fatalf("map = %q mid fade-out, want first", g.gameMap.Name)
	}
	if alpha := g.player.renderAlpha(); alpha == 0 || alpha == 255 {
		t.Fatalf("player alpha mid fade-out = %d, want partial fade", alpha)
	}
	if alpha := g.travelFadeAlpha(); alpha == 0 || alpha == 255 {
		t.Fatalf("cover alpha mid fade-out = %d, want partial fade", alpha)
	}

	g.update(mapFadeOut.duration / 2)
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v at end of fade-out, want playing", g.scene)
	}
	if g.gameMap.Name != "next" {
		t.Fatalf("map = %q at end of fade-out, want next", g.gameMap.Name)
	}
	if g.travelPhase != travelFadingIn {
		t.Fatalf("travel phase at end of fade-out = %v, want fading in", g.travelPhase)
	}
	if alpha := g.travelFadeAlpha(); alpha != 255 {
		t.Fatalf("cover alpha at end of fade-out = %d, want 255", alpha)
	}
	if g.travelTarget != "next" {
		t.Fatalf("travel target at end of fade-out = %q, want next", g.travelTarget)
	}
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("spawn = (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
	if g.player.Name != "Shub-1" || g.player.HP != 2 || g.player.AP != 2 {
		t.Fatalf("player state not preserved: %+v", g.player)
	}
	if g.player.teleporting {
		t.Fatal("player is still fading after arriving on the next map")
	}

	g.update(mapFadeIn.duration / 2)
	if g.gameMap.Name != "next" {
		t.Fatalf("map = %q mid fade-in, want next", g.gameMap.Name)
	}
	if alpha := g.travelFadeAlpha(); alpha == 0 || alpha == 255 {
		t.Fatalf("cover alpha mid fade-in = %d, want partial fade", alpha)
	}

	g.update(mapFadeIn.duration / 2)
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v, want playing", g.scene)
	}
	if g.gameMap.Name != "next" {
		t.Fatalf("map = %q, want next", g.gameMap.Name)
	}
	if g.travelTarget != "" || g.travelPhase != travelIdle {
		t.Fatalf("travel still active after fade-in: target=%q phase=%v", g.travelTarget, g.travelPhase)
	}
	if alpha := g.travelFadeAlpha(); alpha != 0 {
		t.Fatalf("cover alpha after fade-in = %d, want 0", alpha)
	}
	if alpha := g.player.renderAlpha(); alpha != 255 {
		t.Fatalf("player alpha after travel = %d, want 255", alpha)
	}
	if g.turn != 0 || len(g.monsters) != 0 || len(g.projectiles) != 0 || len(g.beams) != 0 || len(g.frenzies) != 0 || len(g.floaters) != 0 ||
		len(g.corpses) != 0 || len(g.acid) != 0 {
		t.Fatalf("world state was not reset after travel")
	}
	if g.player.facing != (pos{}) {
		t.Fatalf("facing = %+v, want reset after travel", g.player.facing)
	}
}

func TestNumberKeysLoadMapsPreservingPlayerStats(t *testing.T) {
	dir := t.TempDir()
	for i := 1; i <= 5; i++ {
		writeTestMap(t, dir, fmt.Sprintf("%02d-map%d", i, i), ".<..", nil)
	}
	t.Chdir(dir)

	g := &Game{
		scene:   scenePlaying,
		tiles:   testTiles(t),
		gameMap: loadTestMap(t, "01-map1.toml"),
		player: &Player{
			Name: "Shub-1", X: 2, Y: 1,
			HP: 2, MaxHP: 5, AP: 2, MaxAP: 4, Mutations: 1,
			Abilities:     [abilityCount]bool{abilityTeleport: true},
			bloodiedUntil: 9, stunnedTurns: 2,
			facing: pos{x: 1, y: 0},
			speed:  moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		rng:         rand.New(rand.NewSource(1)),
		turn:        7,
		monsterPos:  map[pos]*monster{{x: 1, y: 1}: {}},
		monsters:    []*monster{{}},
		projectiles: []*projectile{{}},
		beams:       []*beam{{}},
		frenzies:    []*frenzyBurst{{}},
		floaters:    []*floater{{}},
		corpses:     map[pos]int{{x: 1, y: 1}: 1},
		acid:        map[pos]int{{x: 1, y: 1}: 5},
	}

	keys := []sdl.Keycode{sdl.K_2, sdl.K_3, sdl.K_4, sdl.K_5, sdl.K_1}
	for i, key := range keys {
		if g.handleKey(key) {
			t.Fatalf("key %v reported quit", key)
		}
		wantName := fmt.Sprintf("%02d-map%d", (i+1)%5+1, (i+1)%5+1)
		if g.gameMap.Name != wantName {
			t.Fatalf("after key %v map = %q, want %q", key, g.gameMap.Name, wantName)
		}
		if g.player.X != 2 || g.player.Y != 1 {
			t.Fatalf("after key %v spawn = (%d, %d), want (2, 1)", key, g.player.X, g.player.Y)
		}
		if g.player.Name != "Shub-1" || g.player.HP != 2 || g.player.MaxHP != 5 ||
			g.player.AP != 2 || g.player.MaxAP != 4 || g.player.Mutations != 1 ||
			!g.player.Abilities[abilityTeleport] {
			t.Fatalf("player stats not preserved after key %v: %+v", key, g.player)
		}
		if g.player.bloodiedUntil != 0 || g.player.stunnedTurns != 0 || g.player.facing != (pos{}) {
			t.Fatalf("player transient state not reset after key %v: %+v", key, g.player)
		}
		if g.turn != 0 || len(g.monsters) != 0 || len(g.projectiles) != 0 || len(g.beams) != 0 ||
			len(g.frenzies) != 0 || len(g.floaters) != 0 || len(g.corpses) != 0 || len(g.acid) != 0 {
			t.Fatalf("world state not reset after key %v", key)
		}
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
	if g.gameMap.Name != "first" {
		t.Fatalf("map = %q before fade completes, want first", g.gameMap.Name)
	}
	g.update(mapFadeOut.duration)
	if g.gameMap.Name != "second.toml" {
		t.Fatalf("map = %q at end of fade-out, want second.toml", g.gameMap.Name)
	}
	g.update(mapFadeIn.duration)
	if g.travelTarget != "" {
		t.Fatalf("travel target = %q after fade-in, want empty", g.travelTarget)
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
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v before fade completes, want playing", g.scene)
	}
	if alpha := g.travelFadeAlpha(); alpha != 0 {
		t.Fatalf("cover alpha at start of win exit = %d, want 0", alpha)
	}
	g.update(teleportFadeDuration / 2)
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v mid fade-out, want playing", g.scene)
	}
	if alpha := g.travelFadeAlpha(); alpha != 0 {
		t.Fatalf("cover alpha mid win exit = %d, want 0", alpha)
	}
	g.update(teleportFadeDuration / 2)
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v at end of fade-out, want playing", g.scene)
	}
	if alpha := g.travelFadeAlpha(); alpha != 0 {
		t.Fatalf("cover alpha at end of fade-out = %d, want 0", alpha)
	}
	g.update(travelHoldDuration)
	if g.scene != sceneWin {
		t.Fatalf("scene = %v, want win", g.scene)
	}
	if g.winElapsed != 0 {
		t.Fatalf("win elapsed = %v, want 0", g.winElapsed)
	}
	if g.travelTarget != "" || g.travelPhase != travelIdle {
		t.Fatalf("travel still active on win screen: target=%q phase=%v", g.travelTarget, g.travelPhase)
	}
	if alpha := g.travelFadeAlpha(); alpha != 0 {
		t.Fatalf("cover alpha on win screen = %d, want 0", alpha)
	}
	if !g.player.hidden || g.player.renderAlpha() != 0 {
		t.Fatalf("player visible on win screen: hidden=%v alpha=%d", g.player.hidden, g.player.renderAlpha())
	}
	g.player.update(travelHoldDuration)
	if alpha := g.player.renderAlpha(); alpha != 0 {
		t.Fatalf("player became visible on win screen: alpha=%d", alpha)
	}
}

func TestExitTravelFadeIgnoresInputUntilTransition(t *testing.T) {
	dir := t.TempDir()
	writeTestMap(t, dir, "next", ".<..", nil)
	path := writeTestMap(t, dir, "first", ".<.>", map[string]string{">": "next"})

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
	g.handleKey(sdl.K_SPACE)
	g.handleKey(sdl.K_h)
	g.update(mapFadeOut.duration / 4)
	if g.gameMap.Name != "first" || g.turn != 0 {
		t.Fatalf("input during fade changed state: map=%q turn=%d", g.gameMap.Name, g.turn)
	}
	g.update(mapFadeOut.duration / 2)
	if g.gameMap.Name != "first" {
		t.Fatalf("map = %q before full fade duration, want first", g.gameMap.Name)
	}
	g.update(mapFadeOut.duration / 4)
	if g.gameMap.Name != "next" || g.travelPhase != travelFadingIn {
		t.Fatalf("map = %q phase = %v at end of fade-out, want next fading in", g.gameMap.Name, g.travelPhase)
	}
	spawnX, spawnY := g.player.X, g.player.Y
	g.handleKey(sdl.K_SPACE)
	g.handleKey(sdl.K_h)
	g.update(mapFadeIn.duration / 2)
	if g.gameMap.Name != "next" || g.turn != 0 {
		t.Fatalf("input during fade-in changed state: map=%q turn=%d", g.gameMap.Name, g.turn)
	}
	if g.player.X != spawnX || g.player.Y != spawnY {
		t.Fatalf("player moved during fade-in: (%d, %d) -> (%d, %d)", spawnX, spawnY, g.player.X, g.player.Y)
	}
	g.update(mapFadeIn.duration / 2)
	if g.travelTarget != "" || g.travelPhase != travelIdle {
		t.Fatalf("travel still active after fade-in: target=%q phase=%v", g.travelTarget, g.travelPhase)
	}
	if g.turn != 0 {
		t.Fatalf("turn = %d after travel, want 0", g.turn)
	}
}
