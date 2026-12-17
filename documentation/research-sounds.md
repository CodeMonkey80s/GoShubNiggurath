# Research: Sound Effects Inventory

## Goal

Determine every implemented player action, monster action, destructible
interaction and world event that needs audio feedback, and produce a concrete
sound cue list with counts.

## Current state

Audio playback is implemented in `internal/game/audio.go` using `SDL2_mixer`.
The generated WAV effects and ambient music loops live in
`world/assets/sounds/`, and `sounds = true` in `world/configs/config.toml`
enables audio (set it to `false` for silent play).

`documentation/design.txt` mentions ambient music for:

- title screen
- death screen
- win screen

All 42 SFX cues and the three music tracks below are generated and wired to
their corresponding actions. This research is based on the implemented rules
in `internal/game`, `internal/config` and `world/configs` / `world/maps`.

## Player actions and movements

| Event | Code path | Existing feedback | Proposed cue |
| --- | --- | --- | --- |
| Move one tile (h/j/k/l or arrows) | `movePlayer` | 90 ms slide | `sfx_player_move` |
| Bump wall, mechanism or another non-walkable tile | `movePlayer` / `bump` | 60 ms bump | `sfx_player_bump` |
| Bump into terminal, still alive | `movePlayer` -> `damageTerminal` | bump + `1` floater | `sfx_terminal_hit` |
| Bump into terminal, last HP | `damageTerminal` | bump + `1` floater + terminal and linked target replaced | `sfx_terminal_destroy` |
| Bump into charged pod | `movePlayer` -> `destroyPod` | bump + pod turns destroyed, `+1` AP floater | `sfx_pod_smash_charged` |
| Bump into empty pod | `movePlayer` -> `destroyPod` | free bump, pod destroyed, no turn spent | `sfx_pod_smash_empty` |
| Bump into hazardous energy barrier `D` | `movePlayer` -> `attackPlayerOnTurn` | bump + damage | `sfx_player_bump` + `sfx_player_hurt` |
| Attack a monster by moving into it | `movePlayer` -> `attackMonster` | bump + hit flash + `1` floater; death leaves corpse | `sfx_enemy_hurt` / `sfx_enemy_death` |
| Consume one corpse (space) | `consumePlayer` | corpse removed + `1` AP floater | `sfx_consume_corpse` |
| Consume a corpse pile (space) | `consumePlayer` | pile removed + AP refilled floater | optional `sfx_consume_pile` variant |
| Wait / consume with no corpse or AP capped (space) | `consumePlayer` -> `waitPlayer` | turn advances | optional `sfx_wait` |
| Wait on forward exit `>` | `waitPlayer` -> `beginTravelFade` | screen fade + next map | `sfx_travel` |
| Use Mutate | `mutatePlayer` | max HP or max AP increases | `sfx_ability_mutate` |
| Use Stomp | `stompPlayer` | stuns adjacent monsters, destroys adjacent pods | `sfx_ability_stomp` |
| Use Teleport (`t`) | `teleportPlayer` | player fade out/in in facing direction; kills monster on destination, stuns neighbours; can trigger acid | `sfx_ability_teleport` (+ combat/acid cues) |
| Use Bleat (`b`) | `bleatPlayer` | beam extends in facing direction, confuses monsters along line, clears acid | `sfx_ability_bleat` |
| Use Frenzy (`f`) | `frenzyPlayer` | eight tentacle arms hit all surrounding monsters, executing stunned/confused ones | `sfx_ability_frenzy` (+ combat cues) |
| Use Regenerate | `regeneratePlayer` | heals to full, green flash, heal floater | `sfx_ability_regenerate` |
| Ability rejected (not enough AP, disabled, no facing/teleport destination, full HP) | `activateAbility` / `regeneratePlayer` | silent no-op | optional `sfx_ability_denied` |
| Stunned turn skipped | `skipStunnedPlayerTurn` | turn advances, `z` floater | optional `sfx_stunned_turn_skipped` |
| Press Esc during play | `killPlayer` | player becomes corpse, death screen | `sfx_player_death` |
| Die from damage | `attackPlayerOnTurn` -> `killPlayer` | blood splat, corpse, death screen | `sfx_player_hurt` + `sfx_player_death` |
| Open help (`?`), HUD help (`@`) or examine (`x`) | `handleKeyMod` | overlay scene | optional `sfx_ui_open` |
| Close help / HUD help / examine (space) | `handleKeyMod` | return to play | optional `sfx_ui_close` |
| Start from title (space) | `handleKeyMod` | title fade out -> play | optional `sfx_title_start` |
| Escape through final exit | `travelForward` | fade, `escaped` win screen | `sfx_travel` + `sfx_win` |

