package game

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func testTiles(t *testing.T) *config.TileSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	data := `
[tile."#"]
is_walkable = false

[tile."."]
is_walkable = true
is_transparent = true

[tile."D"]
is_walkable = false
is_transparent = true

[tile."<"]
is_walkable = true
is_transparent = true

[tile.">"]
is_walkable = true
is_transparent = true
`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test tiles: %v", err)
	}

	tiles, err := config.LoadTiles(path)
	if err != nil {
		t.Fatalf("loading test tiles: %v", err)
	}
	return tiles
}

func TestNewPlayerSpawnsOnSpawnGlyph(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.<.#",
			"#####",
		},
	}

	p, err := NewPlayer(m, 1, &config.Config{})
	if err != nil {
		t.Fatalf("NewPlayer: %v", err)
	}

	if p.X != 2 || p.Y != 1 {
		t.Errorf("spawn = (%d, %d), want (2, 1)", p.X, p.Y)
	}
	if !strings.HasPrefix(p.Name, "Shub-") {
		t.Errorf("name = %q, want prefix %q", p.Name, "Shub-")
	}
	if p.Glyph != '@' {
		t.Errorf("glyph = %q, want %q", p.Glyph, '@')
	}
}

func TestNewPlayerInitialVitals(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.<.#",
			"#####",
		},
	}

	p, err := NewPlayer(m, 1, &config.Config{})
	if err != nil {
		t.Fatalf("NewPlayer: %v", err)
	}

	if p.HP != 3 || p.MaxHP != 3 {
		t.Errorf("health = %d/%d, want 3/3", p.HP, p.MaxHP)
	}
	if p.AP != 1 || p.MaxAP != 3 {
		t.Errorf("action points = %d/%d, want 1/3", p.AP, p.MaxAP)
	}
}

func TestNewPlayerConfiguredVitals(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.<.#",
			"#####",
		},
	}

	p, err := NewPlayer(m, 1, &config.Config{PlayerHP: 10, PlayerAP: 10})
	if err != nil {
		t.Fatalf("NewPlayer: %v", err)
	}

	if p.HP != 10 || p.MaxHP != 10 {
		t.Errorf("health = %d/%d, want 10/10", p.HP, p.MaxHP)
	}
	if p.AP != 10 || p.MaxAP != 10 {
		t.Errorf("action points = %d/%d, want 10/10", p.AP, p.MaxAP)
	}
}

func TestNewPlayerEnabledAbilities(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.<.#",
			"#####",
		},
	}

	p, err := NewPlayer(m, 1, &config.Config{})
	if err != nil {
		t.Fatalf("NewPlayer: %v", err)
	}

	for id := range abilityCount {
		want := id == abilityMutate || id == abilityStomp || id == abilityTeleport || id == abilityBleat || id == abilityFrenzy || id == abilityRegenerate
		if p.Abilities[id] != want {
			t.Errorf("ability %d enabled = %v, want %v", id, p.Abilities[id], want)
		}
	}
}

func TestNewPlayerMissingSpawnGlyph(t *testing.T) {
	m := &config.Map{Name: "test", Grid: []string{"###", "#.#", "###"}}

	if _, err := NewPlayer(m, 1, &config.Config{}); err == nil {
		t.Fatal("NewPlayer succeeded without a spawn glyph, want error")
	}
}

func TestNewPlayerMultipleSpawnGlyphs(t *testing.T) {
	m := &config.Map{Name: "test", Grid: []string{"#<#", "#<#", "###"}}

	if _, err := NewPlayer(m, 1, &config.Config{}); err == nil {
		t.Fatal("NewPlayer succeeded with multiple spawn glyphs, want error")
	}
}

