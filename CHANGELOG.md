# Changelog

All notable changes to this project are documented here.
Versions are monotonic integers (v1, v2, ...), newest first.

## Unreleased

## v79 - 2026-12-18
- Add generated changelog and Taskfile tasks

## v78 - 2026-12-18
- Add Taskfile for build, validation, and tagging

## v77 - 2026-12-18
- Merge branch 'main' of https://github.com/CodeMonkey80s/GoShubNiggurath

## v76 - 2026-12-18
- Replace leftover Lab47 text in rich text test

## v75 - 2026-12-18
- Rename module and add README with screenshots

## v74 - 2026-12-18
- Remove HUD ability keys option

## v73 - 2026-12-18
- Add number-key map loading shortcuts

## v72 - 2026-12-18
- Increase Slough recoil to 12 actions

## v71 - 2026-12-18
- Refactor game functions with fail-fast validation

## v70 - 2026-12-18
- Add low-health red vignette pulse

## v69 - 2026-12-18
- Document chaser monster time-pressure design and score proposal

## v68 - 2026-12-18
- Expand examine overlay to all distinct map types

## v67 - 2026-12-18
- Fix monster teleport freeze, hound targeting and UI edge cases

## v66 - 2026-12-17
- Account for destructible barriers in map reachability validation
- Add unit tests for rendering geometry helpers
- Prune expired acid pools each turn
- Prefer injected build version over git shell-out
- Cache static map tiles in a render texture
- Buffer one action pressed during player animation
- Close overlay screens with Escape
- Unify ability definitions into one table
- Remove unused map preview config placeholders
- Validate terminal bounds and drop duplicate validation
- Validate map glyphs, elevators and spawn-to-exit reachability
- Separate headless world construction from SDL display ownership
- Resolve preplaced monsters generically from map glyphs
- Dispatch monster behavior by configured kind
- Centralize upcoming-turn attribution for player actions
- Use configured vitals in HUD help sample
- Clear bloodied state when healing
- Clean up SDL audio subsystem lifecycle
- Make sound asset directory configurable

## v65 - 2026-12-17
- Add # key to toggle sound effects

## v64 - 2026-12-17
- Sync death cause research docs with implementation

## v63 - 2026-12-17
- Remove tile blood splashing system

## v62 - 2026-12-17
- Add death cause tracking and update death screen
- Add wounded Slough recoil behavior
- Switch default map to Quarters and restore 3 HP/AP
- Switch default map to Panopticon and tweak its pods

## v61 - 2026-12-17
- Load player HP and AP from config

## v60 - 2026-12-17
- Update design doc to match current game state

## v59 - 2026-12-17
- Refresh sound research doc for current monsters and abilities

## v58 - 2026-12-17
- Fix ability stun and Bloater death inconsistencies

## v57 - 2026-12-17
- Fix Frenzy and Teleport review findings

## v56 - 2026-12-17
- Rework Frenzy and Teleport, unify ability facing

## v55 - 2026-12-17
- Stack Bleat confusion and lengthen Stomp stun
- Add dual-mode monster pods with endless spawning

## v54 - 2026-12-17
- Add Mindflyer ability-point drain

## v53 - 2026-12-17
- Tune Panopticon pods, restore default map, add headless playtesting research

## v52 - 2026-12-17
- Add Shoggoth and Slough boss monsters

## v51 - 2026-12-17
- Add Panopticon map and new monsters

## v50 - 2026-12-17
- Fix Hound stacking on occupied corpse tiles

## v49 - 2026-12-17
- Add Hound monster

## v48 - 2026-12-17
- Add remaining sound effects and ambient music

## v47 - 2026-12-17
- Add basic sound effects and sound config

## v46 - 2026-12-17
- Add examine command

## v45 - 2026-12-17
- Add HUD explanation screen

## v44 - 2026-12-17
- Add keybindings help screen

## v43 - 2026-12-16
- Make Mutate cost escalate and alternate HP/AP gains

## v42 - 2026-12-16
- Add Ivy enemies and Vivarium map

## v41 - 2026-12-16
- Add Bloater acid pools with Bleat clearing

## v40 - 2026-12-16
- Add pod charging telegraph and smash rewards

## v39 - 2026-12-16
- Add stacked corpse piles and zombie pathfinding

## v38 - 2026-12-16
- Add Frenzy ability with four-way tentacle burst

## v37 - 2026-12-16
- Add screen fade transitions for map changes

## v36 - 2026-12-16
- Add map elevator validation and document base maps

## v35 - 2026-12-16
- Add upper HUD with centered map name

## v34 - 2026-12-16
- Speed up screen fades and add title fade-out

## v33 - 2026-12-16
- Make pods destructible with preallocated monsters

## v32 - 2026-12-16
- Fix pod spawning and SDL resource lifecycle

## v31 - 2026-12-16
- Enable stricter linters and apply modernizations

## v30 - 2026-12-15
- Refactor settings, motion, map state, and helpers

## v29 - 2026-12-15
- Fade title screen in from black

## v28 - 2026-12-15
- Make Bleat directional and polish win/title visuals

## v27 - 2026-12-15
- Apply go fix modernizations

## v26 - 2026-12-15
- Add Bleat ability with confusion beams

## v25 - 2026-12-15
- Add Crew Quarters map, exit fade, zombie, and full Stomp radius

## v24 - 2026-12-15
- Add Lurker monster

## v23 - 2026-12-15
- Refactor game systems and config loading

## v22 - 2026-12-15
- Update title screen and add game seed

## v21 - 2026-12-15
- Animate win screen like death screen

## v20 - 2026-12-15
- Animate death screen tint and typewriter text

## v19 - 2026-12-15
- Add Mutate ability and tune starting health
- Add Stomp ability with stunned enemy indicator

## v18 - 2026-12-15
- Fix gameplay edge cases and refactor shared systems
- Support color names and per-screen scene tints

## v17 - 2026-12-15
- Leave a blood-red player corpse on death
- Add new terminals, map edits, and balance tweaks
- Add destructible terminals and hazardous tiles
- Add Caustic AI and cardinal projectile shooting
- Add Mindflyer AI and teleport animation
- Add tetrary theme colors and tune gameplay config
- Add forward map travel and win screen
- Add weighted monster probabilities to pod spawns

## v16 - 2026-12-14
- Modernize code with go fix

## v15 - 2026-12-14
- Teleport to a random previously visited tile

## v14 - 2026-12-14
- Add teleport ability

## v13 - 2026-12-14
- Add prey ability

## v12 - 2026-12-14
- Add regenerate ability, corpse consumption, HUD ability keys and scaled indicators

## v11 - 2026-12-14
- Consume corpses with space to gain ability points

## v10 - 2026-12-14
- Add blood_enabled option and keep corpse tile background when disabled

## v9 - 2026-12-14
- Add blood splashes, corpses and configurable splash directions

## v8 - 2026-12-14
- Anchor pursuit alert indicators to monsters

## v7 - 2026-12-14
- Add entity speed, monster AI, animations and wait command

## v6 - 2026-12-14
- Rework HUD with max values, abilities and squares

## v5 - 2026-12-12
- Add player vitals and HUD with theme colors and layout modes

## v4 - 2026-12-12
- Add pod-based monster spawning with turns and combat
- Add random player name generation shown on title screen

## v3 - 2026-12-12
- Add wall-bump animation on blocked movement

## v2 - 2026-12-12
- Add title and death scenes with themed colored text

## v1 - 2026-12-12
- Complete CP437 glyph mapping and fill missing font glyphs
- Add player rendering with configurable color
- v0.1.0: initial commit

