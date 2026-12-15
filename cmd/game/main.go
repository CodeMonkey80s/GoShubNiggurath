// Command game runs the lab47v1 game.
package main

import (
	"flag"
	"log/slog"
	"os"

	"lab47v1/internal/game"
)

func main() {
	configPath := flag.String("config", "world/configs/config.toml", "path to the TOML configuration file")
	flag.Parse()

	if err := game.Run(*configPath); err != nil {
		slog.Error("game failed", "error", err)
		os.Exit(1)
	}
}
