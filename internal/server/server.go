package server

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/crypto/acme/autocert"
	"mcp-pdf-search/internal/config"
	"mcp-pdf-search/internal/database"
	"mcp-pdf-search/internal/embedding"
)

// Server is the main server struct.
type Server struct {
	config    *config.Config
	db        *database.DB
	embedding *embedding.Embedding
	server    *http.Server
}

// New creates a new server.
func New(cfg *config.Config, db *database.DB, embedding *embedding.Embedding) *Server {
	return &Server{
		config:    cfg,
		db:        db,
		embedding: embedding,
	}
}

// Start starts the server.
func (s *Server) Start() error {
	addr := fmt.Sprintf(":%d", s.config.Port)
	
	mux := s.setupRoutes()

	s.server = &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	if s.config.Domain != "localhost" && s.config.Domain != "127.0.0.1" {
		slog.Info("Starting server with autocert", "domain", s.config.Domain)
		m := &autocert.Manager{
			Cache:      autocert.DirCache("."),
			Prompt:     autocert.AcceptTOS,
			HostPolicy: autocert.HostWhitelist(s.config.Domain),
		}
		s.server.TLSConfig = m.TLSConfig()
		return s.server.ListenAndServeTLS("", "")
	}

	slog.Info("Starting server without autocert", "addr", addr)
	return s.server.ListenAndServe()
}
