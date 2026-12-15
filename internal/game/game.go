// Package game wires together the game systems and drives the SDL main loop.
package game

import (
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"os"
	"time"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

var (
	colorWhite  = sdl.Color{R: 255, G: 255, B: 255, A: 255}
	colorBlack  = sdl.Color{R: 0, G: 0, B: 0, A: 255}
	colorYellow = sdl.Color{R: 255, G: 255, B: 0, A: 255}
)

// maxGameSeed masks the seed to 24 bits so it renders as six hex characters.
const maxGameSeed = 0xFFFFFF

// Game owns the SDL resources and drives the main loop.
type Game struct {
	logger *slog.Logger

	cfg         *config.Config
	tiles       *config.TileSet
	gameMap     *config.Map
	monsterDefs *config.MonsterSet
	podSystem   *podSystem
	terminals   []*terminal
	player      *Player

	// World state.
	turn        int
	seed        int64
	rng         *rand.Rand
	monsters    []*monster
	monsterPos  map[pos]*monster
	projectiles []*projectile
	floaters    []*floater
	// bloody marks cells splattered with blood; corpses marks cells holding a
	// monster corpse.
	bloody  map[pos]bool
	corpses map[pos]bool

	// visited marks cells the player has stood on, used as teleport targets.
	visited map[pos]bool

	window        *sdl.Window
	renderer      *sdl.Renderer
	font          *Font
	indicatorFont *Font
	overlay       *sdl.Texture
	playerColor   sdl.Color
	bloodBright   sdl.Color
	bloodDim      sdl.Color
	bloodSplash   []pos
	bloodDisabled bool

	scene        scene
	version      string
	deathElapsed time.Duration
	winElapsed   time.Duration
	preyVision   bool
	overlayTint  sdl.Color
	titleTint    sdl.Color
	deathTint    sdl.Color
	winTint      sdl.Color
	hudTint      sdl.Color

	themeColors map[string]sdl.Color
	tileColors  map[string]sdl.Color

	scale int32

	// animTime accumulates frame time for looping status animations such as
	// the stunned indicator's bob.
	animTime time.Duration
}

// Run boots the game, runs the main loop and always releases resources.
func Run(configPath string) error {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// The 24-bit game seed is generated first so every dungeon-related system
	// draws from the same deterministic source and it fits in six hex chars.
	seed := time.Now().UnixNano() & maxGameSeed
	logger.Info("game seed", "seed", seed)

	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}

	tiles, err := config.LoadTiles(cfg.AssetTilesPath)
	if err != nil {
		return err
	}

	monsterDefs, err := config.LoadMonsters(cfg.AssetMonstersPath)
	if err != nil {
		return err
	}

	gameMap, err := config.LoadMap(cfg.MapPath)
	if err != nil {
		return err
	}

	if err := validateMap(gameMap); err != nil {
		return err
	}

	// The player's name is generated once at game start from the game seed.
	player, err := NewPlayer(gameMap, seed)
	if err != nil {
		return err
	}
	logger.Info("player spawned", "name", player.Name, "x", player.X, "y", player.Y)

	logConfig(logger, cfg)

	mapWidth := 0
	if len(gameMap.Grid) > 0 {
		mapWidth = len([]rune(gameMap.Grid[0]))
	}
	logger.Info("assets loaded",
		"tiles", tiles.Len(),
		"monsters", monsterDefs.Len(),
		"map", gameMap.Name,
		"map_size", fmt.Sprintf("%dx%d", mapWidth, len(gameMap.Grid)),
	)

	g, err := newGame(logger, cfg, tiles, gameMap, monsterDefs, player, seed)
	if err != nil {
		return err
	}
	defer g.Close()

	return g.run()
}

