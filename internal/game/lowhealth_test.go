package game

import (
	"testing"
	"time"
)

func TestLowHealthFlashTriggersWhenPlayerDropsToOneHP(t *testing.T) {
	player := &Player{X: 1, Y: 3, HP: 3}
	g := newBloodTestGame(t, player)
	g.lowHealthVignette = true

	g.attackPlayer(nil)
	if player.HP != 2 {
		t.Fatalf("HP = %d, want 2", player.HP)
	}
	if g.lowHealthFlashFor != 0 {
		t.Fatalf("lowHealthFlashFor = %v after dropping to 2 HP, want 0", g.lowHealthFlashFor)
	}

	g.attackPlayer(nil)
	if player.HP != 1 {
		t.Fatalf("HP = %d, want 1", player.HP)
	}
	if g.lowHealthFlashFor != lowHealthFlashDuration {
		t.Fatalf("lowHealthFlashFor = %v, want %v", g.lowHealthFlashFor, lowHealthFlashDuration)
	}
}

func TestLowHealthFlashDisabledBySetting(t *testing.T) {
	player := &Player{X: 1, Y: 3, HP: 2}
	g := newBloodTestGame(t, player)

	g.attackPlayer(nil)
	if player.HP != 1 {
		t.Fatalf("HP = %d, want 1", player.HP)
	}
	if g.lowHealthFlashFor != 0 {
		t.Fatalf("lowHealthFlashFor = %v with effect disabled, want 0", g.lowHealthFlashFor)
	}
}

func TestLowHealthFlashDecaysToZero(t *testing.T) {
	g := &Game{lowHealthVignette: true}
	g.triggerLowHealthFlash()
	if g.lowHealthFlashFor != lowHealthFlashDuration {
		t.Fatalf("lowHealthFlashFor = %v, want %v", g.lowHealthFlashFor, lowHealthFlashDuration)
	}

	g.updateLowHealthFlash(lowHealthFlashDuration / 2)
	if want := lowHealthFlashDuration / 2; g.lowHealthFlashFor != want {
		t.Fatalf("lowHealthFlashFor = %v after half, want %v", g.lowHealthFlashFor, want)
	}
	g.updateLowHealthFlash(lowHealthFlashDuration)
	if g.lowHealthFlashFor != 0 {
		t.Fatalf("lowHealthFlashFor = %v after full duration, want 0", g.lowHealthFlashFor)
	}
}

func TestLowHealthVignetteAlphaStartsAtMaxAndFades(t *testing.T) {
	if got := lowHealthVignetteAlpha(0); got != 0 {
		t.Fatalf("alpha at 0 = %d, want 0", got)
	}
	if got := lowHealthVignetteAlpha(-time.Millisecond); got != 0 {
		t.Fatalf("alpha at negative time = %d, want 0", got)
	}
	if got := lowHealthVignetteAlpha(lowHealthFlashDuration); got != lowHealthVignetteMaxAlpha {
		t.Fatalf("alpha at full duration = %d, want %d", got, lowHealthVignetteMaxAlpha)
	}

	half := lowHealthVignetteAlpha(lowHealthFlashDuration / 2)
	if half == 0 || half >= lowHealthVignetteMaxAlpha {
		t.Fatalf("alpha at half duration = %d, want between 0 and %d", half, lowHealthVignetteMaxAlpha)
	}
	quarter := lowHealthVignetteAlpha(lowHealthFlashDuration / 4)
	if quarter >= half {
		t.Fatalf("alpha at quarter duration = %d, want less than half-duration %d", quarter, half)
	}
}

func TestRegenerateClearsLowHealthFlash(t *testing.T) {
	g := &Game{
		player: &Player{
			X: 2, Y: 1, HP: 1, MaxHP: 5, AP: 3, MaxAP: 3,
			Abilities: [abilityCount]bool{abilityRegenerate: true},
			speed:     moveDuration, bumpSpeed: bumpDuration,
			energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
		},
		lowHealthVignette: true,
	}
	g.triggerLowHealthFlash()

	g.regeneratePlayer()
	if g.lowHealthFlashFor != 0 {
		t.Fatalf("lowHealthFlashFor = %v after regenerate, want 0", g.lowHealthFlashFor)
	}
}
