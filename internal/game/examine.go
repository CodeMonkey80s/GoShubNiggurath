package game

import (
	"unicode/utf8"

	"github.com/veandco/go-sdl2/sdl"
)

// Examine screen glyphs and layout. The player and a representative occurrence
// of every distinct tile and monster type on the map are shown, each with its
// bracketed name placed next to it without overlapping other labels.
const (
	examinePlayerGlyph = '@'

	examineHorizontalLine = '─'
	examineVerticalLine   = '|'
	examineOpenBracket    = '['
	examineCloseBracket   = ']'
)

// examineCell is the world representation and display name of one cell.
type examineCell struct {
	glyph rune
	name  string
	color sdl.Color
}

// examineEntry is one distinct tile or monster type found on the map. Anchors
// lists every cell where that type occurs; the layout picks one representative
// anchor to label.
type examineEntry struct {
	key     string
	monster bool
	glyph   rune
	name    string
	color   sdl.Color
	anchors []pos
}

// examinePlacement is one entry positioned on the examine overlay. LabelX and
// LabelY are the top-left cell of the bracketed name.
type examinePlacement struct {
	entry     examineEntry
	anchor    pos
	labelX    int
	labelY    int
	labelW    int
	connector []pos
}

// examineTileCellAt returns the tile representation and name at (x, y),
// ignoring any monster standing there.
func (g *Game) examineTileCellAt(x, y int) (examineCell, bool) {
	if g == nil || g.gameMap == nil {
		return examineCell{}, false
	}
	key, inBounds := g.gameMap.RuneAt(x, y)
	if !inBounds {
		return examineCell{}, false
	}

	tile, ok := g.tileAt(x, y)
	if !ok {
		glyph := key
		if g.tiles != nil {
			glyph = '?'
		}
		return examineCell{glyph: glyph, name: string(key), color: colorYellow}, true
	}

	glyph, fg, _ := g.tileAppearance(x, y, key)
	name := tile.Name
	if name == "" {
		name = string(key)
	}
	return examineCell{glyph: glyph, name: name, color: fg}, true
}

// examineDistinctEntries scans the whole map and returns one entry per distinct
// tile name and per distinct monster name, in row-major first-seen order. The
// underlying tile is collected even when a monster currently covers it.
func (g *Game) examineDistinctEntries() []examineEntry {
	if g == nil || g.gameMap == nil {
		return nil
	}

	var entries []examineEntry
	index := make(map[string]int)
	add := func(key string, monster bool, cell examineCell, p pos) {
		if i, ok := index[key]; ok {
			entries[i].anchors = append(entries[i].anchors, p)
			return
		}
		index[key] = len(entries)
		entries = append(entries, examineEntry{
			key:     key,
			monster: monster,
			glyph:   cell.glyph,
			name:    cell.name,
			color:   cell.color,
			anchors: []pos{p},
		})
	}

	for y, row := range g.gameMap.Grid {
		x := 0
		for range row {
			p := pos{x: x, y: y}
			if tileCell, ok := g.examineTileCellAt(x, y); ok {
				add("tile:"+tileCell.name, false, tileCell, p)
			}
			if m := g.monsterAt(x, y); m != nil {
				glyph, color := g.monsterAppearance(m)
				name := m.def.Name
				if name == "" {
					name = string(glyph)
				}
				add("monster:"+name, true, examineCell{glyph: glyph, name: name, color: color}, p)
			}
			x++
		}
	}
	return entries
}

// examineIsWall reports whether the map cell (x, y) is a solid wall. Labels
// prefer wall cells so they obscure as little playable map content as possible.
func (g *Game) examineIsWall(x, y int) bool {
	tile, ok := g.tileAt(x, y)
	return ok && !tile.IsTransparent
}

// examineAnchorCell returns the glyph and color to draw at the placement's
// anchor. Tiles use their appearance at that exact occurrence, since one type
// can have multiple glyph variants (for example the wall box-drawing family).
func (g *Game) examineAnchorCell(p examinePlacement) examineCell {
	if !p.entry.monster {
		if cell, ok := g.examineTileCellAt(p.anchor.x, p.anchor.y); ok {
			return cell
		}
	}
	return examineCell{glyph: p.entry.glyph, name: p.entry.name, color: p.entry.color}
}