func TestWaitPlayerConsumesTurn(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, HP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.waitPlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("player position = (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
	if g.player.moving() || g.player.bumping {
		t.Fatal("wait should not start an animation")
	}
	if g.player.energy.amount != energyPerAction {
		t.Fatalf("player energy after wait = %d, want %d", g.player.energy.amount, energyPerAction)
	}

	// Input is ignored while a slide is in progress.
	g.player.animating = true
	g.waitPlayer()
	if g.turn != 1 {
		t.Fatalf("turn advanced during slide: %d, want 1", g.turn)
	}
}

func TestRegeneratePlayerRestoresHealthAndConsumesAPAndTurn(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.regeneratePlayer()
	if g.player.HP != 5 {
		t.Fatalf("HP = %d, want 5", g.player.HP)
	}
	if g.player.AP != 2 {
		t.Fatalf("AP = %d, want 2", g.player.AP)
	}
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.energy.amount != energyPerAction {
		t.Fatalf("energy = %d, want %d", g.player.energy.amount, energyPerAction)
	}
	if len(g.floaters) != 1 || g.floaters[0].text != "4" || g.floaters[0].color != colorHeal {
		t.Fatalf("floaters = %+v, want one green \"4\" healed-HP number", g.floaters)
	}
	if g.player.healFor != healFlashDuration {
		t.Fatalf("healFor = %v, want %v", g.player.healFor, healFlashDuration)
	}
	g.player.update(healFlashDuration)
	if g.player.healFor != 0 {
		t.Fatalf("healFor after update = %v, want 0", g.player.healFor)
	}
}

func TestRegeneratePlayerClearsBloodiedState(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 3, MaxAP: 3, bloodiedUntil: 4,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}
	g.turn = 1

	g.regeneratePlayer()
	if g.player.bloodiedUntil != 0 {
		t.Fatalf("bloodiedUntil = %d after regenerate, want 0", g.player.bloodiedUntil)
	}
	g.player.update(healFlashDuration)
	if g.isBloodied(g.player.bloodiedUntil) {
		t.Fatal("healed player still renders bloodied after heal flash")
	}
}

func TestRegeneratePlayerDoesNothingAtFullHealth(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 5, MaxHP: 5, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.regeneratePlayer()
	if g.player.HP != 5 || g.player.AP != 3 || g.turn != 0 {
		t.Fatalf("state changed at full HP: HP=%d AP=%d turn=%d",
			g.player.HP, g.player.AP, g.turn)
	}
	if len(g.floaters) != 0 || g.player.healFor != 0 {
		t.Fatalf("full-HP regenerate produced feedback: floaters=%d healFor=%v",
			len(g.floaters), g.player.healFor)
	}
}

func TestRegeneratePlayerRequiresFullCost(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 0, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.regeneratePlayer()
	if g.player.HP != 1 || g.player.AP != 0 || g.turn != 0 {
		t.Fatalf("state changed without enough AP: HP=%d AP=%d turn=%d",
			g.player.HP, g.player.AP, g.turn)
	}
}

func TestRegeneratePlayerRequiresEnabledAbility(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 3, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.regeneratePlayer()
	if g.player.HP != 1 || g.player.AP != 3 || g.turn != 0 {
		t.Fatalf("disabled ability activated: HP=%d AP=%d turn=%d",
			g.player.HP, g.player.AP, g.turn)
	}
}

