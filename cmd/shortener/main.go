package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/stpnv0/Shortener/internal/app"
	"github.com/stpnv0/Shortener/internal/config"
	"github.com/wb-go/wbf/zlog"
)

const shutdownTimeout = 15 * time.Second

func main() {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.yaml"
	}
	cfg := config.MustLoad(configPath)

	application, err := app.New(cfg)
	if err != nil {
		zlog.Logger.Fatal().Err(err).Msg("failed to initialize application")
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		if err := application.Run(); err != nil {
			zlog.Logger.Fatal().Err(err).Msg("http server failed")
		}
	}()

	zlog.Logger.Info().Msg("application started, press Ctrl+C to stop")

	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	application.Shutdown(ctx)
}
