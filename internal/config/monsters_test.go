package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMonsters(t *testing.T) {
	data := `
[monster."B"]
name = "Bloater"
hp = 3
speed = 50
fg = "#6a994e"

[monster."F"]
name = "Mindflyer"
hp = 2
speed = 200
fg = "#480ca8"
`

	path := filepath.Join(t.TempDir(), "monsters.toml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test monsters: %v", err)
	}

	ms, err := LoadMonsters(path)
	if err != nil {
		t.Fatalf("LoadMonsters: %v", err)
	}
	if ms.Len() != 2 {
		t.Fatalf("Len = %d, want 2", ms.Len())
	}

	bloater, ok := ms.ByName("Bloater")
	if !ok {
		t.Fatal("ByName(Bloater) not found")
	}
	if bloater.Glyph != "B" || bloater.HP != 3 || bloater.Speed != 50 {
		t.Errorf("Bloater = %+v, want glyph B, hp 3, speed 50", bloater)
	}
	if bloater.Kind() != BehaviorBloater {
		t.Errorf("Bloater kind = %q, want %q", bloater.Kind(), BehaviorBloater)
	}

	mind, ok := ms.ByGlyph("F")
	if !ok {
		t.Fatal("ByGlyph(F) not found")
	}
	if mind.Name != "Mindflyer" || mind.Speed != 200 {
		t.Errorf("Mindflyer = %+v, want name Mindflyer, speed 200", mind)
	}
}

func TestLoadMonstersRejectsBad(t *testing.T) {
	cases := map[string]string{
		"missing name": "[monster.\"B\"]\nhp = 3\nspeed = 50\n",
		"zero hp":      "[monster.\"B\"]\nname = \"X\"\nhp = 0\nspeed = 50\n",
		"zero speed":   "[monster.\"B\"]\nname = \"X\"\nhp = 3\nspeed = 0\n",
		"bad behavior": "[monster.\"B\"]\nname = \"X\"\nbehavior = \"dragon\"\nhp = 3\nspeed = 50\n",
	}
	for name, data := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "monsters.toml")
			if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
				t.Fatalf("writing test monsters: %v", err)
			}
			if _, err := LoadMonsters(path); err == nil {
				t.Fatal("LoadMonsters succeeded, want error")
			}
		})
	}
}