func logConfig(logger *slog.Logger, cfg *config.Config) {
	bloodSplash := ""
	if cfg.BloodSplash != nil {
		bloodSplash = *cfg.BloodSplash
	}
	bloodEnabled := true
	if cfg.BloodEnabled != nil {
		bloodEnabled = *cfg.BloodEnabled
	}

	logger.Info("configuration loaded",
		slog.Group("resolution",
			"width", cfg.ResolutionWidth,
			"height", cfg.ResolutionHeight,
			"fullscreen", cfg.Fullscreen,
		),
		slog.Group("assets",
			"bitmap_font_path", cfg.AssetBitmapFontPath,
			"tiles_path", cfg.AssetTilesPath,
			"monsters_path", cfg.AssetMonstersPath,
		),
		slog.Group("theme",
			"primary", cfg.ThemePrimary,
			"primary_shade", cfg.ThemePrimaryShade,
			"secondary", cfg.ThemeSecondary,
			"secondary_shade", cfg.ThemeSecondaryShade,
			"tetrary", cfg.ThemeTetrary,
			"tetrary_shade", cfg.ThemeTetraryShade,
			"health", cfg.ThemeHealth,
			"health_shade", cfg.ThemeHealthShade,
			"ability", cfg.ThemeAbility,
			"ability_shade", cfg.ThemeAbilityShade,
			"action", cfg.ThemeAction,
			"action_shade", cfg.ThemeActionShade,
			"player_color", cfg.PlayerColor,
			"blood_enabled", bloodEnabled,
			"blood_bright", cfg.BloodBright,
			"blood_dim", cfg.BloodDim,
			"blood_splash", bloodSplash,
		),
		slog.Group("options",
			"map_always_explored", cfg.OptionMapAlwaysExplored,
			"map_always_visible", cfg.OptionMapAlwaysVisible,
			"hud_ability_keys", cfg.OptionHudAbilityKeys,
			"indicator_size", cfg.IndicatorSize,
		),
		slog.Group("scenes",
			"overlay_tint", cfg.OverlayTint,
			"title_tint", cfg.TitleTint,
			"death_tint", cfg.DeathTint,
			"win_tint", cfg.WinTint,
			"hud_tint", cfg.HudTint,
		),
		slog.Group("world",
			"map_path", cfg.MapPath,
		),
	)
}

func newGame(logger *slog.Logger, cfg *config.Config, tiles *config.TileSet, gameMap *config.Map, monsterDefs *config.MonsterSet, player *Player, seed int64) (*Game, error) {
	rng := rand.New(rand.NewSource(seed))

	podSystem, err := newPodSystem(gameMap, monsterDefs, rng)
	if err != nil {
		return nil, err
	}

	terminals, err := buildTerminals(gameMap, tiles)
	if err != nil {
		return nil, err
	}

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return nil, fmt.Errorf("initializing SDL: %w", err)
	}

	// Smooth the integer/fractional upscale of the logical surface.
	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "nearest")

	g := &Game{
		logger:      logger,
		cfg:         cfg,
		tiles:       tiles,
		gameMap:     gameMap,
		monsterDefs: monsterDefs,
		podSystem:   podSystem,
		terminals:   terminals,
		player:      player,
		seed:        seed,
		rng:         rng,
		monsterPos:  make(map[pos]*monster),
		bloody:      make(map[pos]bool),
		corpses:     make(map[pos]bool),
		visited:     make(map[pos]bool),
		scene:       sceneTitle,
		version:     latestVersion(logger),
	}
	g.visit(player.X, player.Y)
	resolveSettings(cfg, logger).apply(g)

	if err := g.initDisplay(); err != nil {
		return nil, err
	}
	return g, nil
}

