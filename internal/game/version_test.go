package game

import (
	"io"
	"log/slog"
	"testing"
)

func TestIsValidVersion(t *testing.T) {
	valid := []string{"v1", "v65", "v999"}
	for _, version := range valid {
		if !isValidVersion(version) {
			t.Errorf("isValidVersion(%q) = false, want true", version)
		}
	}
	invalid := []string{"", "v", "1", "v0", "v-1", "v1.2", "version1", "vabc"}
	for _, version := range invalid {
		if isValidVersion(version) {
			t.Errorf("isValidVersion(%q) = true, want false", version)
		}
	}
}

func TestLatestVersionPrefersInjectedVersion(t *testing.T) {
	old := injectedVersion
	injectedVersion = "v123"
	defer func() { injectedVersion = old }()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if got := latestVersion(logger); got != "v123" {
		t.Fatalf("latestVersion = %q, want v123", got)
	}
}
