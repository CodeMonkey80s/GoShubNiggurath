package game

import (
	"fmt"
	"unicode/utf8"
)

const (
	helpHeader    = "keybindings"
	helpHeaderRow = 1
	helpKeyColumn = 5
)

// keybindingLine is one row of the help screen. An empty key marks a blank
// separator row between groups.
type keybindingLine struct {
	key         string
	description string
}

// coreHelpKeybindings are the non-ability controls shown at the top of the
// help list.
var coreHelpKeybindings = []keybindingLine{
	{key: "?", description: "show keybindings"},
	{key: "@", description: "explain HUD"},
	{key: "hjkl", description: "move or attack"},
	{key: "esc", description: "die"},
	{key: "space", description: "consume corpse or wait"},
}

// abilityHelpDescriptions gives each ability a short description for the help
// screen, indexed by ability ID.
var abilityHelpDescriptions = [abilityCount]string{
	abilityMutate:     "mutate     - raise max HP or AP",
	abilityStomp:      "stomp      - stun adjacent enemies",
	abilityPrey:       "prey       - reveal enemy health",
	abilityTeleport:   "teleport   - jump to a visited tile",
	abilityBleat:      "bleat      - confuse enemies in a line",
	abilityFrenzy:     "frenzy     - strike adjacent enemies",
	abilityRegenerate: "regenerate - restore health",
}

// abilityHelpKey returns the keybinding label shown for an ability on the help
// screen. Bleat is directional, so it displays its uppercase HJKL binding
// rather than its HUD key.
func abilityHelpKey(id int) string {
	if id == abilityBleat {
		return "HJKL"
	}
	if id < 0 || id >= abilityCount {
		return "?"
	}
	return string(abilityKeys[id])
}

// helpKeybindings returns the rows and ability rows for the player's enabled
// abilities, with a blank separator row between the two groups.
func helpKeybindings(p *Player) []keybindingLine {
	lines := append([]keybindingLine(nil), coreHelpKeybindings...)
	lines = append(lines, keybindingLine{})
	for id := range abilityCount {
		if p != nil && !p.Abilities[id] {
			continue
		}
		lines = append(lines, keybindingLine{
			key:         abilityHelpKey(id),
			description: abilityHelpDescriptions[id],
		})
	}
	return lines
}

// drawHelpScreen renders the help overlay: a full-screen tint like the title
// and end screens, a header at the top and the keybinding list centered below
// it.
func (g *Game) drawHelpScreen() error {
	if err := g.drawSceneTint(g.overlayTint); err != nil {
		return err
	}

	headerX := float64(viewportCols-utf8.RuneCountInString(helpHeader)) / 2
	if err := g.drawTextRowAlpha(helpHeader, headerX, float64(helpHeaderRow), g.themeColors[themeSecondary], 255); err != nil {
		return err
	}

	entries := helpKeybindings(g.player)
	maxWidth := 0
	for _, line := range entries {
		if line.key == "" {
			continue
		}
		width := helpKeyColumn + 1 + utf8.RuneCountInString(line.description)
		if width > maxWidth {
			maxWidth = width
		}
	}

	startX := float64(viewportCols-maxWidth) / 2
	startRow := (viewportRows - len(entries)) / 2
	for i, line := range entries {
		if line.key == "" {
			continue
		}
		text := fmt.Sprintf("{theme_secondary}%-*s{theme_primary} %s", helpKeyColumn, line.key, line.description)
		if err := g.drawRichTextRowAlpha(text, startX, float64(startRow+i), 255); err != nil {
			return err
		}
	}
	return nil
}
