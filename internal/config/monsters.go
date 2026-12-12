package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Monster describes a monster type that pods can spawn. Glyph is filled in by
// LoadMonsters from the table key; the remaining fields come from the TOML.
type Monster struct {
	Glyph string // map symbol for the monster (e.g. "B")
	Name  string `toml:"name"`
	Dmg   int    `toml:"dmg"`
	HP    int    `toml:"hp"`
	Speed int    `toml:"speed"`
	Fg    string `toml:"fg"`
}

// MonsterSet is the collection of monster definitions, indexed both by their
// map glyph and by name.
type MonsterSet struct {
	byGlyph map[string]Monster
	byName  map[string]Monster
}

// LoadMonsters reads and decodes the monster definitions from a TOML file.
func LoadMonsters(path string) (*MonsterSet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading monsters file %q: %w", path, err)
	}

	var raw struct {
		Monster map[string]Monster `toml:"monster"`
	}
	if err := toml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing monsters file %q: %w", path, err)
	}

	ms := &MonsterSet{
		byGlyph: make(map[string]Monster, len(raw.Monster)),
		byName:  make(map[string]Monster, len(raw.Monster)),
	}
	for glyph, m := range raw.Monster {
		m.Glyph = glyph
		if m.Name == "" {
			return nil, fmt.Errorf("monster %q: name must not be empty", glyph)
		}
		if m.HP <= 0 {
			return nil, fmt.Errorf("monster %q: hp must be positive", m.Name)
		}
		if m.Speed <= 0 {
			return nil, fmt.Errorf("monster %q: speed must be positive", m.Name)
		}
		ms.byGlyph[glyph] = m
		ms.byName[m.Name] = m
	}

	return ms, nil
}

// ByName returns the monster definition with the given name.
func (ms *MonsterSet) ByName(name string) (Monster, bool) {
	m, ok := ms.byName[name]
	return m, ok
}

// ByGlyph returns the monster definition for the given map glyph.
func (ms *MonsterSet) ByGlyph(glyph string) (Monster, bool) {
	m, ok := ms.byGlyph[glyph]
	return m, ok
}

// Len returns the number of defined monsters.
func (ms *MonsterSet) Len() int {
	return len(ms.byGlyph)
}
