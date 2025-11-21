package main

import (
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/yaninyzwitty/go-cdc-postgres/config"
	"github.com/yaninyzwitty/go-cdc-postgres/controller"
	database "github.com/yaninyzwitty/go-cdc-postgres/db"
)

func main() {

	logLevel := new(slog.LevelVar)
	logLevel.Set(slog.LevelInfo)
	logHandler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})
	logger := slog.New(logHandler)

	// -----------------------------
	// Load configuration
	// -----------------------------
	var cfg config.Config
	if err := cfg.LoadConfig("config.yaml"); err != nil {
		logger.Error("Failed to load configuration", "error", err)
		os.Exit(1)
	}

	// Set debug level if enabled
	if cfg.ServerConfig.Debug {
		logLevel.Set(slog.LevelDebug)
		logger.Debug("Debug mode enabled")
	}

	redisClient := database.NewRedis(cfg, logger)

	dbPool, err := database.NewPool(&cfg)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer dbPool.Close()

	queries := database.NewQueries(dbPool)
	userController := controller.NewUserController(queries, redisClient, logger)

	mux := http.NewServeMux()

	// /users endpoint
	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Incoming request", "method", r.Method, "path", r.URL.Path)

		switch r.Method {
		case http.MethodPost:
			userController.CreateUser(w, r)
		case http.MethodGet:
			userController.ListUsers(w, r)
		default:
			logger.Warn("Method not allowed", "method", r.Method, "path", r.URL.Path)
			http.NotFound(w, r)
		}
	})

	// /users/{id} endpoint
	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/users/")
		logger.Info("Incoming request", "method", r.Method, "path", r.URL.Path, "user_id", id)

		switch r.Method {
		case http.MethodGet:
			userController.GetUserByID(w, r, id)
		case http.MethodPut:
			userController.UpdateUser(w, r, id)
		case http.MethodDelete:
			userController.DeleteUser(w, r, id)
		default:
			logger.Warn("Method not allowed", "method", r.Method, "path", r.URL.Path)
			http.NotFound(w, r)
		}
	})

	// -----------------------------
	// Start HTTP server
	// -----------------------------
	addr := ":8080"
	logger.Info("Starting server", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		logger.Error("Server stopped with error", "error", err)
		os.Exit(1)
	}
}
