# Research: Making Frenzy and Teleport Worth Using

## Problem

The player has six abilities but in practice only reaches for **Stomp** and
**Bleat**. **Frenzy** and **Teleport** are almost never used. Both cost the same
1 AP and 1 turn as the abilities the player does use, yet neither earns its cost.

## Current behaviour (source of truth: `internal/game/player.go`)

| Ability | Cost | Effect |
| --- | --- | --- |
| Stomp `s` | 1 AP, 1 turn | Stun all 8 neighbours for `stompStunTurns` = 6 turns |
| Bleat Shift+HJKL | 1 AP, 1 turn | Confuse every monster in a beam for `bleatConfuseTurns` = 5 turns (stacks) |
| Frenzy `f` | 1 AP, 1 turn | 1 damage to the 4 **cardinal** neighbours only |
| Teleport `t` | 1 AP, 1 turn | Jump to a **random** previously-visited tile, kill any monster there |

Monster HP (`world/configs/monsters.toml`): Zombie 1, Caustic 1, Ivy 1, Hound 1,
Mindflyer 2, Lurker 2, Slough 2, Bloater 5, Shoggoth 6.

AP economy: start at 3 max AP; every ability except Mutate costs 1 AP (Mutate
costs 3, escalating). Corpses refund +1 AP (a pile refills all). A plain
movement-bump attack deals the same 1 damage and costs **0 AP**.

## Why Frenzy is not used

1. **It is redundant with a free basic attack.** Moving into a monster (the
   `hjkl` bump) deals exactly the same 1 damage and costs 0 AP. Frenzy only
   pulls ahead when two or more monsters sit on cardinal neighbours
   simultaneously — rare, and precisely the situation where the player reaches
   for Stomp instead.

2. **No defensive value.** Stomp and Bleat win because they *remove enemy
   actions*, which is the game's most valuable resource. Frenzy spends AP and a
   turn but leaves the player exposed. It kills the 1-HP monsters outright
   (Zombie/Caustic/Ivy/Hound), but the 2+ HP monsters (Mindflyer/Lurker/Slough/
   Bloater/Shoggoth) are only wounded and still get their next action.

3. **It is AP-negative in the common case.** A kill leaves a corpse worth +1 AP,
   but Frenzy already spent 1 AP up front. Frenzy-killing a single 1-HP monster
   is net-zero AP and a wasted turn versus just bumping it for free.

4. **Overlaps Stomp's footprint.** Both target "adjacent" monsters, so Frenzy is
   never the reflexive choice in adjacency situations; it is always competing
   with, and losing to, Stomp.

5. **No scaling.** The design doc lists Mutate as "improved abilities", but
   Mutate currently only raises MaxHP/MaxAP. Frenzy's 1 flat damage never grows,
   so it gets *relatively worse* as the player mutates and faces 5–6 HP
   Bloaters/Shoggoths.

## Why Teleport is not used

1. **No agency — the destination is random.** "Previously visited tile" includes
   every corner the player already fled from. The one decision the ability
   should offer (where to go) is removed, so using it is a gamble, not a plan.

2. **No reliable payoff.** "Kill the monster on the destination tile" is a coin
   flip the player cannot aim. It reads as flavour, not a reason to press `t`.

3. **Strictly worse than walking for escape.** When the player is in danger, the
   deterministic answer (Stomp to freeze the room, or just stepping back) beats
   paying 1 AP + 1 turn for an unpredictable destination that might be worse.

4. **No distinct utility.** It cannot cross walls or reach tiles walking could
   not, so it offers nothing that movement already provides.

## Proposed adjustments

### Frenzy

**Option A — Remove the redundancy (raise its ceiling).**
- Deal 2 damage to cardinal neighbours, or
- hit all 8 neighbours instead of only the 4 cardinal ones.

This makes Frenzy do something a single bump never can. Hitting all 8 finally
differentiates it from Stomp: Stomp = defense (freeze), Frenzy = offense
(clear). Low implementation cost (`len(cardinalSteps)` already exists; a
`diagonalSteps` counterpart is trivial).

**Option B — Refund AP on kill (make it the "feed" ability).**
- If Frenzy kills at least one monster, refund 1 AP.

This flips the economics: Frenzy becomes the way to convert a crowd into biomass
at no net AP cost, rewarding the player for committing to the tentacle burst.
Fits the lore ("constantly hungry, consume corpses for AP"). The refund must be
checked against the AP cap, mirroring `consumePlayer`.

**Option C — Scale with mutation level.**
- Frenzy damage = 1 + `Mutations/2`, matching Mutate's existing cost escalation
  (3, 3, 4, 4, 5, 5 …).

