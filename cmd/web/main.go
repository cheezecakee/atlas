// Package main
package main

import (
	"github.com/cheezecakee/logr"
	"github.com/joho/godotenv"

	"github.com/cheezecakee/atlas/internal/api/web"
	"github.com/cheezecakee/atlas/internal/core/application/commands"
	"github.com/cheezecakee/atlas/internal/core/application/mediator"
	"github.com/cheezecakee/atlas/internal/core/application/queries"
	"github.com/cheezecakee/atlas/internal/infrastructure/db/memory"
)

func main() {
	logr.Init(&logr.PlainTextFormatter{}, logr.LevelInfo, nil)

	if err := godotenv.Load(); err != nil {
		logr.Get().Errorf("No .env file found: %v", err)
	}

	// db := postgres.NewPostgresConn()
	// defer db.Close()

	provider := memory.NewProvider()
	read, write := provider.CreatePorts()

	commands.Init(write, read)
	queries.Init(read)

	registry := mediator.NewRegistry()
	queries.RegisterAll(registry)
	commands.RegisterAll(registry)

	// Initialize with subdirectory packages
	httpServer := web.NewApp(registry, web.WithPort(8080))
	if err := httpServer.Run(); err != nil {
		logr.Get().Errorf("failed to start server: %v", err)
	}
}
