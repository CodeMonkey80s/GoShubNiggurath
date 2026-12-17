# Research: Headless Playtesting

## Goal

Find weak spots in maps, pod spawning rules and monsters by driving the real
game logic headlessly across many seeds and bot policies, collecting
telemetry instead of opinions.

The game is already well suited to this: turns live in `Game.advanceTurn`
(`internal/game/game.go:408`), actions go through the player/ability
functions, `newGame` takes a seed, and rendering is separate from simulation.

## Playtesting approach

### 1. Headless simulation harness

A Go test/tool that builds a `Game` from map + configs + seed without SDL and
drives it turn-by-turn through the same input path the keyboard uses. Run
multiple bot policies:

- **Random** — random legal actions (sanity: no accidental wins, no softlocks).
- **Coward** — avoid/kite monsters, run for the exit.
- **Greedy** — eat every corpse, rush pods.
- **Completionist** — explore every cell, kill everything.
- **Speedrunner** — beeline to the exit.
- **Competent** — uses abilities, avoids pods, eats corpses.

Sweep seeds (200–1000 per map) × each bot and collect per-run telemetry:

- win/death rate, turns-to-clear, damage taken per turn, idle/stuck turns
- damage by source, kills by monster type, pods destroyed/spawned/ignored
- AP economy (abilities used vs available), corpse availability vs hunger pressure

### 2. Map analysis

- Parse each `.toml` map and check: connectivity of all walkable cells,
  reachable exit, dead-end corridors, chokepoint widths, spawn/exit distances,
  line-of-sight lines, cells per room.
- Cross-reference with bot telemetry: where bots die, where they stall, which
  maps are trivial vs brutal, whether any map is unwinnable or trivially
  skippable (exit reachable without fighting, or forced fight with no cover).
- Check design intent vs outcome: "unfinished corridor" flavor should not
  break pathing or LOS.

### 3. Pod spawning rules

Instrument `tickPods` / `spawnRule.charge` (`internal/game/pods.go`) to log
every spawn: turn, trigger type, LOS result, monster rolled, cell chosen.

- Distribution checks: expected vs observed monster mix per pod type, spawn
  cadence, total spawns per map.
- Fairness: can a pod spawn a monster on top of or visible-adjacent to the
  player with no warning? Can cell selection fail silently under crowding? Do
  trigger ranges fire through walls, at map start, or before the player has
  agency?
- Pressure curve: spawns per turn over a run (front-loaded, runaway, dead by
  turn 200?), live monster accumulation, whether spawns outpace kill rate.
- Edge cases: player camping next to a pod, destroying pods before trigger,
  trigger radius vs map size, pods with zero reachable cells.

### 4. Monsters

Per monster type, from telemetry plus targeted scenarios:

- Winnability/risk: average damage dealt to bots, kills, how often ignored or
  kited, turns-to-kill vs threat.
- AI bugs: monsters stuck behind walls, oscillating (lurker reposition,
  mindflyer teleport targets, caustic pursuit), unfair chokepoint attacks,
  ranged attacks with odd LOS, hound/ivy edge cases.
- Matchup matrix: each ability set vs each monster in a small test arena →
  trivial, unbeatable, or AP-tax monsters.
- Config sanity: HP/damage/speed values vs other monsters; flag outliers.

### 5. Visual/UX check

For what simulation cannot judge (readability, tint, HUD, screens,
telegraphed attacks, spawn feedback), run the real binary on an isolated Xvfb
display with its own `XDG_RUNTIME_DIR`/`XDG_CONFIG_HOME`, send input, capture
screenshots and inspect frames — especially whether a spawn or attack is
visible and fair to a human before it lands.

### 6. Output

A ranked report per finding with map/monster/rule, evidence (telemetry +
seed + repro) and a suggested fix, then re-run the same sweep after changes
to measure the delta.

## Win-rate reference for similar games

There is no single roguelike win rate; it depends on who plays and how it is
measured. Rough reference points:

### Traditional roguelikes (long runs, permadeath, no meta-progression)

All runs across all players (dominated by beginners and abandoned runs):

- **DCSS:** ~1.5–2.1% in tournaments; live server stats ~0.6–0.9%. Players
  with 500+ games reach 40–67%; >90% of accounts never win once.
- **NetHack:** ~1–3% all-time on public servers; proven experts ~16% overall,
  ~47% when continuing a streak, 64–70% after several consecutive wins.
- **Cogmind:** ~4–6% of all runs are wins; ~15% of active players win at
  least once per release.

### Shorter / more accessible roguelikes

- **Slay the Spire:** ~9% of all 18M runs are wins (first run ~9.6%); at A0,
  experienced players report 90%+ and frontier AI 90–98%. At A20 Heart,
  strong humans ~50–80%+, AI ~17–20%.
- **Brotato:** 73% of Steam players have won at D0 at least once, 61% at D1,
  37% at D5, 6% at Nightmare. (Achievement = "ever won", not per-run.)
- **Hades-like (meta-progression):** first clear usually takes 10–30 runs;
  win rate then climbs to 70–80%+.

