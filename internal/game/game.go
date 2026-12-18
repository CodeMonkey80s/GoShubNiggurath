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
	colorWhite      = sdl.Color{R: 255, G: 255, B: 255, A: 255}
	colorBlack      = sdl.Color{R: 0, G: 0, B: 0, A: 255}
	colorYellow     = sdl.Color{R: 255, G: 255, B: 0, A: 255}
	colorPodEmpty   = sdl.Color{R: 38, G: 111, B: 128, A: 255}
	colorPodCharged = sdl.Color{R: 126, G: 232, B: 255, A: 255}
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
	audio       soundPlayer
	soundMuted  bool

	// World state.
	turn        int
	seed        int64
	rng         *rand.Rand
	monsters    []*monster
	monsterPos  map[pos]*monster
	projectiles []*projectile
	beams       []*beam
	frenzies    []*frenzyBurst
	floaters    []*floater
	// corpses maps cells to the number of monster corpses stacked on them.
	// acid maps cells to the turn on which their acid pool expires.
	corpses map[pos]int
	acid    map[pos]int

	display display
	gameSettings

	scene               scene
	version             string
	titleElapsed        time.Duration
	titleExiting        bool
	titleFadeOutElapsed time.Duration
	deathElapsed        time.Duration
	deathCause          string
	deathMonster        string
	winElapsed          time.Duration

	// travelTarget is the destination queued while the screen fades out at a
	// forward exit. It is empty when no travel fade is in progress.
	travelTarget      string
	travelPhase       travelPhase
	travelFadeElapsed time.Duration

	// pendingInput is an action key pressed while the player was mid-animation.
	pendingInput pendingInput

	tileColors map[string]sdl.Color

	// animTime accumulates frame time for looping status animations such as
	// the stunned indicator's bob.
	animTime time.Duration

	// lowHealthFlashFor is the remaining time of the red edge vignette pulse
	// shown when the player's health drops to 1 HP.
	lowHealthFlashFor time.Duration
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

	if err := config.ValidateMaps(cfg.MapPath, func(m *config.Map) error {
		return validateMap(m, tiles, monsterDefs)
	}); err != nil {
		return err
	}

	gameMap, err := config.LoadMap(cfg.MapPath)
	if err != nil {
		return err
	}

	if err := validateMap(gameMap, tiles, monsterDefs); err != nil {
		return err
	}

	// The player's name is generated once at game start from the game seed.
	player, err := NewPlayer(gameMap, seed, cfg)
	if err != nil {
		return err
	}
	logger.Info("player spawned", "name", player.Name, "x", player.X, "y", player.Y)

	settings := resolveSettings(cfg, logger)
	logConfig(logger, cfg, settings)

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

	g, err := newGame(logger, cfg, tiles, gameMap, monsterDefs, player, seed, settings)
	if err != nil {
		return err
	}
	defer g.Close()

	return g.run()
}

// loggerOrDefault returns the game's logger, falling back to the default
// logger when none was configured.
func (g *Game) loggerOrDefault() *slog.Logger {
	if g.logger != nil {
		return g.logger
	}
	return slog.Default()
}

