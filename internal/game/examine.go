package game

import (
	"unicode/utf8"

	"github.com/veandco/go-sdl2/sdl"
)

// Examine screen glyphs and layout. The player sits at the center of the
// viewport and each cardinal direction shows the adjacent cell's world glyph
// connected to a bracketed name.
const (
	examinePlayerGlyph = '@'

	examineHorizontalLine = '─'
	examineVerticalLine   = '|'
	examineTopCorner      = '┌'
	examineBottomCorner   = '└'
	examineOpenBracket    = '['
	examineCloseBracket   = ']'

	// examineLabelOffset is how many cells from the player the label begins
	// (east/south) or ends (west). Horizontal connectors occupy the two cells
	// between the adjacent glyph and the label; vertical connectors use one
	// pipe and a corner.
	examineLabelOffset = 4
)

// examineCell is the world representation and display name of one cell.
type examineCell struct {
	glyph rune
	name  string
	color sdl.Color
}

// examineSurroundings holds the adjacent cells in the four cardinal
// directions around the player. A zero cell with ok=false means the direction
// has no in-bounds cell to examine.
type examineSurroundings struct {
	north examineCell
	south examineCell
	west  examineCell
	east  examineCell

	northOK bool
	southOK bool
	westOK  bool
	eastOK  bool
}

// examineCellAt returns the world representation and name of the cell at
// (x, y). Monsters take precedence over their underlying tile.
func (g *Game) examineCellAt(x, y int) (examineCell, bool) {
	if g == nil || g.gameMap == nil {
		return examineCell{}, false
	}
	key, inBounds := g.gameMap.RuneAt(x, y)
	if !inBounds {
		return examineCell{}, false
	}

	if m := g.monsterAt(x, y); m != nil {
		glyph, color := g.monsterAppearance(m)
		return examineCell{glyph: glyph, name: m.def.Name, color: color}, true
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

// examineSurroundingsAt returns the examine cells immediately north, south,
// west and east of the player. Cells outside the map are marked absent.
func (g *Game) examineSurroundingsAt() examineSurroundings {
	if g == nil || g.player == nil {
		return examineSurroundings{}
	}
	var s examineSurroundings
	px, py := g.player.X, g.player.Y
	s.north, s.northOK = g.examineCellAt(px, py-1)
	s.south, s.southOK = g.examineCellAt(px, py+1)
	s.west, s.westOK = g.examineCellAt(px-1, py)
	s.east, s.eastOK = g.examineCellAt(px+1, py)
	return s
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

// drawExamineScreen renders the examine overlay: the same dim tint as the help
// screen, the player at the center, and the four cardinal cells with their
// names connected by dim lines.
func (g *Game) drawExamineScreen() error {
	if err := g.drawSceneTint(g.overlayTint); err != nil {
		return err
	}
	if g.player == nil {
		return nil
	}

	cx := viewportCols / 2
	cy := viewportRows / 2
	dim := g.examineThemeColor(themePrimaryShade, colorGrey)
	white := g.examineThemeColor(themePrimary, colorWhite)

	if err := g.drawTextRowAlpha(string(examinePlayerGlyph), float64(cx), float64(cy), g.examinePlayerColor(), 255); err != nil {
		return err
	}

	surroundings := g.examineSurroundingsAt()

	if surroundings.northOK {
		if err := g.drawExamineCell(surroundings.north, cx, cy-1); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineVerticalLine), float64(cx), float64(cy-2), dim, 255); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineTopCorner), float64(cx), float64(cy-3), dim, 255); err != nil {
			return err
		}
		if err := g.drawExamineLabel(surroundings.north.name, cx+1, cy-3, dim, white); err != nil {
			return err
		}
	}

	if surroundings.southOK {
		if err := g.drawExamineCell(surroundings.south, cx, cy+1); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineVerticalLine), float64(cx), float64(cy+2), dim, 255); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineBottomCorner), float64(cx), float64(cy+3), dim, 255); err != nil {
			return err
		}
		if err := g.drawExamineLabel(surroundings.south.name, cx+1, cy+3, dim, white); err != nil {
			return err
		}
	}

	if surroundings.westOK {
		if err := g.drawExamineCell(surroundings.west, cx-1, cy); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineHorizontalLine)+string(examineHorizontalLine), float64(cx-3), float64(cy), dim, 255); err != nil {
			return err
		}
		labelWidth := examineLabelWidth(surroundings.west.name)
		if err := g.drawExamineLabel(surroundings.west.name, cx-examineLabelOffset-labelWidth+1, cy, dim, white); err != nil {
			return err
		}
	}

	if surroundings.eastOK {
		if err := g.drawExamineCell(surroundings.east, cx+1, cy); err != nil {
			return err
		}
		if err := g.drawTextRowAlpha(string(examineHorizontalLine)+string(examineHorizontalLine), float64(cx+2), float64(cy), dim, 255); err != nil {
			return err
		}
		if err := g.drawExamineLabel(surroundings.east.name, cx+examineLabelOffset, cy, dim, white); err != nil {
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
