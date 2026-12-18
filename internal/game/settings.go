package game

import (
	"log/slog"

	"github.com/veandco/go-sdl2/sdl"

	"github.com/CodeMonkey80s/GoShubNiggurath/internal/config"
)

// gameSettings holds the validated visual options resolved from config.toml.
// Resolving them separately keeps newGame free of parsing/fallback logic and
// makes the resolution testable without touching SDL.
type gameSettings struct {
	bloodBright       sdl.Color
	bloodDim          sdl.Color
	bloodDisabled     bool
	lowHealthVignette bool
	playerColor       sdl.Color

	overlayTint sdl.Color
	titleTint   sdl.Color
	deathTint   sdl.Color
	winTint     sdl.Color
	hudTint     sdl.Color

	themeColors map[string]sdl.Color
}

// resolveSettings parses every color, tint and option from cfg, warning and
// falling back to defaults for invalid values.
func resolveSettings(cfg *config.Config, logger *slog.Logger) gameSettings {
	if cfg == nil {
		cfg = &config.Config{}
	}
	s := gameSettings{
		bloodBright:       colorOption(logger, "blood_bright", cfg.BloodBright, colorBloodyRed),
		bloodDim:          colorOption(logger, "blood_dim", cfg.BloodDim, colorBloodDim),
		lowHealthVignette: cfg.LowHealthVignette,
		playerColor:       colorOption(logger, "player_color", cfg.PlayerColor, colorWhite),
		overlayTint:       resolveTint(logger, cfg.OverlayTint, defaultOverlayTint, "overlay_tint"),
		themeColors:       buildThemeColors(cfg, logger),
	}
	s.titleTint = resolveTint(logger, cfg.TitleTint, s.overlayTint, "title_tint")
	s.deathTint = resolveTint(logger, cfg.DeathTint, s.overlayTint, "death_tint")
	s.winTint = resolveTint(logger, cfg.WinTint, s.overlayTint, "win_tint")
	s.hudTint = resolveTint(logger, cfg.HudTint, defaultHudTint, "hud_tint")
	if cfg.BloodEnabled != nil && !*cfg.BloodEnabled {
		s.bloodDisabled = true
	}
	return s
}
