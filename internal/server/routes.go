package server

import (
	"net/http"

	"mcp-pdf-search/internal/handlers"
)

func (s *Server) setupRoutes() http.Handler {
	mux := http.NewServeMux()

	userHandler := handlers.NewUserHandler(s.db, s.embedding, s.config.ChunkSize)
	adminHandler := handlers.NewAdminHandler(s.db)

	mux.HandleFunc("/pdf", userHandler.AddPDF)
	mux.HandleFunc("/search", userHandler.SearchDocs)
	mux.HandleFunc("/pdf/{hash}", userHandler.GetPDF)

	mux.HandleFunc("/admin/blacklist", adminHandler.BlacklistUser)
	mux.HandleFunc("/admin/reset-quota", adminHandler.ResetTokenQuota)
	mux.HandleFunc("/admin/usage", adminHandler.ShowUsage)
	mux.HandleFunc("/admin/users", adminHandler.ListUsers)

	return mux
}
