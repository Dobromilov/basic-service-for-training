package main

import (
	"basic-service-for-training/internal/config"
	"basic-service-for-training/internal/handler"
	"basic-service-for-training/internal/handler/graph"
	"basic-service-for-training/internal/repository"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/pkg/logger"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	gqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/go-chi/chi/v5"
)

func main() {
	cfg := config.Load()

	l := logger.New(cfg.LogLevel)

	repo := repository.NewRepo()
	logService := service.NewService(repo)
	h := handler.NewHandler(logService)

	router := h.InitRoutes()

	// Инициализация GraphQL
	resolver := graph.NewResolver(*logService)
	gqlServer := gqlhandler.NewDefaultServer(
		graph.NewExecutableSchema(graph.Config{Resolvers: resolver}),
	)

	// Добавляем GraphQL маршрут
	if chiRouter, ok := router.(*chi.Mux); ok {
		chiRouter.Handle("/graphql", gqlServer)
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	go func() {
		l.Info("Logs Service started on port", cfg.Port)
		l.Info("GraphQL endpoint available at /graphql")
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