func TestMutatePlayerAlternatesVitalsAndEscalatesCostAndTurn(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 3, MaxHP: 3, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityMutate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	// First mutation: costs 3 AP and raises MaxHP.
	g.mutatePlayer()
	if g.player.MaxHP != 4 || g.player.MaxAP != 3 {
		t.Fatalf("max vitals after first mutate = %d/%d, want 4/3",
			g.player.MaxHP, g.player.MaxAP)
	}
	if g.player.HP != 3 || g.player.AP != 0 {
		t.Fatalf("current vitals after first mutate = %d/%d, want 3/0",
			g.player.HP, g.player.AP)
	}
	if g.turn != 1 || g.player.Mutations != 1 {
		t.Fatalf("turn = %d mutations = %d, want 1 and 1", g.turn, g.player.Mutations)
	}
	if g.player.energy.amount != energyPerAction {
		t.Fatalf("energy = %d, want %d", g.player.energy.amount, energyPerAction)
	}

	// Second mutation costs 3 AP and raises MaxAP.
	g.player.AP = 2
	g.mutatePlayer()
	if g.player.MaxHP != 4 || g.player.MaxAP != 3 || g.player.AP != 2 || g.turn != 1 {
		t.Fatalf("second mutate activated with 2 AP: maxHP=%d maxAP=%d AP=%d turn=%d",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}
	g.player.AP = 3
	g.mutatePlayer()
	if g.player.MaxHP != 4 || g.player.MaxAP != 4 {
		t.Fatalf("max vitals after second mutate = %d/%d, want 4/4",
			g.player.MaxHP, g.player.MaxAP)
	}
	if g.player.AP != 0 || g.turn != 2 || g.player.Mutations != 2 {
		t.Fatalf("after second mutate: AP=%d turn=%d mutations=%d, want 0, 2, 2",
			g.player.AP, g.turn, g.player.Mutations)
	}

	// Third mutation costs 4 AP and raises MaxHP again.
	g.player.AP = 3
	g.mutatePlayer()
	if g.player.MaxHP != 4 || g.player.MaxAP != 4 || g.player.AP != 3 || g.turn != 2 {
		t.Fatalf("third mutate activated with 3 AP: maxHP=%d maxAP=%d AP=%d turn=%d",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}
	g.player.AP = 4
	g.mutatePlayer()
	if g.player.MaxHP != 5 || g.player.MaxAP != 4 {
		t.Fatalf("max vitals after third mutate = %d/%d, want 5/4",
			g.player.MaxHP, g.player.MaxAP)
	}
	if g.player.AP != 0 || g.turn != 3 || g.player.Mutations != 3 {
		t.Fatalf("after third mutate: AP=%d turn=%d mutations=%d, want 0, 3, 3",
			g.player.AP, g.turn, g.player.Mutations)
	}

	// Fourth mutation also costs 4 AP and raises MaxAP again.
	g.player.AP = 4
	g.mutatePlayer()
	if g.player.MaxHP != 5 || g.player.MaxAP != 5 || g.player.AP != 0 || g.turn != 4 {
		t.Fatalf("after fourth mutate: maxHP=%d maxAP=%d AP=%d turn=%d, want 5, 5, 0, 4",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}
}

func TestMutatePlayerRequiresCostAndEnabledAbility(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 3, MaxHP: 3, AP: 2, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityMutate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.mutatePlayer()
	if g.player.MaxHP != 3 || g.player.MaxAP != 3 || g.player.AP != 2 || g.turn != 0 {
		t.Fatalf("mutated without enough AP: maxHP=%d maxAP=%d AP=%d turn=%d",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}

	g.player.AP = 3
	g.player.Abilities[abilityMutate] = false
	g.mutatePlayer()
	if g.player.MaxHP != 3 || g.player.MaxAP != 3 || g.player.AP != 3 || g.turn != 0 {
		t.Fatalf("disabled mutate changed state: maxHP=%d maxAP=%d AP=%d turn=%d",
			g.player.MaxHP, g.player.MaxAP, g.player.AP, g.turn)
	}
}

func TestConsumePlayerConsumesCorpseAndGrantsAbilityPoint(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses:     map[pos]int{{x: 2, y: 1}: 1},
		themeColors: map[string]sdl.Color{themeAbility: colorBrightAbility},
	}

	g.consumePlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.AP != 2 {
		t.Fatalf("AP = %d, want 2", g.player.AP)
	}
	if g.hasCorpse(2, 1) {
		t.Fatal("corpse was not removed after consuming")
	}
	if len(g.floaters) != 1 || g.floaters[0].text != "1" || g.floaters[0].color != colorBrightAbility ||
		g.floaters[0].x != 2 || g.floaters[0].y != 1 {
		t.Fatalf("floaters = %+v, want one ability-colored \"1\" over the player", g.floaters)
	}
}

func TestConsumePlayerFromCorpsePileRefillsAllAbilityPointsInOneTurn(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 5,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses:     map[pos]int{{x: 2, y: 1}: 3},
		themeColors: map[string]sdl.Color{themeAbility: colorBrightAbility},
	}

	g.consumePlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.AP != 5 {
		t.Fatalf("AP = %d, want 5", g.player.AP)
	}
	if g.hasCorpse(2, 1) {
		t.Fatal("corpse pile was not removed after consuming")
	}
	if len(g.floaters) != 1 || g.floaters[0].text != "4" || g.floaters[0].color != colorBrightAbility {
		t.Fatalf("floaters = %+v, want one ability-colored \"4\"", g.floaters)
	}
}

func TestConsumePlayerFromCorpsePileAtMaxAbilityPointsKeepsPile(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 3, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses: map[pos]int{{x: 2, y: 1}: 2},
	}

	g.consumePlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.AP != 3 {
		t.Fatalf("AP = %d, want 3", g.player.AP)
	}
	if g.corpseCount(2, 1) != 2 {
		t.Fatalf("corpse count = %d, want 2 preserved", g.corpseCount(2, 1))
	}
}

func TestConsumePlayerAtMaxAbilityPointsOnlyAdvancesTurn(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 3, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses: map[pos]int{{x: 2, y: 1}: 1},
	}

	g.consumePlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.AP != 3 {
		t.Fatalf("AP = %d, want 3", g.player.AP)
	}
	if !g.hasCorpse(2, 1) {
		t.Fatal("corpse was removed when ability points were already maxed")
	}
}

