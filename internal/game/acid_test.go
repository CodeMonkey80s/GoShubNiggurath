package game

import (
	"math/rand"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func newAcidTestGame(t *testing.T, grid []string, px, py int) (*Game, *Player) {
	t.Helper()

	player := &Player{
		X: px, Y: py, HP: 3, MaxHP: 5, AP: 3, MaxAP: 3,
		Abilities: [abilityCount]bool{abilityBleat: true, abilityTeleport: true},
		speed:     moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := &Game{
		tiles:      testTiles(t),
		gameMap:    &config.Map{Name: "acid-test", Grid: grid},
		player:     player,
		rng:        rand.New(rand.NewSource(1)),
		monsterPos: make(map[pos]*monster),
		scene:      scenePlaying,
	}
	return g, player
}

func TestBloaterHitLeavesAcidForFourteenTurnsWithoutStacking(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	bloater := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 3, Speed: 0}, 3, 1)

	g.attackMonster(bloater)
	if !g.isAcid(3, 1) {
		t.Fatal("Bloater hit did not leave acid on its tile")
	}
	if len(g.acid) != 1 {
		t.Fatalf("acid pools = %d, want 1", len(g.acid))
	}
	if got := g.acid[pos{x: 3, y: 1}]; got != 1+acidTurns {
		t.Fatalf("acid expires on turn %d, want %d", got, 1+acidTurns)
	}
	for turn := 1; turn < 1+acidTurns; turn++ {
		g.turn = turn
		if !g.isAcid(3, 1) {
			t.Fatalf("acid gone on turn %d, want it to last %d turns", turn, acidTurns)
		}
	}
	g.turn = 1 + acidTurns
	if g.isAcid(3, 1) {
		t.Fatalf("acid still present on turn %d, want it expired", g.turn)
	}

	// A second hit refreshes the same pool instead of stacking another one.
	g.turn = 2
	g.attackMonster(bloater)
	if len(g.acid) != 1 {
		t.Fatalf("acid pools after second hit = %d, want 1", len(g.acid))
	}
	if got := g.acid[pos{x: 3, y: 1}]; got != 3+acidTurns {
		t.Fatalf("refreshed acid expires on turn %d, want %d", got, 3+acidTurns)
	}
}

func TestAdvanceTurnPrunesExpiredAcid(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	g.placeAcid(2, 1, 0)
	g.turn = acidTurns - 1

	g.advanceTurn()
	if len(g.acid) != 0 {
		t.Fatalf("acid pools after expiry = %d, want 0", len(g.acid))
	}
}

func TestBloaterKillingBlowLeavesCorpseAndAcid(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	bloater := g.spawnMonster(config.Monster{Glyph: "B", Name: "Bloater", HP: 1, Speed: 0}, 3, 1)

	g.attackMonster(bloater)
	if !g.hasCorpse(3, 1) {
		t.Fatal("Bloater did not leave a corpse")
	}
	if !g.isAcid(3, 1) {
		t.Fatal("Bloater killing blow did not leave acid")
	}
}

func TestNonBloaterHitDoesNotLeaveAcid(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	zombie := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 0}, 3, 1)

	g.attackMonster(zombie)
	if g.isAcid(3, 1) || len(g.acid) != 0 {
		t.Fatal("non-Bloater hit left acid")
	}
}

func TestPlayerEnteringAcidTakesDamageAndRemovesPool(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	g.placeAcid(2, 1, 0)

	g.movePlayer(1, 0)
	if player.HP != 2 {
		t.Fatalf("HP = %d after entering acid, want 2", player.HP)
	}
	if player.X != 2 || player.Y != 1 {
		t.Fatalf("player position = (%d, %d), want (2, 1)", player.X, player.Y)
	}
	if g.isAcid(2, 1) {
		t.Fatal("acid was not removed after damaging the player")
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}

	g.movePlayer(-1, 0)
	g.movePlayer(1, 0)
	if player.HP != 2 {
		t.Fatalf("HP = %d after re-entering cleared tile, want 2", player.HP)
	}
}

