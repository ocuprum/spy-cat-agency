package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ocuprum/spy-cat-agency/pkg/config"
	"github.com/ocuprum/spy-cat-agency/pkg/http"
	"github.com/ocuprum/spy-cat-agency/pkg/http/handlers"
	"github.com/ocuprum/spy-cat-agency/pkg/logger"
)

const (
	path     = "."
	fileName = ".env"
	cfgType  = "env"
)

func main() {
	cfg, err := config.Load(path, fileName, cfgType)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger, err := logger.New(cfg.Logger)
	if err != nil {
		log.Fatalf("failed to create new logger: %v", err)
	}

	logger.Info("Successfully connected to PostgreSQL")

	metaHandler := handlers.NewMetaHandler()

	srv := http.NewServer(logger, cfg.HTTP, metaHandler)

	go func() {
		if err := srv.Run(); err != nil {
			log.Panicf("failed to run server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)

	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)

		return
	}
}
