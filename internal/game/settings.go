package game

import (
	"log/slog"
	"strings"

	"github.com/veandco/go-sdl2/sdl"

	"lab47v1/internal/config"
)

// gameSettings holds the validated visual options resolved from config.toml.
// Resolving them separately keeps newGame free of parsing/fallback logic and
// makes the resolution testable without touching SDL.
type gameSettings struct {
	bloodBright   sdl.Color
	bloodDim      sdl.Color
	bloodDisabled bool
	bloodSplash   []pos
	playerColor   sdl.Color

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
	s := gameSettings{
		bloodBright: colorOption(logger, "blood_bright", cfg.BloodBright, colorBloodyRed),
		bloodDim:    colorOption(logger, "blood_dim", cfg.BloodDim, colorBloodDim),
		playerColor: colorOption(logger, "player_color", cfg.PlayerColor, colorWhite),
		overlayTint: resolveTint(logger, cfg.OverlayTint, defaultOverlayTint, "overlay_tint"),
		themeColors: buildThemeColors(cfg, logger),
	}
	s.titleTint = resolveTint(logger, cfg.TitleTint, s.overlayTint, "title_tint")
	s.deathTint = resolveTint(logger, cfg.DeathTint, s.overlayTint, "death_tint")
	s.winTint = resolveTint(logger, cfg.WinTint, s.overlayTint, "win_tint")
	s.hudTint = resolveTint(logger, cfg.HudTint, defaultHudTint, "hud_tint")

	if cfg.BloodEnabled != nil && !*cfg.BloodEnabled {
		s.bloodDisabled = true
	}
	if cfg.BloodSplash != nil {
		offsets, invalid := parseBloodSplash(*cfg.BloodSplash)
		if len(invalid) > 0 && logger != nil {
			logger.Warn("invalid blood splash directions", "blood_splash", *cfg.BloodSplash, "invalid", string(invalid))
		}
		s.bloodSplash = offsets
	}
	return s
}

// bloodSplashString formats resolved blood splash offsets as the direction
// letters accepted by blood_splash.
func bloodSplashString(offsets []pos) string {
	var b strings.Builder
	for _, d := range offsets {
		switch d {
		case pos{x: 0, y: -1}:
			b.WriteByte('N')
		case pos{x: 0, y: 1}:
			b.WriteByte('S')
		case pos{x: 1, y: 0}:
			b.WriteByte('E')
		case pos{x: -1, y: 0}:
			b.WriteByte('W')
		}
	}
	return b.String()
}

// apply copies the resolved settings onto g.
func (s gameSettings) apply(g *Game) {
	g.bloodBright = s.bloodBright
	g.bloodDim = s.bloodDim
	g.bloodDisabled = s.bloodDisabled
	g.bloodSplash = s.bloodSplash
	g.playerColor = s.playerColor
	g.overlayTint = s.overlayTint
	g.titleTint = s.titleTint
	g.deathTint = s.deathTint
	g.winTint = s.winTint
	g.hudTint = s.hudTint
	g.themeColors = s.themeColors
}