Input during an active slide/bump/teleport animation is ignored; no sound is
needed for ignored input.

## Destructibles

### Pods

- Pods start dim cyan. Trigger conditions charge a pod for 4 turns, turning it
  light cyan; the held monster spawns when the countdown reaches zero.
- Smashing an empty pod is free, spends no turn and gives no AP.
- Smashing a charged pod kills the held monster without corpse/blood, gives
  `+1` AP (up to cap), and spends a turn.
- Stomp destroys every adjacent pod (empty or charged), triggering the same
  empty/charged outcomes.
- Spent pods with an `endless` table switch to mode 2: they keep spawning from
  that table on their configured interval, ignoring every trigger gate and
  capped by `endless.max_alive`. Spent pods without an `endless` table remain
  pod tiles but never charge again.

Relevant cues: `sfx_pod_charge`, `sfx_pod_spawn`, `sfx_pod_smash_empty`,
`sfx_pod_smash_charged`.

### Terminals

- Bumping a terminal removes 1 HP; all current maps use HP 3 or 4.
- At 0 HP the terminal tile becomes `terminal_disabled` and its linked target
  tile becomes its `destroys_into` tile (energy barrier `D` -> walkable `d`).
- Stomp, Frenzy, Bleat, Teleport, projectiles and monsters do not damage
  terminals; only the player's bump does.

Relevant cues: `sfx_terminal_hit`, `sfx_terminal_destroy` (covers linked
barrier opening).

### Monsters and corpses

- Any monster can be damaged by player bump attacks, Frenzy, Teleport
  destination kill, Red Ivy or Caustic friendly fire. Frenzy also executes
  stunned or confused monsters immediately.
- A killed monster leaves a corpse and blood, except a Slough which leaves no
  corpse; stacked corpses form a pile.
- Bloater takes damage or dies from any source and places/refreshes an acid
  pool on its tile, including on its killing hit and on Frenzy executions or
  Teleport destination kills.
- There are no destructible lockers in the current implementation (the tile
  exists as walkable decor only).

## Monsters

Current definitions in `world/configs/monsters.toml`:

| Monster | HP | Speed | Implemented actions |
| --- | --- | --- | --- |
| Zombie | 1 | 100 | Walks any walkable path toward player; melee attacks when adjacent; wanders otherwise |
| Bloater | 5 | 50 | Same chase/wander logic, requires line of sight; places acid whenever hit or killed |
| Mindflyer | 2 | 200 | Pursues with LOS, drains 1 AP on contact then teleports away and flees 10 turns; otherwise wanders nearby and teleports to a distant free cell after 20 non-pursuing turns |
| Caustic | 1 | 100 | Closes in, then fires cardinal projectile at range <= 5 on a 4-turn cooldown; projectile hits first monster or player, walls stop it; no melee |
| Lurker | 2 | 100 | Chase/wander; hidden after 4 turns and while idle; attacks then repositions to a different side of player |
| Ivy (Blue) | 1 | 100 | Static; targets player on same row/column with LOS; 2-turn charge; fires projectile that stuns player 2 actions or monster 4 turns |
| Ivy (Red) | 1 | 100 | Static; same targeting/charge; fires projectile that deals 1 damage to player or first monster |
| Hound | 1 | 200 | Seeks and eats nearest corpse, flees 10 turns after eating, otherwise hunts and attacks the player |
| Shoggoth | 6 | 100 | Spawns Sloughs on free adjacent cells up to 7 total, regenerates 1 HP every 2 turns, teleports at least 10 tiles from the player when at <= 2 HP, otherwise retreats |
| Slough | 2 | 100 | Default chase/wander behavior; recoils away for 2 actions when hit to 1 HP, then re-engages; leaves no corpse when killed |

