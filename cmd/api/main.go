package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/dapjw/taskmanager/internal/auth"
	"github.com/dapjw/taskmanager/internal/comment"
	"github.com/dapjw/taskmanager/internal/config"
	"github.com/dapjw/taskmanager/internal/database"
	"github.com/dapjw/taskmanager/internal/middleware"
	"github.com/dapjw/taskmanager/internal/project"
	"github.com/dapjw/taskmanager/internal/task"
	"github.com/dapjw/taskmanager/internal/user"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config load failed", "err", err)
		os.Exit(1)
	}

	var handler slog.Handler
	if cfg.AppEnv == "production" {
		handler = slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)})
	} else {
		handler = slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)})
	}
	logger := slog.New(handler)
	slog.SetDefault(logger)

	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer func() { _ = database.Close(db) }()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Logger(logger),
		middleware.Recovery(logger),
		middleware.CORS(cfg.CORSOrigins),
	)

	r.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_error"})
			return
		}
		if err := sqlDB.Ping(); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "db_unreachable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	jm := auth.NewJWTManager(cfg.JWTSecret, cfg.JWTTTL)

	userRepo := user.NewRepository(db)
	userSvc := user.NewService(userRepo, jm)
	userHandler := user.NewHandler(userSvc)

	api := r.Group("/api/v1")
	user.RegisterPublicRoutes(api, userHandler)

	authed := r.Group("/api/v1")
	authed.Use(middleware.AuthRequired(jm))
	user.RegisterProtectedRoutes(authed, userHandler)

	projectRepo := project.NewRepository(db)
	projectSvc := project.NewService(projectRepo)
	projectHandler := project.NewHandler(projectSvc)
	project.RegisterRoutes(authed, projectHandler)

	taskRepo := task.NewRepository(db)
	taskSvc := task.NewService(taskRepo, projectRepo)
	taskHandler := task.NewHandler(taskSvc)
	task.RegisterRoutes(authed, taskHandler)

	commentRepo := comment.NewRepository(db)
	commentSvc := comment.NewService(commentRepo, taskRepo, projectRepo)
	commentHandler := comment.NewHandler(commentSvc)
	comment.RegisterRoutes(authed, commentHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	logger.Info("shutdown requested")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown error", "err", err)
	}
	logger.Info("shutdown complete")
}

func parseLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
