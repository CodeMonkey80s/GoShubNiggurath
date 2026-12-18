package game

import (
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"github.com/veandco/go-sdl2/sdl"
)

// typingOverlay holds the timing for the animated end screens: a brief delay,
// a stepped tint fade, typewriter text and a cursor that blinks a fixed number
// of times before stopping.
type typingOverlay struct {
	delay               time.Duration
	tintFadeDuration    time.Duration
	tintFadeSteps       int
	typeInterval        time.Duration
	cursorBlinkInterval time.Duration
	cursorBlinkCount    int
}

// fadeOverlay holds the timing for a stepped fade-in. The fade lasts duration
// and is quantized into steps visible alpha levels.
type fadeOverlay struct {
	duration time.Duration
	steps    int
}

// alpha returns the faded alpha at elapsed time into the fade. It starts
// transparent, steps up over the duration, then holds full opacity.
func (o fadeOverlay) alpha(elapsed time.Duration) uint8 {
	if elapsed <= 0 {
		return 0
	}
	if elapsed >= o.duration {
		return 255
	}
	step := min(int(elapsed*time.Duration(o.steps)/o.duration), o.steps)
	return uint8(255 * step / o.steps)
}

// titleCoverAlpha returns the alpha of the black cover drawn over the title
// screen. It starts fully opaque at the beginning of the game and fades to
// transparent, revealing the finished title screen beneath it.
func titleCoverAlpha(elapsed time.Duration) uint8 {
	return 255 - titleFade.alpha(elapsed)
}

var (
	// titleFade controls how the black cover fades away from the title screen
	// at the start of the game.
	titleFade = fadeOverlay{
		duration: 200 * time.Millisecond,
		steps:    10,
	}

	// titleFadeOut controls how the black cover fades in over the title screen
	// before switching to the game map.
	titleFadeOut = fadeOverlay{
		duration: 200 * time.Millisecond,
		steps:    10,
	}

	// mapFadeOut controls how the black cover fades in over the current map
	// before an elevator transition loads the next map.
	mapFadeOut = fadeOverlay{
		duration: 200 * time.Millisecond,
		steps:    10,
	}

	// mapFadeIn controls how the black cover fades away after a map change.
	mapFadeIn = fadeOverlay{
		duration: 200 * time.Millisecond,
		steps:    10,
	}

	// deathOverlay keeps the corpse and any killing blow animation visible
	// before the death screen replaces the play scene.
	deathOverlay = typingOverlay{
		delay:               200 * time.Millisecond,
		tintFadeDuration:    200 * time.Millisecond,
		tintFadeSteps:       10,
		typeInterval:        100 * time.Millisecond,
		cursorBlinkInterval: 100 * time.Millisecond,
		cursorBlinkCount:    3,
	}

	// winOverlay uses the same animation approach as the death screen.
	winOverlay = deathOverlay
)

// Text typed out on the end screens; the trailing underscore is the cursor,
// not part of these strings.
const (
	deathText = "died"
	winText   = "escaped"
)

// scene identifies which screen is currently active. The game starts on the
// title screen, moves to the playing scene once the player presses space,
// moves to the death scene when the player presses escape, and moves to the
// win scene after leaving the final map. The help and HUD help scenes overlay
// the map while playing and return to it when space is pressed. The examine
// scene also overlays the map and closes on space.
type scene int

const (
	sceneTitle scene = iota
	scenePlaying
	sceneDeath
	sceneWin
	sceneHelp
	sceneHUDHelp
	sceneExamine
)

// defaultOverlayTint is used when a scene tint is not set: 70% black.
var defaultOverlayTint = sdl.Color{R: 0, G: 0, B: 0, A: 179}

// pendingInput holds one action key pressed while the player was busy. It is
// replayed once the current slide, bump or teleport animation finishes.
type pendingInput struct {
	sym    sdl.Keycode
	mod    sdl.Keymod
	active bool
}

func (g *Game) clearPendingInput() {
	g.pendingInput = pendingInput{}
}

// flushPendingInput replays a buffered action once the player is free.
func (g *Game) flushPendingInput() {
	if !g.pendingInput.active {
		return
	}
	if g.scene != scenePlaying || g.travelTarget != "" {
		g.clearPendingInput()
		return
	}
	if g.player == nil || g.player.dead || g.player.busy() {
		return
	}
	pending := g.pendingInput
	g.clearPendingInput()
	g.handleKeyMod(pending.sym, pending.mod)
}

// handleKey routes an unmodified key press based on the active scene and
// reports whether the game should quit.
func (g *Game) handleKey(sym sdl.Keycode) bool {
	return g.handleKeyMod(sym, 0)
}

