package config

import (
	"fmt"
	"math"
)

// Map is a rectangular grid of tile keys plus any spawner pods declared for it.
type Map struct {
	Name string   `toml:"name"`
	Grid []string `toml:"grid"`

	// Elevators maps an elevator glyph ("<" or ">") to the destination name:
	// a map name without the .toml extension, or "win".
	Elevators map[string]string `toml:"elevators"`

	// Path is the file the map was loaded from. It is not read from TOML and
	// is used to resolve relative elevator destinations.
	Path string `toml:"-"`

	Pods []PodRule `toml:"pods"`

	// Terminals lists destructible terminal cells and the target cell each one
	// changes when destroyed.
	Terminals []Terminal `toml:"terminals"`
}

// RuneAt returns the map glyph at column x of row y and whether the cell is
// inside the grid. It indexes columns by rune position rather than byte offset.
func (m *Map) RuneAt(x, y int) (rune, bool) {
	if m == nil || y < 0 || y >= len(m.Grid) || x < 0 {
		return 0, false
	}
	col := 0
	for _, r := range m.Grid[y] {
		if col == x {
			return r, true
		}
		col++
	}
	return 0, false
}

// Terminal maps a destructible terminal cell (X, Y) onto a target cell
// (TX, TY) that is changed when the terminal is destroyed. HP is the number
// of bumps needed to destroy the terminal.
type Terminal struct {
	X  int `toml:"x"`
	Y  int `toml:"y"`
	TX int `toml:"tx"`
	TY int `toml:"ty"`
	HP int `toml:"hp"`
}

// PodRule describes a monster spawner bound to one or more pod cells. Each
// [[pods]] entry in a map file becomes one PodRule. A pod cell not matched by
// any rule never spawns.
type PodRule struct {
	// Glyph selects which map cells this rule applies to. It defaults to "0"
	// when omitted.
	Glyph string `toml:"glyph"`
	// Count is how many matching pod cells are chosen at random to become live
	// spawners when the map loads. 0 means every matching pod cell.
	Count int `toml:"count"`
	// Monsters is the list of monsters this pod may spawn. One is chosen per
	// spawn using its Weight relative to the other entries' weights.
	Monsters []MonsterSpawn `toml:"monsters"`
	// Total caps how many monsters a single pod may spawn before it is spent.
	// 0 means unlimited.
	Total int `toml:"total"`
	// Trigger is the set of conditions that must all hold for an empty pod to
	// start charging toward a spawn. A nil Trigger means the pod never spawns.
	Trigger *Trigger `toml:"trigger"`
	// Endless enables mode 2: once a pod has exhausted Total, it keeps
	// spawning from this separate list on a fixed turn cadence. Nil keeps the
	// pod finite. Requires a non-nil Trigger and a positive Total.
	Endless *Endless `toml:"endless"`
}

// Endless describes a pod's mode-2 spawn loop after its finite monsters are
// exhausted. Spawns use their own weighted list and ignore trigger gates; only
// destruction and MaxAlive can stop or delay them.
type Endless struct {
	// Monsters is the weighted list used for endless spawns. It is required.
	Monsters []MonsterSpawn `toml:"monsters"`
	// IntervalMin and IntervalMax bound the inclusive number of turns between
	// endless spawns. IntervalMin must be at least 1; an omitted IntervalMax
	// defaults to IntervalMin for a fixed cadence.
	IntervalMin int `toml:"interval_min"`
	IntervalMax int `toml:"interval_max"`
	// MaxAlive caps how many monsters from the rule may be alive at once while
	// spawning endlessly. It is required and must be at least 1.
	MaxAlive int `toml:"max_alive"`
}

// MonsterSpawn is one monster this pod may spawn and its relative selection
// weight. Weights are normalized across the pod's entries, so they need not
// add up to 100.
type MonsterSpawn struct {
	Name   string  `toml:"name"`
	Weight float64 `toml:"weight"`
}

// Trigger is the set of conditions that must all hold on a turn before an
// empty pod starts charging. Once charged, a pod waits four turns and then
// spawns regardless of range or line of sight. Conditions left unset are
// disabled.
type Trigger struct {
	// Chance is the per-turn probability of starting a charge once the other
	// conditions hold. It defaults to 1.0 (always) when omitted.
	Chance *float64 `toml:"chance"`
	// Range requires the player to be within this many tiles of the pod. 0
	// disables the distance gate.
	Range int `toml:"range"`
	// LineOfSight requires the pod to see the player.
	LineOfSight bool `toml:"line_of_sight"`
	// Cooldown is the minimum number of turns between a pod's spawn and its
	// next charge attempt. 0 disables the delay.
	Cooldown int `toml:"cooldown"`
	// MinTurn and MaxTurn bound when an empty pod may start charging by turn
	// number. 0 disables the bound (turns are 1-based).
	MinTurn int `toml:"min_turn"`
	MaxTurn int `toml:"max_turn"`
	// MaxAlive stops an empty pod from starting a charge and a charged pod
	// from spawning while this many monsters from the same rule are already
	// alive. 0 disables the cap.
	MaxAlive int `toml:"max_alive"`
}

// SpawnChance returns the probability an empty pod starts charging once its
// other trigger conditions hold. It defaults to 1.0 when chance is unset. The
// result is only meaningful for a non-nil Trigger; a nil Trigger means the pod
// never spawns.
func (t *Trigger) SpawnChance() float64 {
	if t == nil || t.Chance == nil {
		return 1.0
	}
	return *t.Chance
}

// LoadMap reads and decodes a map definition from a TOML file.
func LoadMap(path string) (*Map, error) {
	var m Map
	if err := decodeTOMLFile("map", path, &m); err != nil {
		return nil, err
	}
	m.Path = path

	if err := validatePods(&m); err != nil {
		return nil, err
	}
	if err := ValidateTerminals(&m); err != nil {
		return nil, err
	}

	return &m, nil
}

