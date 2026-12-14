package game

// energyPerAction is the energy an entity must accumulate before it can act.
// The player gains exactly this much per turn (Normal speed, 100%); monster
// speeds are percentages of that (50 = Slow, 200 = Fast). This gives the
// schedule from the design chart: Fast acts every turn (twice per player
// action at 200), Normal once per turn, and Slow once every two turns (50).
const energyPerAction = 100

// playerSpeed is the player's Normal speed: one action per turn.
const playerSpeed = energyPerAction

// turnMeter tracks how close an entity is to its next action using the
// energy-accumulator model. Each turn the entity gains its speed in energy;
// every action costs energyPerAction. Unlike a fixed countdown slot, this
// handles arbitrary speeds and multiple actions in a single turn without
// losing partial progress.
type turnMeter struct {
	speed  int
	amount int
}

// newTurnMeter creates an empty meter for an entity with the given speed.
func newTurnMeter(speed int) turnMeter {
	return turnMeter{speed: speed}
}

// advance adds one turn's worth of energy at the entity's speed.
func (m *turnMeter) advance() {
	m.amount += m.speed
}

// ready reports whether the entity has enough energy to act.
func (m *turnMeter) ready() bool {
	return m.amount >= energyPerAction
}

// drain removes and returns the number of complete actions the entity has
// stored, leaving only the partial progress toward the next action.
func (m *turnMeter) drain() int {
	actions := m.amount / energyPerAction
	m.amount -= actions * energyPerAction
	return actions
}

// spend consumes energy for one action, reporting whether the entity had
// enough energy to act.
func (m *turnMeter) spend() bool {
	if !m.ready() {
		return false
	}
	m.amount -= energyPerAction
	return true
}