func TestConsumeOnForwardExitLeavesCorpseAndStartsTravel(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#.<.>", "#####"}, Elevators: map[string]string{">": "win"}},
		player: &Player{
			X: 4, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses: map[pos]int{{x: 4, y: 1}: 1},
	}

	g.consumePlayer()
	if g.travelTarget != "win" {
		t.Fatalf("travel target = %q, want win", g.travelTarget)
	}
	if g.turn != 0 || g.player.AP != 1 {
		t.Fatalf("turn = %d, AP = %d; want 0, 1 (exit must not consume the corpse for free)", g.turn, g.player.AP)
	}
	if !g.hasCorpse(4, 1) {
		t.Fatal("corpse on the exit was consumed before traveling")
	}
}

func TestConsumePlayerWithoutCorpseActsAsWait(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses: map[pos]int{{x: 1, y: 1}: 1},
	}

	g.consumePlayer()
	if g.turn != 1 {
		t.Fatalf("turn = %d, want 1", g.turn)
	}
	if g.player.AP != 1 {
		t.Fatalf("AP = %d, want 1", g.player.AP)
	}
	if !g.hasCorpse(1, 1) {
		t.Fatal("corpse on another tile was removed")
	}
}

func TestActionPressedDuringSlideIsBufferedUntilFree(t *testing.T) {
	g := &Game{
		scene:   scenePlaying,
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, HP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			animating: true,
			energy:    turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}
	g.player.update(moveDuration) // clear the current slide
	g.player.animating = true     // emulate another slide in progress
	g.player.elapsed = 0

	if g.handleKey(sdl.K_l) {
		t.Fatal("buffered move reported quit")
	}
	if g.turn != 0 || g.player.X != 2 {
		t.Fatalf("buffered input ran while busy: turn=%d x=%d", g.turn, g.player.X)
	}

	g.player.update(moveDuration)
	g.update(0)
	if g.player.X != 3 || g.turn != 1 {
		t.Fatalf("after slide: x=%d turn=%d, want 3 and 1", g.player.X, g.turn)
	}
	if g.pendingInput.active {
		t.Fatal("buffered input was not cleared after replay")
	}
}

func TestConsumePlayerIgnoredDuringSlide(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			animating: true,
			energy:    turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		corpses: map[pos]int{{x: 2, y: 1}: 1},
	}

	g.consumePlayer()
	if g.turn != 0 {
		t.Fatalf("turn = %d, want 0", g.turn)
	}
	if g.player.AP != 1 {
		t.Fatalf("AP = %d, want 1", g.player.AP)
	}
	if !g.hasCorpse(2, 1) {
		t.Fatal("corpse was consumed during a slide")
	}
}

