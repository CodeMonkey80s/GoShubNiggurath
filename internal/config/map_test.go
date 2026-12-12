package config

import (
	"os"
	"path/filepath"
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
monsters = ["Bloater", "Mindflyer"]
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
	if len(pod.Monsters) != 2 || pod.Monsters[0] != "Bloater" || pod.Monsters[1] != "Mindflyer" {
		t.Errorf("Monsters = %v, want [Bloater Mindflyer]", pod.Monsters)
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

func TestLoadMapPodsDefaultTriggerChance(t *testing.T) {
	data := `
name = "test"

grid = ["###"]

[[pods]]
monsters = ["Hound"]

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
monsters = ["Hound"]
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
	data := `
name = "test"

grid = ["###"]

[[pods]]
monsters = ["Bloater"]

[pods.trigger]
chance = 1.5
`

	if _, err := loadMapFile(t, data); err == nil {
		t.Fatal("LoadMap succeeded with chance > 1, want error")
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
}
