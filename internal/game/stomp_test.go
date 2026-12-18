package game

import (
	"testing"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

func newStompTestGame(t *testing.T) (*Game, *Player) {
	t.Helper()
	grid := []string{
		".....",
		".....",
		".....",
		".....",
		".....",
	}
	player := &Player{
		X: 2, Y: 2, HP: 5, MaxHP: 5, AP: 3, MaxAP: 3,
		Abilities: [abilityCount]bool{abilityStomp: true},
		speed:     moveDuration, bumpSpeed: bumpDuration,
		energy: turnMeter{speed: playerSpeed, amount: energyPerAction},
	}
	g := newAITestGame(t, grid, player)
	g.scene = scenePlaying
	return g, player
}

func TestStompKeyStunsAllNeighboursAndSpendsAP(t *testing.T) {
	g, player := newStompTestGame(t)

	def := config.Monster{Glyph: "B", HP: 3, Speed: 100}
	north := g.spawnMonster(def, 2, 1)
	south := g.spawnMonster(def, 2, 3)
	west := g.spawnMonster(def, 1, 2)
	east := g.spawnMonster(def, 3, 2)
	northwest := g.spawnMonster(def, 1, 1)
	northeast := g.spawnMonster(def, 3, 1)
	southwest := g.spawnMonster(def, 1, 3)
	southeast := g.spawnMonster(def, 3, 3)
	distant := g.spawnMonster(def, 4, 2)

	if g.handleKey(sdl.Keycode(abilityKey(abilityStomp))) {
		t.Fatal("stomp key reported quit")
	}

	if player.AP != 2 || g.turn != 1 {
		t.Fatalf("AP = %d, turn = %d; want 2, 1", player.AP, g.turn)
	}
	for _, m := range []*monster{north, south, west, east, northwest, northeast, southwest, southeast} {
		if !m.stunned() {
			t.Errorf("adjacent monster at (%d, %d) is not stunned", m.x, m.y)
		}
	}
	if distant.stunned() {
		t.Fatal("stomp stunned a monster outside the surrounding tiles")
	}
	// The stomp turn itself is one of the skipped turns, so the timer
	// has already ticked down once during advanceTurn.
	if north.stunnedTurns != stompStunTurns-1 {
		t.Fatalf("stunnedTurns = %d, want %d", north.stunnedTurns, stompStunTurns-1)
	}
	if player.HP != 5 {
		t.Fatalf("player HP = %d after stomp, want 5 (stunned monsters must not attack)", player.HP)
	}
}

func TestStompStunsForSixTurns(t *testing.T) {
	g, player := newStompTestGame(t)

	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)
	startX, startY := m.x, m.y

	g.stompPlayer()
	// Let the remaining stunned turns pass; the monster must stay put
	// and never hit the player.
	for i := range stompStunTurns - 1 {
		if m.stunnedTurns != stompStunTurns-1-i {
			t.Fatalf("before turn %d: stunnedTurns = %d, want %d",
				g.turn+1, m.stunnedTurns, stompStunTurns-1-i)
		}
		g.advanceTurn()
	}
	if m.x != startX || m.y != startY || player.HP != 5 {
		t.Fatalf("monster moved or attacked while stunned: pos (%d,%d), player HP %d", m.x, m.y, player.HP)
	}
	if m.stunned() {
		t.Fatal("monster is still stunned after six turns")
	}

	// On the seventh turn the monster is free to act again.
	g.advanceTurn()
	if player.HP != 4 {
		t.Fatalf("player HP = %d after stun expired, want 4 (monster should attack)", player.HP)
	}
}

func TestStompRefreshesStunDuration(t *testing.T) {
	g, _ := newStompTestGame(t)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)

	g.stompPlayer() // one stunned turn elapsed
	g.advanceTurn() // two
	g.stompPlayer() // refreshed: one turn elapsed again

	if m.stunnedTurns != stompStunTurns-1 {
		t.Fatalf("stunnedTurns = %d after refresh, want %d", m.stunnedTurns, stompStunTurns-1)
	}
}

func TestStompDoesNotShortenLongerStun(t *testing.T) {
	g, _ := newStompTestGame(t)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)
	m.stunnedTurns = stompStunTurns + 2

	g.stompPlayer()

	if m.stunnedTurns != stompStunTurns+1 {
		t.Fatalf("stunnedTurns = %d after stomp, want %d (stun shortened)",
			m.stunnedTurns, stompStunTurns+1)
	}
}

func TestStompRequiresAbilityPointAndEnabledAbility(t *testing.T) {
	g, player := newStompTestGame(t)
	m := g.spawnMonster(config.Monster{Glyph: "B", HP: 3, Speed: 100}, 2, 1)

	player.AP = 0
	g.stompPlayer()
	if m.stunned() || g.turn != 0 {
		t.Fatalf("stomp succeeded without AP: stunned = %v, turn = %d", m.stunned(), g.turn)
	}

	player.AP = 3
	player.Abilities[abilityStomp] = false
	g.stompPlayer()
	if m.stunned() || g.turn != 0 {
		t.Fatalf("disabled stomp succeeded: stunned = %v, turn = %d", m.stunned(), g.turn)
	}
}
