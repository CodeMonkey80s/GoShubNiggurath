package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadIgnoresRemovedBloodSplashOption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	data := []byte("blood_splash = \"NS\"\nblood_enabled = false\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.BloodEnabled == nil || *cfg.BloodEnabled {
		t.Fatalf("BloodEnabled = %v, want false", cfg.BloodEnabled)
	}
}

func TestLoadLowHealthVignette(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("low_health_vignette = true\n"), 0o600); err != nil {
		t.Fatalf("writing config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !cfg.LowHealthVignette {
		t.Fatal("LowHealthVignette = false, want true")
	}
}
