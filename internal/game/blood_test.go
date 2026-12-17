package game

import (
	"testing"

	"lab47v1/internal/config"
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
		bloody:     make(map[pos]bool),
		corpses:    make(map[pos]int),
	}
}

func TestAttackMonsterAtOneHPBloodiesCurrentTileAndTurnsRed(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 2, Speed: 100}, 3, 2)

	g.attackMonster(m)
	if m.hp != 1 {
		t.Fatalf("hp = %d, want 1", m.hp)
	}
	if !g.isBloody(3, 2) {
		t.Fatal("monster's tile was not splashed with blood")
	}
	for _, d := range cardinalSteps {
		if g.isBloody(3+d.x, 2+d.y) {
			t.Fatalf("neighbour (%d, %d) should not be bloodied on 1 HP hit", 3+d.x, 2+d.y)
		}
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

func TestKilledMonsterLeavesCorpseAndBloodCross(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)

	g.attackMonster(m)

	if g.monsterAt(3, 2) != nil {
		t.Fatal("dead monster still occupies its cell")
	}
	if !g.hasCorpse(3, 2) {
		t.Fatal("dead monster did not leave a corpse flag")
	}
	if !g.isBloody(3, 2) {
		t.Fatal("corpse tile is not bloody")
	}
	for _, d := range cardinalSteps {
		if !g.isBloody(3+d.x, 2+d.y) {
			t.Fatalf("neighbour (%d, %d) not bloodied on death", 3+d.x, 2+d.y)
		}
	}
}

func TestBloodDisabledSkipsSplashesAndBloodiedState(t *testing.T) {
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
		t.Fatal("monster should not be bloodied when blood is disabled")
	}
	if g.isBloody(3, 2) {
		t.Fatal("monster tile was bloodied when blood is disabled")
	}

	g.attackMonster(m)
	if !g.hasCorpse(3, 2) {
		t.Fatal("dead monster should still leave a corpse")
	}
	if g.isBloody(3, 2) {
		t.Fatal("corpse tile was bloodied when blood is disabled")
	}
	for _, d := range defaultBloodSplashDirections {
		if g.isBloody(3+d.x, 2+d.y) {
			t.Fatalf("neighbour (%d, %d) was bloodied when blood is disabled", 3+d.x, 2+d.y)
		}
	}

	g.attackPlayer(nil)
	if player.HP != 0 {
		t.Fatalf("player HP = %d, want 0", player.HP)
	}
	if player.bloodiedUntil != 0 || g.isBloodied(player.bloodiedUntil) {
		t.Fatal("player should not be bloodied when blood is disabled")
	}
	if g.isBloody(2, 2) {
		t.Fatal("player tile was bloodied when blood is disabled")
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

func TestBloodSplashEmptyDisablesNeighbours(t *testing.T) {
	offsets, invalid := parseBloodSplash("")
	if len(invalid) != 0 || offsets == nil || len(offsets) != 0 {
		t.Fatalf("parse empty = %+v, invalid %q; want non-nil empty offsets", offsets, string(invalid))
	}

	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	g.bloodSplash = offsets
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)
	g.attackMonster(m)

	if !g.isBloody(3, 2) {
		t.Fatal("corpse tile is not bloody")
	}
	for _, d := range defaultBloodSplashDirections {
		if g.isBloody(3+d.x, 2+d.y) {
			t.Fatalf("neighbour (%d, %d) bloodied with empty blood_splash", 3+d.x, 2+d.y)
		}
	}
}

func TestBloodSplashDirectionsConfigurable(t *testing.T) {
	offsets, invalid := parseBloodSplash("ns, x")
	if len(invalid) != 1 || invalid[0] != 'X' {
		t.Fatalf("invalid = %q, want [X]", string(invalid))
	}
	for _, d := range offsets {
		if d != (pos{x: 0, y: -1}) && d != (pos{x: 0, y: 1}) {
			t.Fatalf("unexpected offset %+v", d)
		}
	}
	if len(offsets) != 2 {
		t.Fatalf("offsets = %+v, want north and south", offsets)
	}

	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	g.bloodSplash = offsets
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 1, Speed: 100}, 3, 2)
	g.attackMonster(m)

	if !g.isBloody(3, 2) {
		t.Fatal("corpse tile is not bloody")
	}
	if !g.isBloody(3, 1) || !g.isBloody(3, 3) {
		t.Fatal("configured north/south neighbours were not bloodied")
	}
	if g.isBloody(2, 2) || g.isBloody(4, 2) {
		t.Fatal("unconfigured east/west neighbours were bloodied")
	}
}

func TestPlayerDeathUsesConfiguredBloodSplashDirections(t *testing.T) {
	player := &Player{X: 2, Y: 2, HP: 1}
	g := newBloodTestGame(t, player)
	g.turn = 1
	offsets, invalid := parseBloodSplash("NS")
	if len(invalid) != 0 {
		t.Fatalf("unexpected invalid directions: %q", string(invalid))
	}
	g.bloodSplash = offsets

	g.attackPlayer(nil)
	if player.HP != 0 || g.scene != sceneDeath {
		t.Fatalf("player HP = %d, scene = %v; want 0 and sceneDeath", player.HP, g.scene)
	}
	if !g.isBloody(2, 2) {
		t.Fatal("player's tile is not bloody on death")
	}
	if !g.isBloody(2, 1) || !g.isBloody(2, 3) {
		t.Fatal("configured north/south neighbours were not bloodied on player death")
	}
	if g.isBloody(1, 2) || g.isBloody(3, 2) {
		t.Fatal("unconfigured east/west neighbours were bloodied on player death")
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

func TestPlayerHitBloodiesTileAndTurnsRedForThreeTurns(t *testing.T) {
	player := &Player{X: 2, Y: 2, HP: 5}
	g := newBloodTestGame(t, player)
	g.turn = 1

	g.attackPlayer(nil)
	if player.HP != 4 {
		t.Fatalf("HP = %d, want 4", player.HP)
	}
	if !g.isBloody(2, 2) {
		t.Fatal("player's tile was not splashed with blood")
	}
	for _, d := range cardinalSteps {
		if g.isBloody(2+d.x, 2+d.y) {
			t.Fatalf("neighbour (%d, %d) should not be bloodied by player hit", 2+d.x, 2+d.y)
		}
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

func TestCorpsePileBrightensGlyphWhenBloodDisabled(t *testing.T) {
	g := newBloodTestGame(t, &Player{X: 1, Y: 3})
	g.bloodDisabled = true
	g.placeCorpse(3, 2)

	fg, singleBg := g.corpseColors(3, 2)
	if fg != g.bloodDimColor() {
		t.Fatalf("single corpse fg = %+v, want dim blood", fg)
	}
	g.placeCorpse(3, 2)
	fg, pileBg := g.corpseColors(3, 2)
	if fg != g.bloodBrightColor() {
		t.Fatalf("corpse pile fg = %+v, want bright blood", fg)
	}
	if pileBg != singleBg {
		t.Fatalf("corpse pile bg = %+v, want same background as single corpse %+v", pileBg, singleBg)
	}
}
