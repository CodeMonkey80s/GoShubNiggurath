package game

import (
	"fmt"
	"math/rand"

	"lab47v1/internal/config"
)

// monsterChoice is one resolved monster option and its relative weight.
type monsterChoice struct {
	def    config.Monster
	weight float64
}

// spawnRule is a resolved pod rule: the raw config, the monster choices it may
// spawn, and the pod cells it picked as live spawners.
type spawnRule struct {
	cfg         config.PodRule
	monsters    []monsterChoice
	totalWeight float64
	pods        []*livePod
	alive       int // monsters currently alive that this rule spawned
}

// livePod is a single pod cell chosen as a spawner.
type livePod struct {
	x, y int
	// remaining is the number of monsters still left to spawn; 0 means the pod
	// is spent when the rule has a positive Total, or unlimited when Total is 0.
	remaining int
	// lastSpawn is the turn of the last spawn, or -1 before the first spawn.
	lastSpawn int
	// monster is the next monster pre-rolled and held invisibly in the pod.
	// hasMonster is false once the pod has no spawns left.
	monster    config.Monster
	hasMonster bool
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

	for i := range gameMap.Pods {
		cfg := &gameMap.Pods[i]

		choices := make([]monsterChoice, 0, len(cfg.Monsters))
		var totalWeight float64
		for _, spawn := range cfg.Monsters {
			def, ok := monsters.ByName(spawn.Name)
			if !ok {
				return nil, fmt.Errorf("map %q: pods[%d] references unknown monster %q", gameMap.Name, i, spawn.Name)
			}
			choices = append(choices, monsterChoice{def: def, weight: spawn.Weight})
			totalWeight += spawn.Weight
		}

		// A nil trigger means the rule never spawns; skip it but still resolve
		// the monster names above so typos are caught.
		if cfg.Trigger == nil {
			continue
		}

		cells := matchingCells(gameMap, cfg.Glyph)
		if len(cells) == 0 {
			continue
		}

		rule := &spawnRule{cfg: *cfg, monsters: choices, totalWeight: totalWeight}
		for _, c := range selectCells(cells, cfg.Count, rng) {
			pod := &livePod{x: c.x, y: c.y, remaining: cfg.Total, lastSpawn: -1}
			rule.allocate(pod, rng)
			rule.pods = append(rule.pods, pod)
		}
		ps.rules = append(ps.rules, rule)
	}

	return ps, nil
}

// allocate pre-rolls the monster a pod holds invisibly until its next spawn.
// A spent pod (positive Total, zero remaining) holds no monster.
func (r *spawnRule) allocate(pod *livePod, rng *rand.Rand) {
	pod.monster = config.Monster{}
	pod.hasMonster = false
	if rng == nil || len(r.monsters) == 0 || r.totalWeight <= 0 {
		return
	}
	if r.cfg.Total > 0 && pod.remaining <= 0 {
		return
	}
	pod.monster = r.pickMonster(rng)
	pod.hasMonster = true
}

// pickMonster chooses one of the rule's monsters using the configured
// relative weights. It returns the zero Monster when the rule has no valid
// choices, so malformed maps cannot panic.
func (r *spawnRule) pickMonster(rng *rand.Rand) config.Monster {
	if len(r.monsters) == 0 || r.totalWeight <= 0 {
		return config.Monster{}
	}
	roll := rng.Float64() * r.totalWeight
	for _, choice := range r.monsters {
		if roll < choice.weight {
			return choice.def
		}
		roll -= choice.weight
	}
	return r.monsters[len(r.monsters)-1].def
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

// tick advances the spawner logic one turn, spawning monsters when trigger
// conditions hold.
func (g *Game) tickPods() {
	if g.podSystem == nil || g.rng == nil || g.player == nil {
		return
	}
	for _, rule := range g.podSystem.rules {
		tr := rule.cfg.Trigger
		if tr == nil {
			continue
		}

		if tr.MinTurn > 0 && g.turn < tr.MinTurn {
			continue
		}
		if tr.MaxTurn > 0 && g.turn > tr.MaxTurn {
			continue
		}
		if tr.MaxAlive > 0 && rule.alive >= tr.MaxAlive {
			continue
		}

		for _, pod := range rule.pods {
			if tr.MaxAlive > 0 && rule.alive >= tr.MaxAlive {
				break
			}
			if pod.destroyed || !pod.hasMonster {
				continue
			}
			// A spent pod (positive Total, zero remaining) never spawns again.
			if rule.cfg.Total > 0 && pod.remaining <= 0 {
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
			// Never spawn on top of an existing monster or the player.
			if g.monsterAt(pod.x, pod.y) != nil {
				continue
			}
			if g.player != nil && g.player.X == pod.x && g.player.Y == pod.y {
				continue
			}

			if len(rule.monsters) == 0 || rule.totalWeight <= 0 {
				continue
			}
			m := g.spawnMonster(pod.monster, pod.x, pod.y)
			m.rule = rule
			rule.alive++
			if rule.cfg.Total > 0 {
				pod.remaining--
			}
			pod.lastSpawn = g.turn
			rule.allocate(pod, g.rng)
		}
	}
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

// destroyPod smashes a pod tile in one hit. Any monster allocated inside the
// pod is killed without leaving a corpse or blood, and the pod tile becomes
// its destroyed variant.
func (g *Game) destroyPod(x, y int) {
	tile, ok := g.tileAt(x, y)
	if !ok || !tile.IsPod {
		return
	}
	if pod := g.livePodAt(x, y); pod != nil {
		pod.destroyed = true
		pod.hasMonster = false
		pod.monster = config.Monster{}
	}
	g.replaceTileWithDestroyed(x, y)
}