// handleKeyMod routes a key press with its modifier state based on the active
// scene and reports whether the game should quit.
func (g *Game) handleKeyMod(sym sdl.Keycode, mod sdl.Keymod) bool {
	// Sound can be toggled from any scene except the end screens, where any
	// key quits the game.
	if g.scene != sceneDeath && g.scene != sceneWin && isSoundToggleKey(sym, mod) {
		g.toggleSound()
		return false
	}
	switch g.scene {
	case sceneTitle:
		switch sym {
		case sdl.K_SPACE:
			if !g.titleExiting {
				g.playSound(soundCueTitleStart)
				g.titleExiting = true
				g.titleFadeOutElapsed = 0
			}
		case sdl.K_ESCAPE:
			return true
		}
	case scenePlaying:
		// Ignore input while the screen fades around a map transition.
		if g.travelTarget != "" {
			return false
		}
		if isHelpKey(sym, mod) {
			g.clearPendingInput()
			g.playSound(soundCueUIOpen)
			g.scene = sceneHelp
			return false
		}
		if isHUDHelpKey(sym, mod) {
			g.clearPendingInput()
			g.playSound(soundCueUIOpen)
			g.scene = sceneHUDHelp
			return false
		}
		if sym == sdl.K_x {
			g.clearPendingInput()
			g.playSound(soundCueUIOpen)
			g.scene = sceneExamine
			return false
		}
		if g.player != nil && g.player.busy() && isPlayerActionKey(sym) {
			g.pendingInput = pendingInput{sym: sym, mod: mod, active: true}
			return false
		}
		if g.player != nil && g.player.stunned() && isPlayerActionKey(sym) {
			g.skipStunnedPlayerTurn()
			return false
		}
		switch sym {
		case sdl.K_ESCAPE:
			g.killPlayer()
		case sdl.K_1:
			g.handleMapNumberKey(1)
		case sdl.K_2:
			g.handleMapNumberKey(2)
		case sdl.K_3:
			g.handleMapNumberKey(3)
		case sdl.K_4:
			g.handleMapNumberKey(4)
		case sdl.K_5:
			g.handleMapNumberKey(5)
		case sdl.K_SPACE:
			g.consumePlayer()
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
	case sceneHelp, sceneHUDHelp, sceneExamine:
		if sym == sdl.K_SPACE || sym == sdl.K_ESCAPE {
			g.playSound(soundCueUIClose)
			g.scene = scenePlaying
		}
	case sceneDeath, sceneWin:
		// Any key quits from the death and win screens.
		return true
	}
	return false
}

// isHelpKey reports whether a key press is the help shortcut: '?' as produced
// by Shift+/ on a US layout, or the dedicated '?' key on layouts that have one.
func isHelpKey(sym sdl.Keycode, mod sdl.Keymod) bool {
	return sym == sdl.K_QUESTION || (sym == sdl.K_SLASH && mod&sdl.KMOD_SHIFT != 0)
}

// isHUDHelpKey reports whether a key press is the HUD explanation shortcut:
// '@' as produced by Shift+2 on a US layout, or the dedicated '@' key on
// layouts that have one.
func isHUDHelpKey(sym sdl.Keycode, mod sdl.Keymod) bool {
	return sym == sdl.K_AT || (sym == sdl.K_2 && mod&sdl.KMOD_SHIFT != 0)
}

// isSoundToggleKey reports whether a key press is the sound toggle shortcut:
// '#' as produced by Shift+3 on a US layout, or the dedicated '#' key on
// layouts that have one.
func isSoundToggleKey(sym sdl.Keycode, mod sdl.Keymod) bool {
	return sym == sdl.K_HASH || (sym == sdl.K_3 && mod&sdl.KMOD_SHIFT != 0)
}

// isPlayerActionKey reports whether a key would normally consume a player
// action. Other keys remain inert while stunned; Escape is never an action.
func isPlayerActionKey(sym sdl.Keycode) bool {
	switch sym {
	case sdl.K_SPACE, sdl.K_h, sdl.K_LEFT, sdl.K_l, sdl.K_RIGHT,
		sdl.K_k, sdl.K_UP, sdl.K_j, sdl.K_DOWN:
		return true
	}
	_, ok := abilityForKey(sym)
	return ok
}

// abilityForKey maps a key press to the ability it activates using the same
// abilityKeys table the HUD displays.
func abilityForKey(sym sdl.Keycode) (int, bool) {
	for id, def := range abilityDefs {
		if sym == sdl.Keycode(def.key) {
			return id, true
		}
	}
	return 0, false
}

// handleAbilityKey activates the ability bound to an input key. Abilities
// without an implementation yet are ignored.
func (g *Game) handleAbilityKey(id int) {
	if id < 0 || id >= abilityCount {
		return
	}
	if activate := abilityDefs[id].activate; activate != nil {
		activate(g)
	}
}

const titleYear = "2026"

// titleLines is the ASCII-art title block. The heavy box-drawing glyphs from
// the design mockup are replaced with the light CP437 forms available in the
// bitmap font. Rich text tags color the art and tagline with theme colors.
var titleLines = []string{
	"{theme_primary} ┌┐┐   ┐   ┬┐{theme_secondary}•{theme_primary}           ┐ ",
	"{theme_primary} └┐├┐┐┌├┐──││┐┌┐┌┐┐┌┌┐┌┐┼├┐",
	"{theme_primary} └┘┘└└┴└┘  ┘└└└┤└┤└┴┘ └┴└┘└",
	"               ┘ ┘{theme_tetrary} microrogue",
}

// drawTitleScreen renders the title tint overlay, the colored title block and
// the bottom footer (version, seed and year) over the map beneath it. At the
// start of the game the whole screen is covered in black, which fades away to
// reveal the finished title screen.
func (g *Game) drawTitleScreen() error {
	if err := g.drawSceneTint(g.titleTint); err != nil {
		return err
	}
	if err := g.drawRichTextBlockAlpha(titleLines, 255); err != nil {
		return err
	}
	if err := g.drawTitleFooter(255); err != nil {
		return err
	}
	coverAlpha := titleCoverAlpha(g.titleElapsed)
	if g.titleExiting {
		coverAlpha = max(coverAlpha, titleFadeOut.alpha(g.titleFadeOutElapsed))
	}
	cover := sdl.Color{R: 0, G: 0, B: 0, A: coverAlpha}
	return g.drawSceneTint(cover)
}

// drawTitleFooter renders the version, six-character hexadecimal game seed and
// year in sequence, centered on the bottom row.
func (g *Game) drawTitleFooter(alpha uint8) error {
	version := g.version
	if version == "" {
		version = fallbackVersion
	}

	hexSeed := fmt.Sprintf("%06x", g.seed&maxGameSeed)
	plain := version + "  " + hexSeed + "  " + titleYear
	text := "{theme_primary_shade}" + version +
		"{theme_primary_shade}  " + hexSeed +
		"{theme_primary_shade}  " + titleYear

	x := float64(viewportCols-utf8.RuneCountInString(plain)) / 2
	return g.drawRichTextRowAlpha(text, x, float64(viewportRows-1), alpha)
}

// typingStart is when the typewriter text begins: right after the tint has
// finished fading in.
func (o typingOverlay) typingStart() time.Duration {
	return o.delay + o.tintFadeDuration
}

// typingDone is when the final character of text has appeared.
func (o typingOverlay) typingDone(text string) time.Duration {
	return o.typingStart() + time.Duration(len([]rune(text)))*o.typeInterval
}

// tintAlpha returns the tint alpha to draw at elapsed time into the screen. It
// stays transparent during the delay, fades in over the fade duration in
// discrete steps, then holds the configured tint alpha.
func (o typingOverlay) tintAlpha(elapsed time.Duration, target uint8) uint8 {
	if elapsed <= o.delay {
		return 0
	}
	fadeElapsed := elapsed - o.delay
	if fadeElapsed >= o.tintFadeDuration {
		return target
	}
	step := min(max(int(fadeElapsed*time.Duration(o.tintFadeSteps)/o.tintFadeDuration), 0), o.tintFadeSteps)
	return uint8(int(target) * step / o.tintFadeSteps)
}

// typedCount returns how many characters of text are visible at elapsed time
// into the screen.
func (o typingOverlay) typedCount(elapsed time.Duration, text string) int {
	start := o.typingStart()
	if elapsed <= start {
		return 0
	}
	count := int((elapsed - start) / o.typeInterval)
	if total := len([]rune(text)); count > total {
		count = total
	}
	return count
}

// cursorVisible reports whether the typing cursor should be drawn at elapsed
// time into the screen. It is visible while typing, then blinks the configured
// number of times after the final character and stays visible once the blink
// sequence ends.
func (o typingOverlay) cursorVisible(elapsed time.Duration, text string) bool {
	typingDone := o.typingDone(text)
	if elapsed < typingDone {
		return true
	}
	phase := int((elapsed - typingDone) / o.cursorBlinkInterval)
	if phase >= 2*o.cursorBlinkCount {
		return true
	}
	return phase%2 == 0
}

// drawTypingScreen renders one of the animated end screens: a stepped tint
// fade, then text typed out one character at a time with a blinking cursor
// over the map beneath it. When accentStart is non-negative, characters from
// that rune offset onward use the death/health accent color.
func (g *Game) drawTypingScreen(tint sdl.Color, elapsed time.Duration, text string, accentStart int, overlay typingOverlay) error {
	tint.A = overlay.tintAlpha(elapsed, tint.A)
	if err := g.drawSceneTint(tint); err != nil {
		return err
	}
	if elapsed < overlay.typingStart() {
		return nil
	}

	typed := overlay.typedCount(elapsed, text)
	display := typingRichText(text, typed, accentStart, overlay.cursorVisible(elapsed, text))
	return g.drawRichTextFixedWidth(display, len([]rune(text))+1)
}

// typingRichText builds the rich-text string for a typed line, coloring the
// accent suffix with the bright red health theme and the cursor with the
// secondary theme.
func typingRichText(text string, typed, accentStart int, cursorVisible bool) string {
	runes := []rune(text)
	typed = max(0, min(typed, len(runes)))
	body := string(runes[:typed])
	if accentStart >= 0 && typed > accentStart {
		accentStart = min(accentStart, len(runes))
		body = string(runes[:accentStart]) + "{theme_health}" + string(runes[accentStart:typed])
	}
	display := "{theme_primary}" + body
	if cursorVisible {
		display += "{theme_secondary}_"
	}
	return display
}

// deathMessage returns the death screen text and the rune offset where the
// cause of death starts, or a negative offset when no cause is recorded.
func (g *Game) deathMessage() (string, int) {
	label := g.deathCauseLabel()
	if label == "" {
		return deathText, -1
	}
	prefix := deathText + " by "
	return prefix + label, len([]rune(prefix))
}

// deathCauseLabel returns the display name for the recorded death cause.
func (g *Game) deathCauseLabel() string {
	switch g.deathCause {
	case deathCauseMonster:
		if g.deathMonster != "" {
			return g.deathMonster
		}
		return deathCauseMonster
	case deathCauseSuicide, deathCauseAcid, deathCauseHazard:
		return g.deathCause
	default:
		return ""
	}
}

// drawDeathScreen renders the animated death overlay over the map beneath it.
func (g *Game) drawDeathScreen() error {
	text, accentStart := g.deathMessage()
	return g.drawTypingScreen(g.deathTint, g.deathElapsed, text, accentStart, deathOverlay)
}

// drawWinScreen renders the animated win overlay over the final map.
func (g *Game) drawWinScreen() error {
	return g.drawTypingScreen(g.winTint, g.winElapsed, winText, -1, winOverlay)
}

// drawSceneTint fills the whole logical surface with tint.
func (g *Game) drawSceneTint(tint sdl.Color) error {
	rect := sdl.Rect{W: g.cfg.ResolutionWidth, H: g.cfg.ResolutionHeight}
	return g.fillBlendedRect(rect, tint)
}

// fillBlendedRect fills rect with color using alpha blending. The renderer is
// temporarily switched to alpha blending, then restored.
func (g *Game) fillBlendedRect(rect sdl.Rect, color sdl.Color) error {
	if err := g.display.renderer.SetDrawBlendMode(sdl.BLENDMODE_BLEND); err != nil {
		return err
	}
	if err := g.display.renderer.SetDrawColor(color.R, color.G, color.B, color.A); err != nil {
		return err
	}
	if err := g.display.renderer.FillRect(&rect); err != nil {
		return err
	}
	return g.display.renderer.SetDrawBlendMode(sdl.BLENDMODE_NONE)
}

// drawTextRowAlpha blits text starting at tile column x on the given tile row,
// tinted with color and faded to alpha, advancing one glyph cell per rune.
// Runes missing from the atlas fall back to '?', matching tile rendering.
func (g *Game) drawTextRowAlpha(text string, x, row float64, color sdl.Color, alpha uint8) error {
	dest := sdl.Rect{
		Y: int32(math.Round(row * float64(g.display.font.cellHeight))),
		W: g.display.font.cellWidth,
		H: g.display.font.cellHeight,
	}
	for _, r := range text {
		dest.X = int32(math.Round(x * float64(g.display.font.cellWidth)))
		if err := g.blitGlyphAlpha(dest, r, color, alpha); err != nil {
			return err
		}
		x++
	}
	return nil
}
