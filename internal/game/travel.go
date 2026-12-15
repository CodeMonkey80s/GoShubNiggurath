package game

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	"lab47v1/internal/config"
)

const (
	exitGlyph      = '>'
	winDestination = "win"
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

// travelForward moves the player through a forward exit. The special "win"
// destination ends the run on the win screen; any other destination loads the
// named map from the same directory as the current map.
func (g *Game) travelForward(target string) error {
	if target == winDestination {
		g.winElapsed = 0
		g.scene = sceneWin
		return nil
	}

	nextMap, err := g.loadNextMap(target)
	if err != nil {
		return err
	}

	podSystem, err := newPodSystem(nextMap, g.monsterDefs, g.rng)
	if err != nil {
		return fmt.Errorf("initializing pods for map %q: %w", nextMap.Name, err)
	}
	terminals, err := buildTerminals(nextMap, g.tiles)
	if err != nil {
		return fmt.Errorf("initializing terminals for map %q: %w", nextMap.Name, err)
	}
	spawnX, spawnY, err := findSpawn(nextMap)
	if err != nil {
		return err
	}

	g.gameMap = nextMap
	g.podSystem = podSystem
	g.terminals = terminals
	g.turn = 0
	g.monsters = nil
	g.monsterPos = make(map[pos]*monster)
	g.projectiles = nil
	g.floaters = nil
	g.bloody = make(map[pos]bool)
	g.corpses = make(map[pos]bool)
	g.visited = make(map[pos]bool)
	g.preyVision = false

	g.player.X, g.player.Y = spawnX, spawnY
	g.player.fromX, g.player.fromY = spawnX, spawnY
	g.player.elapsed = 0
	g.player.animating = false
	g.player.bumpDX, g.player.bumpDY = 0, 0
	g.player.bumpElapsed = 0
	g.player.bumping = false
	g.player.teleportFromX, g.player.teleportFromY = spawnX, spawnY
	g.player.teleportElapsed = 0
	g.player.teleporting = false
	g.player.healFor = 0
	g.player.bloodiedUntil = 0
	g.visit(spawnX, spawnY)

	logger := g.logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Info("loaded map", "map", nextMap.Name, "path", nextMap.Path)
	return nil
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
	if err := validateMap(nextMap); err != nil {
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
	logger := g.logger
	if logger == nil {
		logger = slog.Default()
	}
	logger.Error("traveling to next map", "error", err)
}
