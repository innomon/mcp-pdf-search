package main

import (
	"flag"
	"log/slog"
	"os"

	"mcp-pdf-search/internal/config"
	"mcp-pdf-search/internal/database"
	"mcp-pdf-search/internal/embedding"
	"mcp-pdf-search/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	configFile := flag.String("config", "", "Path to the configuration file")
	flag.Parse()

	cfg, err := config.LoadConfig(*configFile)
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	slog.Info("Configuration loaded", "config", cfg)

	db, err := database.New(cfg.DataStoragePath)
	if err != nil {
		slog.Error("failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	embedding, err := embedding.New(cfg.EmbeddingModelGGUF)
	if err != nil {
		slog.Error("failed to initialize embedding model", "error", err)
		os.Exit(1)
	}
	defer embedding.Close()

	slog.Info("Starting MCP PDF Search Server")

	srv := server.New(cfg, db, embedding)
	if err := srv.Start(); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
