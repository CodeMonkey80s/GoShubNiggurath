package game

import (
	"testing"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func newBloodTestGame(t *testing.T, player *Player) *Game {
	t.Helper()
	return &Game{
		tiles: testTiles(t),
		gameMap: &config.Map{
			Name: "blood-test",
			Grid: []string{
				"#######",
				"#.....#",
				"#.....#",
				"#.....#",
				"#######",
			},
		},
		player:     player,
		monsterPos: make(map[pos]*monster),
		corpses:    make(map[pos]int),
	}
}

func TestAttackMonsterAtOneHPTurnsRed(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 2, Speed: 100}, 3, 2)

	g.attackMonster(m)
	if m.hp != 1 {
		t.Fatalf("hp = %d, want 1", m.hp)
	}
	if m.bloodiedUntil != g.turn+1+bloodiedTurns {
		t.Fatalf("bloodiedUntil = %d, want %d", m.bloodiedUntil, g.turn+1+bloodiedTurns)
	}

	for turn := 1; turn <= bloodiedTurns; turn++ {
		g.turn = turn
		if !g.isBloodied(m.bloodiedUntil) {
			t.Fatalf("monster not red on turn %d", turn)
		}
	}
	g.turn = bloodiedTurns + 1
	if g.isBloodied(m.bloodiedUntil) {
		t.Fatalf("monster still red on turn %d", g.turn)
	}
}

func TestKilledMonsterLeavesCorpse(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)

	g.attackMonster(m)

	if g.monsterAt(3, 2) != nil {
		t.Fatal("dead monster still occupies its cell")
	}
	if !g.hasCorpse(3, 2) {
		t.Fatal("dead monster did not leave a corpse")
	}
}

func TestBloodDisabledSkipsBloodiedStateAndKeepsCorpseTileBackground(t *testing.T) {
	player := &Player{X: 2, Y: 2, HP: 1}
	g := newBloodTestGame(t, player)
	g.bloodDisabled = true
	g.turn = 1

	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 2, Speed: 100}, 3, 2)
	g.attackMonster(m)
	if m.hp != 1 {
		t.Fatalf("hp = %d, want 1", m.hp)
	}
	if m.bloodiedUntil != 0 || g.isBloodied(m.bloodiedUntil) {
		t.Fatal("monster should not be bloodied when blood visuals are disabled")
	}

	g.attackMonster(m)
	if !g.hasCorpse(3, 2) {
		t.Fatal("dead monster should still leave a corpse")
	}
	fg, bg := g.corpseColors(3, 2)
	if fg != g.bloodDimColor() {
		t.Fatalf("corpse fg = %+v, want dim blood", fg)
	}
	if bg != colorBlack {
		t.Fatalf("corpse bg = %+v, want normal tile background", bg)
	}

	g.attackPlayer(nil)
	if player.HP != 0 {
		t.Fatalf("player HP = %d, want 0", player.HP)
	}
	if player.bloodiedUntil != 0 || g.isBloodied(player.bloodiedUntil) {
		t.Fatal("player should not be bloodied when blood visuals are disabled")
	}
}

func TestPlayerAttackBloodiesMonsterForThreeTurnsAfterAdvance(t *testing.T) {
	player := &Player{
		X: 1, Y: 2, HP: 5,
		speed: moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := newBloodTestGame(t, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 2, Speed: 100}, 2, 2)

	g.movePlayer(1, 0)
	if m.hp != 1 {
		t.Fatalf("monster hp = %d, want 1", m.hp)
	}
	firstTurn := g.turn // advanceTurn moved to turn 1
	if firstTurn != 1 {
		t.Fatalf("turn = %d, want 1", firstTurn)
	}
	if m.bloodiedUntil != firstTurn+bloodiedTurns {
		t.Fatalf("monster bloodiedUntil = %d, want %d", m.bloodiedUntil, firstTurn+bloodiedTurns)
	}
	for turn := firstTurn; turn < firstTurn+bloodiedTurns; turn++ {
		g.turn = turn
		if !g.isBloodied(m.bloodiedUntil) {
			t.Fatalf("monster not red on turn %d", turn)
		}
	}
	g.turn = firstTurn + bloodiedTurns
	if g.isBloodied(m.bloodiedUntil) {
		t.Fatalf("monster still red on turn %d", g.turn)
	}
}

func TestPlayerDeathTurnsIntoCorpse(t *testing.T) {
	player := &Player{X: 2, Y: 2, HP: 1, Glyph: '@'}
	g := newBloodTestGame(t, player)

	g.attackPlayer(nil)
	if player.HP != 0 || g.scene != sceneDeath {
		t.Fatalf("player HP = %d, scene = %v; want 0 and sceneDeath", player.HP, g.scene)
	}
	if !player.dead {
		t.Fatal("player was not marked dead")
	}
	if player.Glyph != corpseGlyph {
		t.Fatalf("player glyph = %q, want %q", player.Glyph, corpseGlyph)
	}
	if player.animating || player.bumping || player.teleporting {
		t.Fatal("dead player is still animating")
	}
}

func TestPlayerHitTurnsRedForThreeTurns(t *testing.T) {
	player := &Player{X: 2, Y: 2, HP: 5}
	g := newBloodTestGame(t, player)
	g.turn = 1

	g.attackPlayer(nil)
	if player.HP != 4 {
		t.Fatalf("HP = %d, want 4", player.HP)
	}

	for turn := 1; turn <= bloodiedTurns; turn++ {
		g.turn = turn
		if !g.isBloodied(player.bloodiedUntil) {
			t.Fatalf("player not red on turn %d", turn)
		}
	}
	g.turn = bloodiedTurns + 1
	if g.isBloodied(player.bloodiedUntil) {
		t.Fatalf("player still red on turn %d", g.turn)
	}

	// A second hit resets the timer to three turns from that hit.
	g.turn = 4
	g.attackPlayer(nil)
	for turn := 4; turn < 4+bloodiedTurns; turn++ {
		g.turn = turn
		if !g.isBloodied(player.bloodiedUntil) {
			t.Fatalf("player not red on turn %d after second hit", turn)
		}
	}
	g.turn = 4 + bloodiedTurns
	if g.isBloodied(player.bloodiedUntil) {
		t.Fatalf("player still red on turn %d after second hit", g.turn)
	}
}

func TestCorpsesStackOnSameTileAndTurnBright(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)

	g.attackMonster(m)
	if g.corpseCount(3, 2) != 1 || g.isCorpsePile(3, 2) {
		t.Fatalf("corpse count = %d, pile = %v; want 1, false", g.corpseCount(3, 2), g.isCorpsePile(3, 2))
	}
	fg, bg := g.corpseColors(3, 2)
	if fg != g.bloodDimColor() || bg != g.bloodDimColor() {
		t.Fatalf("single corpse colors = %+v / %+v, want dim glyph on dim background", fg, bg)
	}

	m2 := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)
	g.attackMonster(m2)
	if g.corpseCount(3, 2) != 2 || !g.isCorpsePile(3, 2) {
		t.Fatalf("corpse count = %d, pile = %v; want 2, true", g.corpseCount(3, 2), g.isCorpsePile(3, 2))
	}
	fg, bg = g.corpseColors(3, 2)
	if fg != g.bloodBrightColor() || bg != g.bloodDimColor() {
		t.Fatalf("corpse pile colors = %+v / %+v, want bright glyph on dim background", fg, bg)
	}
}
