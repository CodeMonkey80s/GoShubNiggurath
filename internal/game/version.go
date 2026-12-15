package game

import (
	"context"
	"log/slog"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const fallbackVersion = "v0"

// latestVersion reads the most recent reachable git tag and validates that it
// uses the game's monotonic vN version scheme.
func latestVersion(logger *slog.Logger) string {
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

// isValidVersion reports whether version is a monotonic tag of the form vN
// with a positive integer N.
func isValidVersion(version string) bool {
	if len(version) < 2 || version[0] != 'v' {
		return false
	}
	n, err := strconv.Atoi(version[1:])
	return err == nil && n > 0
}
