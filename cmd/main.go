package main

import (
	"basic-service-for-training/internal/config"
	"basic-service-for-training/internal/grpcserver"
	"basic-service-for-training/internal/handler"
	"basic-service-for-training/internal/repository"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/pkg/logger"
	"basic-service-for-training/proto/orders/v1"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()
	l := logger.New(cfg.LogLevel)

	orderRepo := repository.NewOrderRepo()
	orderService := service.NewOrderService(orderRepo)

	grpcServer := grpc.NewServer()
	ordersServer := grpcserver.NewOrdersServer(orderService)
	orderv1.RegisterOrdersServiceServer(grpcServer, ordersServer)

	grpcLis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		l.Error("Failed to listen for gRPC:", err)
		os.Exit(1)
	}

	go func() {
		l.Info(fmt.Sprintf("gRPC Orders Service started on port %s", cfg.Port))
		if err := grpcServer.Serve(grpcLis); err != nil {
			l.Error("gRPC server failed:", err)
		}
	}()

	orderHandler := handler.NewOrderHandler(orderService)
	mux := http.NewServeMux()
	orderHandler.RegisterRoutes(mux)

	httpServer := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: mux,
	}

	go func() {
		l.Info(fmt.Sprintf("HTTP REST Service started on port %s", cfg.HTTPPort))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			l.Error("HTTP server failed:", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("Shutting down servers...")
	httpServer.Close()
	grpcServer.GracefulStop()

	l.Info("Servers exited")
}
