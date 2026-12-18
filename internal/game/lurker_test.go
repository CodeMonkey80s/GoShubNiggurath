package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func lurkerDef() config.Monster {
	return config.Monster{Glyph: "L", Name: lurkerName, HP: 2, Speed: 100}
}

func TestLurkerDisappearsAfterFourTurns(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	g.turn = 10
	m := g.spawnMonster(lurkerDef(), 3, 1)

	for _, turn := range []int{10, 11, 12, 13} {
		g.turn = turn
		if !g.monsterVisible(m) {
			t.Fatalf("Lurker hidden on turn %d, want visible for four full turns after spawn", turn)
		}
	}
	g.turn = 14
	if g.monsterVisible(m) {
		t.Fatal("Lurker still visible after four full turns")
	}
}

func TestLurkerShowsOnlyDuringAttackAnimation(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 2, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(lurkerDef(), 1, 1)
	m.spawnTurn = -10
	if g.monsterVisible(m) {
		t.Fatal("test setup: Lurker should be hidden")
	}

	g.actMonster(m)
	if player.HP != 2 {
		t.Fatalf("player HP = %d after hidden Lurker attack, want 2", player.HP)
	}
	if !m.bumping {
		t.Fatal("Lurker attack did not start its bump animation")
	}
	if !g.monsterVisible(m) {
		t.Fatal("Lurker should be visible during its attack animation")
	}
	if m.lastAttackDir != (pos{x: -1, y: 0}) {
		t.Fatalf("lastAttackDir = %+v, want (-1, 0)", m.lastAttackDir)
	}

	m.update(bumpDuration)
	if m.bumping {
		t.Fatal("bump animation still active after its duration")
	}
	if g.monsterVisible(m) {
		t.Fatal("Lurker should be hidden again after its attack animation")
	}
}

func TestStompRevealsLurkerWhileStunned(t *testing.T) {
	g, player := newStompTestGame(t)
	m := g.spawnMonster(lurkerDef(), 2, 1)
	m.spawnTurn = -10
	if g.monsterVisible(m) {
		t.Fatal("test setup: Lurker should be hidden")
	}

	g.stompPlayer()
	if !m.stunned() {
		t.Fatal("Stomp did not stun the Lurker")
	}
	if !g.monsterVisible(m) {
		t.Fatal("stunned Lurker should be visible")
	}

	for range stompStunTurns - 1 {
		g.advanceTurn()
	}
	if m.stunned() {
		t.Fatal("Lurker is still stunned after six turns")
	}
	if g.monsterVisible(m) {
		t.Fatal("Lurker should disappear again once Stomp wears off")
	}
	if player.HP != 5 {
		t.Fatalf("player HP = %d, want 5", player.HP)
	}
}

func TestLurkerRepositionsToDifferentSideAfterAttack(t *testing.T) {
	grid := []string{
		".......",
		".......",
		".......",
		".......",
		".......",
		".......",
		".......",
	}
	player := &Player{X: 3, Y: 3, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(lurkerDef(), 3, 2)
	m.spawnTurn = -10
	initialDir := pos{x: 0, y: -1}

	g.actMonster(m)
	if player.HP != 4 {
		t.Fatalf("player HP = %d after first attack, want 4", player.HP)
	}
	if m.lastAttackDir != initialDir {
		t.Fatalf("lastAttackDir = %+v, want %+v", m.lastAttackDir, initialDir)
	}
	if !m.repositioning {
		t.Fatal("Lurker did not start repositioning after attacking")
	}

	for range 20 {
		g.actMonster(m)
		if player.HP == 4 {
			continue
		}
		if player.HP != 3 {
			t.Fatalf("player HP = %d after second attack, want 3", player.HP)
		}
		attackDir := pos{x: player.X - m.x, y: player.Y - m.y}
		if attackDir == initialDir {
			t.Fatalf("Lurker attacked again from the same side %+v", attackDir)
		}
		return
	}
	t.Fatal("Lurker did not attack from a new side within 20 actions")
}

func TestLurkerFallsBackToSameSideWhenNoAlternatePath(t *testing.T) {
	grid := []string{
		"#####",
		"##.##",
		"#...#",
		"##.##",
		"#####",
	}
	player := &Player{X: 2, Y: 2, HP: 5}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(lurkerDef(), 1, 2)
	m.spawnTurn = -10

	g.actMonster(m)
	if player.HP != 4 {
		t.Fatalf("player HP = %d after first attack, want 4", player.HP)
	}
	g.actMonster(m)
	if player.HP != 3 {
		t.Fatalf("player HP = %d after fallback attack, want 3", player.HP)
	}
}
