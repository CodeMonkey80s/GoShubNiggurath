# Shub-Niggurath: microrogue

A minimalist Lovecraftian micro-roguelike. You are a dark young of Shub-Niggurath, trapped in an underground biolaboratory. Fight through five maps of pods, monsters, and bioluminescent horrors, consume corpses to fuel your abilities, and find the way out.

![Gameplay](screenshots/gameplay.png)

## Features

- 5 maps to fight through (Quarters, UTurn, Corridor, Vivarium, Panopticon)
- Turn-based grid combat on an always-visible 48x27 map
- Ability-driven play: mutate, stomp, teleport, bleat, frenzy, regenerate
- Monster pods, terminals, barriers, acid, and a boss encounter
- Retro bitmap presentation with CRT scanlines and sound
- Configurable via TOML (maps, tiles, monsters, colors, audio)

## Build & Run

Requires Go 1.27+ and SDL2 development libraries.

```sh
go build ./cmd/game
./game
```

The optional `-config` flag overrides `world/configs/config.toml`:

```sh
./game -config world/configs/config.toml
```

## Controls

| Key | Action |
| --- | --- |
| `hjkl` / arrows | Move or attack |
| `space` | Consume corpse or wait |
| `m s t b f r` | Abilities: mutate, stomp, teleport, bleat, frenzy, regenerate |
| `x` | Examine surroundings |
| `@` | Explain HUD |
| `?` | Show keybindings |
| `#` | Toggle sound effects |
| `esc` | Quit / die |

## Project Layout

- `cmd/game` — entry point
- `internal/config` — TOML config loaders
- `internal/game` — game loop, AI, rendering, audio
- `world/` — maps, configs, assets, saves, and run stats
- `documentation/` — design notes and research

## Screenshots

![Title screen](screenshots/title.png)

![Death screen](screenshots/death.png)