func logConfig(logger *slog.Logger, cfg *config.Config, settings gameSettings) {
	bloodEnabled := !settings.bloodDisabled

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
			"sounds_path", soundAssetDir(cfg),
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
			"player_hp", cfg.PlayerHP,
			"player_ap", cfg.PlayerAP,
			"blood_enabled", bloodEnabled,
			"blood_bright", cfg.BloodBright,
			"blood_dim", cfg.BloodDim,
		),
		slog.Group("options",
			"hud_ability_keys", cfg.OptionHudAbilityKeys,
			"indicator_size", cfg.IndicatorSize,
			"low_health_vignette", cfg.LowHealthVignette,
			"sounds", cfg.Sounds,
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

// newWorld builds the state-only game from loaded assets without touching SDL
// or audio, so tests and headless simulations can drive the real simulation.
func newWorld(logger *slog.Logger, cfg *config.Config, tiles *config.TileSet, gameMap *config.Map, monsterDefs *config.MonsterSet, player *Player, seed int64, settings gameSettings) (*Game, error) {
	rng := rand.New(rand.NewSource(seed))

	placements := resolveMapMonsterSpawns(gameMap, monsterDefs)
	podSystem, terminals, err := newMapRuntime(gameMap, tiles, monsterDefs, rng)
	if err != nil {
		return nil, err
	}

	g := &Game{
		logger:       logger,
		cfg:          cfg,
		tiles:        tiles,
		gameMap:      gameMap,
		monsterDefs:  monsterDefs,
		podSystem:    podSystem,
		terminals:    terminals,
		player:       player,
		seed:         seed,
		rng:          rng,
		monsterPos:   make(map[pos]*monster),
		corpses:      make(map[pos]int),
		gameSettings: settings,
		scene:        sceneTitle,
	}
	g.spawnMapMonsters(placements)
	return g, nil
}

// newGame builds the world and then attaches the SDL display, audio player and
// title presentation.
func newGame(logger *slog.Logger, cfg *config.Config, tiles *config.TileSet, gameMap *config.Map, monsterDefs *config.MonsterSet, player *Player, seed int64, settings gameSettings) (*Game, error) {
	g, err := newWorld(logger, cfg, tiles, gameMap, monsterDefs, player, seed, settings)
	if err != nil {
		return nil, err
	}
	g.version = latestVersion(logger)

	if err := g.display.init(cfg, logger); err != nil {
		return nil, err
	}
	if cfg != nil && cfg.Sounds {
		audio, err := newMixAudio(logger, soundAssetDir(cfg))
		if err != nil {
			g.Close()
			return nil, fmt.Errorf("initializing sounds: %w", err)
		}
		if audio != nil {
			g.audio = audio
		}
	}
	g.playMusic(musicCueTitle)
	return g, nil
}

// newMapRuntime builds the per-map runtime systems shared by the initial map
// and maps loaded while traveling.
func newMapRuntime(gameMap *config.Map, tiles *config.TileSet, monsterDefs *config.MonsterSet, rng *rand.Rand) (*podSystem, []*terminal, error) {
	podSystem, err := newPodSystem(gameMap, monsterDefs, rng)
	if err != nil {
		return nil, nil, fmt.Errorf("initializing pods for map %q: %w", gameMap.Name, err)
	}
	terminals, err := buildTerminals(gameMap, tiles)
	if err != nil {
		return nil, nil, fmt.Errorf("initializing terminals for map %q: %w", gameMap.Name, err)
	}
	return podSystem, terminals, nil
}

// validateMap enforces map dimensions, known glyphs, spawn/elevator placement
// and a walkable route from spawn to the forward exit.
func validateMap(m *config.Map, tiles *config.TileSet, monsterDefs *config.MonsterSet) error {
	if m == nil {
		return fmt.Errorf("invalid map: nil map")
	}
	if tiles == nil {
		return fmt.Errorf("invalid map %q: nil tile set", m.Name)
	}
	if len(m.Grid) != viewportRows {
		return fmt.Errorf("invalid map %q: has %d rows, want %d", m.Name, len(m.Grid), viewportRows)
	}

	monsterGlyph := func(r rune) bool {
		if monsterDefs == nil {
			return false
		}
		_, ok := monsterDefs.ByGlyph(string(r))
		return ok
	}
	for y, line := range m.Grid {
		runes := []rune(line)
		if len(runes) != viewportCols {
			return fmt.Errorf("invalid map %q: row %d has %d columns, want %d", m.Name, y, len(runes), viewportCols)
		}
		for x, r := range runes {
			_, tileOK := tiles.LookupRune(r)
			if !tileOK && !monsterGlyph(r) {
				return fmt.Errorf("invalid map %q: unknown glyph %q at (%d, %d)", m.Name, r, x, y)
			}
		}
	}

	for glyph := range m.Elevators {
		runes := []rune(glyph)
		if len(runes) != 1 {
			return fmt.Errorf("invalid map %q: elevator glyph %q must be a single rune", m.Name, glyph)
		}
		if !gridContainsRune(m.Grid, runes[0]) {
			return fmt.Errorf("invalid map %q: elevator glyph %q does not appear in grid", m.Name, glyph)
		}
	}

	spawnX, spawnY, err := findSpawn(m)
	if err != nil {
		return err
	}

	if target, ok := m.Elevators[string(exitGlyph)]; ok && target != "" {
		walkable := func(x, y int) bool {
			key, inBounds := m.RuneAt(x, y)
			if !inBounds {
				return false
			}
			tile, ok := tiles.LookupRune(key)
			if !ok {
				return monsterGlyph(key)
			}
			if tile.IsWalkable {
				return true
			}
			// A barrier opened by destroying a linked terminal becomes
			// walkable, so count it as passable when checking reachability.
			if tile.DestroysInto == "" {
				return false
			}
			next, _, ok := tiles.ByID(tile.DestroysInto)
			return ok && next.IsWalkable
		}
		if !reachableFromCell(m, spawnX, spawnY, exitGlyph, walkable) {
			return fmt.Errorf("invalid map %q: forward exit %q is not reachable from spawn", m.Name, exitGlyph)
		}
	}
	// Validate runtime map definitions too (pod monster references and
	// terminal tile links) so a broken map fails at startup rather than when
	// the player tries to travel to it.
	if _, _, err := newMapRuntime(m, tiles, monsterDefs, rand.New(rand.NewSource(0))); err != nil {
		return fmt.Errorf("invalid map %q: %w", m.Name, err)
	}
	return nil
}

// gridContainsRune reports whether any row of grid contains r.
func gridContainsRune(grid []string, r rune) bool {
	for _, row := range grid {
		for _, cell := range row {
			if cell == r {
				return true
			}
		}
	}
	return false
}

// reachableFromCell reports whether a four-directional walkable path connects
// (startX, startY) to any cell holding target.
func reachableFromCell(m *config.Map, startX, startY int, target rune, walkable func(x, y int) bool) bool {
	start := pos{x: startX, y: startY}
	visited := map[pos]bool{start: true}
	queue := []pos{start}
	for head := 0; head < len(queue); head++ {
		cur := queue[head]
		for _, d := range cardinalSteps {
			next := pos{x: cur.x + d.x, y: cur.y + d.y}
			if visited[next] {
				continue
			}
			key, inBounds := m.RuneAt(next.x, next.y)
			if !inBounds || !walkable(next.x, next.y) {
				continue
			}
			if key == target {
				return true
			}
			visited[next] = true
			queue = append(queue, next)
		}
	}
	return false
}

// Close releases the audio and SDL display resources. It is safe to call
// multiple times.
func (g *Game) Close() {
	if g.audio != nil {
		g.audio.close()
		g.audio = nil
	}
	g.display.Close()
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
				if g.handleKeyMod(e.Keysym.Sym, sdl.Keymod(e.Keysym.Mod)) {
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
		g.display.renderer.Present()

		sdl.Delay(16)
	}

	return nil
}

// filterActive compacts items in place, keeping those for which keep returns
// true, and clears the vacated tail for garbage collection.
func filterActive[T any](items []T, keep func(T) bool) []T {
	alive := items[:0]
	for _, item := range items {
		if keep(item) {
			alive = append(alive, item)
		}
	}
	var zero T
	for i := len(alive); i < len(items); i++ {
		items[i] = zero
	}
	return alive
}

// update advances the frame-based animations (monster hit flashes and floating
// damage numbers) by dt.
func (g *Game) update(dt time.Duration) {
	g.animTime += dt
	g.updateLowHealthFlash(dt)
	switch g.scene {
	case sceneTitle:
		if g.titleExiting {
			g.titleFadeOutElapsed += dt
			if g.titleFadeOutElapsed >= titleFadeOut.duration {
				g.stopMusic()
				g.scene = scenePlaying
				g.titleExiting = false
				g.titleFadeOutElapsed = 0
			}
		} else {
			g.titleElapsed += dt
		}
	case sceneDeath:
		g.deathElapsed += dt
	case sceneWin:
		g.winElapsed += dt
	}
	g.updateTravelFade(dt)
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
	g.updateBeams(dt)
	g.updateFrenzies(dt)
	g.updateFloaters(dt)
	g.flushPendingInput()
}

// nextTurn returns the turn number that player-phase actions resolving before
// advanceTurn belong to. Monsters act after advanceTurn increments g.turn and
// therefore use g.turn directly.
func (g *Game) nextTurn() int {
	return g.turn + 1
}

// advanceTurn moves the world forward by one game turn. It is called on every
// player move attempt. Pods roll to spawn, and every movable entity
// accumulates energy toward its next action according to its speed.
func (g *Game) advanceTurn() {
	g.turn++
	g.pruneExpiredAcid()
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
		if m.dead {
			continue
		}
		confused := m.confused()
		if confused {
			m.confusedTurns--
		}
		if m.stunned() {
			m.stunnedTurns--
			continue
		}
		g.tickMonsterRegen(m)
		m.energy.advance()
		for range m.energy.drain() {
			if g.scene == sceneDeath {
				break
			}
			if m.dead {
				break
			}
			if confused {
				g.actConfused(m)
				continue
			}
			g.actMonster(m)
		}
	}
}