// initDisplay initializes SDL and creates the window, renderer, fonts and
// optional CRT overlay. It closes partially created resources on failure.
func (g *Game) initDisplay() error {
	cfg := g.cfg

	if err := sdl.Init(sdl.INIT_VIDEO); err != nil {
		return fmt.Errorf("initializing SDL: %w", err)
	}

	// Smooth the integer/fractional upscale of the logical surface.
	sdl.SetHint(sdl.HINT_RENDER_SCALE_QUALITY, "nearest")

	windowFlags := uint32(sdl.WINDOW_SHOWN)
	if cfg.Fullscreen {
		windowFlags = sdl.WINDOW_FULLSCREEN_DESKTOP
	}

	var err error
	g.window, err = sdl.CreateWindow(
		"lab47v1",
		sdl.WINDOWPOS_CENTERED, sdl.WINDOWPOS_CENTERED,
		cfg.ResolutionWidth, cfg.ResolutionHeight,
		windowFlags,
	)
	if err != nil {
		g.Close()
		return fmt.Errorf("creating window: %w", err)
	}

	// Hide the OS cursor for the whole session; Close restores it.
	if _, err := sdl.ShowCursor(sdl.DISABLE); err != nil {
		g.Close()
		return fmt.Errorf("hiding cursor: %w", err)
	}

	g.renderer, err = sdl.CreateRenderer(g.window, -1, sdl.RENDERER_ACCELERATED)
	if err != nil {
		g.Close()
		return fmt.Errorf("creating renderer: %w", err)
	}

	// Render in the configured resolution; SDL scales the logical surface to
	// the actual window (the desktop resolution when fullscreen).
	if err := g.renderer.SetLogicalSize(cfg.ResolutionWidth, cfg.ResolutionHeight); err != nil {
		g.Close()
		return fmt.Errorf("setting logical size: %w", err)
	}

	g.scale = computeScale(cfg)

	g.font, err = loadFont(g.renderer, cfg.AssetBitmapFontPath, g.scale)
	if err != nil {
		g.Close()
		return err
	}

	indicatorScale := indicatorFontScale(g.scale, cfg.IndicatorSize)
	g.indicatorFont, err = loadFont(g.renderer, cfg.AssetBitmapFontPath, indicatorScale)
	if err != nil {
		g.Close()
		return err
	}

	if cfg.Scanlines {
		tint, err := scanlineColor(cfg)
		if err != nil {
			g.Close()
			return err
		}
		winWidth, winHeight := g.window.GetSize()
		g.overlay, err = createGlassOverlay(g.renderer, winWidth, winHeight, tint, cfg.ScanlinesVignette)
		if err != nil {
			g.Close()
			return err
		}
	}

	width, height := g.window.GetSize()
	g.logger.Info("window created",
		"width",
		width,
		"height",
		height,
		"fullscreen",
		cfg.Fullscreen,
		"scale",
		g.scale,
		"scanlines",
		cfg.Scanlines,
	)

	return nil
}

// computeScale derives the integer pixel scale that maps one 8x8 glyph into
// the configured resolution (e.g. 1920 / (48*8) = 5, i.e. 40x40 tiles).
func computeScale(cfg *config.Config) int32 {
	scaleX := cfg.ResolutionWidth / (viewportCols * glyphWidth)
	scaleY := cfg.ResolutionHeight / (viewportRows * glyphHeight)
	scale := min(scaleY, scaleX)
	if scale < 1 {
		scale = 1
	}
	return scale
}

// validateMap enforces that the map is exactly viewportCols x viewportRows.
func validateMap(m *config.Map) error {
	if len(m.Grid) != viewportRows {
		return fmt.Errorf("invalid map %q: has %d rows, want %d", m.Name, len(m.Grid), viewportRows)
	}
	for i, line := range m.Grid {
		if cols := len([]rune(line)); cols != viewportCols {
			return fmt.Errorf("invalid map %q: row %d has %d columns, want %d", m.Name, i, cols, viewportCols)
		}
	}
	return nil
}

// Close releases SDL resources in reverse order of creation. It is safe to
// call multiple times.
func (g *Game) Close() {
	if g.overlay != nil {
		_ = g.overlay.Destroy()
		g.overlay = nil
	}
	if g.indicatorFont != nil {
		g.indicatorFont.Destroy()
		g.indicatorFont = nil
	}
	if g.font != nil {
		g.font.Destroy()
		g.font = nil
	}
	if g.renderer != nil {
		_ = g.renderer.Destroy()
		g.renderer = nil
	}
	if g.window != nil {
		_ = g.window.Destroy()
		g.window = nil
	}
	// Restore the cursor so the desktop is usable after the game exits.
	_, _ = sdl.ShowCursor(sdl.ENABLE)
	sdl.Quit()
}

// run is the main loop. ESC or closing the window quits.
func (g *Game) run() error {
	last := sdl.GetTicks64()
	running := true
	for running {
		for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
			switch e := event.(type) {
			case *sdl.QuitEvent:
				running = false
			case *sdl.KeyboardEvent:
				if e.Type != sdl.KEYDOWN {
					continue
				}
				// Ignore OS-generated key repeats so holding a key does not
				// keep the player moving.
				if e.Repeat != 0 {
					continue
				}
				if g.handleKey(e.Keysym.Sym) {
					running = false
				}
			}
		}

		now := sdl.GetTicks64()
		dt := time.Duration(now-last) * time.Millisecond
		last = now

		g.player.update(dt)
		g.update(dt)

		if err := g.render(); err != nil {
			return err
		}
		g.renderer.Present()

		sdl.Delay(16)
	}

	return nil
}

