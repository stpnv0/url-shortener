package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/stpnv0/Shortener/internal/app"
	"github.com/stpnv0/Shortener/internal/config"
)

func main() {
	cfg := config.MustLoad()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatalf("app init: %v", err)
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	serverErr := make(chan error, 1)
	go func() {
		if err := application.Run(); err != nil {
			serverErr <- err
		}
	}()

	select {
	case <-quit:
	case err = <-serverErr:
		log.Printf("http server failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	application.Shutdown(ctx)
}
