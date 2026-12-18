package game

import (
	"testing"
	"time"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestCausticAwaitsSevenTurnsThenWanders(t *testing.T) {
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
		"###############",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 11, 4)

	if g.hasLineOfSight(m.x, m.y, player.X, player.Y) {
		t.Fatal("test setup: Caustic should not see the player")
	}

	g.turn = causticAwaitTurns - 1
	g.actMonster(m)
	if m.hasTarget || m.animating || m.x != 11 || m.y != 4 {
		t.Fatalf("Caustic acted before %d turns elapsed: target=%+v animating=%v pos=(%d,%d)",
			causticAwaitTurns, m.target, m.animating, m.x, m.y)
	}

	g.turn = causticAwaitTurns
	g.actMonster(m)
	if !m.hasTarget {
		t.Fatal("Caustic did not pick a wander target after waiting")
	}
	if m.x == 11 && m.y == 4 {
		t.Fatalf("Caustic did not start moving toward %+v", m.target)
	}
	if abs(m.target.x-11) > causticWanderRadius || abs(m.target.y-4) > causticWanderRadius {
		t.Fatalf("wander target %+v outside radius %d", m.target, causticWanderRadius)
	}
}

func TestCausticApproachesAndShootsFromFiveTiles(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 13, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 1, 1)

	// Too far to shoot: it closes one tile and does not fire.
	g.actMonster(m)
	if m.x != 2 || m.y != 1 {
		t.Fatalf("Caustic moved to (%d,%d), want (2,1)", m.x, m.y)
	}
	if len(g.projectiles) != 0 || player.HP != 3 {
		t.Fatalf("Caustic fired from distance 12: projectiles=%d HP=%d", len(g.projectiles), player.HP)
	}

	// Place it six tiles away: it takes one step to exactly five tiles.
	m.x, m.y = 7, 1
	g.monsterPos = map[pos]*monster{{x: 7, y: 1}: m}
	g.actMonster(m)
	if m.x != 8 || m.y != 1 {
		t.Fatalf("Caustic moved to (%d,%d), want (8,1) five tiles from player", m.x, m.y)
	}
	if len(g.projectiles) != 0 {
		t.Fatalf("Caustic fired while still moving into position: %d projectiles", len(g.projectiles))
	}

	// At five tiles it fires and deals exactly 1 damage.
	g.turn = 1
	g.actMonster(m)
	if m.x != 8 || m.y != 1 {
		t.Fatalf("Caustic moved to (%d,%d) at shot range", m.x, m.y)
	}
	if player.HP != 2 {
		t.Fatalf("player HP = %d after projectile hit, want 2", player.HP)
	}
	if len(g.projectiles) != 1 {
		t.Fatalf("projectiles = %d after shot, want 1", len(g.projectiles))
	}
	p := g.projectiles[0]
	if p.fromX != 8 || p.fromY != 1 || p.toX != 13 || p.toY != 1 {
		t.Fatalf("projectile = (%d,%d)->(%d,%d), want (8,1)->(13,1)", p.fromX, p.fromY, p.toX, p.toY)
	}
}

func TestCausticProjectileCooldownIsFourTurns(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 13, Y: 1, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 8, 1)

	g.turn = 10
	g.actMonster(m)
	if player.HP != 4 || len(g.projectiles) != 1 {
		t.Fatalf("first shot: HP=%d projectiles=%d, want 4 and 1", player.HP, len(g.projectiles))
	}

	for _, turn := range []int{11, 12, 13} {
		g.turn = turn
		g.actMonster(m)
	}
	if player.HP != 4 || len(g.projectiles) != 1 {
		t.Fatalf("Caustic fired again before 4 turns: HP=%d projectiles=%d", player.HP, len(g.projectiles))
	}

	g.turn = 14
	g.actMonster(m)
	if player.HP != 3 || len(g.projectiles) != 2 {
		t.Fatalf("after cooldown: HP=%d projectiles=%d, want 3 and 2", player.HP, len(g.projectiles))
	}
}

func TestCausticDoesNotRetreatWhenPlayerApproaches(t *testing.T) {
	grid := []string{
		"########",
		"#......#",
		"########",
	}
	player := &Player{X: 6, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 4, 1)

	g.actMonster(m)
	if m.x != 4 || m.y != 1 {
		t.Fatalf("Caustic retreated to (%d,%d) when player was adjacent", m.x, m.y)
	}
	if player.HP != 2 {
		t.Fatalf("player HP = %d adjacent to Caustic, want 2", player.HP)
	}
}

func TestCausticOnlyShootsAlongCardinalDirections(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#.....#",
		"#.....#",
		"#######",
	}
	player := &Player{X: 4, Y: 3, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 3, 2)

	// Diagonally adjacent and within range, but not on the player's row or
	// column: it must align before firing.
	g.actMonster(m)
	if m.x == 3 && m.y == 2 {
		t.Fatalf("Caustic did not move to align with player")
	}
	if len(g.projectiles) != 0 || player.HP != 3 {
		t.Fatalf("Caustic fired diagonally: projectiles=%d HP=%d", len(g.projectiles), player.HP)
	}
	if m.x != player.X && m.y != player.Y {
		t.Fatalf("Caustic at (%d,%d) is still not aligned with player (%d,%d)", m.x, m.y, player.X, player.Y)
	}

	g.actMonster(m)
	if player.HP != 2 || len(g.projectiles) != 1 {
		t.Fatalf("aligned Caustic did not shoot: HP=%d projectiles=%d", player.HP, len(g.projectiles))
	}
	p := g.projectiles[0]
	if p.fromX != p.toX && p.fromY != p.toY {
		t.Fatalf("projectile not cardinal: (%d,%d)->(%d,%d)", p.fromX, p.fromY, p.toX, p.toY)
	}
}

func TestCausticProjectileHitsOtherMonster(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 6, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	caustic := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 1, 1)
	blocker := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 1, Speed: 100}, 3, 1)

	g.actMonster(caustic)
	if g.monsterAt(3, 1) != nil {
		t.Fatal("projectile did not kill the blocking monster")
	}
	if g.monsterAt(1, 1) != caustic {
		t.Fatal("Caustic disappeared after firing")
	}
	if !g.hasCorpse(blocker.x, blocker.y) {
		t.Fatalf("no corpse left at (%d,%d)", blocker.x, blocker.y)
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d, want 3 when monster blocked the shot", player.HP)
	}
	if len(g.projectiles) != 1 || g.projectiles[0].toX != 3 || g.projectiles[0].toY != 1 {
		t.Fatalf("projectile did not stop on the blocking monster: %+v", g.projectiles)
	}
}

func TestProjectileAnimationInterpolatesAndExpires(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	g := newAITestGame(t, grid, &Player{X: 1, Y: 1})
	p := newProjectile(pos{x: 1, y: 1}, pos{x: 4, y: 1}, colorWhite)
	g.projectiles = []*projectile{p}

	if fx, fy := p.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render at start = (%v,%v), want (1,1)", fx, fy)
	}
	g.update(causticProjectileDuration / 2)
	if len(g.projectiles) != 1 {
		t.Fatal("projectile expired halfway through its animation")
	}
	fx, fy := p.renderPosition()
	if !nearlyEqual(fx, 2.5) || fy != 1 {
		t.Fatalf("render at half = (%v,%v), want (2.5,1)", fx, fy)
	}
	g.update(causticProjectileDuration/2 + time.Millisecond)
	if len(g.projectiles) != 0 {
		t.Fatalf("projectile still alive after animation: %d", len(g.projectiles))
	}
}