Reuses an existing, unimplemented design hook ("improved abilities") and keeps
Frenzy relevant against high-HP monsters in the late game.

**Option D — Combo with the CC the player already uses.**
- Frenzy deals bonus damage (or executes) monsters that are stunned or confused.

Stomp/Bleat already mark monsters (`stunnedTurns` / `confusedTurns`); Frenzy
becomes the finisher that closes the loop the player is already running. This
strengthens the other abilities instead of competing with them, which is the
cheapest way to change player behaviour.

### Teleport

**Option A — Deterministic escape.**
- Teleport to the *furthest* visited tile (or the spawn tile / nearest exit)
  instead of a random one.

Preserves the "panic button" role but removes the gamble: it always moves the
player away, so it competes on escape value with Stomp instead of losing to it.

**Option B — Arrival burst (drop-in attack).**
- On arrival, damage/stun monsters adjacent to the destination (a materialisation
  shockwave).

Turns Teleport from pure escape into an aggressive repositioning tool with a
reliable payoff, and gives it a defensive effect (brief stun) consistent with the
Stomp/Bleat pattern the player already values.

**Option C — Let the player choose the destination.**
- Highlight visited tiles and move a cursor to pick the target.

The biggest usability win (real agency), but the largest change: it needs a
selection mode, cursor rendering, and key handling. Treat as a follow-up once the
mechanical value is established.

**Option D — Mobility utility.**
- Teleport may cross non-walkable walls to a visited tile (blink).

Gives it a role walking cannot fill (reach cut-off pockets, flank, skip hazards),
though it does not by itself fix the randomness problem.

## Recommended direction

Apply the *smallest set* that makes each ability clearly worth its cost, leaning
on mechanics that already exist:

- **Unify direction selection.** Record the player's **last movement direction**
  (facing) on every `hjkl` move, including blocked bumps, and use it for **both
  Bleat and Teleport**. Bleat becomes a single keypress (`b`) that fires in the
  remembered direction instead of Shift+HJKL; Teleport blinks the same way.

- **Frenzy = setup → payoff finisher.** Hit all 8 neighbours (A), and **kill
  stunned/confused monsters instantly** (D) so it chains with Stomp/Bleat, at
  **2 AP**. This gives Frenzy a distinct identity from Stomp (damage vs. control)
  and turns it into the button you reach for *after* landing a stun or confuse.

- **Teleport = directional blink.** Blink up to 4 tiles in the player's **last
  movement direction** (ray-cast, stop at wall), killing the monster landed on,
  with a **2-turn** arrival stun on the 8 neighbours. This restores agency
  (choose direction instead of a random destination) and makes it usable both
  offensively and as an escape.

- **Defer to a follow-up:** mutation-scaled Frenzy damage (and possibly a
  player-chosen teleport destination) — additive once the base incentives land.

### Why this change is contained

- The only AP-cost change is Frenzy 1 → 2 in `abilityDefs`; the
  `abilityCosts` / `abilityAvailable` flow and the HUD keep working unchanged.
- It reuses existing primitives: `monsterAt`, `killMonster`, Stomp's monster
  stun (`m.stunnedTurns = …`), and the `stunnedTurns`/`confusedTurns` markers;
  the only new primitives are an 8-neighbour `diagonalSteps` constant and a
  `facing` field on `Player`.
- The input change is localized: Bleat's Shift+HJKL branch in `scene.go` is
  replaced by a `b` keypress that reads the shared facing, so Bleat and Teleport
  share one direction mechanism.
- It keeps Stomp and Bleat strong (defense) while giving Frenzy and Teleport
  clearly different, complementary roles (offense and mobility), so the player
  has a reason to reach for all four.

## Accepted design (agreed, pending implementation)

### Direction selection (facing) — Bleat and Teleport

- The player **remembers the last direction they moved** (`hjkl`, including
  blocked bumps) in a new `facing` field on `Player`.
- **Bleat and Teleport both use this facing automatically**; neither asks for a
  direction at cast time.
- Bleat changes from Shift+HJKL to a single **`b`** keypress that fires in the
  facing direction; its help-screen keybinding changes from `HJKL` to `b`.
- If no direction has been recorded yet (the player has not moved), both
  abilities **deny** with no AP spent.

Consequence: Bleat can no longer be aimed independently of movement — it fires in
the direction of your last move. This trades a little aiming flexibility for one
shared, consistent direction mechanism across both abilities.

### Frenzy `f` — cost 2 AP

- Hits **all 8 surrounding tiles** (cardinal + diagonal), not just the 4
  cardinal ones.
