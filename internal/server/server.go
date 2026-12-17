package server

import (
	"context"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v3"

	"LifeOS/internal/config"
)

type Server struct {
	app    *fiber.App
	config config.Config
}

const appName = "LifeOS"

func New(cfg config.Config) (*Server, error) {
	app := fiber.New(fiber.Config{
		AppName:     appName,
		ReadTimeout: cfg.ReadTimeout,
	})

	return &Server{
		app:    app,
		config: cfg,
	}, nil
}

func (s *Server) Run() error {
	err := s.app.Listen(s.config.Addr)
	if err != nil {
		return fmt.Errorf("запуск сервера: %w", err)
	}

	log.Printf("сервер запущен на %s", s.config.Addr)
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	err := s.app.Shutdown()
	if err != nil {
		return fmt.Errorf("остановка сервера: %w", err)
	}

	log.Println("сервер остановлен")

	return nil
}
