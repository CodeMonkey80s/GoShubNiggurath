// Package config loads the game configuration from a TOML file.
package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Config holds every setting read from config.toml.
type Config struct {
	ResolutionWidth  int32 `toml:"resolution_width"`
	ResolutionHeight int32 `toml:"resolution_height"`
	Fullscreen       bool  `toml:"fullscreen"`

	Scanlines         bool   `toml:"scanlines"`
	ScanlinesTint     string `toml:"scanlines_tint"`
	ScanlinesVignette bool   `toml:"scanlines_vignette"`

	Sounds bool `toml:"sounds"`

	OverlayTint string `toml:"overlay_tint"`

	TitleTint string `toml:"title_tint"`
	DeathTint string `toml:"death_tint"`
	WinTint   string `toml:"win_tint"`

	HudTint string `toml:"hud_tint"`

	AssetBitmapFontPath string `toml:"asset_bitmap_font_path"`
	AssetTilesPath      string `toml:"asset_tiles_path"`
	AssetMonstersPath   string `toml:"asset_monsters_path"`
	AssetSoundsPath     string `toml:"asset_sounds_path"`

	MapPath string `toml:"map_path"`

	ThemePrimary        string `toml:"theme_primary"`
	ThemePrimaryShade   string `toml:"theme_primary_shade"`
	ThemeSecondary      string `toml:"theme_secondary"`
	ThemeSecondaryShade string `toml:"theme_secondary_shade"`
	ThemeTetrary        string `toml:"theme_tetrary"`
	ThemeTetraryShade   string `toml:"theme_tetrary_shade"`

	ThemeHealth       string `toml:"theme_health"`
	ThemeHealthShade  string `toml:"theme_health_shade"`
	ThemeAbility      string `toml:"theme_ability"`
	ThemeAbilityShade string `toml:"theme_ability_shade"`
	ThemeAction       string `toml:"theme_action"`
	ThemeActionShade  string `toml:"theme_action_shade"`

	PlayerColor string `toml:"player_color"`
	PlayerHP    int    `toml:"player_hp"`
	PlayerAP    int    `toml:"player_ap"`

	BloodEnabled *bool  `toml:"blood_enabled"`
	BloodBright  string `toml:"blood_bright"`
	BloodDim     string `toml:"blood_dim"`

	// OptionMapAlwaysExplored and OptionMapAlwaysVisible are reserved
	// placeholders and currently have no gameplay effect.
	OptionMapAlwaysExplored bool `toml:"option_map_always_explored"`
	OptionMapAlwaysVisible  bool `toml:"option_map_always_visible"`
	OptionHudAbilityKeys    bool `toml:"option_hud_ability_keys"`

	IndicatorSize float64 `toml:"indicator_size"`
}

// Load reads and decodes the TOML configuration file at path.
func Load(path string) (*Config, error) {
	var cfg Config
	if err := decodeTOMLFile("config", path, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// decodeTOMLFile reads and decodes a TOML file, wrapping read and parse errors
// with the given file kind.
func decodeTOMLFile(kind, path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s file %q: %w", kind, path, err)
	}
	if err := toml.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("parsing %s file %q: %w", kind, path, err)
	}
	return nil
}