// update advances the frame-based animations (monster hit flashes and floating
// damage numbers) by dt.
func (g *Game) update(dt time.Duration) {
	g.animTime += dt
	switch g.scene {
	case sceneDeath:
		g.deathElapsed += dt
	case sceneWin:
		g.winElapsed += dt
	}
	for _, m := range g.monsters {
		m.update(dt)
		if m.hitFor > 0 {
			m.hitFor -= dt
			if m.hitFor < 0 {
				m.hitFor = 0
			}
		}
	}
	g.updateProjectiles(dt)
	g.updateFloaters(dt)
}

// advanceTurn moves the world forward by one game turn. It is called on every
// player move attempt. Pods roll to spawn, and every movable entity
// accumulates energy toward its next action according to its speed.
func (g *Game) advanceTurn() {
	g.turn++
	g.tickPods()

	// The player starts ready and gains Normal speed each turn, restoring the
	// action spent on this turn's keypress.
	g.player.energy.advance()

	// Snapshot the slice because a Caustic projectile can kill another monster
	// (including another Caustic) while this loop is running.
	monsters := append([]*monster(nil), g.monsters...)
	for _, m := range monsters {
		if g.scene == sceneDeath {
			break
		}
		if !g.monsterAlive(m) {
			continue
		}
		if m.stunned() {
			m.stunnedTurns--
			continue
		}
		m.energy.advance()
		for range m.energy.drain() {
			if g.scene == sceneDeath {
				break
			}
			if !g.monsterAlive(m) {
				break
			}
			g.actMonster(m)
		}
	}
}

// monsterAlive reports whether m is still present in the live monster list.
func (g *Game) monsterAlive(m *monster) bool {
	return !m.dead
}

func (g *Game) render() error {
	if err := g.renderer.SetDrawColor(0, 0, 0, 255); err != nil {
		return err
	}
	if err := g.renderer.Clear(); err != nil {
		return err
	}

	for row, line := range g.gameMap.Grid {
		col := 0
		for _, key := range line {
			if err := g.drawTile(col, row, key); err != nil {
				return err
			}
			col++
		}
	}

	for p := range g.corpses {
		if err := g.drawGlyph(p.x, p.y, corpseGlyph, g.bloodBrightColor(), g.corpseBackgroundColor(p.x, p.y)); err != nil {
			return err
		}
	}

	if !g.preyVision {
		for _, m := range g.monsters {
			if err := g.drawMonster(m); err != nil {
				return err
			}
			if err := g.drawStunMarker(m); err != nil {
				return err
			}
		}
	}

	for _, p := range g.projectiles {
		if err := g.drawProjectile(p); err != nil {
			return err
		}
	}

	if err := g.drawPlayer(); err != nil {
		return err
	}

	for _, f := range g.floaters {
		if err := g.drawFloater(f); err != nil {
			return err
		}
	}

	// Draw the HUD before prey vision's tint so it is dimmed along with the
	// rest of the scene.
	if g.scene == scenePlaying {
		if err := g.drawHUD(); err != nil {
			return err
		}
	}

	// Prey vision dims the whole scene like the title and death screens, then
	// redraws monsters above the tint as health numbers.
	if g.preyVision {
		if err := g.drawSceneTint(g.overlayTint); err != nil {
			return err
		}
		for _, m := range g.monsters {
			if err := g.drawMonster(m); err != nil {
				return err
			}
			if err := g.drawStunMarker(m); err != nil {
				return err
			}
		}
	}

	switch g.scene {
	case sceneTitle:
		if err := g.drawTitleScreen(); err != nil {
			return err
		}
	case sceneDeath:
		if g.deathElapsed >= deathOverlay.delay {
			if err := g.drawDeathScreen(); err != nil {
				return err
			}
		}
	case sceneWin:
		if g.winElapsed >= winOverlay.delay {
			if err := g.drawWinScreen(); err != nil {
				return err
			}
		}
	}

	if g.overlay != nil {
		// Composite the CRT overlay 1:1 in window coordinates so the lines
		// stay crisp regardless of the logical-surface upscale.
		if err := g.renderer.SetLogicalSize(0, 0); err != nil {
			return err
		}
		w, h := g.window.GetSize()
		dst := sdl.Rect{W: w, H: h}
		if err := g.renderer.Copy(g.overlay, nil, &dst); err != nil {
			return err
		}
		if err := g.renderer.SetLogicalSize(g.cfg.ResolutionWidth, g.cfg.ResolutionHeight); err != nil {
			return err
		}
	}

	return nil
}

