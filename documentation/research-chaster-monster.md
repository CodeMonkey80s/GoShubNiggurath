# Research: Chaser Monster as Time Pressure

## Proposal

After N turns on a map (configured per map in its TOML file), a special monster
spawns at the map entrance (the player's initial spawn cell `<`).

- Speed 50, cannot be killed, stunned, or bleated.
- Moves toward the player every turn.
- Ranged attack "sucks" 1 HP from the player, with range equal to the Caustic's.
- Each subsequent attack drains one more point (1, 2, 3, 4, ...) until the
  player escapes the map or dies.

Status: **proposed, not implemented**.

## Why it fits

Pods are RNG-driven soft pressure that the player can fight and destroy. A
single inevitable, unkillable chaser adds a different pressure axis: a
deterministic clock that makes backtracking, over-clearing, and lingering
risky, and pushes the player toward the exit. It works best as zone denial /
forward pressure rather than an outright killer.

## What the current engine implies

### Speed 50 is half speed

`turnMeter` gives the player 100 energy per turn. A monster with speed 50
gains one action every two player turns (Bloater is the only current monster
at 50; most are 100, Hound and Mindflyer are 200). So "moves toward the
player every turn" conflicts with speed 50:

- At 50 it can never catch a player walking away in open space.
- It catches the player only when they are stunned, body-blocked, standing
  still to bump a terminal/pod, or backtracking into it.

That can be the intended role (positional threat), but its ranged attack does
most of the real work.

### HP economy is tight

- Starting HP is 3 (`player_hp = 3` in `world/configs/config.toml`); HP does
  not refill between maps (`Player.resetForMap` preserves HP).
- Regenerate costs 1 AP and heals to MaxHP; Mutate raises MaxHP by 1 every
  other use for an escalating AP cost (`3, 3, 4, 4, ...`).
- With drain 1, 2, 3, ..., two hits kill a base-HP player (`1 + 2 = 3`);
  three hits kill almost anyone. That is closer to "first hit is a warning,
  second is death" than a gradual escalation.

Possible gentler curves: `1, 1, 2, 2, 3, ...` or +1 every second hit.

### Caustic range comes with rules

`causticShotRange = 5` is Manhattan distance, but Caustic also requires:

- same row or column (`dx == 0 || dy == 0`),
- transparent line of sight,
- `projectileImpact` stops at the first opaque tile **or other monster**,
  and the intercepted monster takes the hit instead,
- `causticShotCooldownTurns = 4` measured in game turns.

"Same distance" is clear; alignment, LOS, monster interception, and cooldown
must be decided explicitly. Also decide whether blocked/missed shots escalate
the drain — only successful hits on the player should.

### Turn counter is per map

`g.turn` resets to 0 in `enterMap`, so a per-map `spawn_turn` naturally means
turns since entering the map. Pods already use turn-based `min_turn` /
`max_turn` windows, so the config style fits. Decide whether drain escalation
and monster state reset on map transition (recommended: yes) and whether a map
can disable it (0 or omitted).

## Sharp edges to decide before coding

1. **Immunity touches every system.** Guards needed in `attackMonster`,
   `killMonster`, `confuse`, `stunMonster`, Frenzy's execute, Teleport's
   landing kill, and Caustic friendly fire. Also define what happens when the
   player bumps into it, and whether Teleport's blink ray (which ignores
   monsters) passes through it or stops at it.
2. **It is a walking wall.** `monsterCanEnter` prevents sharing a tile, so in
   a one-tile corridor it can permanently block the player from the exit.
   Conversely, other monsters and pods can body-block it — a line of Zombies
   or a pod on a choke can stall the clock. Decide whether it shoves/phases
   through/consumes other monsters, or whether blocking is allowed.
3. **Spawn edge cases.** It spawns on `<`; what if the player or another
   monster is standing there? (Waiting on `<` advances the turn; `<` is not
   the forward exit.) Consider spawning on a nearby free tile if occupied and
   animating the materialisation.
4. **Telegraphing.** An unkillable timed spawn needs warning (e.g. audio cue
   and floater/HUD hint around N-5 or N-10), otherwise it reads as a gotcha.
5. **Immunity feedback.** Pressing Stomp/Bleat/Frenzy on it with no reaction
   looks like a bug. Use a denied sound/floater or other visible response so
   immunity is legible.
6. **Exit is instant.** Standing on `>` and pressing wait starts the travel
   fade without advancing the turn (`waitPlayerWithSound` returns before
   `advanceTurn`), so the player cannot be shot while leaving once on the
   exit.
7. **Per-map scale.** Shortest `<` → `>` path after opening the barrier is
   52, 74, 34, 31, 40 tiles on maps 01–05, plus terminal bumps and fights.
   Timers should therefore be tuned per map rather than one global N.

## Tuning direction

- As written (speed 50, Caustic-aligned range, 1/2/3 drain), it is a **slow
  area-denial clock**: mostly a reason not to linger, with two hits as a hard
  fail state.
- To make it actually hunt, either drop the alignment requirement (any LOS
  within 5), shorten shot cadence, or make it **accelerate after each
  successful drain** (e.g. 50 → 60 → 70...). That creates a feedback loop: if
  it never tags the player it stays outrun-able; once it lands a drain,
  staying alive gets harder.
- Add per-map `spawn_turn` (0/omitted = off) plus a warning lead time.
- Let its pathing ignore or shove other monsters so it cannot be stalled.
- Show clear drain feedback (floater `-2`, escalating visual intensity) so
  the escalation is readable.

## Suggested implementation touch points

Config:
- New `Behavior` in `internal/config/monsters.go` (e.g. `chaser`) and entry in
  `world/configs/monsters.toml` (glyph, name, hp placeholder, speed 50, fg).
- Per-map field/table in `internal/config/map.go` (e.g. `spawn_turn`) with
  validation in `LoadMap`.

Game:
- Spawn in `advanceTurn` / pod tick path when map turn reaches the configured
  turn, using `findSpawn` coordinates with an occupancy fallback.
- New AI branch in `actMonster` (in `internal/game/ai.go`) reusing
  walkable-path chasing and Caustic-style line/LOS firing, with an escalating
  drain counter and a generalized damage amount (current `attackPlayerOnTurn`
  hardcodes 1 HP and floater `"1"`).
- Immunity checks in `monster.go` / `ai.go` / `player.go`, including Teleport
  and Frenzy paths.
- Death cause already uses `attacker.def.Name` (`damageSourceMonster`), so
  "died by <name>" works once the monster is spawned.
- Tests: spawn timing and warning, immunity to every ability, pathing without
  LOS, shot range/alignment/LOS/cooldown, escalation, reset on map change,
  and death message.
