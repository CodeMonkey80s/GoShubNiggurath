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

func TestAbilityAvailable(t *testing.T) {
	tests := []struct {
		name  string
		id    int
		ap    int
		maxAP int
		want  bool
	}{
		{name: "mutate at full AP", id: abilityMutate, ap: 3, maxAP: 3, want: true},
		{name: "mutate below full AP", id: abilityMutate, ap: 2, maxAP: 3, want: false},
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
