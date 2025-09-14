package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ocuprum/spy-cat-agency/internal/handlers"
	postgresReps "github.com/ocuprum/spy-cat-agency/internal/repositories/postgres"
	"github.com/ocuprum/spy-cat-agency/internal/services"
	"github.com/ocuprum/spy-cat-agency/pkg/catapi"
	"github.com/ocuprum/spy-cat-agency/pkg/config"
	"github.com/ocuprum/spy-cat-agency/pkg/http"
	metaHandlers "github.com/ocuprum/spy-cat-agency/pkg/http/handlers"
	"github.com/ocuprum/spy-cat-agency/pkg/logger"
	"github.com/ocuprum/spy-cat-agency/pkg/postgres"
	"github.com/ocuprum/spy-cat-agency/pkg/validator"
)

const (
	path     = "."
	fileName = ".env"
	cfgType  = "env"
)

func main() {
	err := catapi.Breeds()
	if err != nil {
		log.Fatalf("failed to get breeds: %v", err)
	}

	cfg, err := config.Load(path, fileName, cfgType)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	logger, err := logger.New(cfg.Logger)
	if err != nil {
		log.Fatalf("failed to create new logger: %v", err)
	}

	db, err := postgres.NewConnection(cfg.Postgres.DSN)
	if err != nil {
		log.Fatalf("error connecting to PostgreSQL: %v", err)
	}

	logger.Info("Successfully connected to PostgreSQL")

	catsRep := postgresReps.NewCatsRepository(db)
	catsSvc := services.NewCatsService(logger, catsRep)
	catsHandler := handlers.NewCatsHandler(logger, validator.New(), catsSvc)

	metaHandler := metaHandlers.NewMetaHandler()

	srv := http.NewServer(logger, cfg.HTTP, metaHandler, catsHandler)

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