- A monster that is **stunned or confused is killed instantly** (leaves a corpse,
  same as `killMonster`). This is the execute that chains with Stomp/Bleat.
- Any other monster in the ring takes **1 damage** (unchanged).
- Applies to **every** monster, including the Shoggoth — a landed Stomp+Frenzy
  (3 AP, 2 turns) one-shots it. Watch this in playtesting; add a boss guard only
  if it feels too cheap.
- The 2 AP cost means Frenzy is **not usable on the first turn**: the player
  starts with 1 AP (`initialAP`), so Frenzy first becomes available after
  consuming a corpse (or Mutating MaxAP). This reinforces it as a payoff ability
  rather than a panic button.

Resulting identity: Frenzy is a **setup → payoff finisher**, mediocre raw
(2 AP for 1 damage) but excellent after Stomp/Bleat. Stomp is the reliable setup
(stunned monsters hold still); Bleat is the greedy setup (confused monsters
wander and may drift out of the ring).

### Teleport `t` — cost 1 AP (directional blink)

- **Blink in the player's last movement direction**, up to `teleportDistance`
  (4) tiles, **ray-cast** so it stops short at the first wall/edge. Replaces the
  random `randomVisitedTile`.
- The ray ignores monsters; if the tile it lands on holds a monster, that monster
  is **killed** (unchanged "kill on destination").
- **Arrival shockwave:** stuns all 8 neighbours of the landing tile for
  **2 turns** (`teleportStunTurns = 2`, one-third of Stomp's 6). The stun mostly
  pays for the offensive use (blink into a crowd), while escape rewards itself.
- If there is no room to move (flush against a wall in the facing direction, or
  no recorded direction yet), the blink **denies** with no AP spent.
- Triggers acid on arrival (unchanged).

Resulting identity: a positioning tool usable both ways — blink **away** to
escape, or blink **into** a crowd and use the 2-turn stun for a free follow-up.
Stomp stays the cheap reliable lockdown (6 turns); Teleport is mobility + a short
shockwave.

### Implementation notes

- Add a `facing pos` field to `Player`, set on every `movePlayer` (including
  blocked bumps), and reset in `resetForMap` so each new map starts with no
  facing. It is the single direction source for both Bleat and Teleport.
- Add a `diagonalSteps` (or 8-neighbour `surroundSteps`) constant alongside
  `cardinalSteps`.
- `frenzyPlayer`: snapshot the 8 targets; `killMonster` for stunned/confused,
  `attackMonster` otherwise. Update the `frenzyBurst` visual to draw all 8 arms
  (currently 4 cardinal).
- `bleatPlayer`: read the shared `facing` instead of taking a `dir` parameter,
  and register it in `abilityActivations` (its entry is currently nil). Remove
  the Shift+HJKL Bleat branch and the now-dead `bleatDirectionForKey` from
  `scene.go`; update `abilityHelpKey` to return `b` for Bleat instead of `HJKL`;
  deny (via `activateAbility`'s `pre()` hook) when no facing is recorded.
- `teleportPlayer`: add `teleportDistance = 4` and `teleportStunTurns = 2`
  constants. Ray-cast up to `teleportDistance` tiles in the shared `facing`,
  stopping at the first non-walkable tile — wall, pod, terminal, or edge
  (mirror `bleatPlayer`'s line-walk); deny via `activateAbility`'s `pre()` hook
  when there is no valid destination. Kill a monster on the landing tile, then
  stun the 8 neighbours for `teleportStunTurns`.
- Remove the now-dead `g.visited` map and `randomVisitedTile` (write-only once
  teleport stops using it). This touches `game.go` (init + spawn visit),
  `travel.go`/`enterMap` (reset + spawn visit), and the `g.visit(x, y)` calls in
  `movePlayer` and `teleportPlayer`, plus the `visited` assertions in
  `travel_test.go`/`player_test.go`. Re-add `visited` if the deferred
  player-chosen destination is ever pursued.
- Update `abilityHelpDescriptions`: Teleport's "jump to a visited tile" is now
  wrong (e.g. "blink in move direction"); Frenzy's "strike adjacent enemies"
  can mention the stun/confuse execute.
- Update tests: `frenzy_test.go` (cost 1 → 2, cardinal → 8 tiles, execute),
  `bleat_test.go` (Shift+HJKL → set facing + press `b`), and `scene_test.go` /
  `player_test.go` (teleport no longer uses `visited`/`randomVisitedTile`).
- Set `abilityDefs[abilityFrenzy].cost` to 2; no other AP-cost, `abilityCosts`,
  or HUD changes.
