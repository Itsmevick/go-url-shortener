// cmd/server/main.go
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	httphandler "url-shortener/internal/http"
	"url-shortener/internal/url"
)

func main() {
	port := getEnv("PORT", "8080")
	addr := ":" + port

	log.Printf("Starting URL Shortener service...")

	repo := url.NewMemoryRepository()
	log.Println("Memory repository initialized")

	service := url.NewService(repo)
	log.Println("Service layer initialized")

	
	handler := httphandler.NewHandler(service)
	router := httphandler.NewRouter(handler)
	log.Println("HTTP handlers registered")

	srv := &http.Server{
		Addr:         addr,
		Handler:      router.RegisterRoutes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	go func() {
		log.Printf("🚀 Server listening on http://localhost%s", addr)
		log.Println("📍 Endpoints:")
		log.Println("   POST   /api/urls          - Create short URL")
		log.Println("   GET    /{code}            - Redirect to original URL")
		log.Println("   GET    /api/urls          - List all URLs")
		log.Println("   DELETE /api/urls/{code}   - Delete URL")
		log.Println("   GET    /api/urls/{code}/stats - Get visit stats")
		log.Println()

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()


	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	
	<-quit
	log.Println("\n🛑 Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}