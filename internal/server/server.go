package server

import (
	"context"
	"fmt"
	"net/http"

	"moun/internal/auth"
	"moun/internal/config"
	"moun/internal/feed"
	"moun/internal/invite"
	"moun/internal/messaging"
	"moun/internal/realtime"
)

type Server struct {
	cfg              *config.Config
	authService      *auth.Service
	inviteService    *invite.Service
	messagingService *messaging.Service
	feedService      *feed.Service
	wsHub            *realtime.Hub
	wsHandler        *realtime.Handler
}

func NewServer(cfg *config.Config) (*http.Server, *Server) {
	tokenService := auth.NewTokenService(cfg.Auth.JWTSecret, cfg.Auth.TokenExpiry)

	// Create WebSocket hub
	wsHub := realtime.NewHub()

	s := &Server{
		cfg:              cfg,
		authService:      auth.NewService(&cfg.Auth),
		inviteService:    invite.NewService(&cfg.Auth),
		messagingService: messaging.NewService(),
		feedService:      feed.NewService(&cfg.Auth),
		wsHub:            wsHub,
		wsHandler:        realtime.NewHandler(wsHub, tokenService),
	}

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      s.RegisterRoutes(),
		IdleTimeout:  cfg.Server.IdleTimeout,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return server, s
}

// StartHub starts the WebSocket hub in a goroutine
func (s *Server) StartHub(ctx context.Context) {
	go s.wsHub.Run(ctx)
}

// GetHub returns the WebSocket hub for external use
func (s *Server) GetHub() *realtime.Hub {
	return s.wsHub
}
