package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-starter/internal/config"
	"go-starter/internal/handler"
	"go-starter/internal/repository"
	"go-starter/internal/router"
	"go-starter/internal/service"
	"go-starter/pkg/cache"
	"go-starter/pkg/database"
)

func main() {
	// ── Load Config ───────────────────────────
	cfg := config.Load()

	// ── Connect DB ────────────────────────────
	db := database.NewPostgres(cfg)
	defer db.Close()

	// ── Connect Redis ─────────────────────────
	rdb := cache.NewRedis(cfg)
	defer rdb.Close()

	// ── Wire Dependencies ─────────────────────
	// repository layer
	userRepo := repository.NewUserRepository(db)

	// service layer
	userSvc := service.NewUserService(userRepo, cfg)

	// handler layer
	authHandler := handler.NewAuthHandler(userSvc)
	userHandler := handler.NewUserHandler(userSvc)

	// ── Setup Router ──────────────────────────
	r := router.NewRouter(cfg, rdb, authHandler, userHandler)
	app := r.Setup()

	// ── Start Server ──────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.AppPort,
		Handler:      app,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// start in goroutine
	go func() {
		fmt.Printf("\n🚀 %s running on http://localhost:%s\n",
			cfg.AppName, cfg.AppPort)
		fmt.Println("─────────────────────────────────")
		fmt.Println("  POST   /api/v1/auth/register")
		fmt.Println("  POST   /api/v1/auth/login")
		fmt.Println("  GET    /api/v1/users/profile  🔒")
		fmt.Println("  PUT    /api/v1/users/profile  🔒")
		fmt.Println("  GET    /api/v1/admin/users    🔒👑")
		fmt.Println("  GET    /health")
		fmt.Println("─────────────────────────────────")

		if err := srv.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Fatal("server error:", err)
		}
	}()

	// ── Graceful Shutdown ─────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutdown signal received...")

	ctx, cancel := context.WithTimeout(
		context.Background(), 30*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("forced shutdown:", err)
	}

	log.Println("✅ server shutdown cleanly")
}
