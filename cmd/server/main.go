package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/projectbadger/zitadel-actions-roles/pkg/config"
	"github.com/projectbadger/zitadel-actions-roles/pkg/log"
	"github.com/projectbadger/zitadel-actions-roles/pkg/server"
)

var (
	version string

	// Create channel to listen for signals.
	signalChan chan (os.Signal) = make(chan os.Signal, 1)
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		slog.Error("error setting up config", "error", err)
		os.Exit(1)
	}
	cfg.CheckVersion(version, true)
	if err := log.Setup(cfg.Log); err != nil {
		slog.Error("error setting up logging", "error", err)
		os.Exit(1)
	}
	server, err := server.NewServer(cfg)
	if err != nil {
		slog.Error("error setting up server", "error", err)
		os.Exit(1)
	}

	// SIGINT handles Ctrl+C locally.
	// SIGTERM handles Cloud Run termination signal.
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	if err := server.Run(); err != nil {
		slog.Error("error from server",
			"error", err)
	}

	sig := <-signalChan
	slog.Info("caught signal", "signal", sig)
	// Timeout if waiting for connections to return idle.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Info("server shutdown failed",
			"error", err)
	}
	slog.Info("server exited")
	log.Shutdown()
}