// layoutExaminePlacements chooses one anchor per entry and places every
// bracketed label inside the viewport without overlaps. Labels stay as close
// to their anchor as possible, prefer solid wall cells, and keep at least one
// blank column between labels sharing a row. isWall may be nil.
func layoutExaminePlacements(entries []examineEntry, player pos, isWall func(x, y int) bool) []examinePlacement {
	if len(entries) == 0 {
		return nil
	}

	wall := make([]bool, viewportCols*viewportRows)
	if isWall != nil {
		for y := range viewportRows {
			for x := range viewportCols {
				wall[y*viewportCols+x] = isWall(x, y)
			}
		}
	}
	wallAt := func(x, y int) bool {
		if x < 0 || y < 0 || x >= viewportCols || y >= viewportRows {
			return false
		}
		return wall[y*viewportCols+x]
	}
	neighborWalls := func(p pos) int {
		score := 0
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if wallAt(p.x+dx, p.y+dy) {
					score++
				}
			}
		}
		return score
	}

	// Cells occupied by monsters are reserved for their monster entries, so a
	// tile anchor never hides under a monster unless that is its only location.
	monsterCells := make(map[pos]bool)
	for _, e := range entries {
		if !e.monster {
			continue
		}
		for _, p := range e.anchors {
			monsterCells[p] = true
		}
	}

	placements := make([]examinePlacement, 0, len(entries))
	used := map[pos]bool{player: true}
	chooseAnchor := func(e examineEntry, forbidden map[pos]bool) (pos, bool) {
		var best pos
		bestScore := -1
		found := false
		for _, p := range e.anchors {
			if used[p] || forbidden[p] {
				continue
			}
			score := neighborWalls(p)
			if !found || score > bestScore {
				best, bestScore, found = p, score, true
			}
		}
		if !found {
			for _, p := range e.anchors {
				if !used[p] {
					return p, true
				}
			}
		}
		return best, found
	}

	// Place tile anchors first (avoiding monster cells), then monsters. Within
	// each pass preserve the entry order so the result is deterministic.
	byKey := make(map[string]examinePlacement, len(entries))
	for pass := range 2 {
		for _, e := range entries {
			if e.monster != (pass == 1) {
				continue
			}
			var forbidden map[pos]bool
			if !e.monster {
				forbidden = monsterCells
			}
			anchor, ok := chooseAnchor(e, forbidden)
			if !ok {
				continue
			}
			used[anchor] = true
			byKey[e.key] = examinePlacement{entry: e, anchor: anchor}
		}
	}
	for _, e := range entries {
		if p, ok := byKey[e.key]; ok {
			placements = append(placements, p)
		}
	}
	if len(placements) == 0 {
		return nil
	}

	blocked := make([]bool, viewportCols*viewportRows)
	mark := func(x, y int) {
		if x >= 0 && y >= 0 && x < viewportCols && y < viewportRows {
			blocked[y*viewportCols+x] = true
		}
	}
	isBlocked := func(x, y int) bool {
		if x < 0 || y < 0 || x >= viewportCols || y >= viewportRows {
			return true
		}
		return blocked[y*viewportCols+x]
	}
	mark(player.x, player.y)
	for _, p := range placements {
		mark(p.anchor.x, p.anchor.y)
	}

	for i := range placements {
		p := &placements[i]
		w := examineLabelWidth(p.entry.name)
		bestScore := 0
		found := false
		var labelX, labelY int
		var connector []pos

		for ly := range viewportRows {
			for lx := 0; lx+w <= viewportCols; lx++ {
				free := true
				for x := lx; x < lx+w; x++ {
					if isBlocked(x, ly) {
						free = false
						break
					}
				}
				if !free {
					continue
				}

				ax, ay := p.anchor.x, p.anchor.y
				gap := 0
				if lx > ax {
					gap = lx - ax - 1
				} else if lx+w-1 < ax {
					gap = ax - (lx + w - 1) - 1
				}
				dy := ay - ly
				if dy < 0 {
					dy = -dy
				}
				if dy == 0 && gap == 0 {
					// Same row, touching the anchor glyph: keep a blank cell.
					continue
				}

				var cells []pos
				aligned := false
				if dy == 0 {
					aligned = true
					if lx > ax {
						for x := ax + 1; x < lx; x++ {
							if isBlocked(x, ly) {
								free = false
								break
							}
							cells = append(cells, pos{x: x, y: ly})
						}
					} else {
						for x := lx + w; x < ax; x++ {
							if isBlocked(x, ly) {
								free = false
								break
							}
							cells = append(cells, pos{x: x, y: ly})
						}
					}
				} else if gap == 0 && ly < ay {
					aligned = true
					for y := ly + 1; y < ay; y++ {
						if isBlocked(ax, y) {
							free = false
							break
						}
						cells = append(cells, pos{x: ax, y: y})
					}
				} else if gap == 0 {
					aligned = true
					for y := ay + 1; y < ly; y++ {
						if isBlocked(ax, y) {
							free = false
							break
						}
						cells = append(cells, pos{x: ax, y: y})
					}
				}
				if !free {
					continue
				}

				dist := gap
				if dy > 0 {
					if gap == 0 {
						dist = dy
					} else {
						dist = gap + dy
					}
				}
				nonWall := 0
				for x := lx; x < lx+w; x++ {
					if !wallAt(x, ly) {
						nonWall++
					}
				}
				score := dist * 1000
				if dy > 0 {
					score += 300
				}
				if lx < ax {
					score += 100
				}
				if gap > 0 && dy > 0 {
					score += 200
				}
				if !aligned {
					score += 100
				}
				score += nonWall * 2

				if !found || score < bestScore {
					found = true
					bestScore = score
					labelX, labelY = lx, ly
					connector = cells
				}
			}
		}
		if !found {
			continue
		}

		p.labelX = labelX
		p.labelY = labelY
		p.labelW = w
		p.connector = connector
		for x := labelX; x < labelX+w; x++ {
			mark(x, labelY)
		}
		// Keep one blank cell on either side of a label so two entries on the
		// same row are always visibly separated.
		mark(labelX-1, labelY)
		mark(labelX+w, labelY)
		for _, c := range connector {
			mark(c.x, c.y)
		}
	}
	return placements
}