func TestLethalAcidDoesNotAdvanceTurn(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	player.HP = 1
	g.placeAcid(2, 1, 0)

	g.movePlayer(1, 0)
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want sceneDeath", g.scene)
	}
	if g.turn != 0 {
		t.Fatalf("turn = %d, want 0 after lethal acid", g.turn)
	}
}

func TestMonstersAreUnaffectedByAcidAndDoNotRemoveIt(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 3, 1)
	zombie := g.spawnMonster(config.Monster{Glyph: "Z", Name: "Zombie", HP: 2, Speed: 100}, 1, 1)
	g.placeAcid(2, 1, 0)

	g.actMonster(zombie)
	if zombie.x != 2 || zombie.y != 1 {
		t.Fatalf("zombie position = (%d, %d), want (2, 1)", zombie.x, zombie.y)
	}
	if zombie.hp != 2 {
		t.Fatalf("zombie HP = %d, want 2", zombie.hp)
	}
	if !g.isAcid(2, 1) {
		t.Fatal("monster walking over acid removed it")
	}
	if player.HP != 3 {
		t.Fatalf("player HP = %d, want 3", player.HP)
	}
}

func TestTeleportingIntoAcidDamagesPlayerAndRemovesPool(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	player.facing = pos{x: 1, y: 0}
	g.placeAcid(3, 1, 0)

	g.teleportPlayer()
	if player.X != 3 || player.Y != 1 {
		t.Fatalf("player position = (%d, %d), want (3, 1)", player.X, player.Y)
	}
	if player.HP != 2 {
		t.Fatalf("HP = %d after teleporting into acid, want 2", player.HP)
	}
	if g.isAcid(3, 1) {
		t.Fatal("acid was not removed after teleport damage")
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
}

func TestTeleportingOntoBloaterLeavesAndTriggersAcid(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	player.facing = pos{x: 1, y: 0}
	g.spawnMonster(config.Monster{Glyph: "B", Name: bloaterName, HP: 5, Speed: 0}, 3, 1)

	g.teleportPlayer()
	if player.HP != 2 {
		t.Fatalf("HP = %d after teleporting onto a Bloater, want 2", player.HP)
	}
	if g.isAcid(3, 1) {
		t.Fatal("acid left by landing Bloater was not consumed by teleport damage")
	}
}

func TestBleatClearsOnlyAcidOnBeamPath(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#########",
		"#.......#",
		"#...#...#",
		"#.......#",
		"#########",
	}, 2, 2)
	onPlayer := pos{x: 2, y: 2}
	onBeam := pos{x: 3, y: 2}
	perpendicular := pos{x: 3, y: 1}
	behindWall := pos{x: 5, y: 2}
	for _, p := range []pos{onPlayer, onBeam, perpendicular, behindWall} {
		g.placeAcid(p.x, p.y, 0)
	}

	player.facing = pos{x: 1, y: 0}
	g.handleKey(sdl.Keycode(abilityKey(abilityBleat)))
	if player.X != 2 || player.Y != 2 {
		t.Fatalf("player moved to (%d, %d) instead of casting bleat", player.X, player.Y)
	}
	if g.isAcid(onBeam.x, onBeam.y) {
		t.Fatal("bleat did not clear acid on its beam path")
	}
	for _, p := range []pos{onPlayer, perpendicular, behindWall} {
		if !g.isAcid(p.x, p.y) {
			t.Fatalf("bleat cleared acid off its beam path at (%d, %d)", p.x, p.y)
		}
	}
}

func TestCorpseOnAcidUsesAcidColorForSingleAndPile(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	g.placeAcid(3, 1, 0)
	g.placeCorpse(3, 1)
	fg, _ := g.corpseColors(3, 1)
	if fg != colorAcid {
		t.Fatalf("single corpse on acid fg = %+v, want acid color", fg)
	}
	g.placeCorpse(3, 1)
	fg, _ = g.corpseColors(3, 1)
	if fg != colorAcid {
		t.Fatalf("corpse pile on acid fg = %+v, want acid color", fg)
	}
}
