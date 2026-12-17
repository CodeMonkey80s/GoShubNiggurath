# Research: Death Causes

## Goal

Track why a run ends in memory on `Game`, distinguishing suicide (ESC during
play), monster kills, acid, and hazards. This document owns only the
classification and attribution of death causes, plus the "died by …" death
screen that surfaces them. Persistence, per-run JSON, aggregate `all.json`
counters, and run-result recording are owned by
`research-run-statistics.md`.

This work is **implemented**. The state lives on `Game.deathCause` /
`Game.deathMonster` (`internal/game/game.go:65`), the cause constants and the
`damageSource` enum live in `internal/game/ai.go`, and the classification tests
are in `internal/game/death_test.go`.

## Death cause taxonomy

`killPlayer` (`internal/game/ai.go:644`) is shared by the ESC quit and real
death, and `attackPlayerOnTurn` records what hit the player via its source
parameter. Every player death is classified:

| cause     | trigger                                           | attribution  |
|-----------|---------------------------------------------------|--------------|
| `suicide` | ESC during play (`scene.go:169`)                  | —            |
| `monster` | generic melee `ai.go:156` (Zombie/Bloater/Slough) | monster name |
| `monster` | Hound melee `hound.go:69`                         | Hound        |
| `monster` | Lurker melee `ai.go:322`                          | Lurker       |
| `monster` | Caustic shot `ai.go:503`                          | Caustic      |
| `monster` | Red Ivy shot `ivy.go:126`                         | Ivy (Red)    |
| `acid`    | acid pool contact `acid.go:49`                    | —            |
| `hazard`  | barrier bump `player.go:656/665`                  | —            |

ESC on the title screen is not a run end and records no cause (it exits without
calling `killPlayer`). Closing the window (`sdl.QuitEvent`) also records no
cause; `research-run-statistics.md` treats that empty state as a quit. The
`win` outcome is not a death cause and is handled by
`research-run-statistics.md`.

Attribution rule: a **Bloater counts as the killer only when it directly kills
the player** (melee: `deathCause = "monster"`, `deathMonster = "Bloater"`).
Damage from its acid pool is `deathCause = "acid"` with no monster. Acid pools
store only an expiry turn (`map[pos]int`), so we never infer the Bloater that
left the pool.

## In-memory state

On `Game`:

- `deathCause`: `"" | "suicide" | "monster" | "acid" | "hazard"`. Constants
  `deathCauseSuicide/Monster/Acid/Hazard` in `ai.go:562`.
- `deathMonster`: `monsters.toml` name only when `deathCause == "monster"`,
  otherwise empty.

Damage attribution uses a `damageSource` enum (`ai.go:571`):

```go
type damageSource int

const (
	damageSourceMonster damageSource = iota
	damageSourceAcid
	damageSourceHazard
)
```

Both fields start empty because each run builds a fresh `Game`; there is no
explicit reset. The first lethal hit wins: `recordDeathCause` returns early if
`deathCause` is already set, so a later hit cannot overwrite the cause
(`ai.go:609`).

## Kill and quit paths

- ESC during play routes through `scene.go:169` -> `killPlayer`.
- `attackPlayer(attacker *monster)` (`ai.go:583`) forwards to
  `attackPlayerOnTurn(g.turn, damageSourceMonster, attacker)`; on the lethal hit
  it calls `recordDeathCause(source, attacker)` before `killPlayer`.
- `killPlayer` (`ai.go:644`) sets `deathCause = "suicide"` only when no cause
  was already set, so it never overwrites a `monster`, `acid`, or `hazard`
  cause.
- Title-screen ESC exits without recording a cause or a run.
- Win/final-exit handling (`travel.go:153`) belongs to
  `research-run-statistics.md`.

## Death screen

The death overlay now names the cause: `drawDeathScreen` (`scene.go:415`) asks
`deathMessage` (`scene.go:390`) for the text and the rune offset where the cause
starts, then `drawTypingScreen` renders that suffix in the health-accent red.

- `deathCauseLabel` (`scene.go:400`): monster cause -> `deathMonster` (or
  `"monster"` when nameless); suicide/acid/hazard -> the raw cause; empty -> no
  label.
- `deathMessage` returns `"died"` when there is no cause, otherwise
  `"died by <label>"`.
- A win still shows the plain `"escaped"` (`drawWinScreen`, `scene.go:421`).

## Instrumentation

| Metric                 | Hook                          | Location                |
|------------------------|-------------------------------|-------------------------|
| death cause + attacker | `recordDeathCause`            | `ai.go:608`             |
| lethal hit entry       | `attackPlayerOnTurn`          | `ai.go:590`             |
| suicide default        | `killPlayer`                  | `ai.go:644`             |
| ESC during play        | `handleKeyMod`                | `scene.go:169`          |
| death screen label     | `deathMessage` / `deathCauseLabel` | `scene.go:390` / `scene.go:400` |

## Tests

`internal/game/death_test.go` covers:

- Death-cause classification: ESC -> `suicide`; generic melee -> `monster` +
  monster name; Hound -> `monster` + `Hound`; Lurker -> `monster` + `Lurker`;
  Caustic shot -> `monster` + `Caustic`; Red Ivy -> `monster` + `Ivy (Red)`;
  acid -> `acid`; barrier -> `hazard`.
- Bloater direct melee kill -> `deathMonster = "Bloater"`; Bloater acid kill ->
  `deathCause = "acid"`, empty `deathMonster`.
- `killPlayer` defaults an empty cause to `suicide` and preserves a pre-set
  `monster`/`acid`/`hazard` cause.
- Lethal damage after death does not overwrite the first cause.
- `deathMessage`/`deathCauseLabel` text and accent offset for every cause, and
  the red accent rendering of the cause suffix.