// examinePlayerColor returns the configured player color, falling back to
// white when the game was not configured (for example in tests).
func (g *Game) examinePlayerColor() sdl.Color {
	if g.playerColor.A == 0 {
		return colorWhite
	}
	return g.playerColor
}

// examineThemeColor returns a resolved theme color, falling back to white for
// the primary text and grey for the shaded/dimmed text.
func (g *Game) examineThemeColor(name string, fallback sdl.Color) sdl.Color {
	if c, ok := g.themeColors[name]; ok && c.A != 0 {
		return c
	}
	return fallback
}

// drawExamineScreen renders the examine overlay: the map is dimmed, the player
// keeps its place on the map, and one representative occurrence of every
// distinct tile and monster type is highlighted with a bracketed name nearby.
func (g *Game) drawExamineScreen() error {
	if err := g.drawSceneTint(g.overlayTint); err != nil {
		return err
	}
	if g.player == nil || g.gameMap == nil {
		return nil
	}

	dim := g.examineThemeColor(themePrimaryShade, colorGrey)
	white := g.examineThemeColor(themePrimary, colorWhite)

	playerPos := pos{x: g.player.X, y: g.player.Y}
	entries := g.examineDistinctEntries()
	placements := layoutExaminePlacements(entries, playerPos, g.examineIsWall)

	for _, p := range placements {
		for _, c := range p.connector {
			char := examineHorizontalLine
			if c.x == p.anchor.x && c.y != p.anchor.y {
				char = examineVerticalLine
			}
			if err := g.drawTextRowAlpha(string(char), float64(c.x), float64(c.y), dim, 255); err != nil {
				return err
			}
		}
	}

	for _, p := range placements {
		cell := g.examineAnchorCell(p)
		if err := g.drawExamineCell(cell, p.anchor.x, p.anchor.y); err != nil {
			return err
		}
	}

	if err := g.drawTextRowAlpha(string(examinePlayerGlyph), float64(playerPos.x), float64(playerPos.y), g.examinePlayerColor(), 255); err != nil {
		return err
	}

	for _, p := range placements {
		if p.labelW == 0 {
			continue
		}
		if err := g.drawExamineLabel(p.entry.name, p.labelX, p.labelY, dim, white); err != nil {
			return err
		}
	}

	return nil
}

// drawExamineCell draws the world glyph for a targeted cell.
func (g *Game) drawExamineCell(cell examineCell, x, y int) error {
	color := cell.color
	if color.A == 0 {
		color = colorWhite
	}
	return g.drawTextRowAlpha(string(cell.glyph), float64(x), float64(y), color, 255)
}

// examineLabelWidth returns the rune width of the bracketed name label.
func examineLabelWidth(name string) int {
	return utf8.RuneCountInString(name) + 2
}

// drawExamineLabel draws "[name]" with dim brackets and a white name starting
// at column x on row y.
func (g *Game) drawExamineLabel(name string, x, y int, dim, white sdl.Color) error {
	if err := g.drawTextRowAlpha(string(examineOpenBracket), float64(x), float64(y), dim, 255); err != nil {
		return err
	}
	if err := g.drawTextRowAlpha(name, float64(x+1), float64(y), white, 255); err != nil {
		return err
	}
	return g.drawTextRowAlpha(string(examineCloseBracket), float64(x+1+utf8.RuneCountInString(name)), float64(y), dim, 255)
}