func (g *Game) drawTile(col, row int, key rune) error {
	glyph := key
	var fg, bg sdl.Color

	if tile, ok := g.tiles.LookupRune(key); ok {
		if tile.Glyph != "" {
			glyph = []rune(tile.Glyph)[0]
		}
		fg = g.tileColor(tile.Fg, colorWhite)
		bg = g.tileColor(tile.Bg, colorBlack)
	} else {
		glyph = '?'
		fg = colorYellow
		bg = colorBlack
	}

	if g.isBloody(col, row) {
		fg = g.bloodBrightColor()
		bg = g.bloodDimColor()
	}

	return g.drawGlyph(col, row, glyph, fg, bg)
}

// drawPlayer renders the player glyph over the map, interpolated between
// tiles while a slide is in progress. No background is filled: the map tile
// beneath must stay visible as the sprite passes over it. A dead player is
// instead drawn as a corpse, matching how killed monsters are rendered.
func (g *Game) drawPlayer() error {
	if g.player.dead {
		return g.drawGlyph(g.player.X, g.player.Y, g.player.Glyph, g.bloodBrightColor(), g.corpseBackgroundColor(g.player.X, g.player.Y))
	}

	fx, fy := g.player.renderPosition()
	dest := g.glyphDest(fx, fy)

	color := g.playerColor
	if g.player.healFor > 0 {
		color = colorHeal
	} else if g.isBloodied(g.player.bloodiedUntil) {
		color = g.bloodBrightColor()
	}

	return g.blitGlyphAlpha(dest, g.player.Glyph, color, g.player.renderAlpha())
}

func (g *Game) drawGlyph(col, row int, glyph rune, fg, bg sdl.Color) error {
	tileWidth := g.font.cellWidth
	tileHeight := g.font.cellHeight
	dest := sdl.Rect{
		X: int32(col) * tileWidth,
		Y: int32(row) * tileHeight,
		W: tileWidth,
		H: tileHeight,
	}

	if err := g.renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A); err != nil {
		return err
	}
	if err := g.renderer.FillRect(&dest); err != nil {
		return err
	}

	return g.blitGlyph(dest, glyph, fg)
}

// blitGlyph copies a single glyph from the font atlas into dest, tinted with
// fg. The atlas has a transparent background, so whatever was drawn before
// stays visible around the glyph.
func (g *Game) blitGlyph(dest sdl.Rect, glyph rune, fg sdl.Color) error {
	return g.blitGlyphAlpha(dest, glyph, fg, 255)
}

// blitGlyphAlpha is blitGlyph with an explicit alpha, used for fading effects
// such as floating damage numbers.
func (g *Game) blitGlyphAlpha(dest sdl.Rect, glyph rune, fg sdl.Color, alpha uint8) error {
	return g.blitGlyphAlphaFrom(g.font, dest, glyph, fg, alpha)
}

// blitGlyphAlphaFrom is blitGlyphAlpha using a specific pre-scaled font.
func (g *Game) blitGlyphAlphaFrom(font *Font, dest sdl.Rect, glyph rune, fg sdl.Color, alpha uint8) error {
	if font == nil {
		return nil
	}
	src, ok := font.srcRect(glyph)
	if !ok {
		src, _ = font.srcRect('?')
	}
	if err := font.texture.SetColorMod(fg.R, fg.G, fg.B); err != nil {
		return err
	}
	if err := font.texture.SetAlphaMod(alpha); err != nil {
		return err
	}
	return g.renderer.Copy(font.texture, &src, &dest)
}

// glyphDest returns the pixel rectangle for a glyph at fractional tile
// coordinates (fx, fy).
func (g *Game) glyphDest(fx, fy float64) sdl.Rect {
	return sdl.Rect{
		X: int32(math.Round(fx * float64(g.font.cellWidth))),
		Y: int32(math.Round(fy * float64(g.font.cellHeight))),
		W: g.font.cellWidth,
		H: g.font.cellHeight,
	}
}

// tileColor parses a configured tile color once per unique value and caches
// it, returning fallback for empty or invalid values.
func (g *Game) tileColor(hex string, fallback sdl.Color) sdl.Color {
	if hex == "" {
		return fallback
	}
	if c, ok := g.tileColors[hex]; ok {
		return c
	}
	c, err := parseHexColorRGBA(hex)
	if err != nil {
		return fallback
	}
	if g.tileColors == nil {
		g.tileColors = make(map[string]sdl.Color)
	}
	g.tileColors[hex] = c
	return c
}
