package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// StartDestination is the elevator destination that marks a map as a
	// starting point.
	StartDestination = "-"
	// WinDestination is the elevator destination that ends the run on the win
	// screen.
	WinDestination = "win"
	// forwardElevatorGlyph is the elevator glyph that travels forward to the
	// destination map.
	forwardElevatorGlyph = ">"
)

// ValidateMaps loads every map in the directory of mapPath and verifies the
// map graph. Every elevator destination must name an existing map file (or be
// "-" / "win"), at least one map must be a starting point ("-"), at least one
// map must have a "win" elevator, and a forward route must exist from a
// starting point to a win map.
func ValidateMaps(mapPath string, validators ...func(*Map) error) error {
	if mapPath == "" {
		return fmt.Errorf("validating maps: empty map path")
	}

	dir := filepath.Dir(mapPath)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading map directory %q: %w", dir, err)
	}

	// Seed the graph with every map file in the directory. Targets outside
	// the scanned set (for example, maps in a subdirectory) are loaded on
	// demand while walking elevator destinations.
	nodes := make(map[string]*Map)
	order := make([]string, 0, len(entries))
	addMap := func(path string) (string, error) {
		key, err := canonicalMapPath(path)
		if err != nil {
			return "", err
		}
		if _, ok := nodes[key]; ok {
			return key, nil
		}
		m, err := LoadMap(path)
		if err != nil {
			return "", err
		}
		for _, validate := range validators {
			if err := validate(m); err != nil {
				return "", err
			}
		}
		nodes[key] = m
		order = append(order, key)
		return key, nil
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".toml") {
			continue
		}
		if _, err := addMap(filepath.Join(dir, entry.Name())); err != nil {
			return fmt.Errorf("loading map directory %q: %w", dir, err)
		}
	}
	if _, err := addMap(mapPath); err != nil {
		return fmt.Errorf("loading start map %q: %w", mapPath, err)
	}

	starts := make(map[string]bool)
	hasWinDestination := false
	winMaps := make(map[string]bool)
	edges := make(map[string][]string)

	// order grows while processing as elevator targets outside the scanned
	// directory are loaded on demand.
	for processed := 0; processed < len(order); {
		from := order[processed]
		processed++
		m := nodes[from]

		glyphs := make([]string, 0, len(m.Elevators))
		for glyph := range m.Elevators {
			glyphs = append(glyphs, glyph)
		}
		slices.Sort(glyphs)

		for _, glyph := range glyphs {
			dest := m.Elevators[glyph]
			if dest == "" {
				return fmt.Errorf("map %q: elevator %q has empty destination", m.Name, glyph)
			}
			runes := []rune(glyph)
			if len(runes) != 1 {
				return fmt.Errorf("map %q: elevator glyph %q must be a single rune", m.Name, glyph)
			}
			if !mapGridContains(m.Grid, runes[0]) {
				return fmt.Errorf("map %q: elevator glyph %q does not appear in grid", m.Name, glyph)
			}
			switch dest {
			case StartDestination:
				starts[from] = true
				continue
			case WinDestination:
				hasWinDestination = true
				if glyph == forwardElevatorGlyph {
					winMaps[from] = true
				}
				continue
			}

			targetPath := dest
			if !strings.HasSuffix(targetPath, ".toml") {
				targetPath += ".toml"
			}
			if !filepath.IsAbs(targetPath) {
				targetPath = filepath.Join(filepath.Dir(m.Path), targetPath)
			}

			to, err := addMap(targetPath)
			if err != nil {
				return fmt.Errorf("map %q: elevator %q destination %q: %w", m.Name, glyph, dest, err)
			}
			if glyph == forwardElevatorGlyph {
				edges[from] = append(edges[from], to)
			}
		}
	}

	if len(starts) == 0 {
		return fmt.Errorf("map graph has no starting point: no elevator destination is %q", StartDestination)
	}
	if !hasWinDestination {
		return fmt.Errorf("map graph has no win destination: no elevator destination is %q", WinDestination)
	}

	queue := make([]string, 0, len(starts))
	visited := make(map[string]bool, len(starts))
	for from := range starts {
		queue = append(queue, from)
		visited[from] = true
	}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		if winMaps[from] {
			return nil
		}
		for _, to := range edges[from] {
			if visited[to] {
				continue
			}
			visited[to] = true
			queue = append(queue, to)
		}
	}

	return fmt.Errorf("map graph has no forward route from a starting point (%q) to a win map (%q)", StartDestination, WinDestination)
}

// mapGridContains reports whether any row of grid contains r.
func mapGridContains(grid []string, r rune) bool {
	for _, row := range grid {
		for _, cell := range row {
			if cell == r {
				return true
			}
		}
	}
	return false
}

func canonicalMapPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving map path %q: %w", path, err)
	}
	return filepath.Clean(abs), nil
}
