package game

import "testing"

func TestSloughRecoilsWhenHitToHalfHealth(t *testing.T) {
	grid := []string{
		"#######",
		"#.....#",
		"#######",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(sloughDef(), 3, 1)

	g.attackMonster(m)
	if m.hp != 1 {
		t.Fatalf("Slough HP = %d after hit, want 1", m.hp)
	}
	if m.recoilTurns != sloughRecoilTurns {
		t.Fatalf("recoil turns = %d, want %d", m.recoilTurns, sloughRecoilTurns)
	}
}

func TestSloughRecoilRetreatsThenReengages(t *testing.T) {
	grid := []string{
		"###################",
		"#.................#",
		"###################",
	}
	player := &Player{X: 1, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(sloughDef(), 2, 1)

	g.attackMonster(m)
	m.pursuing = true
	m.hasTarget = true
	m.target = pos{x: player.X, y: player.Y}

	for i := range sloughRecoilTurns {
		before := abs(m.x-player.X) + abs(m.y-player.Y)
		g.actMonster(m)
		after := abs(m.x-player.X) + abs(m.y-player.Y)
		if after <= before {
			t.Fatalf("recoil action %d distance = %d, want greater than %d", i+1, after, before)
		}
		if player.HP != 3 {
			t.Fatalf("recoiling Slough damaged player on action %d: HP = %d", i+1, player.HP)
		}
	}
	if m.hp != 1 {
		t.Fatalf("Slough HP after recoil = %d, want 1", m.hp)
	}
	if m.recoilTurns != 0 {
		t.Fatalf("recoil turns after retreat = %d, want 0", m.recoilTurns)
	}
	if m.pursuing || m.hasTarget {
		t.Fatalf("Slough retained pursuit state after recoil: pursuing=%v hasTarget=%v", m.pursuing, m.hasTarget)
	}

	before := abs(m.x-player.X) + abs(m.y-player.Y)
	g.actMonster(m)
	after := abs(m.x-player.X) + abs(m.y-player.Y)
	if after >= before {
		t.Fatalf("Slough distance after recoil = %d, want it to close in from %d", after, before)
	}
	if m.recoilTurns != 0 {
		t.Fatalf("recoil re-triggered without a new hit: turns = %d", m.recoilTurns)
	}
}

func TestSloughCorneredRecoilResumesAttack(t *testing.T) {
	grid := []string{
		"####",
		"#..#",
		"####",
	}
	player := &Player{X: 2, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(sloughDef(), 1, 1)
	m.hp = 1
	m.recoilTurns = sloughRecoilTurns
	m.pursuing = true

	g.actMonster(m)
	if m.recoilTurns != 0 {
		t.Fatalf("cornered Slough recoil turns = %d, want 0", m.recoilTurns)
	}
	if m.x != 1 || m.y != 1 {
		t.Fatalf("cornered Slough moved to (%d,%d), want (1,1)", m.x, m.y)
	}
	if player.HP != 2 {
		t.Fatalf("player HP = %d, want 2 after cornered Slough attack", player.HP)
	}
}
