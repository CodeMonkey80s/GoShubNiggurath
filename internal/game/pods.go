package game

import (
	"fmt"
	"math/rand"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// monsterChoice is one resolved monster option and its relative weight.
type monsterChoice struct {
	def    config.Monster
	weight float64
}

// spawnRule is a resolved pod rule: the raw config, the monster choices it may
// spawn, and the pod cells it picked as live spawners.
type spawnRule struct {
	cfg                config.PodRule
	monsters           []monsterChoice
	totalWeight        float64
	endlessMonsters    []monsterChoice
	endlessTotalWeight float64
	pods               []*livePod
	alive              int // monsters currently alive that this rule spawned
}

// podChargeTurns is how long a pod stays charged before its monster spawns.
const podChargeTurns = 4

// podMode tracks whether a live pod is spending its finite monsters (mode 1)
// or looping on its endless list (mode 2).
type podMode int

const (
	podModeFinite podMode = iota
	podModeEndless
)

// livePod is a single pod cell chosen as a spawner.
type livePod struct {
	x, y int
	// remaining is the number of finite monsters still left to spawn; 0 means
	// the pod is spent when the rule has a positive Total, or unlimited when
	// Total is 0.
	remaining int
	// lastSpawn is the turn of the last spawn, or -1 before the first spawn.
	lastSpawn int
	// monster is the monster assigned to the pod while it is charging in mode
	// 1 or waiting for its next endless spawn in mode 2. hasMonster is true
	// from assignment until the monster spawns or the pod is destroyed.
	monster    config.Monster
	hasMonster bool
	// readyTurn is the turn on which a charged mode-1 monster spawns, or -1
	// while the pod is empty.
	readyTurn int
	// mode is mode 1 until the pod exhausts its finite spawns and has an
	// endless table, then mode 2 forever.
	mode podMode
	// nextEndlessTurn is the first turn on which a mode-2 pod may spawn its
	// held monster, or -1 outside mode 2.
	nextEndlessTurn int
	// destroyed marks a pod that has been smashed so it no longer spawns.
	destroyed bool
}

// podSystem owns every live pod and rolls to spawn monsters on game turns.
type podSystem struct {
	rules []*spawnRule
}

// newPodSystem resolves a map's pod rules against the monster set and picks the
// live pod cells at random.
func newPodSystem(gameMap *config.Map, monsters *config.MonsterSet, rng *rand.Rand) (*podSystem, error) {
	ps := &podSystem{}
	if gameMap == nil {
		return ps, nil
	}
	if monsters == nil && len(gameMap.Pods) > 0 {
		return nil, fmt.Errorf("map %q: monster set is nil", gameMap.Name)
	}

	// Each pod cell belongs to at most one rule, even when several rules
	// match the same glyph.
	claimed := make(map[pos]bool)
	for i := range gameMap.Pods {
		cfg := &gameMap.Pods[i]

		choices, totalWeight, err := resolveMonsterChoices(
			gameMap.Name, fmt.Sprintf("pods[%d]", i), cfg.Monsters, monsters)
		if err != nil {
			return nil, err
		}

		var endlessChoices []monsterChoice
		var endlessTotalWeight float64
		if cfg.Endless != nil {
			endlessChoices, endlessTotalWeight, err = resolveMonsterChoices(
				gameMap.Name, fmt.Sprintf("pods[%d].endless", i), cfg.Endless.Monsters, monsters)
			if err != nil {
				return nil, err
			}
		}

		// A nil trigger means the rule never spawns; skip it but still resolve
		// the monster names above so typos are caught.
		if cfg.Trigger == nil {
			continue
		}

		var cells []pos
		for _, c := range matchingCells(gameMap, cfg.Glyph) {
			if !claimed[c] {
				cells = append(cells, c)
			}
		}
		if len(cells) == 0 {
			continue
		}

		rule := &spawnRule{
			cfg:                *cfg,
			monsters:           choices,
			totalWeight:        totalWeight,
			endlessMonsters:    endlessChoices,
			endlessTotalWeight: endlessTotalWeight,
		}
		for _, c := range selectCells(cells, cfg.Count, rng) {
			claimed[c] = true
			pod := &livePod{
				x:               c.x,
				y:               c.y,
				remaining:       cfg.Total,
				lastSpawn:       -1,
				readyTurn:       -1,
				nextEndlessTurn: -1,
			}
			rule.pods = append(rule.pods, pod)
		}
		ps.rules = append(ps.rules, rule)
	}

	return ps, nil
}

// resolveMonsterChoices resolves a config monster list against the loaded
// monster set, returning its weighted choices and their total weight. label
// names the list in error messages (for example "pods[0].endless").
func resolveMonsterChoices(mapName, label string, spawns []config.MonsterSpawn, monsters *config.MonsterSet) ([]monsterChoice, float64, error) {
	if monsters == nil && len(spawns) > 0 {
		return nil, 0, fmt.Errorf("map %q: %s references monsters but monster set is nil", mapName, label)
	}
	choices := make([]monsterChoice, 0, len(spawns))
	var totalWeight float64
	for _, spawn := range spawns {
		def, ok := monsters.ByName(spawn.Name)
		if !ok {
			return nil, 0, fmt.Errorf("map %q: %s references unknown monster %q", mapName, label, spawn.Name)
		}
		choices = append(choices, monsterChoice{def: def, weight: spawn.Weight})
		totalWeight += spawn.Weight
	}
	return choices, totalWeight, nil
}

// charge assigns a monster to a pod and starts its spawn countdown.
func (r *spawnRule) charge(pod *livePod, turn int, rng *rand.Rand) {
	pod.monster = r.pickMonster(rng)
	pod.hasMonster = true
	pod.readyTurn = turn + podChargeTurns
}

// pickMonster chooses one of the rule's finite monsters using the configured
// relative weights. It returns the zero Monster when the rule has no valid
// choices, so malformed maps cannot panic.
func (r *spawnRule) pickMonster(rng *rand.Rand) config.Monster {
	return pickChoice(r.monsters, r.totalWeight, rng)
}

// pickEndlessMonster chooses one of the rule's endless monsters using the
// configured relative weights.
func (r *spawnRule) pickEndlessMonster(rng *rand.Rand) config.Monster {
	return pickChoice(r.endlessMonsters, r.endlessTotalWeight, rng)
}

func pickChoice(choices []monsterChoice, totalWeight float64, rng *rand.Rand) config.Monster {
	if len(choices) == 0 || totalWeight <= 0 {
		return config.Monster{}
	}
	roll := rng.Float64() * totalWeight
	for _, choice := range choices {
		if roll < choice.weight {
			return choice.def
		}
		roll -= choice.weight
	}
	return choices[len(choices)-1].def
}

// enterEndless switches a spent pod to mode 2, pre-allocates its next monster,
// and schedules the first endless spawn.
func (r *spawnRule) enterEndless(pod *livePod, turn int, rng *rand.Rand) {
	if r.cfg.Endless == nil || len(r.endlessMonsters) == 0 || r.endlessTotalWeight <= 0 {
		return
	}
	pod.mode = podModeEndless
	pod.monster = r.pickEndlessMonster(rng)
	pod.hasMonster = true
	pod.readyTurn = -1
	pod.nextEndlessTurn = turn + randomInterval(rng, r.cfg.Endless.IntervalMin, r.cfg.Endless.IntervalMax)
}

// randomInterval returns a random integer in the inclusive range [low, high].
func randomInterval(rng *rand.Rand, low, high int) int {
	if high < low {
		return low
	}
	return low + rng.Intn(high-low+1)
}

// matchingCells returns every map cell whose glyph equals the pod glyph.
func matchingCells(gameMap *config.Map, glyph string) []pos {
	runes := []rune(glyph)
	if len(runes) != 1 {
		return nil
	}
	target := runes[0]
	var cells []pos
	gridCells(gameMap, func(x, y int, key rune) {
		if key == target {
			cells = append(cells, pos{x: x, y: y})
		}
	})
	return cells
}

// selectCells returns count randomly chosen cells, or all of them when count is
// zero or at least the number of available cells.
func selectCells(cells []pos, count int, rng *rand.Rand) []pos {
	if count <= 0 || count >= len(cells) {
		return cells
	}
	shuffled := make([]pos, len(cells))
	copy(shuffled, cells)
	rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
	return shuffled[:count]
}

// tick advances the spawner logic one turn. Trigger conditions decide when an
// empty pod charges; once charged, its countdown runs and it spawns after
// podChargeTurns turns regardless of range or line of sight.
func (g *Game) tickPods() {
	if g.podSystem == nil || g.rng == nil || g.player == nil {
		return
	}
	for _, rule := range g.podSystem.rules {
		tr := rule.cfg.Trigger
		if tr == nil {
			continue
		}

		for _, pod := range rule.pods {
			if pod.destroyed {
				continue
			}

			if pod.mode == podModeEndless {
				g.tickEndlessPod(rule, pod)
				continue
			}

			if pod.hasMonster {
				if g.turn < pod.readyTurn {
					continue
				}
				if tr.MaxAlive > 0 && rule.alive >= tr.MaxAlive {
					continue
				}
				if len(rule.monsters) == 0 || rule.totalWeight <= 0 {
					continue
				}
				// Never spawn on top of an existing monster or the player.
				if g.monsterAt(pod.x, pod.y) != nil {
					continue
				}
				if g.player != nil && g.player.X == pod.x && g.player.Y == pod.y {
					continue
				}

				m := g.spawnMonster(pod.monster, pod.x, pod.y)
				g.playSound(soundCuePodSpawn)
				m.rule = rule
				rule.alive++
				pod.lastSpawn = g.turn
				pod.monster = config.Monster{}
				pod.hasMonster = false
				pod.readyTurn = -1
				if rule.cfg.Total > 0 {
					pod.remaining--
					if pod.remaining <= 0 && rule.cfg.Endless != nil {
						rule.enterEndless(pod, g.turn, g.rng)
					}
				}
				continue
			}

			// Trigger conditions only gate when an empty pod starts charging.
			if tr.MinTurn > 0 && g.turn < tr.MinTurn {
				continue
			}
			if tr.MaxTurn > 0 && g.turn > tr.MaxTurn {
				continue
			}
			// A spent pod (positive Total, zero remaining) never charges again.
			if rule.cfg.Total > 0 && pod.remaining <= 0 {
				continue
			}
			if tr.MaxAlive > 0 && rule.alive >= tr.MaxAlive {
				continue
			}
			if tr.Cooldown > 0 && pod.lastSpawn >= 0 && g.turn-pod.lastSpawn < tr.Cooldown {
				continue
			}
			if !g.inTriggerRange(pod.x, pod.y, tr) {
				continue
			}
			if g.rng.Float64() >= tr.SpawnChance() {
				continue
			}
			if len(rule.monsters) == 0 || rule.totalWeight <= 0 {
				continue
			}
			rule.charge(pod, g.turn, g.rng)
			g.playSound(soundCuePodCharge)
		}
	}
}

// tickEndlessPod advances a mode-2 pod. Unlike mode 1, it ignores every
// trigger gate: only destruction, the endless max_alive cap, and occupied
// spawn cells can delay it. A blocked pod keeps its due turn and retries on
// the next turn.
func (g *Game) tickEndlessPod(rule *spawnRule, pod *livePod) {
	if pod.nextEndlessTurn < 0 || g.turn < pod.nextEndlessTurn {
		return
	}
	endless := rule.cfg.Endless
	if endless == nil {
		return
	}
	if endless.MaxAlive > 0 && rule.alive >= endless.MaxAlive {
		return
	}
	if len(rule.endlessMonsters) == 0 || rule.endlessTotalWeight <= 0 {
		return
	}
	// Never spawn on top of an existing monster or the player.
	if g.monsterAt(pod.x, pod.y) != nil {
		return
	}
	if g.player != nil && g.player.X == pod.x && g.player.Y == pod.y {
		return
	}

	m := g.spawnMonster(pod.monster, pod.x, pod.y)
	g.playSound(soundCuePodSpawn)
	m.rule = rule
	rule.alive++
	pod.lastSpawn = g.turn
	pod.monster = rule.pickEndlessMonster(g.rng)
	pod.hasMonster = true
	pod.nextEndlessTurn = g.turn + randomInterval(g.rng, endless.IntervalMin, endless.IntervalMax)
}

// inTriggerRange reports whether the pod at (px, py) is within the player's
// trigger range and, when required, has line of sight to the player.
func (g *Game) inTriggerRange(px, py int, tr *config.Trigger) bool {
	if tr == nil {
		return true
	}

	dx := abs(g.player.X - px)
	dy := abs(g.player.Y - py)
	if tr.Range > 0 && max(dx, dy) > tr.Range {
		return false
	}
	if tr.LineOfSight && !g.hasLineOfSight(px, py, g.player.X, g.player.Y) {
		return false
	}
	return true
}

// hasLineOfSight reports whether every tile along the line from (x0, y0) to
// (x1, y1) is transparent. The endpoints themselves are not checked.
func (g *Game) hasLineOfSight(x0, y0, x1, y1 int) bool {
	goal := pos{x: x1, y: y1}
	for _, cell := range lineCells(pos{x: x0, y: y0}, goal) {
		if cell == goal {
			break
		}
		tile, ok := g.tileAt(cell.x, cell.y)
		if !ok || !tile.IsTransparent {
			return false
		}
	}
	return true
}

// livePodAt returns the live pod at (x, y), or nil.
func (g *Game) livePodAt(x, y int) *livePod {
	if g.podSystem == nil {
		return nil
	}
	for _, rule := range g.podSystem.rules {
		for _, pod := range rule.pods {
			if !pod.destroyed && pod.x == x && pod.y == y {
				return pod
			}
		}
	}
	return nil
}

// podContainsMonster reports whether the pod cell at (x, y) currently holds a
// monster waiting to spawn.
func (g *Game) podContainsMonster(x, y int) bool {
	pod := g.livePodAt(x, y)
	return pod != nil && pod.hasMonster
}

// destroyPod smashes a pod tile in one hit. A contained monster is killed
// without leaving a corpse and grants the player one ability point
// (up to the AP cap). The pod tile becomes its destroyed variant.
func (g *Game) destroyPod(x, y int) {
	tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsPod {
		return
	}
	contained := false
	if pod := g.livePodAt(x, y); pod != nil {
		contained = pod.hasMonster
		pod.destroyed = true
		pod.hasMonster = false
		pod.monster = config.Monster{}
		pod.readyTurn = -1
		pod.nextEndlessTurn = -1
	}
	g.replaceTileWithDestroyed(x, y)
	if contained {
		g.playSound(soundCuePodSmashCharged)
	} else {
		g.playSound(soundCuePodSmashEmpty)
	}
	if contained && g.player != nil && g.player.AP < g.player.MaxAP {
		g.player.AP++
		g.spawnFloater(x, y, "1", g.themeColors[themeAbility])
	}
}
