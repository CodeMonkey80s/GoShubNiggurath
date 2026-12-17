package game

import (
	"fmt"
	"unicode/utf8"

	"lab47v1/internal/config"
)

const (
	hudHelpHeader    = "HUD"
	hudHelpHeaderRow = 1
	hudHelpSampleRow = 4
)

// startingHUDPlayer returns a sample player in the game's configured initial
// state, used to render the HUD example with all abilities enabled.
func startingHUDPlayer(cfg *config.Config) *Player {
	hp, maxHP := initialHP, initialMaxHP
	ap, maxAP := initialAP, initialMaxAP
	if cfg != nil {
		if cfg.PlayerHP > 0 {
			hp, maxHP = cfg.PlayerHP, cfg.PlayerHP
		}
		if cfg.PlayerAP > 0 {
			ap, maxAP = cfg.PlayerAP, cfg.PlayerAP
		}
	}
	var abilities [abilityCount]bool
	for id := range abilityCount {
		abilities[id] = true
	}
	return &Player{
		HP:        hp,
		MaxHP:     maxHP,
		AP:        ap,
		MaxAP:     maxAP,
		Abilities: abilities,
	}
}

// allAbilityIDs returns every ability ID in HUD order.
func allAbilityIDs() []int {
	ids := make([]int, 0, abilityCount)
	for id := range abilityCount {
		ids = append(ids, id)
	}
	return ids
}

// drawStartingHUD renders the HUD row for the given player state using the
// same layout as the in-game bottom HUD, with ability letters always shown.
func (g *Game) drawStartingHUD(row float64, p *Player) error {
	abilities := allAbilityIDs()
	hpWidth := p.MaxHP
	abWidth := len(abilities)
	apWidth := p.MaxAP

	total := hpWidth + 1 + abWidth + 1 + apWidth
	x := float64(viewportCols-total) / 2

	if err := g.drawVitalsBar(x, row, p.HP, p.MaxHP, true,
		g.themeColors[themeHealth], g.themeColors[themeHealthShade]); err != nil {
		return err
	}

	x += float64(hpWidth + 1)
	if err := g.drawAbilitiesFor(x, row, abilities, p, true); err != nil {
		return err
	}

	x += float64(abWidth + 1)
	return g.drawVitalsBar(x, row, p.AP, p.MaxAP, false,
		g.themeColors[themeAction], g.themeColors[themeActionShade])
}

// hudHelpLegendLines returns the colored legend explaining the HUD squares,
// ability letter colors and each ability letter for the configured initial
// player state.
func hudHelpLegendLines(cfg *config.Config) []string {
	lines := []string{
		fmt.Sprintf("{%s}%c{theme_primary}  bright - current HP", themeHealth, hudPointGlyph),
		fmt.Sprintf("{%s}%c{theme_primary}  dim    - max HP", themeHealthShade, hudPointGlyph),
		fmt.Sprintf("{%s}%c{theme_primary}  bright - current AP", themeAction, hudPointGlyph),
		fmt.Sprintf("{%s}%c{theme_primary}  dim    - max AP", themeActionShade, hudPointGlyph),
		"",
		fmt.Sprintf("{%s}%c{theme_primary}  bright letter - ability usable", themeAbility, abilityKeys[abilityStomp]),
		fmt.Sprintf("{%s}%c{theme_primary}  dim letter    - not enough AP", themeAbilityShade, abilityKeys[abilityMutate]),
		"",
	}

	sample := startingHUDPlayer(cfg)
	for id := range abilityCount {
		color := themeAbility
		if !abilityAvailable(id, sample) {
			color = themeAbilityShade
		}
		lines = append(lines, fmt.Sprintf("{%s}%c{theme_primary}  %s",
			color, abilityGlyph(id, true), abilityHelpDescriptions[id]))
	}
	return lines
}

// richTextWidth returns the visible rune width of a formatted rich-text line.
func (g *Game) richTextWidth(text string) int {
	segments := parseRichText(text, g.themeColors[themePrimary], g.resolveTextColor)
	width := 0
	for _, segment := range segments {
		width += utf8.RuneCountInString(segment.text)
	}
	return width
}

// drawHUDHelpScreen renders the HUD explanation overlay: the tinted backdrop,
// a header, an example HUD in the starting state and a centered legend below.
func (g *Game) drawHUDHelpScreen() error {
	if err := g.drawSceneTint(g.overlayTint); err != nil {
		return err
	}

	headerX := float64(viewportCols-utf8.RuneCountInString(hudHelpHeader)) / 2
	if err := g.drawTextRowAlpha(hudHelpHeader, headerX, float64(hudHelpHeaderRow), g.themeColors[themeSecondary], 255); err != nil {
		return err
	}

	if err := g.drawStartingHUD(float64(hudHelpSampleRow), startingHUDPlayer(g.cfg)); err != nil {
		return err
	}

	legend := hudHelpLegendLines(g.cfg)
	maxWidth := 0
	for _, line := range legend {
		if width := g.richTextWidth(line); width > maxWidth {
			maxWidth = width
		}
	}

	startX := float64(viewportCols-maxWidth) / 2
	startRow := (viewportRows - len(legend)) / 2
	for i, line := range legend {
		if line == "" {
			continue
		}
		if err := g.drawRichTextRowAlpha(line, startX, float64(startRow+i), 255); err != nil {
			return err
		}
	}
	return nil
}
