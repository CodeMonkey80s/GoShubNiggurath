package game

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

const (
	exitGlyph      = '>'
	winDestination = "win"

	// travelHoldDuration is how long the player stays fully invisible before
	// the win screen replaces the play scene.
	travelHoldDuration = 150 * time.Millisecond
)

// travelPhase is the stage of a screen fade around a map transition.
type travelPhase int

const (
	travelIdle travelPhase = iota
	travelFadingOut
	travelFadingIn
)

// forwardExitTarget reports whether the player is standing on a forward exit
// and returns the destination named by the current map.
func (g *Game) forwardExitTarget() (string, bool) {
	if g.gameMap == nil || g.player == nil {
		return "", false
	}
	row := g.gameMap.Grid
	if g.player.Y < 0 || g.player.Y >= len(row) {
		return "", false
	}
	cells := []rune(row[g.player.Y])
	if g.player.X < 0 || g.player.X >= len(cells) || cells[g.player.X] != exitGlyph {
		return "", false
	}
	target := g.gameMap.Elevators[string(exitGlyph)]
	if target == "" {
		return "", false
	}
	return target, true
}

// beginTravelFade starts the screen fade-out at a forward exit. The map
// transition happens in updateTravelFade once the screen is fully covered.
func (g *Game) beginTravelFade(target string) {
	if g.player == nil {
		return
	}
	g.clearPendingInput()
	g.travelTarget = target
	g.travelPhase = travelFadingOut
	g.travelFadeElapsed = 0
	g.playSound(soundCueTravel)
	g.player.teleportFromX, g.player.teleportFromY = g.player.X, g.player.Y
	g.player.teleportElapsed = 0
	g.player.teleporting = true
}

// updateTravelFade advances the screen fade around a map transition: it fades
// to black, loads the destination, then fades the new scene back in.
func (g *Game) updateTravelFade(dt time.Duration) {
	if g.travelTarget == "" {
		return
	}
	g.travelFadeElapsed += dt

	switch g.travelPhase {
	case travelFadingOut:
		if g.player != nil {
			// Keep the player hidden once the fade-out finishes so they do not
			// start the fade-in half of the teleport animation before the map
			// transition happens.
			g.player.teleporting = true
			g.player.teleportElapsed = min(g.travelFadeElapsed, teleportFadeDuration)
		}

		// The win screen has its own transition, so the final elevator skips
		// the map screen fade and only waits for the player to disappear.
		winExit := g.travelTarget == winDestination
		fadeDuration := mapFadeOut.duration
		if winExit {
			fadeDuration = teleportFadeDuration + travelHoldDuration
		}
		if g.travelFadeElapsed < fadeDuration {
			return
		}

		target := g.travelTarget
		g.travelFadeElapsed = 0
		g.travelPhase = travelFadingIn
		if winExit {
			g.travelTarget = ""
			g.travelPhase = travelIdle
		}
		if err := g.travelForward(target); err != nil {
			g.logTravelError(err)
			if g.player != nil {
				g.player.stop()
			}
		}
	case travelFadingIn:
		if g.travelFadeElapsed < mapFadeIn.duration {
			return
		}
		g.travelTarget = ""
		g.travelPhase = travelIdle
		g.travelFadeElapsed = 0
	}
}

// travelFadeAlpha returns the alpha of the black cover drawn over the scene
// during a map transition. It rises to fully opaque during the fade-out, then
// drops back to transparent during the fade-in.
func (g *Game) travelFadeAlpha() uint8 {
	if g.travelTarget == "" || g.travelTarget == winDestination {
		return 0
	}
	if g.travelPhase == travelFadingIn {
		return 255 - mapFadeIn.alpha(g.travelFadeElapsed)
	}
	return mapFadeOut.alpha(g.travelFadeElapsed)
}

// cancelTravelFade clears any pending map transition fade, e.g. when the
// player dies before the transition completes.
func (g *Game) cancelTravelFade() {
	g.travelTarget = ""
	g.travelPhase = travelIdle
	g.travelFadeElapsed = 0
}

