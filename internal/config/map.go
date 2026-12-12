package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Map is a rectangular grid of tile keys.
type Map struct {
	Name string   `toml:"name"`
	Grid []string `toml:"grid"`
}

// LoadMap reads and decodes a map definition from a TOML file.
func LoadMap(path string) (*Map, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading map file %q: %w", path, err)
	}

	var m Map
	if err := toml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing map file %q: %w", path, err)
	}

	return &m, nil
}
