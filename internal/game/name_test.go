package game

import (
	"math/rand"
	"strings"
	"testing"
)

func TestGenerateNamePrefix(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for i := 0; i < 100; i++ {
		name := GenerateName(r)
		if !strings.HasPrefix(name, "Shub-") {
			t.Fatalf("name = %q, want prefix %q", name, "Shub-")
		}
		if len(name) <= len("Shub-") {
			t.Fatalf("name = %q, want a syllable after the prefix", name)
		}
	}
}

func TestGenerateNameDeterministic(t *testing.T) {
	a := newName(42)
	b := newName(42)
	if a != b {
		t.Fatalf("same seed produced different names: %q vs %q", a, b)
	}
}

func TestGenerateNamesUnique(t *testing.T) {
	names := GenerateNames(50, 7)
	if len(names) != 50 {
		t.Fatalf("len = %d, want 50", len(names))
	}
	seen := make(map[string]struct{}, len(names))
	for _, name := range names {
		if _, ok := seen[name]; ok {
			t.Fatalf("duplicate name %q", name)
		}
		seen[name] = struct{}{}
	}
}