// travelForward moves the player through a forward exit. The special "win"
// destination ends the run on the win screen; any other destination loads the
// named map from the same directory as the current map.
func (g *Game) travelForward(target string) error {
	if target == winDestination {
		if g.player != nil {
			g.player.stop()
			g.player.hidden = true
		}
		g.playSound(soundCueWin)
		g.playMusic(musicCueWin)
		g.winElapsed = 0
		g.scene = sceneWin
		return nil
	}

	nextMap, err := g.loadNextMap(target)
	if err != nil {
		return err
	}
	return g.enterLoadedMap(nextMap)
}

// enterLoadedMap initializes a loaded map's runtime state and places the
// player at its spawn cell, preserving player stats.
func (g *Game) enterLoadedMap(nextMap *config.Map) error {
	placements := resolveMapMonsterSpawns(nextMap, g.monsterDefs)
	podSystem, terminals, err := newMapRuntime(nextMap, g.tiles, g.monsterDefs, g.rng)
	if err != nil {
		return err
	}
	spawnX, spawnY, err := findSpawn(nextMap)
	if err != nil {
		return err
	}

	g.enterMap(nextMap, podSystem, terminals, spawnX, spawnY)
	g.spawnMapMonsters(placements)
	return nil
}

// handleMapNumberKey loads and enters the numbered map, logging failures
// without interrupting play.
func (g *Game) handleMapNumberKey(number int) {
	g.clearPendingInput()
	if err := g.loadMapByNumber(number); err != nil {
		g.logTravelError(err)
	}
}

// loadMapByNumber loads the map whose file in the current map directory is
// numbered with the given one-based index and enters it, preserving player
// stats and resetting per-map world state.
func (g *Game) loadMapByNumber(number int) error {
	if g.player == nil {
		return fmt.Errorf("loading map %d: no player", number)
	}
	dir := g.mapDirectory()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("loading map %d from %q: %w", number, dir, err)
	}

	prefix := fmt.Sprintf("%02d-", number)
	var matches []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, ".toml") {
			matches = append(matches, name)
		}
	}
	if len(matches) != 1 {
		return fmt.Errorf("loading map %d from %q: found %d matching files, want 1", number, dir, len(matches))
	}

	nextMap, err := g.loadNextMap(matches[0])
	if err != nil {
		return err
	}
	return g.enterLoadedMap(nextMap)
}

// enterMap swaps in a newly loaded map and resets all per-map world state,
// placing the player at the map's spawn cell.
func (g *Game) enterMap(nextMap *config.Map, podSystem *podSystem, terminals []*terminal, spawnX, spawnY int) {
	g.gameMap = nextMap
	g.podSystem = podSystem
	g.terminals = terminals
	g.turn = 0
	g.monsters = nil
	g.monsterPos = make(map[pos]*monster)
	g.projectiles = nil
	g.beams = nil
	g.frenzies = nil
	g.floaters = nil
	g.corpses = make(map[pos]int)
	g.acid = make(map[pos]int)
	g.clearPendingInput()
	g.lowHealthFlashFor = 0
	g.display.mapLayerDirty = true

	g.player.resetForMap(spawnX, spawnY)

	g.loggerOrDefault().Info("loaded map", "map", nextMap.Name, "path", nextMap.Path)
}

// loadNextMap resolves a destination name relative to the current map file,
// loads it and validates its dimensions.
func (g *Game) loadNextMap(target string) (*config.Map, error) {
	name := target
	if !strings.HasSuffix(name, ".toml") {
		name += ".toml"
	}
	path := name
	if !filepath.IsAbs(path) {
		path = filepath.Join(g.mapDirectory(), path)
	}

	nextMap, err := config.LoadMap(path)
	if err != nil {
		return nil, fmt.Errorf("loading next map %q: %w", path, err)
	}
	if err := validateMap(nextMap, g.tiles, g.monsterDefs); err != nil {
		return nil, fmt.Errorf("validating next map %q: %w", path, err)
	}
	return nextMap, nil
}

// mapDirectory returns the directory of the current map file, falling back to
// the configured map path when the map was constructed without a source path.
func (g *Game) mapDirectory() string {
	if g.gameMap != nil && g.gameMap.Path != "" {
		return filepath.Dir(g.gameMap.Path)
	}
	if g.cfg != nil && g.cfg.MapPath != "" {
		return filepath.Dir(g.cfg.MapPath)
	}
	return "."
}

func (g *Game) logTravelError(err error) {
	g.loggerOrDefault().Error("traveling to next map", "error", err)
}
