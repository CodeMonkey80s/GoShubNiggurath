package game

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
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

func TestExamineDistinctEntriesIncludeAllTypesOnce(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#...#",
			"#...#",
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
	zombie2 := &monster{
		def:   config.Monster{Glyph: "Z", Name: "Zombie"},
		x:     1,
		y:     3,
		color: sdl.Color{R: 1, G: 2, B: 3, A: 255},
	}
	lurker := &monster{
		def:   config.Monster{Glyph: "L", Name: "Lurker"},
		x:     3,
		y:     2,
		color: sdl.Color{R: 4, G: 5, B: 6, A: 255},
	}
	g.monsterPos[pos{x: 2, y: 1}] = zombie
	g.monsterPos[pos{x: 1, y: 3}] = zombie2
	g.monsterPos[pos{x: 3, y: 2}] = lurker

	entries := g.examineDistinctEntries()
	counts := make(map[string]int)
	for _, e := range entries {
		counts[e.name]++
	}
	want := []string{"Wall", "Ground", "Zombie", "Lurker"}
	if len(entries) != len(want) {
		t.Fatalf("entries = %+v, want one each of %v", entries, want)
	}
	for _, name := range want {
		if counts[name] != 1 {
			t.Fatalf("count[%q] = %d, want 1 (entries: %+v)", name, counts[name], entries)
		}
	}
	for _, e := range entries {
		if e.name == "Zombie" && len(e.anchors) != 2 {
			t.Fatalf("Zombie anchors = %v, want both occurrences", e.anchors)
		}
	}
}

func TestExamineLayoutPlacesEveryTypeInsideViewport(t *testing.T) {
	m := &config.Map{
		Name: "test",
		Grid: []string{
			"#####",
			"#...#",
			"#...#",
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
	g.monsterPos[pos{x: 2, y: 1}] = &monster{
		def:   config.Monster{Glyph: "Z", Name: "Zombie"},
		x:     2,
		y:     1,
		color: sdl.Color{R: 1, G: 2, B: 3, A: 255},
	}
	g.monsterPos[pos{x: 3, y: 2}] = &monster{
		def:   config.Monster{Glyph: "L", Name: "Lurker"},
		x:     3,
		y:     2,
		color: sdl.Color{R: 4, G: 5, B: 6, A: 255},
	}

	player := pos{x: g.player.X, y: g.player.Y}
	entries := g.examineDistinctEntries()
	placements := layoutExaminePlacements(entries, player, g.examineIsWall)
	validateExamineLayout(t, entries, placements, player)
}

func TestExamineLayoutWorksForAllWorldMaps(t *testing.T) {
	tiles, err := config.LoadTiles("../../world/configs/tiles.toml")
	if err != nil {
		t.Fatalf("loading tiles: %v", err)
	}
	paths, err := filepath.Glob("../../world/maps/*.toml")
	if err != nil {
		t.Fatalf("globbing maps: %v", err)
	}
	if len(paths) == 0 {
		t.Fatal("no world maps found")
	}

	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			m, err := config.LoadMap(path)
			if err != nil {
				t.Fatalf("loading map: %v", err)
			}
			g := &Game{
				gameMap:    m,
				tiles:      tiles,
				player:     &Player{X: 20, Y: 15},
				monsterPos: make(map[pos]*monster),
			}
			player := pos{x: g.player.X, y: g.player.Y}
			entries := g.examineDistinctEntries()
			if len(entries) == 0 {
				t.Fatal("no distinct entries collected")
			}
			placements := layoutExaminePlacements(entries, player, g.examineIsWall)
			validateExamineLayout(t, entries, placements, player)
		})
	}
}

func TestExamineLayoutSeparatesLabelsWithLongNames(t *testing.T) {
	entries := make([]examineEntry, 0, 20)
	for i := range 20 {
		name := fmt.Sprintf("Very Long Name %02d", i)
		entries = append(entries, examineEntry{
			key:   fmt.Sprintf("tile:%s", name),
			glyph: rune('a' + i),
			name:  name,
			anchors: []pos{{
				x: 4 + (i%5)*10,
				y: 2 + (i/5)*5,
			}},
		})
	}

	placements := layoutExaminePlacements(entries, pos{x: 24, y: 13}, func(int, int) bool { return true })
	validateExamineLayout(t, entries, placements, pos{x: 24, y: 13})
}

func validateExamineLayout(t *testing.T, entries []examineEntry, placements []examinePlacement, player pos) {
	t.Helper()

	if len(placements) != len(entries) {
		t.Fatalf("placements = %d, want %d entries", len(placements), len(entries))
	}

	seenEntries := make(map[string]bool)
	anchors := make(map[pos]bool)
	for _, p := range placements {
		if seenEntries[p.entry.key] {
			t.Fatalf("entry %q placed more than once", p.entry.key)
		}
		seenEntries[p.entry.key] = true
		if p.labelW == 0 {
			t.Fatalf("entry %q (%s) has no label placement", p.entry.key, p.entry.name)
		}
		if p.anchor == player {
			t.Fatalf("entry %q anchored on the player", p.entry.key)
		}
		if p.anchor.x < 0 || p.anchor.y < 0 || p.anchor.x >= viewportCols || p.anchor.y >= viewportRows {
			t.Fatalf("entry %q anchor out of viewport: %+v", p.entry.key, p.anchor)
		}
		if anchors[p.anchor] {
			t.Fatalf("entry %q shares anchor %+v", p.entry.key, p.anchor)
		}
		anchors[p.anchor] = true

		if p.labelX < 0 || p.labelY < 0 || p.labelX+p.labelW > viewportCols || p.labelY >= viewportRows {
			t.Fatalf("entry %q label out of viewport: x=%d y=%d w=%d", p.entry.key, p.labelX, p.labelY, p.labelW)
		}
		if p.labelW != examineLabelWidth(p.entry.name) {
			t.Fatalf("entry %q labelW = %d, want %d", p.entry.key, p.labelW, examineLabelWidth(p.entry.name))
		}
	}

	labelCells := make(map[pos]int)
	for i, p := range placements {
		for x := p.labelX; x < p.labelX+p.labelW; x++ {
			cell := pos{x: x, y: p.labelY}
			if cell == player {
				t.Fatalf("entry %q label covers the player", p.entry.key)
			}
			if anchors[cell] {
				t.Fatalf("entry %q label covers an anchor at %+v", p.entry.key, cell)
			}
			if other, ok := labelCells[cell]; ok {
				t.Fatalf("entries %d and %d overlap at %+v", other, i, cell)
			}
			labelCells[cell] = i
		}
	}
	for i, p := range placements {
		for j := i + 1; j < len(placements); j++ {
			other := placements[j]
			if p.labelY != other.labelY {
				continue
			}
			left, right := p, other
			if left.labelX > right.labelX {
				left, right = right, left
			}
			if left.labelX+left.labelW >= right.labelX {
				t.Fatalf("labels on row %d are not separated: %d..%d and %d..%d",
					p.labelY, left.labelX, left.labelX+left.labelW, right.labelX, right.labelX+right.labelW)
			}
		}
	}
}

func TestExamineLabelWidthIncludesBrackets(t *testing.T) {
	if got := examineLabelWidth("Wall"); got != 6 {
		t.Fatalf("examineLabelWidth(Wall) = %d, want 6", got)
	}
}