func TestTeleportPlayerBlinksInFacingDirectionAndFades(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}

	g.teleportPlayer()
	if g.player.X != 3 || g.player.Y != 1 {
		t.Fatalf("position = (%d, %d), want (3, 1)", g.player.X, g.player.Y)
	}
	if g.player.AP != 2 || g.turn != 1 {
		t.Fatalf("AP = %d, turn = %d, want 2, 1", g.player.AP, g.turn)
	}
	if !g.player.teleporting {
		t.Fatal("teleport fade was not started")
	}
	if g.player.energy.amount != energyPerAction {
		t.Fatalf("energy = %d, want %d", g.player.energy.amount, energyPerAction)
	}

	if fx, fy := g.player.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render position at fade start = (%v, %v), want (1, 1)", fx, fy)
	}
	if alpha := g.player.renderAlpha(); alpha != 255 {
		t.Fatalf("alpha at fade start = %d, want 255", alpha)
	}

	g.player.update(teleportFadeDuration / 2)
	if fx, fy := g.player.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render position mid fade-out = (%v, %v), want (1, 1)", fx, fy)
	}
	if alpha := g.player.renderAlpha(); alpha == 0 || alpha == 255 || alpha > 150 {
		t.Fatalf("alpha mid fade-out = %d, want partial fade", alpha)
	}

	g.player.update(teleportFadeDuration / 2)
	if fx, fy := g.player.renderPosition(); fx != 3 || fy != 1 {
		t.Fatalf("render position at fade-in start = (%v, %v), want (3, 1)", fx, fy)
	}
	if alpha := g.player.renderAlpha(); alpha != 0 {
		t.Fatalf("alpha at fade-in start = %d, want 0", alpha)
	}

	g.player.update(teleportFadeDuration / 2)
	if fx, fy := g.player.renderPosition(); fx != 3 || fy != 1 {
		t.Fatalf("render position mid fade-in = (%v, %v), want (3, 1)", fx, fy)
	}
	if alpha := g.player.renderAlpha(); alpha == 0 || alpha == 255 || alpha < 100 {
		t.Fatalf("alpha mid fade-in = %d, want partial fade", alpha)
	}

	g.player.update(teleportFadeDuration / 2)
	if g.player.teleporting {
		t.Fatal("teleport fade still running after its duration")
	}
	if alpha := g.player.renderAlpha(); alpha != 255 {
		t.Fatalf("alpha after fade = %d, want 255", alpha)
	}
}

func TestTeleportPlayerDeniesWithoutFacing(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 2, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	g.teleportPlayer()
	if g.player.X != 2 || g.player.Y != 1 || g.player.AP != 3 || g.turn != 0 ||
		g.player.teleporting {
		t.Fatalf("teleported without facing: pos=(%d,%d) AP=%d turn=%d teleporting=%v",
			g.player.X, g.player.Y, g.player.AP, g.turn, g.player.teleporting)
	}
}

func TestTeleportPlayerDeniesWhenFacingWall(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: -1, y: 0},
		},
	}

	g.teleportPlayer()
	if g.player.X != 1 || g.player.Y != 1 || g.player.AP != 3 || g.turn != 0 ||
		g.player.teleporting {
		t.Fatalf("teleported into a wall: pos=(%d,%d) AP=%d turn=%d teleporting=%v",
			g.player.X, g.player.Y, g.player.AP, g.turn, g.player.teleporting)
	}
}

func TestTeleportPlayerRequiresAPAndEnabledAbility(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 1, Y: 1, AP: 0, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}

	g.teleportPlayer()
	if g.player.X != 1 || g.player.Y != 1 || g.player.AP != 0 || g.turn != 0 || g.player.teleporting {
		t.Fatalf("teleported without AP: pos=(%d,%d) AP=%d turn=%d teleporting=%v",
			g.player.X, g.player.Y, g.player.AP, g.turn, g.player.teleporting)
	}

	disabled := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}
	disabled.teleportPlayer()
	if disabled.player.X != 1 || disabled.player.Y != 1 || disabled.player.AP != 3 || disabled.turn != 0 {
		t.Fatalf("disabled teleport changed state: pos=(%d,%d) AP=%d turn=%d",
			disabled.player.X, disabled.player.Y, disabled.player.AP, disabled.turn)
	}
}

