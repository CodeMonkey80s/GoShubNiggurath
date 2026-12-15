package game

import "testing"

func TestEnabledAbilities(t *testing.T) {
	g := &Game{player: &Player{}}
	g.player.Abilities[abilityMutate] = true
	g.player.Abilities[abilityStomp] = true

	got := g.enabledAbilities()
	want := []int{abilityMutate, abilityStomp}
	if len(got) != len(want) {
		t.Fatalf("enabled abilities = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("enabled abilities = %v, want %v", got, want)
		}
	}

	g.player.Abilities[abilityPrey] = true
	g.player.Abilities[abilityStomp] = false
	got = g.enabledAbilities()
	want = []int{abilityMutate, abilityPrey}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("enabled abilities = %v, want %v", got, want)
	}
}

func TestAbilityGlyph(t *testing.T) {
	tests := []struct {
		name string
		id   int
		keys bool
		want rune
	}{
		{name: "number", id: abilityStomp, keys: false, want: '1'},
		{name: "key", id: abilityStomp, keys: true, want: 's'},
		{name: "last key", id: abilityRegenerate, keys: true, want: 'r'},
		{name: "first key", id: abilityMutate, keys: true, want: 'm'},
		{name: "invalid", id: abilityCount, keys: true, want: '?'},
		{name: "negative", id: -1, keys: false, want: '?'},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := abilityGlyph(tt.id, tt.keys); got != tt.want {
				t.Errorf("abilityGlyph(%d, %v) = %q, want %q", tt.id, tt.keys, got, tt.want)
			}
		})
	}
}

func TestAbilityAvailable(t *testing.T) {
	tests := []struct {
		name  string
		id    int
		ap    int
		maxAP int
		want  bool
	}{
		{name: "mutate affordable", id: abilityMutate, ap: 3, maxAP: 3, want: true},
		{name: "mutate below max AP", id: abilityMutate, ap: 3, maxAP: 4, want: true},
		{name: "mutate unaffordable", id: abilityMutate, ap: 2, maxAP: 3, want: false},
		{name: "stomp affordable", id: abilityStomp, ap: 1, maxAP: 3, want: true},
		{name: "stomp unaffordable", id: abilityStomp, ap: 0, maxAP: 3, want: false},
		{name: "regenerate affordable", id: abilityRegenerate, ap: 3, maxAP: 3, want: true},
		{name: "regenerate unaffordable", id: abilityRegenerate, ap: 2, maxAP: 3, want: false},
		{name: "invalid ability", id: abilityCount, ap: 3, maxAP: 3, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := abilityAvailable(tt.id, tt.ap, tt.maxAP); got != tt.want {
				t.Errorf("abilityAvailable(%d, %d, %d) = %v, want %v",
					tt.id, tt.ap, tt.maxAP, got, tt.want)
			}
		})
	}
}
