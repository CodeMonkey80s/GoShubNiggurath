package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func TestTurnMeterChartSchedule(t *testing.T) {
	fast := newTurnMeter(200)
	normal := newTurnMeter(100)
	slow := newTurnMeter(50)

	got := [3][]int{}
	for range 4 {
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

func TestIndicatorFontScale(t *testing.T) {
	cases := []struct {
		base int32
		size float64
		want int32
	}{
		{base: 5, size: 0, want: 3},
		{base: 5, size: 0.6, want: 3},
		{base: 5, size: 0.2, want: 1},
		{base: 5, size: 1.5, want: 5},
		{base: 1, size: 0.1, want: 1},
	}
	for _, tc := range cases {
		if got := indicatorFontScale(tc.base, tc.size); got != tc.want {
			t.Errorf("indicatorFontScale(%d, %v) = %d, want %d", tc.base, tc.size, got, tc.want)
		}
	}
}

func TestFloaterDestCenteredAboveTile(t *testing.T) {
	g := &Game{
		display: display{
			font:          &Font{cellWidth: 40, cellHeight: 40},
			indicatorFont: &Font{cellWidth: 24, cellHeight: 24},
		},
	}
	f := &floater{x: 2, y: 3, life: 500}
	got := g.floaterDest(f, g.display.indicatorFont)
	// Tile (2,3) spans x=80..120, y=120..160; a 24px indicator centered over
	// it starts directly above its top edge.
	want := sdl.Rect{X: 88, Y: 96, W: 24, H: 24}
	if got != want {
		t.Fatalf("floaterDest = %+v, want %+v", got, want)
	}

	// At full age it has risen by exactly one tile.
	f.age = floaterLife
	got = g.floaterDest(f, g.display.indicatorFont)
	want.Y -= 40
	if got != want {
		t.Fatalf("floaterDest at end = %+v, want %+v", got, want)
	}

	// Multi-glyph floaters (such as "-1") widen around the same center.
	f = &floater{x: 2, y: 3, text: "-1", life: 500}
	got = g.floaterDest(f, g.display.indicatorFont)
	want = sdl.Rect{X: 76, Y: 96, W: 48, H: 24}
	if got != want {
		t.Fatalf("multi-glyph floaterDest = %+v, want %+v", got, want)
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
