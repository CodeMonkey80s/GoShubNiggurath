package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func newFrenzyTestGame(t *testing.T, grid []string) (*Game, *Player) {
	t.Helper()

	player := &Player{
		X: 2, Y: 2, HP: 5, MaxHP: 5, AP: 3, MaxAP: 3,
		Abilities: [abilityCount]bool{abilityFrenzy: true},
		speed:     moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	return g, player
}

func TestFrenzyKeyDamagesAllEightNeighboursAndSpendsAP(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, player := newFrenzyTestGame(t, grid)
	def := config.Monster{Glyph: "B", HP: 3, Speed: 0}
	north := g.spawnMonster(def, 2, 1)
	south := g.spawnMonster(def, 2, 3)
	west := g.spawnMonster(def, 1, 2)
	east := g.spawnMonster(def, 3, 2)
	northwest := g.spawnMonster(def, 1, 1)
	northeast := g.spawnMonster(def, 3, 1)
	southwest := g.spawnMonster(def, 1, 3)
	southeast := g.spawnMonster(def, 3, 3)

	if g.handleKey(sdl.Keycode(abilityKey(abilityFrenzy))) {
		t.Fatal("frenzy key reported quit")
	}

	if player.AP != 1 || g.turn != 1 {
		t.Fatalf("AP = %d, turn = %d; want 1, 1", player.AP, g.turn)
	}
	if player.X != 2 || player.Y != 2 {
		t.Fatalf("player moved to (%d, %d), want (2, 2)", player.X, player.Y)
	}
	for _, m := range []*monster{north, south, west, east, northwest, northeast, southwest, southeast} {
		if m.hp != 2 {
			t.Errorf("monster at (%d, %d) HP = %d, want 2", m.x, m.y, m.hp)
		}
	}
	if len(g.frenzies) != 1 {
		t.Fatalf("frenzy bursts = %d, want 1", len(g.frenzies))
	}
	if f := g.frenzies[0]; f.x != 2 || f.y != 2 {
		t.Fatalf("frenzy burst centred at (%d, %d), want (2, 2)", f.x, f.y)
	}
}

func TestFrenzyExecutesStunnedAndConfusedMonsters(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, _ := newFrenzyTestGame(t, grid)
	def := config.Monster{Glyph: "B", HP: 5, Speed: 0}
	stunned := g.spawnMonster(def, 2, 1)
	confused := g.spawnMonster(def, 2, 3)
	normal := g.spawnMonster(def, 1, 2)
	stunned.stunnedTurns = stompStunTurns
	confused.confuse()

	g.frenzyPlayer()

	if !stunned.dead {
		t.Fatal("stunned monster was not executed")
	}
	if !confused.dead {
		t.Fatal("confused monster was not executed")
	}
	if normal.dead || normal.hp != 4 {
		t.Fatalf("normal monster: dead=%v hp=%d, want alive at 4", normal.dead, normal.hp)
	}
	if len(g.monsters) != 1 {
		t.Fatalf("monsters = %d, want 1 (only the normal monster)", len(g.monsters))
	}
}

func TestFrenzyExecutionLeavesBloaterAcid(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, _ := newFrenzyTestGame(t, grid)
	bloater := g.spawnMonster(config.Monster{Glyph: "B", Name: bloaterName, HP: 5, Speed: 0}, 2, 1)
	bloater.stunnedTurns = stompStunTurns

	g.frenzyPlayer()

	if !bloater.dead {
		t.Fatal("stunned Bloater was not executed")
	}
	if !g.isAcid(2, 1) {
		t.Fatal("executed Bloater did not leave acid on its tile")
	}
}

func TestFrenzyKillsAllNeighboursSafely(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, _ := newFrenzyTestGame(t, grid)
	def := config.Monster{Glyph: "B", HP: 1, Speed: 0}
	var cells []pos
	for _, d := range surroundSteps {
		cell := pos{x: 2 + d.x, y: 2 + d.y}
		cells = append(cells, cell)
		g.spawnMonster(def, cell.x, cell.y)
	}

	g.frenzyPlayer()

	if len(g.monsters) != 0 {
		t.Fatalf("monsters = %d after lethal frenzy, want 0", len(g.monsters))
	}
	for _, cell := range cells {
		if !g.hasCorpse(cell.x, cell.y) {
			t.Errorf("missing corpse at (%d, %d)", cell.x, cell.y)
		}
	}
}

func TestFrenzyRequiresAbilityPointAndEnabledAbility(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, player := newFrenzyTestGame(t, grid)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 0}, 2, 1)

	player.AP = 0
	g.frenzyPlayer()
	if m.hp != 3 || len(g.frenzies) != 0 || g.turn != 0 {
		t.Fatalf("frenzy succeeded without AP: HP=%d bursts=%d turn=%d",
			m.hp, len(g.frenzies), g.turn)
	}

	player.AP = 1
	g.frenzyPlayer()
	if m.hp != 3 || len(g.frenzies) != 0 || g.turn != 0 {
		t.Fatalf("frenzy succeeded with 1 AP: HP=%d bursts=%d turn=%d",
			m.hp, len(g.frenzies), g.turn)
	}

	player.AP = 3
	player.Abilities[abilityFrenzy] = false
	g.frenzyPlayer()
	if m.hp != 3 || len(g.frenzies) != 0 || g.turn != 0 {
		t.Fatalf("disabled frenzy succeeded: HP=%d bursts=%d turn=%d",
			m.hp, len(g.frenzies), g.turn)
	}
}

func TestFrenzyBurstAnimationExpires(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#...#",
		"#...#",
		"#####",
	}
	g, _ := newFrenzyTestGame(t, grid)

	g.frenzyPlayer()
	if len(g.frenzies) != 1 {
		t.Fatalf("frenzy bursts = %d after cast, want 1", len(g.frenzies))
	}
	g.update(frenzyExtendDuration)
	if len(g.frenzies) != 1 {
		t.Fatalf("frenzy bursts = %d while extending, want 1", len(g.frenzies))
	}
	g.update(frenzyFadeDuration)
	if len(g.frenzies) != 0 {
		t.Fatalf("frenzy bursts = %d after animation expired, want 0", len(g.frenzies))
	}
}
