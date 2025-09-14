package http

import (
	"context"
	"log/slog"

	"github.com/gofiber/fiber/v2"
)

type Server struct {
	log *slog.Logger
	cfg Config
	app *fiber.App
}

func NewServer(log *slog.Logger, cfg Config, hh ...Handler) *Server {
	app := fiber.New(fiber.Config{
		EnablePrintRoutes: true,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	})

	for _, h := range hh {
		h.Register(app)
	}

	return &Server{
		log: log.With(slog.String("component", "http-server")),
		cfg: cfg,
		app: app,
	}
}

func (s *Server) Run() error {
	s.log.Info("Running HTTP server")
	defer s.log.Info("HTTP server stopped")

	return s.app.Listen(s.cfg.Address())
}

func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Info("Shutting HTTP server down")

	return s.app.ShutdownWithContext(ctx)
}
