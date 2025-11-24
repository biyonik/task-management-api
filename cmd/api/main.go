// cmd/api/main.go
package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/biyonik/task-management-api/internal/config"
	"github.com/biyonik/task-management-api/internal/controllers"
	"github.com/biyonik/task-management-api/internal/middleware"
	"github.com/biyonik/task-management-api/internal/repositories"
	"github.com/biyonik/task-management-api/internal/router"
	"github.com/biyonik/task-management-api/internal/services"
	"github.com/biyonik/task-management-api/pkg/cache"
	"github.com/biyonik/task-management-api/pkg/container"
	"github.com/biyonik/task-management-api/pkg/database"
)

// -----------------------------------------------------------------------------
// Task Management API - Clean Architecture
// -----------------------------------------------------------------------------
// Layered Architecture:
// Controller (HTTP) -> Service (Business Logic) -> Repository (Data Access)
// -----------------------------------------------------------------------------

func main() {
	// DI Container
	c := container.New()

	// Register services
	c.Register(func(c *container.Container) (*config.Config, error) {
		return config.Load(), nil
	})

	c.Register(func(c *container.Container) (*log.Logger, error) {
		return log.New(os.Stdout, "[Task-API] ", log.Ldate|log.Ltime|log.Lshortfile), nil
	})

	c.Register(func(c *container.Container) (*sql.DB, error) {
		cfg := c.MustGet(reflect.TypeOf((*config.Config)(nil))).(*config.Config)
		db, err := database.Connect(cfg.DB.DSN)
		if err != nil {
			return nil, err
		}
		return db, nil
	})

	c.Register(func(c *container.Container) (database.Grammar, error) {
		return database.NewMySQLGrammar(), nil
	})

	c.Register(func(c *container.Container) (cache.Cache, error) {
		cfg := c.MustGet(reflect.TypeOf((*config.Config)(nil))).(*config.Config)
		logger := c.MustGet(reflect.TypeOf((*log.Logger)(nil))).(*log.Logger)

		switch cfg.Cache.Driver {
		case "redis":
			redisConfig := &database.RedisConfig{
				Host:         cfg.Redis.Host,
				Port:         cfg.Redis.Port,
				Password:     cfg.Redis.Password,
				DB:           cfg.Redis.DB,
				PoolSize:     10,
				MinIdleConns: 2,
			}

			redisClient, err := database.NewRedisClient(redisConfig, logger)
			if err != nil {
				logger.Printf("⚠️  Redis failed, using file cache")
				return cache.NewFileCache(cfg.Cache.FileDir, logger)
			}

			return cache.NewRedisCache(redisClient.Client(), logger, cfg.Cache.Prefix), nil
		default:
			return cache.NewMemoryCache(logger), nil
		}
	})

	// Repositories
	c.Register(func(c *container.Container) (*repositories.WorkspaceRepository, error) {
		db := c.MustGet(reflect.TypeOf((*sql.DB)(nil))).(*sql.DB)
		grammar := c.MustGet(reflect.TypeOf((*database.Grammar)(nil)).Elem()).(database.Grammar)
		return repositories.NewWorkspaceRepository(db, grammar), nil
	})

	c.Register(func(c *container.Container) (*repositories.BoardRepository, error) {
		db := c.MustGet(reflect.TypeOf((*sql.DB)(nil))).(*sql.DB)
		grammar := c.MustGet(reflect.TypeOf((*database.Grammar)(nil)).Elem()).(database.Grammar)
		return repositories.NewBoardRepository(db, grammar), nil
	})

	c.Register(func(c *container.Container) (*repositories.CardRepository, error) {
		db := c.MustGet(reflect.TypeOf((*sql.DB)(nil))).(*sql.DB)
		grammar := c.MustGet(reflect.TypeOf((*database.Grammar)(nil)).Elem()).(database.Grammar)
		return repositories.NewCardRepository(db, grammar), nil
	})

	// Services (Business Logic Layer)
	c.Register(func(c *container.Container) (*services.WorkspaceService, error) {
		workspaceRepo := c.MustGet(reflect.TypeOf((*repositories.WorkspaceRepository)(nil))).(*repositories.WorkspaceRepository)
		return services.NewWorkspaceService(workspaceRepo), nil
	})

	c.Register(func(c *container.Container) (*services.CardService, error) {
		cardRepo := c.MustGet(reflect.TypeOf((*repositories.CardRepository)(nil))).(*repositories.CardRepository)
		workspaceRepo := c.MustGet(reflect.TypeOf((*repositories.WorkspaceRepository)(nil))).(*repositories.WorkspaceRepository)
		return services.NewCardService(cardRepo, workspaceRepo), nil
	})

	// Controllers (Thin HTTP Handlers)
	c.Register(func(c *container.Container) (*controllers.WorkspaceController, error) {
		workspaceService := c.MustGet(reflect.TypeOf((*services.WorkspaceService)(nil))).(*services.WorkspaceService)
		return controllers.NewWorkspaceController(workspaceService), nil
	})

	// Resolve
	logger := c.MustGet(reflect.TypeOf((*log.Logger)(nil))).(*log.Logger)
	cfg := c.MustGet(reflect.TypeOf((*config.Config)(nil))).(*config.Config)
	workspaceController := c.MustGet(reflect.TypeOf((*controllers.WorkspaceController)(nil))).(*controllers.WorkspaceController)

	// Router
	r := router.New()

	// Global Middleware
	r.Use(middleware.PanicRecovery(logger))
	r.Use(middleware.Logging)
	r.Use(middleware.CORSMiddleware("*"))
	r.Use(middleware.RateLimit(100, 60))

	// Routes
	r.GET("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Task Management API v1.0.0"))
	})

	r.GET("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API routes (protected)
	api := r.Group("/api")
	api.Use(middleware.Auth())

	// Workspace routes
	api.GET("/workspaces", workspaceController.Index)
	api.POST("/workspaces", workspaceController.Create)
	api.GET("/workspaces/show", workspaceController.Show)
	api.PUT("/workspaces/update", workspaceController.Update)
	api.DELETE("/workspaces/delete", workspaceController.Delete)
	api.GET("/workspaces/members", workspaceController.GetMembers)
	api.POST("/workspaces/members", workspaceController.AddMember)

	// Server
	srv := &http.Server{
		Addr:           ":" + cfg.Server.Port,
		Handler:        r,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		logger.Println("\n" + strings.Repeat("=", 70))
		logger.Printf("🚀 Task Management API v1.0.0 - Clean Architecture")
		logger.Println(strings.Repeat("=", 70))
		logger.Printf("📍 Server: http://localhost:%s", cfg.Server.Port)
		logger.Printf("🏗️  Architecture: Controller -> Service -> Repository")
		logger.Printf("💾 Cache: %s", cfg.Cache.Driver)
		logger.Println(strings.Repeat("-", 70))
		logger.Println("📡 Endpoints:")
		logger.Println("   - GET  /api/workspaces")
		logger.Println("   - POST /api/workspaces")
		logger.Println("   - GET  /api/workspaces/show?id=1")
		logger.Println(strings.Repeat("=", 70))

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	logger.Println("\n🛑 Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Printf("⚠️  Forced shutdown: %v", err)
	} else {
		logger.Println("✅ Server stopped gracefully")
	}

	db := c.MustGet(reflect.TypeOf((*sql.DB)(nil))).(*sql.DB)
	if err := db.Close(); err != nil {
		logger.Printf("⚠️  DB close error: %v", err)
	} else {
		logger.Println("✅ DB connections closed")
	}

	logger.Println("👋 Goodbye!")
}