func TestTeleportPlayerKillsMonsterAtLandingAndStunsNeighbours(t *testing.T) {
	g := &Game{
		tiles:      testTiles(t),
		gameMap:    &config.Map{Grid: []string{"#####", "#...#", "#...#", "#####"}},
		monsterPos: make(map[pos]*monster),
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}
	m := g.spawnMonster(config.Monster{Glyph: "m", HP: 5}, 3, 1)
	neighbour := g.spawnMonster(config.Monster{Glyph: "n", HP: 5}, 3, 2)

	g.teleportPlayer()
	if g.monsterAt(3, 1) != nil || len(g.monsters) != 1 {
		t.Fatalf("monster at landing survived: monsters=%d", len(g.monsters))
	}
	if !g.hasCorpse(3, 1) {
		t.Fatal("landed-on monster did not leave a corpse")
	}
	if m.hp != 5 {
		t.Fatalf("monster HP changed to %d, want 5", m.hp)
	}
	if !neighbour.stunned() {
		t.Fatal("monster next to landing tile was not stunned")
	}
	if neighbour.stunnedTurns != teleportStunTurns-1 {
		t.Fatalf("neighbour stunnedTurns = %d, want %d", neighbour.stunnedTurns, teleportStunTurns-1)
	}
	if g.player.X != 3 || g.player.Y != 1 {
		t.Fatalf("player position = (%d, %d), want (3, 1)", g.player.X, g.player.Y)
	}
}

func TestTeleportPlayerDoesNotShortenLongerStun(t *testing.T) {
	g := &Game{
		tiles:      testTiles(t),
		gameMap:    &config.Map{Grid: []string{"#####", "#...#", "#...#", "#####"}},
		monsterPos: make(map[pos]*monster),
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}
	neighbour := g.spawnMonster(config.Monster{Glyph: "n", HP: 5}, 3, 2)
	neighbour.stunnedTurns = stompStunTurns

	g.teleportPlayer()
	if neighbour.stunnedTurns != stompStunTurns-1 {
		t.Fatalf("neighbour stunnedTurns = %d, want %d (stun shortened)",
			neighbour.stunnedTurns, stompStunTurns-1)
	}
}

func TestTeleportPlayerStopsAtMaximumDistance(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"##########", "#........#", "##########"}},
		player: &Player{
			X: 1, Y: 1, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityTeleport: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
			facing: pos{x: 1, y: 0},
		},
	}

	g.teleportPlayer()
	if wantX := 1 + teleportDistance; g.player.X != wantX || g.player.Y != 1 {
		t.Fatalf("position = (%d, %d), want (%d, 1)", g.player.X, g.player.Y, wantX)
	}
}

