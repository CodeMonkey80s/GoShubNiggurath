package game

import (
	"math/rand"
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func newAITestGame(t *testing.T, grid []string, player *Player) *Game {
	t.Helper()
	return &Game{
		tiles:      testTiles(t),
		gameMap:    &config.Map{Name: "ai-test", Grid: grid},
		player:     player,
		rng:        rand.New(rand.NewSource(1)),
		monsterPos: make(map[pos]*monster),
	}
}

func TestMonsterActsWhileTeleportAnimationPlays(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 3, Speed: 100}, 1, 1)
	m.teleporting = true

	g.actMonster(m)
	if m.x != 2 || m.y != 1 {
		t.Fatalf("teleporting monster stayed at (%d, %d), want it to act and move to (2, 1)", m.x, m.y)
	}
}

func TestMonsterChasesAndAttacksPlayer(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 3, MaxHP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 3, Speed: 100}, 1, 1)

	g.actMonster(m)
	if m.target != (pos{x: 3, y: 1}) {
		t.Fatalf("target = %+v, want player at (3, 1)", m.target)
	}
	if m.x != 2 || m.y != 1 {
		t.Fatalf("monster moved to (%d, %d), want (2, 1)", m.x, m.y)
	}
	if !m.animating {
		t.Fatal("monster slide animation not started")
	}
	if g.monsterAt(1, 1) != nil || g.monsterAt(2, 1) != m {
		t.Fatal("monster occupancy map not updated after move")
	}
	if len(g.floaters) != 1 || g.floaters[0].text != "!" {
		t.Fatalf("floaters = %+v, want one pursuit \"!\" indicator", g.floaters)
	}

	// Now adjacent: next action attacks the player for exactly 1 HP.
	g.actMonster(m)
	if player.HP != 2 {
		t.Fatalf("player HP = %d after hit, want 2", player.HP)
	}
	if !m.bumping {
		t.Fatal("monster attack did not start a bump animation")
	}
	if m.x != 2 || m.y != 1 {
		t.Fatalf("attacking monster moved to (%d, %d), want (2, 1)", m.x, m.y)
	}
	if len(g.floaters) != 2 || g.floaters[len(g.floaters)-1].text != "1" {
		t.Fatalf("floaters = %+v, want damage \"1\" after the \"!\" indicator", g.floaters)
	}

	// Two more hits kill the player and switch to the death scene.
	g.actMonster(m)
	g.actMonster(m)
	if player.HP != 0 {
		t.Fatalf("player HP = %d, want 0", player.HP)
	}
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want sceneDeath", g.scene)
	}
}

func TestMonsterWandersTowardTarget(t *testing.T) {
	// A wall blocks line of sight from the monster to the player.
	grid := []string{
		"#####",
		"#...#",
		"###.#",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 3, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 1, 1)
	m.target = pos{x: 3, y: 1}
	m.hasTarget = true

	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: monster should not have line of sight to the player")
	}

	g.actMonster(m)
	if m.x != 2 || m.y != 1 {
		t.Fatalf("monster moved to (%d, %d), want one step toward target at (2, 1)", m.x, m.y)
	}
	if player.HP != 3 {
		t.Fatalf("wandering monster damaged the player: HP = %d", player.HP)
	}
}

func TestMonsterPicksRandomTargetWhenNoLOS(t *testing.T) {
	// A central wall blocks line of sight while every floor cell stays
	// reachable around it.
	grid := []string{
		"#######",
		"#.....#",
		"#.###.#",
		"#.....#",
		"#######",
	}
	player := &Player{X: 3, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 3, 3)

	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: monster should not have line of sight to the player")
	}

	g.actMonster(m)
	if !m.hasTarget {
		t.Fatal("monster did not pick a wander target")
	}
	if m.target == (pos{x: 3, y: 3}) || m.target == (pos{x: player.X, y: player.Y}) {
		t.Fatalf("invalid wander target %+v", m.target)
	}
	if m.x == 3 && m.y == 3 {
		t.Fatalf("monster did not move toward wander target %+v", m.target)
	}
	if !m.animating {
		t.Fatal("monster slide animation not started")
	}
}

