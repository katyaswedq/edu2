// @title Lists API
// @version 1.0.0
// @description REST API для управления списками и задачами

// @host localhost:8080
// @BasePath /

// @schemes http
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"EDU2/internal/config"
	"EDU2/internal/database"
	httphandlers "EDU2/internal/http"
	"EDU2/internal/service"
	"EDU2/internal/storage/postgres"
)

func main() {
	cfg := config.Load()
	
	ctx := context.Background()
	
	log.Println("Connecting to database...")
	pool, err := database.NewPool(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()
	log.Println("Connected to database")
	
	listRepo := postgres.NewListRepo(pool)
	taskRepo := postgres.NewTaskRepo(pool)
	
	listSvc := service.NewListService(listRepo)
	taskSvc := service.NewTaskService(taskRepo, listRepo)
	
	router := httphandlers.NewRouter(listSvc, taskSvc)
	
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	go func() {
		log.Printf("Starting server on port %s...", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server stopped")
}