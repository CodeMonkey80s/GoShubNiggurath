package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeMapFile(t *testing.T, dir, name, elevators string) string {
	t.Helper()

	data := "name = \"" + name + "\"\n\ngrid = [\".<.>.\"]\n"
	if elevators != "" {
		data += "\n[elevators]\n" + elevators
	}
	path := filepath.Join(dir, name+".toml")
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test map: %v", err)
	}
	return path
}

func TestValidateMapsValidRoute(t *testing.T) {
	dir := t.TempDir()
	writeMapFile(t, dir, "start", "\"<\" = \"-\"\n\">\" = \"middle\"\n")
	writeMapFile(t, dir, "middle", "\"<\" = \"start\"\n\">\" = \"win\"\n")
	start := writeMapFile(t, dir, "last", "\"<\" = \"middle\"\n\">\" = \"win\"\n")
	_ = start

	if err := ValidateMaps(filepath.Join(dir, "middle.toml")); err != nil {
		t.Fatalf("ValidateMaps: %v", err)
	}
}

func TestValidateMapsDirectStartToWin(t *testing.T) {
	dir := t.TempDir()
	start := writeMapFile(t, dir, "start", "\"<\" = \"-\"\n\">\" = \"win\"\n")
	if err := ValidateMaps(start); err != nil {
		t.Fatalf("ValidateMaps: %v", err)
	}
}

func TestValidateMapsElevatorGlyphMissingFromGrid(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "start.toml")
	data := "name = \"start\"\n\ngrid = [\"###\"]\n\n[elevators]\n\"<\" = \"-\"\n\">\" = \"win\"\n"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatalf("writing test map: %v", err)
	}
	if err := ValidateMaps(path); err == nil || !strings.Contains(err.Error(), "does not appear in grid") {
		t.Fatalf("ValidateMaps error = %v, want missing elevator glyph error", err)
	}
}

func TestValidateMapsMissingDestination(t *testing.T) {
	dir := t.TempDir()
	start := writeMapFile(t, dir, "start", "\"<\" = \"-\"\n\">\" = \"missing\"\n")
	if err := ValidateMaps(start); err == nil {
		t.Fatal("ValidateMaps succeeded with missing destination, want error")
	}
}

func TestValidateMapsMissingStart(t *testing.T) {
	dir := t.TempDir()
	start := writeMapFile(t, dir, "start", "\"<\" = \"prev\"\n\">\" = \"win\"\n")
	writeMapFile(t, dir, "prev", "\"<\" = \"start\"\n")
	if err := ValidateMaps(start); err == nil || !strings.Contains(err.Error(), "starting point") {
		t.Fatalf("ValidateMaps error = %v, want missing starting point", err)
	}
}

func TestValidateMapsMissingWin(t *testing.T) {
	dir := t.TempDir()
	start := writeMapFile(t, dir, "start", "\"<\" = \"-\"\n\">\" = \"next\"\n")
	writeMapFile(t, dir, "next", "\"<\" = \"start\"\n")
	if err := ValidateMaps(start); err == nil || !strings.Contains(err.Error(), "win destination") {
		t.Fatalf("ValidateMaps error = %v, want missing win destination", err)
	}
}

func TestValidateMapsNoRoute(t *testing.T) {
	dir := t.TempDir()
	start := writeMapFile(t, dir, "start", "\"<\" = \"-\"\n\">\" = \"dead-end\"\n")
	writeMapFile(t, dir, "dead-end", "\"<\" = \"start\"\n")
	// This map has the win elevator but is only reachable through a backward
	// elevator, which cannot be used to travel forward in the game.
	writeMapFile(t, dir, "island", "\"<\" = \"start\"\n\">\" = \"win\"\n")
	if err := ValidateMaps(start); err == nil || !strings.Contains(err.Error(), "route") {
		t.Fatalf("ValidateMaps error = %v, want no-route error", err)
	}
}

func TestValidateMapsShippedWorld(t *testing.T) {
	if err := ValidateMaps("../../world/maps/01-Quarters.toml"); err != nil {
		t.Fatalf("ValidateMaps shipped world: %v", err)
	}
}
