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

	g.player.Abilities[abilityTeleport] = true
	g.player.Abilities[abilityStomp] = false
	got = g.enabledAbilities()
	want = []int{abilityMutate, abilityTeleport}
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
		name      string
		id        int
		ap        int
		mutations int
		want      bool
	}{
		{name: "mutate affordable", id: abilityMutate, ap: 3, mutations: 0, want: true},
		{name: "mutate unaffordable", id: abilityMutate, ap: 2, mutations: 0, want: false},
		{name: "second mutate affordable", id: abilityMutate, ap: 3, mutations: 1, want: true},
		{name: "second mutate unaffordable", id: abilityMutate, ap: 2, mutations: 1, want: false},
		{name: "third mutate affordable", id: abilityMutate, ap: 4, mutations: 2, want: true},
		{name: "third mutate unaffordable", id: abilityMutate, ap: 3, mutations: 2, want: false},
		{name: "fourth mutate affordable", id: abilityMutate, ap: 4, mutations: 3, want: true},
		{name: "fifth mutate affordable", id: abilityMutate, ap: 5, mutations: 4, want: true},
		{name: "stomp affordable", id: abilityStomp, ap: 1, mutations: 0, want: true},
		{name: "stomp unaffordable", id: abilityStomp, ap: 0, mutations: 0, want: false},
		{name: "regenerate affordable", id: abilityRegenerate, ap: 1, mutations: 0, want: true},
		{name: "regenerate unaffordable", id: abilityRegenerate, ap: 0, mutations: 0, want: false},
		{name: "invalid ability", id: abilityCount, ap: 3, mutations: 0, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Player{AP: tt.ap, Mutations: tt.mutations}
			if got := abilityAvailable(tt.id, p); got != tt.want {
				t.Errorf("abilityAvailable(%d, %+v) = %v, want %v",
					tt.id, p, got, tt.want)
			}
		})
	}
}
