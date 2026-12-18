package game

import (
	"context"
	"log/slog"
	"os/exec"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

const fallbackVersion = "v0"

// injectedVersion can be set at build time with
// -ldflags "-X github.com/CodeMonkey80s/GoShubNiggurath/internal/game.injectedVersion=vN".
var injectedVersion string

// latestVersion returns the build-time injected version when present, then a
// valid module/VCS tag from build info, and finally falls back to reading the
// most recent reachable git tag during development.
func latestVersion(logger *slog.Logger) string {
	if version := injectedVersion; isValidVersion(version) {
		return version
	}
	if version := buildInfoVersion(); isValidVersion(version) {
		return version
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "git", "describe", "--tags", "--abbrev=0").Output()
	if err != nil {
		logger.Warn("could not read version from git tags", "error", err)
		return fallbackVersion
	}

	version := strings.TrimSpace(string(out))
	if !isValidVersion(version) {
		logger.Warn("ignoring invalid git version tag", "version", version)
		return fallbackVersion
	}
	return version
}

// buildInfoVersion extracts a valid version tag from the compiled module
// metadata when the binary was built with VCS stamping.
func buildInfoVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	if isValidVersion(info.Main.Version) {
		return info.Main.Version
	}
	for _, setting := range info.Settings {
		if setting.Key == "vcs.tag" && isValidVersion(setting.Value) {
			return setting.Value
		}
	}
	return ""
}

// isValidVersion reports whether version is a monotonic tag of the form vN
// with a positive integer N.
func isValidVersion(version string) bool {
	if len(version) < 2 || version[0] != 'v' {
		return false
	}
	n, err := strconv.Atoi(version[1:])
	return err == nil && n > 0
}
