# Research: Score

## Goal

Define what actions increase the player's score so a run ends with a single,
legible number that fits Shub-Niggurath, reinforces the intended gameplay loop,
and gives short microrogue runs something to compare. No score exists in the
game today: the death screen shows `died by …`, the win screen shows `escaped`,
and `research-run-statistics.md` lists the per-run counters a score can consume
once implemented.

## Accepted proposal: simple flat points

Everything the player actively does on a map is worth **1 point**. Progress is
handled by fixed map bonuses, and escaping the dungeon is worth a large flat
bonus.

| Action | Points |
| --- | ---: |
| Corpse consumed | **+1** per corpse (a stack/pile of N counts N) |
| Monster killed | **+1** per spawned monster |
| Charged pod smashed | **+1** per charged pod (empty pod smash = 0) |
| Map completed | **+100** per map left through its forward exit |
| Perfect map clear | **+200 extra** per perfectly cleared map |
| Win | **+1000** flat |

Free actions score 0: walking, waiting, Space with no corpse or at full AP,
stunned skips, empty pod smashes, ability casts that achieve nothing.

```
event_points = corpses_consumed + monsters_killed + charged_pods_smashed
map_points   = 100 * maps_completed + 200 * maps_perfectly_cleared
score        = event_points + map_points + (1000 if result == "win" else 0)
```

Tiebreak: fewer `turns` wins on equal score.

### Why flat event weights are enough

- Kill-and-eat (1 + 1 = 2) still beats kill-and-leave (1), so the score nudges
  feeding without needing a heavier corpse weight.
- Smashing a charged pod is worth 1, the same as a kill, but also grants +1 AP
  and costs no corpse turn — good value in play, without needing a special
  score weight.
- There is no weight table to remember or tune. Every "did something useful"
  event is 1; the map/win bonuses carry the progression.
- This replaces the earlier per-map depth multiplier: deeper maps are now
  rewarded by each completed map's +100 and by being closer to the +1000 win,
  while individual kills/eats are worth the same everywhere.

## Definitions and edge cases

### Map completed (+100)

Awarded when the player takes the map's forward exit (`travelForward`). The
final map's winning exit also counts as completing that map (+100 plus the
+1000 win bonus). Dying or quitting mid-map gives no completion bonus for that
map; previous maps' bonuses are kept.

### Perfect map clear (+200 extra)

Checked at the moment the player leaves a map via its forward exit. A map is
perfectly cleared when, at that moment:

- every pod on the map is destroyed (note: smashing an empty pod is already
  free, so leaving no pod behind is always possible),
- no living monsters remain, and
- no corpses remain on the floor.

Checking "no corpse remains" rather than "the player personally consumed every
corpse" matters: a Hound can eat a corpse before the player reaches it. That
costs the player the +1 consume point but must not silently lock them out of
the +200 bonus. The player can still see a missed corpse in the end-screen
breakdown.

Checking "all pods destroyed" instead of "all charged pods smashed" matters:
an empty pod left intact can charge later, so the map is not actually safe.
Charged pod smashes still earn their +1 event point; empty pod smashes earn 0
but are required for the perfect clear.

## Examples

### 1. Early death on map 1

`corpses 2 + kills 4 + pods 0 = 6`; no map completed, no win.

**Score: 6**

### 2. Death on map 3

| Map | Corpses | Kills | Pods | Map bonus |
| --- | ---: | ---: | ---: | ---: |
| 1 (completed) | 4 | 6 | 1 | 100 |
| 2 (completed) | 3 | 5 | 1 | 100 |
| 3 (died) | 1 | 3 | 0 | 0 |
| | 8 | 14 | 2 | 200 |

`events 24 + maps 200` → **Score: 224**

### 3. Normal win (no perfect clears)

Totals over five maps: `corpses 28 + kills 47 + pods 11 = 86` events.
All 5 maps completed = `500`. Win = `1000`.

`86 + 500 + 1000` → **Score: 1586**

### 4. Strong win with two perfect clears

Say the same run also perfectly cleared 2 maps: `+2 * 200 = 400`.

`86 + 500 + 400 + 1000` → **Score: 1986**

### 5. Clean sweep win (all 5 maps perfectly cleared)

`corpses 46 + kills 72 + pods 16 = 134` events.
All 5 maps completed = `500`; all 5 perfect = `1000`; win = `1000`.

`134 + 500 + 1000 + 1000` → **Score: 2634**

### 6. Deep death on map 5

`corpses 18 + kills 27 + pods 5 = 50` events; 4 maps completed = `400`; no win.

`50 + 400` → **Score: 450**

A win is at least `1000 + 500 = 1500` plus events, so escaping always ranks
above any normal death/quit run, while deaths at different depths still
separate by map bonuses and events.

## Anti-farming guardrails

- **The +1000 win bonus dominates.** Normal non-win runs land roughly 10–500;
  wins start at 1500. Grinding a single map is never a substitute for escaping.
- **Perfect clear requires shutting down pods.** Because every shipped map has
  `[pods.endless]`, leaving pods alive means the map is never cleared; smashing
  them is the intended counterplay.
- **Endless spawns are still a long-tail risk** if a player stalls on map 5 to
  farm +1 kill/eat points. The `turns` tiebreak discourages slow farms; if that
  is not enough, make monsters spawned by an `[pods.endless]` rule yield no
  kill/corpse score. Do not re-add per-map multipliers or heavier weights for
  this; it is a spawn-source rule, not a scoring-weight issue.

## Display and persistence

- **End screen only** (death and win), not a live HUD counter. Show the total
  and a compact breakdown, e.g.
  `eaten 28 · killed 47 · pods 11 · maps 500 · perfect 0 · escaped +1000`
  and `score 1586`. On a win the `+1000` line makes the jump understandable;
  on a loss show the partial breakdown with no win line.
- Keep the HUD limited to HP, abilities, AP, and map name. Help/HUD-help text
  can mention that eating, kills, pod smashes, clean maps, and escaping build
  score.
- Persist through the run-statistics work (`internal/game/stats.go` once
  implemented): add `score`, per-map completed/perfect flags or counts, and
  the existing per-run counters (`corpses_consumed`, `kills_total`,
  `pods_smashed_charged`, `maps_visited`, `result`, `turns`) to the run JSON;
  add `bests.best_score` (optionally best per outcome) to `runs/all.json`. Hook
  points: `consumePlayer`, `killMonsterOnTurn`, `destroyPod`, and `travelForward`
  / the win transition. Evaluate the perfect-clear condition before
  `enterMap` resets the current map's monsters, pods, and corpses.
- Tests to add later: each event adds +1; stack of N adds N; empty pod/waits/
  AP spend add 0; map completion +100 and perfect clear +200; final-map win
  adds completion + win; no completion on mid-map death; perfect clear fails
  with a living monster, a remaining corpse, or an intact pod; Hound-eaten
  corpse does not block perfect clear; score persists and round-trips.

## Recommendation

Adopt the simple flat scheme: **+1** for each corpse consumed, monster killed,
and charged pod smashed; **+100** per completed map plus **+200** bonus for a
perfectly cleared map (all pods destroyed, no living monsters, no corpses
left); and **+1000** flat for winning. It is easy to explain, keeps Shub's core
loop as the event score, rewards clean play per map, and makes escaping the
unambiguous top outcome.