### Shared monster events

- Move one tile (slide) -> `sfx_monster_move` (can use pitch/timbre variants
  per monster; Bloater lower/slower, Mindflyer faster).
- Acquire player and show `!` -> optional `sfx_enemy_alert`.
- Lose player and show `?` -> optional `sfx_enemy_lost_target`.
- Melee bump attack on player -> `sfx_player_hurt` (monster bump animation
  needs no extra cue, or layer with the hurt cue).
- Take damage from any source -> `sfx_enemy_hurt`.
- Die and leave corpse -> `sfx_enemy_death`.
- Stunned by Stomp, Teleport or Blue Ivy -> `sfx_enemy_stun` (Stomp and
  Teleport already play their ability cue; avoid stacking too many simultaneous
  cues).
- Confused by Bleat -> optional `sfx_enemy_confuse`; Bleat activation cue
  already communicates the ability.
- Confused monsters mostly wait (75%) or step randomly (25%); no dedicated cue
  beyond existing movement/status sounds.
- Acid pool placed/refreshed by Bloater hit or death -> `sfx_acid_place`.
- Acid pool entered by player (damage + pool removed) -> `sfx_acid_burn`
  (can replace or layer with `sfx_player_hurt`).
- Acid pools expire after 14 turns silently; Bleat clears acid along its beam
  as part of `sfx_ability_bleat`.
- Hound eats a corpse -> `sfx_consume_corpse`.

### Monster-specific sounds

- Mindflyer drain and teleport fade -> `sfx_ability_denied` for the drained AP
  and `sfx_monster_teleport`.
- Caustic projectile launch -> `sfx_caustic_fire`.
- Blue Ivy charging -> `sfx_ivy_charge`; Blue Ivy shot -> `sfx_ivy_fire_blue`;
  hit player -> `sfx_player_stun`; hit monster -> `sfx_enemy_stun`.
- Red Ivy charging -> `sfx_ivy_charge`; Red Ivy shot -> `sfx_ivy_fire_red`;
  hit player -> `sfx_player_hurt`; hit monster -> `sfx_enemy_hurt`.
- Projectile stopped harmlessly by a wall -> optional `sfx_projectile_hit_wall`.

## World, visual effects and meta

- Teleport ability uses 150 ms fade out + 150 ms fade in; map travel uses
  200 ms fade out + 200 ms fade in; final escape uses a shorter player fade and
  hold before the win screen.
- Frenzy burst lasts 220 ms; Bleat beam lasts 340 ms; projectiles fly for
  180 ms (damage resolves immediately at fire time).
- Blood splashes, hit flashes and floating damage numbers are visual
  duplicates of combat events; they should reuse the same combat/hurt cues
  rather than introduce separate sounds.
- No separate sound is needed for a corpse pile existing; consuming it can
  use a distinct optional cue.

## Proposed sound manifest

Priority: **core** = needed for gameplay clarity; **optional** = polish or
redundant feedback. Counts are distinct logical cues; monster variants can be
implemented by pitch/rate/volume variation on shared assets.

### Core SFX (31)

