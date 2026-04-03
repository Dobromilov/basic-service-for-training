package main

import (
	"basic-service-for-training/internal/config"
	"basic-service-for-training/internal/handler"
	"basic-service-for-training/internal/repository"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/pkg/logger"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.Load()

	l := logger.New(cfg.LogLevel)

	repo := repository.NewRepo()
	logService := service.NewService(repo)
	h := handler.NewHandler(logService)

	// Create and start signaling hub
	hub := handler.NewSignalingHub()
	go hub.Run()

	router := h.InitRoutes(hub)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	go func() {
		l.Info("WebRTC Signaling Service started on port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error("Server failed:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		l.Error("Server forced to shutdown:", err)
	}

	l.Info("Server exited")
}
