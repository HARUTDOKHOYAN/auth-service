package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/aircase/auth-service/docs"
	"github.com/aircase/auth-service/internal/config"
	"github.com/aircase/auth-service/internal/db"
	"github.com/aircase/auth-service/internal/handler"
	"github.com/aircase/auth-service/internal/repository"
	"github.com/aircase/auth-service/internal/router"
	"github.com/aircase/auth-service/internal/service"
)

// @title           AirCase Auth Service
// @version         1.0
// @description     Registration, login, and JWT issuance/introspection.

// @contact.name   API Support
// @contact.email  harutyun.dokhoyan@picsart.com

// @license.name  MIT

// @host      localhost:8081
// @BasePath  /

// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Type "Bearer" followed by a space and your JWT, e.g. "Bearer eyJhbGci...".

func main() {
	cfg := config.Load()

	// Connect to MongoDB.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	client, err := db.Connect(ctx, cfg)
	cancel()
	if err != nil {
		log.Fatalf("mongo: %v", err)
	}
	defer func() {
		if err := client.Disconnect(context.Background()); err != nil {
			log.Printf("mongo disconnect: %v", err)
		}
	}()
	log.Printf("connected to MongoDB database %q", cfg.MongoDB)

	// Build the dependency graph: repository -> service -> handler.
	initCtx, initCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer initCancel()
	userRepo, err := repository.NewUserRepository(initCtx, client.Database(cfg.MongoDB))
	if err != nil {
		log.Fatalf("repository: %v", err)
	}
	authSvc := service.NewAuthService(userRepo, cfg)
	authHandler := handler.NewAuthHandler(authSvc)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(cfg, authHandler),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start the server in a goroutine so it doesn't block graceful shutdown.
	go func() {
		log.Printf("auth-service listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for an interrupt signal to gracefully shut down the server.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}

	log.Println("server stopped")
}