| ID | Cue | Trigger |
| --- | --- | --- |
| 1 | `sfx_player_move` | Player successfully moves one tile |
| 2 | `sfx_player_bump` | Player bump blocked by wall/obstacle |
| 3 | `sfx_monster_move` | Any monster moves one tile |
| 4 | `sfx_enemy_hurt` | Any monster loses 1 HP |
| 5 | `sfx_enemy_death` | Any monster dies and leaves a corpse |
| 6 | `sfx_player_hurt` | Player loses 1 HP to melee/projectile/hazard |
| 7 | `sfx_player_stun` | Blue Ivy stuns the player |
| 8 | `sfx_player_death` | Player HP reaches 0 or Esc suicide |
| 9 | `sfx_consume_corpse` | Player consumes one corpse |
| 10 | `sfx_pod_smash_empty` | Empty pod bumped or stomped |
| 11 | `sfx_pod_smash_charged` | Charged pod smashed for AP |
| 12 | `sfx_pod_charge` | Pod starts its 4-turn charge |
| 13 | `sfx_pod_spawn` | Charged pod spawns its monster |
| 14 | `sfx_terminal_hit` | Terminal bumped but still has HP |
| 15 | `sfx_terminal_destroy` | Terminal reaches 0 HP and linked barrier changes |
| 16 | `sfx_ability_mutate` | Mutate raises max HP/AP |
| 17 | `sfx_ability_stomp` | Stomp activates |
| 18 | `sfx_ability_teleport` | Teleport activates |
| 19 | `sfx_ability_bleat` | Bleat beam fires |
| 20 | `sfx_ability_frenzy` | Frenzy tentacle burst activates |
| 21 | `sfx_ability_regenerate` | Regenerate heals the player |
| 22 | `sfx_caustic_fire` | Caustic launches projectile |
| 23 | `sfx_ivy_charge` | Ivy advances/starts its 2-turn charge |
| 24 | `sfx_ivy_fire_blue` | Blue Ivy fires a stunning projectile |
| 25 | `sfx_ivy_fire_red` | Red Ivy fires a damaging projectile |
| 26 | `sfx_monster_teleport` | Mindflyer teleports |
| 27 | `sfx_enemy_stun` | Monster is stunned by Stomp, Teleport or Blue Ivy |
| 28 | `sfx_acid_place` | Bloater hit places/refreshes acid |
| 29 | `sfx_acid_burn` | Player enters acid and takes damage |
| 30 | `sfx_travel` | Forward exit fade / map transition |
| 31 | `sfx_win` | Final escape / win screen appears |

### Optional / polish SFX (11)

| ID | Cue | Trigger |
| --- | --- | --- |
| 32 | `sfx_consume_pile` | Consuming a stacked corpse pile (variant of #9) |
| 33 | `sfx_wait` | Wait/no-op turn via Space |
| 34 | `sfx_ability_denied` | Ability rejected by AP/availability/target/HP |
| 35 | `sfx_stunned_turn_skipped` | Player stunned action is skipped |
| 36 | `sfx_enemy_confuse` | Monster becomes confused from Bleat |
| 37 | `sfx_enemy_alert` | Monster acquires player (`!` floater) |
| 38 | `sfx_enemy_lost_target` | Monster loses player (`?` floater) |
| 39 | `sfx_projectile_hit_wall` | Projectile stops harmlessly at a wall |
| 40 | `sfx_title_start` | Space starts game from title screen |
| 41 | `sfx_ui_open` | Help / HUD help / examine overlay opens |
| 42 | `sfx_ui_close` | Overlay closes |

### Music / ambience

From `documentation/design.txt`:

- title screen ambient track
- death screen ambient track
- win screen ambient track

Optional: one looping gameplay ambience track (or one per map theme) if the
game wants background atmosphere during play.

## Total

- **Recommended SFX: 42 distinct cues** = **31 core** + **11 optional**.
- **Music: 3 ambient tracks** (title, death, win); optionally 1 gameplay
  ambience loop.
- **Minimum practical asset count: 42 SFX + 3 music = 45 audio assets**
  (46 with gameplay ambience), assuming shared monster sounds are reused with
  pitch/rate variants rather than per-monster files.
- If aggressive collapsing is desired, shared roles (e.g. player/enemy stun,
  player/enemy hurt, single Ivy fire, single corpse consume) can reduce the
  SFX floor to roughly 25 cues, at the cost of less distinct feedback.
