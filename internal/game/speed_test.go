package game

import (
	"testing"

	"lab47v1/internal/config"
)

func TestTurnMeterChartSchedule(t *testing.T) {
	fast := newTurnMeter(200)
	normal := newTurnMeter(100)
	slow := newTurnMeter(50)

	got := [3][]int{}
	for turn := 0; turn < 4; turn++ {
		fast.advance()
		normal.advance()
		slow.advance()
		got[0] = append(got[0], fast.drain())
		got[1] = append(got[1], normal.drain())
		got[2] = append(got[2], slow.drain())
	}

	want := [3][]int{
		{2, 2, 2, 2}, // Fast (2x): acts twice every player action
		{1, 1, 1, 1}, // Normal (player): once per action
		{0, 1, 0, 1}, // Slow (1/2): once every two actions
	}
	for i := range want {
		for turn := range want[i] {
			if got[i][turn] != want[i][turn] {
				t.Fatalf("meter %d turn %d actions = %d, want %d (all: %v)",
					i, turn+1, got[i][turn], want[i][turn], got[i])
			}
		}
	}
}

func TestTurnMeterSpend(t *testing.T) {
	m := newTurnMeter(playerSpeed)
	if m.spend() {
		t.Fatal("empty meter allowed an action")
	}

	m.advance()
	if !m.spend() {
		t.Fatal("meter should allow an action after gaining Normal speed")
	}
	if m.spend() {
		t.Fatal("meter allowed two actions from one turn of energy")
	}
}

func TestPlayerActionConsumesAndRestoresEnergy(t *testing.T) {
	g := &Game{
		tiles:   testTiles(t),
		gameMap: &config.Map{Grid: []string{"#####", "#...#", "#####"}},
		player:  &Player{X: 1, Y: 1, speed: moveDuration, energy: turnMeter{speed: playerSpeed, amount: energyPerAction}},
	}

	g.movePlayer(1, 0)
	if g.player.energy.amount != energyPerAction {
		t.Fatalf("player energy after action = %d, want %d", g.player.energy.amount, energyPerAction)
	}
}
