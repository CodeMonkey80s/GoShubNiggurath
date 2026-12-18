package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func requireDeathCause(t *testing.T, g *Game, cause, monster string) {
	t.Helper()
	if g.deathCause != cause || g.deathMonster != monster {
		t.Fatalf("death cause = %q / %q, want %q / %q",
			g.deathCause, g.deathMonster, cause, monster)
	}
	if g.scene != sceneDeath {
		t.Fatalf("scene = %v, want sceneDeath", g.scene)
	}
}

func TestEscapeDuringPlayRecordsSuicideCause(t *testing.T) {
	g := &Game{scene: scenePlaying}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape during play reported quit")
	}
	requireDeathCause(t, g, deathCauseSuicide, "")
}

func TestTitleEscapeRecordsNoDeathCause(t *testing.T) {
	g := &Game{scene: sceneTitle}

	if !g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape on title did not quit")
	}
	if g.deathCause != "" || g.deathMonster != "" {
		t.Fatalf("title escape recorded death cause %q / %q, want empty",
			g.deathCause, g.deathMonster)
	}
	if g.scene != sceneTitle {
		t.Fatalf("scene = %v, want sceneTitle", g.scene)
	}
}

func TestGenericMeleeKillRecordsMonsterCause(t *testing.T) {
	for _, name := range []string{"Zombie", "Bloater", "Slough"} {
		t.Run(name, func(t *testing.T) {
			grid := []string{
				"#####",
				"#...#",
				"#####",
			}
			player := &Player{X: 3, Y: 1, HP: 1}
			g := newAITestGame(t, grid, player)
			g.scene = scenePlaying
			m := g.spawnMonster(config.Monster{Glyph: "Z", Name: name, HP: 2, Speed: 100}, 2, 1)

			g.actMonster(m)
			requireDeathCause(t, g, deathCauseMonster, name)
		})
	}
}

func TestHoundMeleeKillRecordsMonsterCause(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 1}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(houndDef(), 2, 1)

	g.actMonster(m)
	requireDeathCause(t, g, deathCauseMonster, houndName)
}

func TestLurkerMeleeKillRecordsMonsterCause(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 3, Y: 1, HP: 1}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(lurkerDef(), 2, 1)
	m.spawnTurn = -10

	g.actMonster(m)
	requireDeathCause(t, g, deathCauseMonster, lurkerName)
}

func TestCausticShotKillRecordsMonsterCause(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 13, Y: 1, HP: 1}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: "C", Name: causticName, HP: 1, Speed: 100}, 8, 1)
	g.turn = 1

	g.actMonster(m)
	requireDeathCause(t, g, deathCauseMonster, causticName)
}

func TestRedIvyShotKillRecordsMonsterCause(t *testing.T) {
	grid := []string{
		"###############",
		"#.............#",
		"###############",
	}
	player := &Player{X: 13, Y: 1, HP: 1}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	m := g.spawnMonster(config.Monster{Glyph: ivyRedGlyph, Name: ivyRedName, HP: 1, Speed: 100}, 1, 1)

	for range ivyChargeTurns + 1 {
		g.actMonster(m)
	}
	requireDeathCause(t, g, deathCauseMonster, ivyRedName)
}

func TestAcidKillRecordsAcidCauseWithoutMonster(t *testing.T) {
	g, _ := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	g.player.HP = 1
	g.placeAcid(3, 1, 0)

	g.triggerAcid(3, 1, 1)
	requireDeathCause(t, g, deathCauseAcid, "")
}

func TestBloaterAcidKillIsNotAttributedToBloater(t *testing.T) {
	g, player := newAcidTestGame(t, []string{
		"#####",
		"#...#",
		"#####",
	}, 1, 1)
	player.HP = 1
	player.facing = pos{x: 1, y: 0}
	g.spawnMonster(config.Monster{Glyph: "B", Name: bloaterName, HP: 5, Speed: 0}, 3, 1)

	g.teleportPlayer()
	requireDeathCause(t, g, deathCauseAcid, "")
}

func TestHazardKillRecordsHazardCauseWithoutMonster(t *testing.T) {
	tests := map[string]string{
		"barrier bump": "#.D.#",
		"hazard entry": "#.h.#",
	}
	for name, row := range tests {
		t.Run(name, func(t *testing.T) {
			m := &config.Map{
				Name: "test",
				Grid: []string{
					"#####",
					row,
					"#####",
				},
			}
			g := newTerminalTestGame(t, m)
			g.player.HP = 1

			g.movePlayer(1, 0)
			requireDeathCause(t, g, deathCauseHazard, "")
		})
	}
}