func TestMonsterCollision(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 1, Y: 1}
	g := newAITestGame(t, grid, player)
	other := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)

	if g.monsterCanEnter(0, 1) {
		t.Error("monster can enter a wall")
	}
	if g.monsterCanEnter(9, 9) {
		t.Error("monster can enter out-of-bounds cell")
	}
	if g.monsterCanEnter(player.X, player.Y) {
		t.Error("monster can enter the player's cell")
	}
	if g.monsterCanEnter(other.x, other.y) {
		t.Error("monster can enter another monster's cell")
	}
	if !g.monsterCanEnter(3, 1) {
		t.Error("monster should be able to enter an empty floor cell")
	}
}

func TestMonstersActAfterPlayer(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{
		X: 1, Y: 1, HP: 3,
		speed: moveDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 2, 1)

	// The player attacks and kills the adjacent monster before it can act.
	g.movePlayer(1, 0)
	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d after player attack, want 0", len(g.monsters))
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d, want 3 (monster must not act after dying)", player.HP)
	}
}

func TestMonsterAnimationInterpolatesAndBumps(t *testing.T) {
	m := &monster{
		x: 2, y: 1, fromX: 1, fromY: 1,
		speed: moveDuration, bumpSpeed: bumpDuration,
		animating: true,
	}
	if fx, fy := m.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render at start = (%v, %v), want (1, 1)", fx, fy)
	}
	m.update(moveDuration / 2)
	if fx, fy := m.renderPosition(); fx != 1.5 || fy != 1 {
		t.Fatalf("render at half = (%v, %v), want (1.5, 1)", fx, fy)
	}
	m.update(moveDuration / 2)
	if m.moving() {
		t.Fatal("slide still active after duration")
	}

	m.bump(-1, 0)
	m.update(bumpDuration / 2)
	fx, _ := m.renderPosition()
	if !nearlyEqual(fx, 2-bumpDistance) {
		t.Fatalf("bump peak x = %v, want %v", fx, 2-bumpDistance)
	}
	if off := m.bumpOffset(); !nearlyEqual(off, bumpDistance) {
		t.Fatalf("bump offset at peak = %v, want %v", off, bumpDistance)
	}
	m.update(bumpDuration / 2)
	if m.bumping {
		t.Fatal("bump still active after duration")
	}
}

func TestMindflyerWandersWithinNineByNineArea(t *testing.T) {
	// A wall splits the map so the player is out of sight; the Mindflyer
	// stays in the right-hand room and must choose targets near itself.
	grid := []string{
		"###############",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"#......#......#",
		"###############",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "F", Name: "Mindflyer", HP: 1, Speed: 200}, 12, 8)

	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: Mindflyer should not have line of sight to the player")
	}

	for i := range 20 {
		from := pos{x: m.x, y: m.y}
		m.hasTarget = false
		m.teleporting = false
		m.lastTeleportTurn = g.turn
		g.actMonster(m)
		if m.target.x < from.x-mindflyerWanderRadius || m.target.x > from.x+mindflyerWanderRadius ||
			m.target.y < from.y-mindflyerWanderRadius || m.target.y > from.y+mindflyerWanderRadius {
			t.Fatalf("wander target %+v outside 9x9 area around (%d, %d)", m.target, from.x, from.y)
		}
		if m.x == from.x && m.y == from.y {
			t.Fatalf("action %d: Mindflyer did not move toward %+v", i, m.target)
		}
	}
}

