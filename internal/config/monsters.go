package config

import "fmt"

// Behavior selects the AI and special rules used by a monster. New monsters
// should set behavior explicitly in monsters.toml.
type Behavior string

// Supported monster behaviors.
const (
	BehaviorDefault   Behavior = "default"
	BehaviorZombie    Behavior = "zombie"
	BehaviorBloater   Behavior = "bloater"
	BehaviorMindflyer Behavior = "mindflyer"
	BehaviorCaustic   Behavior = "caustic"
	BehaviorLurker    Behavior = "lurker"
	BehaviorBlueIvy   Behavior = "blue_ivy"
	BehaviorRedIvy    Behavior = "red_ivy"
	BehaviorHound     Behavior = "hound"
	BehaviorShoggoth  Behavior = "shoggoth"
	BehaviorSlough    Behavior = "slough"
)

// legacyBehaviors infers a behavior from the historical monster names when
// configs or test fixtures omit the behavior field.
var legacyBehaviors = map[string]Behavior{
	"Zombie":     BehaviorZombie,
	"Bloater":    BehaviorBloater,
	"Mindflyer":  BehaviorMindflyer,
	"Caustic":    BehaviorCaustic,
	"Lurker":     BehaviorLurker,
	"Ivy (Blue)": BehaviorBlueIvy,
	"Ivy (Red)":  BehaviorRedIvy,
	"Hound":      BehaviorHound,
	"Shoggoth":   BehaviorShoggoth,
	"Slough":     BehaviorSlough,
}

func validBehavior(b Behavior) bool {
	switch b {
	case BehaviorDefault, BehaviorZombie, BehaviorBloater, BehaviorMindflyer,
		BehaviorCaustic, BehaviorLurker, BehaviorBlueIvy, BehaviorRedIvy,
		BehaviorHound, BehaviorShoggoth, BehaviorSlough:
		return true
	}
	return false
}

// Monster describes a monster type that pods can spawn. Glyph is filled in by
// LoadMonsters from the table key; the remaining fields come from the TOML.
type Monster struct {
	Glyph    string   // map symbol for the monster (e.g. "B")
	Name     string   `toml:"name"`
	Behavior Behavior `toml:"behavior"`
	HP       int      `toml:"hp"`
	Speed    int      `toml:"speed"`
	Fg       string   `toml:"fg"`
}

// Kind returns the monster's explicit behavior, falling back to the legacy
// name mapping when behavior is omitted, and finally to BehaviorDefault.
func (m Monster) Kind() Behavior {
	if m.Behavior != "" {
		return m.Behavior
	}
	if b, ok := legacyBehaviors[m.Name]; ok {
		return b
	}
	return BehaviorDefault
}

// MonsterSet is the collection of monster definitions, indexed both by their
// map glyph and by name.
type MonsterSet struct {
	byGlyph map[string]Monster
	byName  map[string]Monster
}

// LoadMonsters reads and decodes the monster definitions from a TOML file.
func LoadMonsters(path string) (*MonsterSet, error) {
	var raw struct {
		Monster map[string]Monster `toml:"monster"`
	}
	if err := decodeTOMLFile("monsters", path, &raw); err != nil {
		return nil, err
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
		if existing, ok := ms.byName[m.Name]; ok {
			return nil, fmt.Errorf("monster %q: duplicate name %q also used by %q", glyph, m.Name, existing.Glyph)
		}
		m.Behavior = m.Kind()
		if !validBehavior(m.Behavior) {
			return nil, fmt.Errorf("monster %q: unknown behavior %q", m.Name, m.Behavior)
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