func (g *Game) render() error {
	if err := g.display.renderer.SetDrawColor(0, 0, 0, 255); err != nil {
		return err
	}
	if err := g.display.renderer.Clear(); err != nil {
		return err
	}

	if err := g.ensureMapLayer(); err != nil {
		return err
	}
	if g.display.mapLayer != nil {
		if err := g.display.renderer.Copy(g.display.mapLayer, nil, nil); err != nil {
			return err
		}
	}
	if err := g.drawDynamicTiles(); err != nil {
		return err
	}

	for p := range g.corpses {
		fg, bg := g.corpseColors(p.x, p.y)
		if err := g.drawGlyph(p.x, p.y, corpseGlyph, fg, bg); err != nil {
			return err
		}
	}

	for _, b := range g.beams {
		if err := g.drawBeam(b); err != nil {
			return err
		}
	}

	if err := g.drawMonsters(); err != nil {
		return err
	}

	for _, p := range g.projectiles {
		if err := g.drawProjectile(p); err != nil {
			return err
		}
	}

	for _, f := range g.frenzies {
		if err := g.drawFrenzy(f); err != nil {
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

	if g.scene == scenePlaying {
		if err := g.drawLowHealthVignette(); err != nil {
			return err
		}
		if err := g.drawHUD(); err != nil {
			return err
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
	case sceneHelp:
		if err := g.drawHelpScreen(); err != nil {
			return err
		}
	case sceneHUDHelp:
		if err := g.drawHUDHelpScreen(); err != nil {
			return err
		}
	case sceneExamine:
		if err := g.drawExamineScreen(); err != nil {
			return err
		}
	}

	if alpha := g.travelFadeAlpha(); alpha > 0 {
		cover := sdl.Color{R: 0, G: 0, B: 0, A: alpha}
		if err := g.drawSceneTint(cover); err != nil {
			return err
		}
	}

	if g.display.overlay != nil {
		// Composite the CRT overlay 1:1 in window coordinates so the lines
		// stay crisp regardless of the logical-surface upscale.
		if err := g.display.renderer.SetLogicalSize(0, 0); err != nil {
			return err
		}
		w, h := g.display.window.GetSize()
		dst := sdl.Rect{W: w, H: h}
		if err := g.display.renderer.Copy(g.display.overlay, nil, &dst); err != nil {
			return err
		}
		if err := g.display.renderer.SetLogicalSize(g.cfg.ResolutionWidth, g.cfg.ResolutionHeight); err != nil {
			return err
		}
	}

	return nil
}

// drawMonsters renders every monster and its stun marker in order.
func (g *Game) drawMonsters() error {
	for _, m := range g.monsters {
		if err := g.drawMonster(m); err != nil {
			return err
		}
		if err := g.drawStunMarker(m); err != nil {
			return err
		}
		if err := g.drawConfuseMarker(m); err != nil {
			return err
		}
	}
	return nil
}

// baseTileAppearance resolves the static glyph and colors for map glyph key,
// without dynamic charged-pod or acid overrides.
func (g *Game) baseTileAppearance(key rune) (rune, sdl.Color, sdl.Color) {
	if g.tiles == nil {
		return key, colorWhite, colorBlack
	}
	tile, ok := g.tiles.LookupRune(key)
	if !ok {
		return '?', colorYellow, colorBlack
	}

	glyph := firstRune(tile.Glyph, key)
	fg := g.tileColor(tile.Fg, colorWhite)
	if tile.IsPod {
		fg = colorPodEmpty
	}
	bg := g.tileColor(tile.Bg, colorBlack)
	return glyph, fg, bg
}

// tileAppearance resolves the glyph and colors used to draw the map cell
// (col, row) for map glyph key, including pod and acid overrides.
func (g *Game) tileAppearance(col, row int, key rune) (rune, sdl.Color, sdl.Color) {
	glyph, fg, bg := g.baseTileAppearance(key)
	if g.isAcid(col, row) {
		return acidGlyph, colorAcid, bg
	}
	if g.tiles == nil {
		return glyph, fg, bg
	}
	tile, ok := g.tiles.LookupRune(key)
	if ok && tile.IsPod && g.podContainsMonster(col, row) {
		fg = colorPodCharged
	}
	return glyph, fg, bg
}

func (g *Game) drawBaseTile(col, row int, key rune) error {
	glyph, fg, bg := g.baseTileAppearance(key)
	return g.drawGlyph(col, row, glyph, fg, bg)
}

// ensureMapLayer rebuilds the cached static map texture when invalidated.
func (g *Game) ensureMapLayer() error {
	font := g.display.font
	if font == nil {
		return nil
	}
	if g.display.mapLayer != nil && !g.display.mapLayerDirty {
		return nil
	}
	if g.display.mapLayer != nil {
		_ = g.display.mapLayer.Destroy()
		g.display.mapLayer = nil
	}

	width := viewportCols * font.cellWidth
	height := viewportRows * font.cellHeight
	renderer := g.display.renderer
	layer, err := renderer.CreateTexture(sdl.PIXELFORMAT_ARGB8888, sdl.TEXTUREACCESS_TARGET, width, height)
	if err != nil {
		return fmt.Errorf("creating map layer texture: %w", err)
	}

	previous := renderer.GetRenderTarget()
	if err := renderer.SetRenderTarget(layer); err != nil {
		_ = layer.Destroy()
		return fmt.Errorf("binding map layer texture: %w", err)
	}
	drawErr := renderer.SetDrawColor(0, 0, 0, 255)
	if drawErr == nil {
		drawErr = renderer.Clear()
	}
	if drawErr == nil {
		for row, line := range g.gameMap.Grid {
			col := 0
			for _, key := range line {
				if err := g.drawBaseTile(col, row, key); err != nil {
					drawErr = err
					break
				}
				col++
			}
			if drawErr != nil {
				break
			}
		}
	}
	restoreErr := renderer.SetRenderTarget(previous)
	if drawErr != nil {
		_ = layer.Destroy()
		return drawErr
	}
	if restoreErr != nil {
		_ = layer.Destroy()
		return fmt.Errorf("restoring render target: %w", restoreErr)
	}
	g.display.mapLayer = layer
	g.display.mapLayerDirty = false
	return nil
}

// drawDynamicTiles overlays tiles whose appearance changes during play:
// charged pods and active acid pools.
func (g *Game) drawDynamicTiles() error {
	if g.podSystem != nil {
		for _, rule := range g.podSystem.rules {
			for _, pod := range rule.pods {
				if pod.destroyed || !pod.hasMonster {
					continue
				}
				key, ok := g.gameMap.RuneAt(pod.x, pod.y)
				if !ok {
					continue
				}
				glyph, _, bg := g.baseTileAppearance(key)
				if err := g.drawGlyph(pod.x, pod.y, glyph, colorPodCharged, bg); err != nil {
					return err
				}
			}
		}
	}
	for p, until := range g.acid {
		if g.turn >= until {
			continue
		}
		key, ok := g.gameMap.RuneAt(p.x, p.y)
		if !ok {
			continue
		}
		_, _, bg := g.baseTileAppearance(key)
		if err := g.drawGlyph(p.x, p.y, acidGlyph, colorAcid, bg); err != nil {
			return err
		}
	}
	return nil
}

// drawPlayer renders the player glyph over the map, interpolated between
// tiles while a slide is in progress. No background is filled: the map tile
// beneath must stay visible as the sprite passes over it. A dead player is
// instead drawn as a corpse, matching how killed monsters are rendered.
func (g *Game) drawPlayer() error {
	if g.player.dead {
		return g.drawGlyph(g.player.X, g.player.Y, g.player.Glyph, g.bloodBrightColor(), g.corpseBackgroundColor(g.player.X, g.player.Y))
	}
	if g.player.hidden {
		return nil
	}

	fx, fy := g.player.renderPosition()
	dest := g.glyphDest(fx, fy)

	color := g.playerColor
	if g.player.healFor > 0 {
		color = colorHeal
	} else if g.player.stunned() {
		color = colorStun
	} else if g.isBloodied(g.player.bloodiedUntil) {
		color = g.bloodBrightColor()
	}

	return g.blitGlyphAlpha(dest, g.player.Glyph, color, g.player.renderAlpha())
}

func (g *Game) drawGlyph(col, row int, glyph rune, fg, bg sdl.Color) error {
	tileWidth := g.display.font.cellWidth
	tileHeight := g.display.font.cellHeight
	dest := sdl.Rect{
		X: int32(col) * tileWidth,
		Y: int32(row) * tileHeight,
		W: tileWidth,
		H: tileHeight,
	}

	if err := g.display.renderer.SetDrawColor(bg.R, bg.G, bg.B, bg.A); err != nil {
		return err
	}
	if err := g.display.renderer.FillRect(&dest); err != nil {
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
	return g.blitGlyphAlphaFrom(g.display.font, dest, glyph, fg, alpha)
}

// indicatorGlyphFont returns the indicator font, falling back to the main
// font when no separate indicator font is configured.
func (g *Game) indicatorGlyphFont() *Font {
	if g.display.indicatorFont != nil {
		return g.display.indicatorFont
	}
	return g.display.font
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
	return g.display.renderer.Copy(font.texture, &src, &dest)
}

// glyphDest returns the pixel rectangle for a glyph at fractional tile
// coordinates (fx, fy).
func (g *Game) glyphDest(fx, fy float64) sdl.Rect {
	return sdl.Rect{
		X: int32(math.Round(fx * float64(g.display.font.cellWidth))),
		Y: int32(math.Round(fy * float64(g.display.font.cellHeight))),
		W: g.display.font.cellWidth,
		H: g.display.font.cellHeight,
	}
}

// tileColor parses a configured tile color once per unique value and caches
// it, returning fallback for empty or invalid values.
func (g *Game) tileColor(hex string, fallback sdl.Color) sdl.Color {
	if hex == "" {
		return fallback
	}
	if g.tileColors == nil {
		g.tileColors = make(map[string]sdl.Color)
	}
	if c, ok := g.tileColors[hex]; ok {
		return c
	}
	c, err := parseHexColorRGBA(hex)
	if err != nil {
		c = fallback
	}
	g.tileColors[hex] = c
	return c
}