// ValidateTerminals rejects malformed terminal declarations.
func ValidateTerminals(m *Map) error {
	if m == nil {
		return nil
	}
	inBounds := func(x, y int) bool {
		if x < 0 || y < 0 || y >= len(m.Grid) {
			return false
		}
		return x < len([]rune(m.Grid[y]))
	}
	for i, terminal := range m.Terminals {
		if terminal.HP <= 0 {
			return fmt.Errorf("map %q: terminals[%d] hp %d must be positive", m.Name, i, terminal.HP)
		}
		if terminal.X < 0 || terminal.Y < 0 || terminal.TX < 0 || terminal.TY < 0 {
			return fmt.Errorf("map %q: terminals[%d] coordinates must not be negative", m.Name, i)
		}
		if !inBounds(terminal.X, terminal.Y) {
			return fmt.Errorf("map %q: terminals[%d] cell (%d, %d) is outside the map", m.Name, i, terminal.X, terminal.Y)
		}
		if !inBounds(terminal.TX, terminal.TY) {
			return fmt.Errorf("map %q: terminals[%d] target (%d, %d) is outside the map", m.Name, i, terminal.TX, terminal.TY)
		}
	}
	return nil
}

// validatePods applies defaults and rejects malformed pod rules.
func validatePods(m *Map) error {
	for i := range m.Pods {
		pod := &m.Pods[i]

		if pod.Glyph == "" {
			pod.Glyph = "0"
		}
		if err := validateMonsterSpawns(m.Name, fmt.Sprintf("pods[%d]", i), pod.Monsters); err != nil {
			return err
		}
		if pod.Count < 0 {
			return fmt.Errorf("map %q: pods[%d] has negative count %d", m.Name, i, pod.Count)
		}
		if pod.Total < 0 {
			return fmt.Errorf("map %q: pods[%d] has negative total %d", m.Name, i, pod.Total)
		}
		if err := validateTrigger(m.Name, i, pod.Trigger); err != nil {
			return err
		}
		if pod.Endless != nil {
			if pod.Trigger == nil {
				return fmt.Errorf("map %q: pods[%d].endless requires a trigger", m.Name, i)
			}
			if pod.Total == 0 {
				return fmt.Errorf("map %q: pods[%d].endless requires a positive total", m.Name, i)
			}
			if err := validateEndless(m.Name, i, pod.Endless); err != nil {
				return err
			}
		}
	}
	return nil
}

// validateMonsterSpawns checks a pod monster list; prefix names the list's
// location in the config (for example "pods[0]" or "pods[0].endless").
func validateMonsterSpawns(name, prefix string, monsters []MonsterSpawn) error {
	if len(monsters) == 0 {
		return fmt.Errorf("map %q: %s must list at least one monster", name, prefix)
	}
	for j, spawn := range monsters {
		if spawn.Name == "" {
			return fmt.Errorf("map %q: %s.monsters[%d] must have a name", name, prefix, j)
		}
		if spawn.Weight <= 0 || math.IsNaN(spawn.Weight) || math.IsInf(spawn.Weight, 0) {
			return fmt.Errorf("map %q: %s.monsters[%d] weight %v must be positive and finite", name, prefix, j, spawn.Weight)
		}
	}
	return nil
}

func validateEndless(name string, i int, endless *Endless) error {
	if err := validateMonsterSpawns(name, fmt.Sprintf("pods[%d].endless", i), endless.Monsters); err != nil {
		return err
	}
	if endless.IntervalMin < 1 {
		return fmt.Errorf("map %q: pods[%d].endless.interval_min %d must be at least 1", name, i, endless.IntervalMin)
	}
	if endless.IntervalMax == 0 {
		endless.IntervalMax = endless.IntervalMin
	}
	if endless.IntervalMax < endless.IntervalMin {
		return fmt.Errorf("map %q: pods[%d].endless.interval_max %d must not be less than interval_min %d", name, i, endless.IntervalMax, endless.IntervalMin)
	}
	if endless.MaxAlive < 1 {
		return fmt.Errorf("map %q: pods[%d].endless.max_alive %d must be at least 1", name, i, endless.MaxAlive)
	}
	return nil
}

func validateTrigger(name string, i int, t *Trigger) error {
	if t == nil {
		return nil
	}
	if t.Chance != nil && (math.IsNaN(*t.Chance) || *t.Chance < 0 || *t.Chance > 1) {
		return fmt.Errorf("map %q: pods[%d].trigger.chance %v out of range [0, 1]", name, i, *t.Chance)
	}
	if t.Range < 0 {
		return fmt.Errorf("map %q: pods[%d].trigger.range must not be negative", name, i)
	}
	if t.Cooldown < 0 {
		return fmt.Errorf("map %q: pods[%d].trigger.cooldown must not be negative", name, i)
	}
	if t.MinTurn < 0 {
		return fmt.Errorf("map %q: pods[%d].trigger.min_turn must not be negative", name, i)
	}
	if t.MaxTurn < 0 {
		return fmt.Errorf("map %q: pods[%d].trigger.max_turn must not be negative", name, i)
	}
	if t.MinTurn > 0 && t.MaxTurn > 0 && t.MinTurn > t.MaxTurn {
		return fmt.Errorf("map %q: pods[%d].trigger.min_turn %d must not exceed max_turn %d", name, i, t.MinTurn, t.MaxTurn)
	}
	if t.MaxAlive < 0 {
		return fmt.Errorf("map %q: pods[%d].trigger.max_alive must not be negative", name, i)
	}
	return nil
}
