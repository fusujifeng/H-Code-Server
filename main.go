package main

import (
	"fmt"
	"log/slog"
	"os"

	"h-code-server/config"
	"h-code-server/internal/model"
	"h-code-server/router"
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	cfg := config.Load()
	slog.Info("config loaded", "port", cfg.Server.Port)
	model.InitDB(cfg.DB.Path)
	r := router.Setup(cfg)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	slog.Info("server starting", "addr", addr)
	if err := r.Run(addr); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
