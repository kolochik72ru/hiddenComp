package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hiddencomp/internal/service"
)

func main() {
	// Инициализация сервиса
	svc := service.New()

	// Запуск воркера
	svc.StartWorker()

	// HTTP маршрутизация
	mux := http.NewServeMux()
	mux.HandleFunc("/check", svc.HandleCheck)
	mux.HandleFunc("/report", svc.HandleReport)
	mux.HandleFunc("/admin/stop", svc.HandleAdminStop)
	mux.HandleFunc("/admin/start", svc.HandleAdminStart)
	mux.HandleFunc("/admin/cleanup", svc.HandleCleanup)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Запуск сервера в отдельной горутине
	go func() {
		log.Println("Server is running on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Graceful shutdown через Ctrl+C или SIGTERM
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server shutdown failed: %v", err)
	}

	log.Println("Stopping worker...")
	svc.Shutdown()
	log.Println("Shutdown complete.")
}
