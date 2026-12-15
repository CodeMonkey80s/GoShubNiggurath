package game

import (
	"math"
	"time"

	"github.com/veandco/go-sdl2/sdl"
)

// deathScreenDelay is how long the corpse and any killing blow animation stay
// visible before the death screen replaces the play scene.
const deathScreenDelay = 500 * time.Millisecond

// scene identifies which screen is currently active. The game starts on the
// title screen, moves to the playing scene once the player presses space,
// moves to the death scene when the player presses escape, and moves to the
// win scene after leaving the final map.
type scene int

const (
	sceneTitle scene = iota
	scenePlaying
	sceneDeath
	sceneWin
)

// defaultOverlayTint is used when a scene tint is not set: 70% black.
var defaultOverlayTint = sdl.Color{R: 0, G: 0, B: 0, A: 179}

// handleKey routes a key press based on the active scene and reports whether
// the game should quit.
func (g *Game) handleKey(sym sdl.Keycode) bool {
	switch g.scene {
	case sceneTitle:
		switch sym {
		case sdl.K_SPACE:
			g.scene = scenePlaying
		case sdl.K_ESCAPE:
			return true
		}
	case scenePlaying:
		switch sym {
		case sdl.K_ESCAPE:
			g.killPlayer()
		case sdl.K_SPACE:
			if g.preyVision {
				g.preyVision = false
			} else {
				g.consumePlayer()
			}
		case sdl.K_h, sdl.K_LEFT:
			g.movePlayer(-1, 0)
		case sdl.K_l, sdl.K_RIGHT:
			g.movePlayer(1, 0)
		case sdl.K_k, sdl.K_UP:
			g.movePlayer(0, -1)
		case sdl.K_j, sdl.K_DOWN:
			g.movePlayer(0, 1)
		default:
			if id, ok := abilityForKey(sym); ok {
				g.handleAbilityKey(id)
			}
		}
	case sceneDeath, sceneWin:
		// Any key quits from the death and win screens.
		return true
	}
	return false
}

// abilityForKey maps a key press to the ability it activates using the same
// abilityKeys table the HUD displays.
func abilityForKey(sym sdl.Keycode) (int, bool) {
	for id, key := range abilityKeys {
		if sym == sdl.Keycode(key) {
			return id, true
		}
	}
	return 0, false
}

// handleAbilityKey activates the ability bound to an input key. Abilities
// without an implementation yet are ignored.
func (g *Game) handleAbilityKey(id int) {
	switch id {
	case abilityMutate:
		g.mutatePlayer()
	case abilityStomp:
		g.stompPlayer()
	case abilityPrey:
		g.preyPlayer()
	case abilityTeleport:
		g.teleportPlayer()
	case abilityRegenerate:
		g.regeneratePlayer()
	}
}

// drawTitleScreen renders the title tint overlay and the colored title with
// the player's generated name over the map beneath it.
func (g *Game) drawTitleScreen() error {
	if err := g.drawSceneTint(g.titleTint); err != nil {
		return err
	}
	return g.drawRichText("{theme_primary_shade}────────────────────[ {theme_primary}lab{theme_secondary}47{theme_primary_shade} ]────────────────────")
}

// drawDeathScreen renders the death tint overlay and the colored death text
// over the map beneath it.
func (g *Game) drawDeathScreen() error {
	if err := g.drawSceneTint(g.deathTint); err != nil {
		return err
	}
	return g.drawRichText("{theme_primary}died{theme_secondary}_")
}

// drawWinScreen renders the win tint overlay and the colored escaped text over
// the final map.
func (g *Game) drawWinScreen() error {
	if err := g.drawSceneTint(g.winTint); err != nil {
		return err
	}
	return g.drawRichText("{theme_primary}escaped{theme_secondary}_")
}

// drawSceneTint fills the whole logical surface with tint. The renderer is
// temporarily switched to alpha blending so the tint's alpha is applied, then
// restored.
func (g *Game) drawSceneTint(tint sdl.Color) error {
	if err := g.renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		return err
	}
	if err := g.renderer.SetDrawColor(tint.R, tint.G, tint.B, tint.A); err != nil {
		return err
	}
	rect := sdl.Rect{W: g.cfg.ResolutionWidth, H: g.cfg.ResolutionHeight}
	if err := g.renderer.FillRect(&rect); err != nil {
		return err
	}
	return g.renderer.SetDrawBlendMode(sdl.BLENDMODE_NONE)
}

// drawText blits text starting at tile column x on the vertically centered
// row, tinted with color, advancing one glyph cell per rune. Runes missing
// from the atlas fall back to '?', matching tile rendering.
func (g *Game) drawText(text string, x float64, color sdl.Color) error {
	return g.drawTextRow(text, x, float64(viewportRows)/2, color)
}

// drawTextRow blits text starting at tile column x on the given tile row,
// tinted with color, advancing one glyph cell per rune. Runes missing from the
// atlas fall back to '?', matching tile rendering.
func (g *Game) drawTextRow(text string, x, row float64, color sdl.Color) error {
	dest := sdl.Rect{
		Y: int32(math.Round(row * float64(g.font.cellHeight))),
		W: g.font.cellWidth,
		H: g.font.cellHeight,
	}
	for _, r := range text {
		dest.X = int32(math.Round(x * float64(g.font.cellWidth)))
		if err := g.blitGlyph(dest, r, color); err != nil {
			return err
		}
		x++
	}
	return nil
}
