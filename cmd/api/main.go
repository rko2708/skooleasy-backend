package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"github.com/skooleasy/skooleasy-backend/internal/app"
	"github.com/skooleasy/skooleasy-backend/internal/config"
)

func main() {
	cfg := config.Load()

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownCtx.Done()

		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := application.Close(closeCtx); err != nil {
			log.Printf("shutdown warning: %v", err)
		}
	}()

	log.Printf("starting API on %s", cfg.HTTPAddress)
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