### Bots / perfect play

With full information, good bots score high: a NetHack fuzzer ascends 79% of
stock-RNG runs; Slay the Spire bots reach 98% at A0. On DCSS the best bot
wins ~15% with its best combo because the search space is enormous.

### Targets for this game (short, fixed-map microrogue)

Closer to Brotato / Slay the Spire at A0 than to DCSS:

- **Random bot:** ~0–5% (no accidental wins).
- **Naive scripted bot:** ~10–30%.
- **Competent bot:** 60–90% — a short roguelike should not be a 2% slog.
- **Per-map:** no map pushes a competent bot to near-0% or near-100%; deaths
  spread across the 5 maps.
- **First-time human:** losing the first several runs is normal; first win
  should be achievable within roughly 5–20 runs.
- **Winnability floor:** on most seeds a near-optimal policy should be able
  to win; unavoidable spawn-RNG deaths are a design bug, not difficulty.

Measure win rate by bot tier, not one aggregate. All-player numbers are
confounded by skill mix, aborted runs and challenge runs; bot tiers give
cleaner balance signal.

## Headless implementation: behaviors that must be preserved

A naive headless driver will silently simulate a different game, because
several behaviors are not in `advanceTurn` — they are in `update(dt)` and in
the input router.

### 1. `newGame` is not headless

`newGame` (`internal/game/game.go:216`) calls `g.init(cfg, logger)` →
`display.init` (SDL video, window, renderer, `img.Init`, fonts) and, when
`cfg.Sounds` is true, `newMixAudio` — audio init failure aborts the game.
Hand-building `&Game{}` fixtures like the unit tests do skips `podSystem`,
terminals, ivies, bosses, `visited`, `themeColors`, settings, etc.

**Fix:** factor a state-only constructor (`newWorld`) out of `newGame`
(everything except `display.init`/audio/title setup); `newGame` becomes
`newWorld` + display/audio. The harness uses `newWorld` plus the real config
loading (`config.Load*`, `NewPlayer`) so it cannot drift.

### 2. Gameplay-relevant timers live in `update(dt)`

- `movePlayer` sets `player.animating = true`; `busy()` stays true until
  `player.update(dt)` clears the slide. The next `movePlayer` /
  `consumePlayer` / ability is silently ignored — no turn, no RNG consumed.
  Same for `bump` (60ms) and teleport.
- Title: `scene` starts at `sceneTitle`; movement keys do nothing until
  `handleKey(SPACE)` plus `titleFadeOut.duration` of `update(dt)` elapses.
- Map travel: stepping on an exit only starts a fade (`beginTravelFade`);
  `travelForward` → `enterMap` happens in `updateTravelFade(dt)` after
  `mapFadeOut.duration`, and input is ignored while `travelTarget != ""`. The
  win screen (`sceneWin`) is reached only through this fade path. Without
  `update(dt)` a bot never leaves map 1 and never wins.
- `updateProjectiles/Beams/Frenzies/Floaters` are purely visual lifetimes;
  no damage happens there. Fixed-dt stepping does not change combat outcomes
  as long as it clears `spriteMotion`, travel fades and title fade.

**Fix:** harness loop = feed input via `handleKeyMod`, then advance
`update(dt)` and `player.update(dt)` in realistic 16ms frames until the action
settles or the scene transition completes. This also preserves the real
"key pressed during animation is dropped" behavior (which is itself a UX weak
spot: there is no input buffer).

### 3. Drive input through `handleKeyMod`, not `movePlayer` directly

Stun handling lives in `handleKeyMod`: when `player.stunned()` it calls
`skipStunnedPlayerTurn` instead of the action. Calling `movePlayer` directly
would let a stunned player move and produce wrong results. `handleKeyMod`
also handles Shift+bleat, ability key lookup, help/examine routing and the
travel lock. SDL key constants are plain ints, so it can be called without
SDL initialized.

### 4. RNG stream and map chaining

- `g.rng` is seeded once per run and shared across maps (`travelForward`
  passes `g.rng` into `newMapRuntime`). Do not reseed per map; do not skip
  init draws (`newPodSystem`, ivies, bosses, player name).
- Rendering and audio do not consume `g.rng` (audio has its own time-seeded
  rng), so skipping render does not perturb spawn/teleport rolls.
- Travel loads maps from disk relative to `gameMap.Path`; fixture games with
  empty `Path` cannot travel — use real `config.LoadMap`.

### 5. Side effects to disable

Set `cfg.Sounds=false` (or inject a stub `soundPlayer`) for sweeps;
`playSound`/`playMusic`/`stopMusic` already no-op with nil audio. Avoid
running `newGame` in parallel (SDL is global); the state-only constructor
makes per-seed parallelism safe.

### What headless still will not cover

Visual telegraphing (is a pod spawn visible before it hits?), animation feel
and responsiveness, audio cue firing, and human timing. Those stay in the
Xvfb + screenshot pass. Everything else — turns, pods, AI, damage, abilities,
travel, win/loss — runs the identical code path if the harness uses the same
constructor, input router and `update(dt)` stepping.
