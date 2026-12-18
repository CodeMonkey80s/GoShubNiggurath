package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func examineTestTiles(t *testing.T) *config.TileSet {
	t.Helper()

	path := filepath.Join(t.TempDir(), "tiles.toml")
	data := `
[tile."#"]
name = "Wall"
glyph = "▓"
fg = "#444444"
bg = "#111111"

[tile."."]
name = "Ground"
is_walkable = true
is_transparent = true
fg = "#131313"
bg = "#111111"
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

func TestScenePlayingXOpensExamine(t *testing.T) {
	g := &Game{
		scene: scenePlaying,
		player: &Player{
			X: 2, Y: 1, AP: 1, MaxAP: 3,
			speed: moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
	}

	if g.handleKey(sdl.K_x) {
		t.Fatal("examine key reported quit")
	}
	if g.scene != sceneExamine {
		t.Fatalf("scene = %v, want examine", g.scene)
	}
	if g.turn != 0 || g.player.AP != 1 {
		t.Fatalf("examine key advanced game: turn=%d AP=%d, want 0, 1", g.turn, g.player.AP)
	}
}

func TestSceneExamineSpaceReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneExamine}

	if g.handleKey(sdl.K_SPACE) {
		t.Fatal("space on examine reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after space, want playing", g.scene)
	}
}

func TestSceneExamineEscapeReturnsToPlaying(t *testing.T) {
	g := &Game{scene: sceneExamine}

	if g.handleKey(sdl.K_ESCAPE) {
		t.Fatal("escape on examine reported quit")
	}
	if g.scene != scenePlaying {
		t.Fatalf("scene = %v after escape, want playing", g.scene)
	}
}

func TestSceneExamineIgnoresOtherKeys(t *testing.T) {
	for _, key := range []sdl.Keycode{sdl.K_h, sdl.K_x, sdl.K_j} {
		g := &Game{scene: sceneExamine}
		if g.handleKey(key) {
			t.Fatalf("key %v on examine reported quit", key)
		}
		if g.scene != sceneExamine {
			t.Fatalf("key %v changed scene to %v, want examine", key, g.scene)
		}
	}
}

func TestExamineSurroundingsUseWorldRepresentations(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#.Z.#",
			"#.@L#",
			"#...#",
			"#####",
		},
	}
	g := &Game{
		gameMap:    m,
		tiles:      examineTestTiles(t),
		player:     &Player{X: 2, Y: 2},
		monsterPos: make(map[pos]*monster),
	}
	zombie := &monster{
		def:   config.Monster{Glyph: "Z", Name: "Zombie"},
		x:     2,
		y:     1,
		color: sdl.Color{R: 1, G: 2, B: 3, A: 255},
	}
	lurker := &monster{
		def:   config.Monster{Glyph: "L", Name: "Lurker"},
		x:     3,
		y:     2,
		color: sdl.Color{R: 4, G: 5, B: 6, A: 255},
	}
	g.monsterPos[pos{x: 2, y: 1}] = zombie
	g.monsterPos[pos{x: 3, y: 2}] = lurker

	s := g.examineSurroundingsAt()
	if !s.northOK || s.north.glyph != 'Z' || s.north.name != "Zombie" {
		t.Fatalf("north = %+v ok=%v, want Zombie", s.north, s.northOK)
	}
	if !s.eastOK || s.east.glyph != 'L' || s.east.name != "Lurker" {
		t.Fatalf("east = %+v ok=%v, want Lurker", s.east, s.eastOK)
	}
	if !s.westOK || s.west.glyph != '.' || s.west.name != "Ground" {
		t.Fatalf("west = %+v ok=%v, want Ground", s.west, s.westOK)
	}
	if !s.southOK || s.south.glyph != '.' || s.south.name != "Ground" {
		t.Fatalf("south = %+v ok=%v, want Ground", s.south, s.southOK)
	}
}

func TestExamineSurroundingsUseTileGlyphAndOmitOutOfBounds(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#",
			"@",
		},
	}
	g := &Game{
		gameMap:    m,
		tiles:      examineTestTiles(t),
		player:     &Player{X: 0, Y: 1},
		monsterPos: make(map[pos]*monster),
	}

	s := g.examineSurroundingsAt()
	if !s.northOK || s.north.glyph != '▓' || s.north.name != "Wall" {
		t.Fatalf("north = %+v ok=%v, want Wall glyph ▓", s.north, s.northOK)
	}
	if s.southOK || s.westOK || s.eastOK {
		t.Fatalf("out-of-bounds directions reported present: %+v", s)
	}
}

func TestExamineLabelWidthIncludesBrackets(t *testing.T) {
	if got := examineLabelWidth("Wall"); got != 6 {
		t.Fatalf("examineLabelWidth(Wall) = %d, want 6", got)
	}
}