func TestMovePlayer(t *testing.T) {
	g := &Game{
		tiles: testTiles(t),
		gameMap: &config.Map{
			Grid: []string{
				"#####",
				"#...#",
				"#####",
			},
		},
		player: &Player{X: 2, Y: 1, speed: moveDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	g.movePlayer(-1, 0)
	g.player.update(moveDuration)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("after walking left: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
	if g.player.facing != (pos{x: -1, y: 0}) {
		t.Fatalf("facing = %+v, want west", g.player.facing)
	}

	// Walls and the map border must block movement, but a blocked bump still
	// records the attempted direction as the player's facing.
	g.movePlayer(-1, 0)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved into a wall: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
	if g.player.facing != (pos{x: -1, y: 0}) {
		t.Fatalf("facing after blocked west bump = %+v, want west", g.player.facing)
	}
	g.player.update(bumpDuration)

	g.movePlayer(0, -1)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved into a wall: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
	if g.player.facing != (pos{x: 0, y: -1}) {
		t.Fatalf("facing after blocked north bump = %+v, want north", g.player.facing)
	}
	g.player.update(bumpDuration)

	g.movePlayer(0, 1)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved into a wall: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
	if g.player.facing != (pos{x: 0, y: 1}) {
		t.Fatalf("facing after blocked south bump = %+v, want south", g.player.facing)
	}
	g.player.update(bumpDuration)

	// Jumping outside the map is also blocked.
	g.movePlayer(0, -5)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved out of bounds: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
}

func TestMovePlayerBlocksUndefinedTiles(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#?..#", "#####"}},
		player:  &Player{X: 2, Y: 1, speed: moveDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	g.movePlayer(-1, 0)
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("player walked onto an undefined tile: (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
	if g.player.moving() {
		t.Fatal("blocked move started a slide")
	}
}

func TestMovePlayerAnimatesSlide(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player:  &Player{X: 2, Y: 1, speed: moveDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	g.movePlayer(-1, 0)
	if !g.player.moving() {
		t.Fatal("slide was not started")
	}
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("logical position = (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}

	// The sprite starts on the origin tile.
	if fx, fy := g.player.renderPosition(); fx != 2 || fy != 1 {
		t.Fatalf("render position at start = (%v, %v), want (2, 1)", fx, fy)
	}

	// Halfway through, it sits exactly between the two tiles.
	g.player.update(moveDuration / 2)
	if fx, fy := g.player.renderPosition(); fx != 1.5 || fy != 1 {
		t.Fatalf("render position at half = (%v, %v), want (1.5, 1)", fx, fy)
	}

	// Further input is ignored while sliding.
	g.movePlayer(1, 0)
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved mid-slide: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}

	// Once the slide completes, the sprite rests on the destination tile and
	// movement is possible again.
	g.player.update(moveDuration)
	if g.player.moving() {
		t.Fatal("slide still in progress after its duration")
	}
	if fx, fy := g.player.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render position at end = (%v, %v), want (1, 1)", fx, fy)
	}

	g.movePlayer(1, 0)
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("player did not move after the slide: (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
}

func TestMovePlayerBumpsOnObstacle(t *testing.T) {
	g := &Game{
		tiles: testTiles(t),
		gameMap: &config.Map{
			Grid: []string{
				"#####",
				"#...#",
				"#####",
			},
		},
		player: &Player{X: 1, Y: 1, speed: moveDuration, bumpSpeed: bumpDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	// Walking into the wall at (0, 1) refuses the move and starts a bump.
	g.movePlayer(-1, 0)
	if g.player.moving() {
		t.Fatal("blocked move started a slide")
	}
	if !g.player.bumping {
		t.Fatal("blocked move did not start a bump")
	}
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("logical position changed on a bump: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}

	// At rest the sprite sits exactly on its tile.
	if fx, fy := g.player.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render position at bump start = (%v, %v), want (1, 1)", fx, fy)
	}

	// Halfway through, it has pushed toward the wall and not yet sprung back.
	g.player.update(bumpDuration / 2)
	want := 1 - bumpDistance
	if fx, fy := g.player.renderPosition(); !nearlyEqual(fx, want) || fy != 1 {
		t.Fatalf("render position at bump peak = (%v, %v), want (~%v, 1)", fx, fy, want)
	}
	if off := g.player.bumpOffset(); !nearlyEqual(off, bumpDistance) {
		t.Fatalf("bump offset at peak = %v, want %v", off, bumpDistance)
	}

	// The bump plays out and the sprite springs back to its tile.
	g.player.update(bumpDuration / 2)
	if g.player.bumping {
		t.Fatal("bump still in progress after its duration")
	}
	if fx, fy := g.player.renderPosition(); fx != 1 || fy != 1 {
		t.Fatalf("render position after bump = (%v, %v), want (1, 1)", fx, fy)
	}

	// Once settled, movement is possible again.
	g.movePlayer(1, 0)
	if g.player.X != 2 || g.player.Y != 1 {
		t.Fatalf("player did not move after the bump: (%d, %d), want (2, 1)", g.player.X, g.player.Y)
	}
}

func TestMovePlayerIgnoresInputDuringBump(t *testing.T) {
	g := &Game{
		tiles: testTiles(t),
		gameMap: &config.Map{
			Grid: []string{
				"#####",
				"#...#",
				"#####",
			},
		},
		player: &Player{X: 1, Y: 1, speed: moveDuration, bumpSpeed: bumpDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	g.movePlayer(-1, 0) // bump into the wall
	g.movePlayer(1, 0)  // ignored while bumping
	if g.player.X != 1 || g.player.Y != 1 {
		t.Fatalf("player moved during a bump: (%d, %d), want (1, 1)", g.player.X, g.player.Y)
	}
}

// nearlyEqual reports whether a and b differ by less than a small epsilon,
// used for bump positions derived from trigonometry.
func nearlyEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}
