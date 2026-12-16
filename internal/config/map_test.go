package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func loadMapFile(t *testing.T, data string) (*Map, error) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "map.toml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test map: %v", err)
	}
	return LoadMap(path)
}

func TestLoadMapPods(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[[pods]]
count = 3
monsters = [
	{ name = "Bloater", weight = 75 },
	{ name = "Mindflyer", weight = 25 },
]
total = 2

[pods.trigger]
chance = 0.5
line_of_sight = true
range = 8
`

	m, err := loadMapFile(t, data)
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if len(m.Pods) != 1 {
		t.Fatalf("len(Pods) = %d, want 1", len(m.Pods))
	}

	pod := m.Pods[0]
	if pod.Glyph != "0" {
		t.Errorf("Glyph = %q, want %q", pod.Glyph, "0")
	}
	if pod.Count != 3 {
		t.Errorf("Count = %d, want 3", pod.Count)
	}
	wantMonsters := []MonsterSpawn{
		{Name: "Bloater", Weight: 75},
		{Name: "Mindflyer", Weight: 25},
	}
	if !slices.Equal(pod.Monsters, wantMonsters) {
		t.Errorf("Monsters = %v, want %v", pod.Monsters, wantMonsters)
	}
	if pod.Total != 2 {
		t.Errorf("Total = %d, want 2", pod.Total)
	}

	if pod.Trigger == nil {
		t.Fatal("Trigger is nil, want non-nil")
	}
	if got := pod.Trigger.SpawnChance(); got != 0.5 {
		t.Errorf("SpawnChance() = %v, want 0.5", got)
	}
	if !pod.Trigger.LineOfSight {
		t.Error("LineOfSight = false, want true")
	}
	if pod.Trigger.Range != 8 {
		t.Errorf("Range = %d, want 8", pod.Trigger.Range)
	}
}

func TestLoadMapElevatorsAndPath(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[elevators]
"<" = "-"
">" = "next-map"
`

	m, err := loadMapFile(t, data)
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if got := m.Elevators["<"]; got != "-" {
		t.Errorf(`Elevators["<"] = %q, want "-"`, got)
	}
	if got := m.Elevators[">"]; got != "next-map" {
		t.Errorf(`Elevators[">"] = %q, want "next-map"`, got)
	}
	if m.Path == "" {
		t.Error("Path is empty, want the loaded map path")
	}
}

func TestLoadMapPodsDefaultTriggerChance(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[[pods]]
monsters = [{ name = "Hound", weight = 1 }]

[pods.trigger]
`

	m, err := loadMapFile(t, data)
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if m.Pods[0].Trigger == nil {
		t.Fatal("Trigger is nil for an empty [trigger] table")
	}
	if got := m.Pods[0].Trigger.SpawnChance(); got != 1.0 {
		t.Errorf("SpawnChance() = %v, want 1.0", got)
	}
}

func TestLoadMapPodsNoTrigger(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[[pods]]
monsters = [{ name = "Hound", weight = 1 }]
`

	m, err := loadMapFile(t, data)
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if m.Pods[0].Trigger != nil {
		t.Error("Trigger should be nil when [trigger] is omitted")
	}
}

func TestLoadMapPodsMissingMonsters(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[[pods]]
count = 1
`

	if _, err := loadMapFile(t, data); err == nil {
		t.Fatal("LoadMap succeeded without monsters, want error")
	}
}

func TestLoadMapPodsChanceOutOfRange(t *testing.T) {
	tests := map[string]string{
		"above one":  "1.5",
		"below zero": "-0.5",
		"nan":        "nan",
	}
	for name, chance := range tests {
		t.Run(name, func(t *testing.T) {
			data := `
name = "test"

grid = ["###"]

[[pods]]
monsters = [{ name = "Bloater", weight = 1 }]

[pods.trigger]
chance = ` + chance + `
`

			if _, err := loadMapFile(t, data); err == nil {
				t.Fatalf("LoadMap succeeded with chance %s, want error", chance)
			}
		})
	}
}

func TestLoadMapPodsBadMonsterSpawns(t *testing.T) {
	tests := map[string]string{
		"missing weight":    `monsters = [{ name = "Hound" }]`,
		"zero weight":       `monsters = [{ name = "Hound", weight = 0 }]`,
		"negative weight":   `monsters = [{ name = "Hound", weight = -1 }]`,
		"negative infinity": `monsters = [{ name = "Hound", weight = -inf }]`,
		"positive infinity": `monsters = [{ name = "Hound", weight = inf }]`,
		"missing name":      `monsters = [{ weight = 1 }]`,
	}

	for name, monsters := range tests {
		t.Run(name, func(t *testing.T) {
			data := `
name = "test"

grid = ["###"]

[[pods]]
` + monsters + "\n"

			if _, err := loadMapFile(t, data); err == nil {
				t.Fatal("LoadMap succeeded with invalid monster spawn, want error")
			}
		})
	}
}

func TestLoadMapTerminals(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

terminals = [
	{ x = 1, y = 2, tx = 3, ty = 4, hp = 5 },
]
`

	m, err := loadMapFile(t, data)
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if len(m.Terminals) != 1 {
		t.Fatalf("len(Terminals) = %d, want 1", len(m.Terminals))
	}
	want := Terminal{X: 1, Y: 2, TX: 3, TY: 4, HP: 5}
	if m.Terminals[0] != want {
		t.Errorf("Terminals[0] = %+v, want %+v", m.Terminals[0], want)
	}
}

func TestLoadMapTerminalsInvalidHP(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

terminals = [
	{ x = 1, y = 2, tx = 3, ty = 4, hp = 0 },
]
`

	if _, err := loadMapFile(t, data); err == nil {
		t.Fatal("LoadMap succeeded with non-positive terminal hp, want error")
	}
}

// TestLoadDrownedOfficeMap parses the shipped map to catch TOML regressions
// (for example, a [trigger] table written as top-level instead of [pods.trigger]).
func TestLoadDrownedOfficeMap(t *testing.T) {
	m, err := LoadMap("../../world/maps/drowned-office.toml")
	if err != nil {
		t.Fatalf("LoadMap: %v", err)
	}
	if len(m.Pods) == 0 {
		t.Fatal("drowned-office.toml should declare at least one pod")
	}
	for i, pod := range m.Pods {
		if len(pod.Monsters) == 0 {
			t.Errorf("pods[%d] has no monsters", i)
		}
	}
	wantTerminals := []Terminal{
		{X: 23, Y: 8, TX: 29, TY: 12, HP: 3},
		{X: 35, Y: 14, TX: 33, TY: 5, HP: 3},
	}
	if !slices.Equal(m.Terminals, wantTerminals) {
		t.Errorf("drowned-office.toml terminals = %+v, want %+v", m.Terminals, wantTerminals)
	}
}