func TestMindflyerTeleportsEveryTwentyTurnsWhenNotPursuing(t *testing.T) {
	grid := make([]string, 20)
	wall := "################################"
	grid[0] = wall
	grid[len(grid)-1] = wall
	for y := 1; y < len(grid)-1; y++ {
		row := []rune("################################")
		for x := 1; x < len(row)-1; x++ {
			row[x] = '.'
		}
		row[8] = '#'
		grid[y] = string(row)
	}

	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "F", Name: "Mindflyer", HP: 1, Speed: 200}, 20, 10)
	m.lastTeleportTurn = 0

	g.turn = mindflyerTeleportTurns - 1
	g.actMonster(m)
	if m.teleporting {
		t.Fatal("Mindflyer teleported before 20 turns elapsed")
	}

	from := pos{x: m.x, y: m.y}
	g.turn = mindflyerTeleportTurns
	g.actMonster(m)
	if !m.teleporting {
		t.Fatal("Mindflyer did not teleport at 20 turns")
	}
	if m.x == from.x && m.y == from.y {
		t.Fatalf("Mindflyer teleported onto its own cell (%d, %d)", from.x, from.y)
	}
	if dist := abs(m.x-from.x) + abs(m.y-from.y); dist < mindflyerTeleportMinDistance {
		t.Fatalf("teleport distance = %d, want at least %d", dist, mindflyerTeleportMinDistance)
	}
	if g.monsterAt(from.x, from.y) != nil {
		t.Fatal("old cell still occupied after teleport")
	}
	if g.monsterAt(m.x, m.y) != m {
		t.Fatal("new cell not occupied after teleport")
	}
	if m.lastTeleportTurn != g.turn {
		t.Fatalf("lastTeleportTurn = %d, want %d", m.lastTeleportTurn, g.turn)
	}
}

func TestMindflyerDoesNotTeleportWhilePursuing(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 5, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.turn = 100
	m := g.spawnMonster(config.Monster{Glyph: "F", Name: "Mindflyer", HP: 1, Speed: 200}, 2, 1)

	g.actMonster(m)
	if m.teleporting {
		t.Fatal("Mindflyer teleported while it could see the player")
	}
	if !m.pursuing {
		t.Fatal("Mindflyer did not start pursuing the player")
	}
	if m.x != 3 || m.y != 1 {
		t.Fatalf("Mindflyer moved to (%d, %d), want (3, 1)", m.x, m.y)
	}
}

func TestMonsterTeleportFadeAnimation(t *testing.T) {
	m := &monster{
		x: 5, y: 5,
		teleportFromX: 1, teleportFromY: 2,
		teleporting: true,
		speed:       moveDuration,
		bumpSpeed:   bumpDuration,
	}

	if fx, fy := m.renderPosition(); fx != 1 || fy != 2 {
		t.Fatalf("render at start = (%v, %v), want (1, 2)", fx, fy)
	}
	if a := m.renderAlpha(); a != 255 {
		t.Fatalf("alpha at start = %d, want 255", a)
	}

	m.update(teleportFadeDuration / 2)
	if fx, fy := m.renderPosition(); fx != 1 || fy != 2 {
		t.Fatalf("render while fading out = (%v, %v), want (1, 2)", fx, fy)
	}
	if a := m.renderAlpha(); a == 0 || a == 255 {
		t.Fatalf("alpha mid fade-out = %d, want between 0 and 255", a)
	}

	m.update(teleportFadeDuration / 2)
	if fx, fy := m.renderPosition(); fx != 5 || fy != 5 {
		t.Fatalf("render at destination = (%v, %v), want (5, 5)", fx, fy)
	}
	if a := m.renderAlpha(); a != 0 {
		t.Fatalf("alpha at destination swap = %d, want 0", a)
	}

	m.update(teleportFadeDuration / 2)
	if fx, fy := m.renderPosition(); fx != 5 || fy != 5 {
		t.Fatalf("render while fading in = (%v, %v), want (5, 5)", fx, fy)
	}
	if a := m.renderAlpha(); a == 0 || a == 255 {
		t.Fatalf("alpha mid fade-in = %d, want between 0 and 255", a)
	}

	m.update(teleportFadeDuration / 2)
	if m.teleporting {
		t.Fatal("teleport fade still running after its duration")
	}
	if a := m.renderAlpha(); a != 255 {
		t.Fatalf("alpha after teleport = %d, want 255", a)
	}
}
