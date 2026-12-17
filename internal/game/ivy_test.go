package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

func TestVivariumIvyPlacements(t *testing.T) {
	gameMap, err := config.LoadMap("../../world/maps/04-Vivarium.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	monsters, err := config.LoadMonsters("../../world/configs/monsters.toml")
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	spawns, err := resolveIvySpawns(gameMap, monsters)
	if err != nil {
		t.Fatalf("resolveIvySpawns: %v", err)
	}

	want := map[[2]int]string{
		{14, 6}:  ivyBlueName,
		{34, 6}:  ivyBlueName,
		{13, 7}:  ivyBlueName,
		{21, 16}: ivyBlueName,
		{27, 16}: ivyBlueName,
		{14, 19}: ivyBlueName,
		{34, 19}: ivyBlueName,
		{37, 20}: ivyBlueName,
		{11, 21}: ivyBlueName,
		{21, 6}:  ivyRedName,
		{27, 6}:  ivyRedName,
		{21, 11}: ivyRedName,
		{27, 11}: ivyRedName,
		{12, 16}: ivyRedName,
		{36, 16}: ivyRedName,
	}
	if len(spawns) != len(want) {
		t.Fatalf("Ivy spawns = %d, want %d", len(spawns), len(want))
	}

	g := &Game{gameMap: gameMap, monsterPos: make(map[pos]*monster)}
	g.spawnIvies(spawns)
	if len(g.monsters) != len(want) {
		t.Fatalf("live Ivies = %d, want %d", len(g.monsters), len(want))
	}
	for _, spawn := range spawns {
		at := [2]int{spawn.x, spawn.y}
		wantName, ok := want[at]
		if !ok {
			t.Errorf("unexpected Ivy placement (%d,%d)", spawn.x, spawn.y)
			continue
		}
		if spawn.def.Name != wantName {
			t.Errorf("Ivy at (%d,%d) = %q, want %q", spawn.x, spawn.y, spawn.def.Name, wantName)
		}
		wantGlyph := ivyBlueGlyph
		if wantName == ivyRedName {
			wantGlyph = ivyRedGlyph
		}
		if spawn.def.Glyph != wantGlyph {
			t.Errorf("Ivy at (%d,%d) glyph = %q, want %q", spawn.x, spawn.y, spawn.def.Glyph, wantGlyph)
		}
		if spawn.def.HP != 1 || spawn.def.Speed != 100 {
			t.Errorf("Ivy at (%d,%d) HP/speed = %d/%d, want 1/100", spawn.x, spawn.y, spawn.def.HP, spawn.def.Speed)
		}
		placed := g.monsterAt(spawn.x, spawn.y)
		if placed == nil || placed.def.Name != wantName {
			t.Errorf("live Ivy at (%d,%d) = %+v, want %q", spawn.x, spawn.y, placed, wantName)
		}
	}
}

func TestIvyChargesTwoTurnsThenFiresCardinalShot(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 13, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	ivy := g.spawnMonster(config.Monster{Glyph: ivyRedGlyph, Name: ivyRedName, HP: 1, Speed: 100}, 1, 1)

	g.actMonster(ivy)
	if ivy.ivyCharge != 1 || len(g.projectiles) != 0 {
		t.Fatalf("after first charge: charge=%d projectiles=%d, want 1/0", ivy.ivyCharge, len(g.projectiles))
	}
	g.actMonster(ivy)
	if ivy.ivyCharge != 2 || len(g.projectiles) != 0 {
		t.Fatalf("after second charge: charge=%d projectiles=%d, want 2/0", ivy.ivyCharge, len(g.projectiles))
	}
	if ivy.x != 1 || ivy.y != 1 {
		t.Fatalf("static Ivy moved to (%d,%d)", ivy.x, ivy.y)
	}

	g.actMonster(ivy)
	if player.HP != 2 {
		t.Fatalf("player HP = %d after Red Ivy shot, want 2", player.HP)
	}
	if ivy.ivyCharge != 0 || len(g.projectiles) != 1 {
		t.Fatalf("after firing: charge=%d projectiles=%d, want 0/1", ivy.ivyCharge, len(g.projectiles))
	}
	shot := g.projectiles[0]
	if shot.fromX != 1 || shot.fromY != 1 || shot.toX != 13 || shot.toY != 1 {
		t.Fatalf("shot = (%d,%d)->(%d,%d), want (1,1)->(13,1)", shot.fromX, shot.fromY, shot.toX, shot.toY)
	}
}

func TestIvyChargePausesWhenLineOfSightBreaks(t *testing.T) {
	grid := []string{
		"#########",
		"#.......#",
		"#########",
	}
	player := &Player{X: 7, Y: 1, HP: 3}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	ivy := g.spawnMonster(config.Monster{Glyph: ivyRedGlyph, Name: ivyRedName, HP: 1, Speed: 100}, 1, 1)

	g.actMonster(ivy)
	g.gameMap.Grid[1] = "#..#....#"
	g.actMonster(ivy)
	if ivy.ivyCharge != 1 || ivy.pursuing || len(g.projectiles) != 0 {
		t.Fatalf("blocked charge: charge=%d pursuing=%v projectiles=%d, want 1/false/0",
			ivy.ivyCharge, ivy.pursuing, len(g.projectiles))
	}

	g.gameMap.Grid[1] = "#.......#"
	g.actMonster(ivy)
	if ivy.ivyCharge != 2 || len(g.projectiles) != 0 {
		t.Fatalf("resumed charge: charge=%d projectiles=%d, want 2/0", ivy.ivyCharge, len(g.projectiles))
	}
	g.actMonster(ivy)
	if player.HP != 2 || len(g.projectiles) != 1 {
		t.Fatalf("resumed shot: HP=%d projectiles=%d, want 2/1", player.HP, len(g.projectiles))
	}
}

func TestIvyDoesNotChargeDiagonally(t *testing.T) {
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
	ivy := g.spawnMonster(config.Monster{Glyph: ivyRedGlyph, Name: ivyRedName, HP: 1, Speed: 100}, 3, 2)

	for range ivyChargeTurns + 2 {
		g.actMonster(ivy)
	}
	if ivy.ivyCharge != 0 || len(g.projectiles) != 0 || player.HP != 3 {
		t.Fatalf("diagonal target: charge=%d projectiles=%d HP=%d, want 0/0/3",
			ivy.ivyCharge, len(g.projectiles), player.HP)
	}
	if ivy.x != 3 || ivy.y != 2 {
		t.Fatalf("static Ivy moved toward diagonal target: (%d,%d)", ivy.x, ivy.y)
	}
}

func TestIvyProjectileAppliesVariantEffectToMonsterBlocker(t *testing.T) {
	for _, name := range []string{ivyBlueName, ivyRedName} {
		t.Run(name, func(t *testing.T) {
			grid := []string{
				"#########",
				"#.......#",
				"#########",
			}
			player := &Player{X: 7, Y: 1, HP: 3}
			g := newAITestGame(t, grid, player)
			g.scene = scenePlaying
			glyph := ivyBlueGlyph
			if name == ivyRedName {
				glyph = ivyRedGlyph
			}
			ivy := g.spawnMonster(config.Monster{Glyph: glyph, Name: name, HP: 1, Speed: 100}, 1, 1)
			blocker := g.spawnMonster(config.Monster{Glyph: "B", Name: "Target", HP: 2, Speed: 100}, 3, 1)

			for range ivyChargeTurns + 1 {
				g.actMonster(ivy)
			}
			if player.HP != 3 || player.stunned() {
				t.Fatalf("blocked shot affected player: HP=%d stunned=%v", player.HP, player.stunned())
			}
			if len(g.projectiles) != 1 || g.projectiles[0].toX != 3 || g.projectiles[0].toY != 1 {
				t.Fatalf("shot did not stop at blocker: %+v", g.projectiles)
			}

			switch name {
			case ivyBlueName:
				if blocker.hp != 2 || blocker.stunnedTurns != ivyBlueMonsterStunTurns {
					t.Fatalf("Blue blocker HP/stun = %d/%d, want 2/%d", blocker.hp, blocker.stunnedTurns, ivyBlueMonsterStunTurns)
				}
			case ivyRedName:
				if blocker.hp != 1 || blocker.stunned() {
					t.Fatalf("Red blocker HP/stun = %d/%v, want 1/false", blocker.hp, blocker.stunned())
				}
			}
		})
	}
}

func TestBlueIvyStunsPlayerForTwoActions(t *testing.T) {
	grid := []string{
		"########",
		"#......#",
		"########",
	}
	player := &Player{
		X: 6, Y: 1, HP: 3,
		speed: moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	ivy := g.spawnMonster(config.Monster{Glyph: ivyBlueGlyph, Name: ivyBlueName, HP: 1, Speed: 100}, 1, 1)

	for range ivyChargeTurns + 1 {
		g.actMonster(ivy)
	}
	if player.HP != 3 || player.stunnedTurns != ivyBluePlayerStunTurns {
		t.Fatalf("Blue hit: HP=%d stun=%d, want 3/%d", player.HP, player.stunnedTurns, ivyBluePlayerStunTurns)
	}
	if len(g.projectiles) != 1 {
		t.Fatalf("Blue projectiles = %d, want 1", len(g.projectiles))
	}

	g.handleKey(sdl.K_F1)
	if g.turn != 0 || player.stunnedTurns != ivyBluePlayerStunTurns {
		t.Fatal("non-action key consumed a stunned turn")
	}
	for remaining := ivyBluePlayerStunTurns - 1; remaining >= 0; remaining-- {
		g.handleKey(sdl.K_h)
		if player.X != 6 {
			t.Fatalf("stunned player moved to x=%d", player.X)
		}
		if player.stunnedTurns != remaining {
			t.Fatalf("stun remaining = %d, want %d", player.stunnedTurns, remaining)
		}
		if !player.energy.ready() {
			t.Fatal("player energy was not restored after a stunned turn")
		}
	}
	if g.turn != ivyBluePlayerStunTurns {
		t.Fatalf("world turns = %d, want %d", g.turn, ivyBluePlayerStunTurns)
	}
	if player.HP != 3 || len(g.projectiles) != 1 {
		t.Fatalf("stunned turns caused another hit: HP=%d projectiles=%d", player.HP, len(g.projectiles))
	}
}

func TestConfusedIvyRemainsStatic(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	g := newAITestGame(t, grid, &Player{X: 3, Y: 1, HP: 3})
	ivy := g.spawnMonster(config.Monster{Glyph: ivyBlueGlyph, Name: ivyBlueName, HP: 1, Speed: 100}, 1, 1)
	ivy.ivyCharge = 1

	for range 20 {
		g.actConfused(ivy)
	}
	if ivy.x != 1 || ivy.y != 1 {
		t.Fatalf("confused Ivy moved to (%d,%d)", ivy.x, ivy.y)
	}
	if ivy.ivyCharge != 1 {
		t.Fatalf("confused Ivy charge = %d, want paused at 1", ivy.ivyCharge)
	}
}