func TestKillPlayerDefaultsToSuicideAndPreservesCause(t *testing.T) {
	tests := []struct {
		name         string
		deathCause   string
		deathMonster string
		wantCause    string
		wantMonster  string
	}{
		{
			name:        "defaults empty cause to suicide",
			wantCause:   deathCauseSuicide,
			wantMonster: "",
		},
		{
			name:         "preserves monster cause",
			deathCause:   deathCauseMonster,
			deathMonster: bloaterName,
			wantCause:    deathCauseMonster,
			wantMonster:  bloaterName,
		},
		{
			name:        "preserves acid cause",
			deathCause:  deathCauseAcid,
			wantCause:   deathCauseAcid,
			wantMonster: "",
		},
		{
			name:        "preserves hazard cause",
			deathCause:  deathCauseHazard,
			wantCause:   deathCauseHazard,
			wantMonster: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := &Game{
				scene:        scenePlaying,
				player:       &Player{X: 2, Y: 2, HP: 3},
				deathCause:   tc.deathCause,
				deathMonster: tc.deathMonster,
			}

			g.killPlayer()
			requireDeathCause(t, g, tc.wantCause, tc.wantMonster)
		})
	}
}

func TestLethalDamageAfterDeathPreservesCause(t *testing.T) {
	grid := []string{
		"#####",
		"#...#",
		"#####",
	}
	player := &Player{X: 2, Y: 1, HP: 1}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	bloater := g.spawnMonster(config.Monster{Glyph: "B", Name: bloaterName, HP: 5, Speed: 0}, 1, 1)

	g.attackPlayer(bloater)
	requireDeathCause(t, g, deathCauseMonster, bloaterName)

	g.attackPlayerOnTurn(g.turn+1, damageSourceAcid, nil)
	requireDeathCause(t, g, deathCauseMonster, bloaterName)
	if player.HP != 0 {
		t.Fatalf("HP = %d after post-death damage, want 0", player.HP)
	}
}

func TestDeathMessageIncludesCause(t *testing.T) {
	prefixLen := len([]rune("died by "))
	tests := []struct {
		name       string
		cause      string
		monster    string
		wantText   string
		wantAccent int
	}{
		{
			name:       "no cause",
			wantText:   "died",
			wantAccent: -1,
		},
		{
			name:       "suicide",
			cause:      deathCauseSuicide,
			wantText:   "died by suicide",
			wantAccent: prefixLen,
		},
		{
			name:       "monster",
			cause:      deathCauseMonster,
			monster:    causticName,
			wantText:   "died by Caustic",
			wantAccent: prefixLen,
		},
		{
			name:       "monster without name",
			cause:      deathCauseMonster,
			wantText:   "died by monster",
			wantAccent: prefixLen,
		},
		{
			name:       "acid",
			cause:      deathCauseAcid,
			wantText:   "died by acid",
			wantAccent: prefixLen,
		},
		{
			name:       "hazard",
			cause:      deathCauseHazard,
			wantText:   "died by hazard",
			wantAccent: prefixLen,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := &Game{deathCause: tc.cause, deathMonster: tc.monster}
			text, accent := g.deathMessage()
			if text != tc.wantText || accent != tc.wantAccent {
				t.Fatalf("deathMessage() = %q, %d; want %q, %d",
					text, accent, tc.wantText, tc.wantAccent)
			}
		})
	}
}

func TestDeathScreenAccentsCauseInRed(t *testing.T) {
	text := "died by Bloater"
	display := typingRichText(text, len([]rune(text)), len([]rune("died by ")), true)
	segments := parseRichText(display, colorWhite, testResolveThemeColor())

	want := []richTextSegment{
		{color: colorWhite, text: "died by "},
		{color: colorBrightBlood, text: "Bloater"},
		{color: colorOrange, text: "_"},
	}
	if len(segments) != len(want) {
		t.Fatalf("segments = %+v, want %+v", segments, want)
	}
	for i := range want {
		if segments[i] != want[i] {
			t.Errorf("segment %d = %+v, want %+v", i, segments[i], want[i])
		}
	}
}
