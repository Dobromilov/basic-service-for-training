package main

import (
	"basic-service-for-training/internal/config"
	"basic-service-for-training/internal/grpcserver"
	"basic-service-for-training/internal/repository"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/pkg/logger"
	"basic-service-for-training/proto/orders/v1"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

func main() {
	cfg := config.Load()

	l := logger.New(cfg.LogLevel)

	// Создаем репозиторий и сервис
	orderRepo := repository.NewOrderRepo()
	orderService := service.NewOrderService(orderRepo)

	// Создаем gRPC сервер
	grpcServer := grpc.NewServer()
	ordersServer := grpcserver.NewOrdersServer(orderService)
	orderv1.RegisterOrdersServiceServer(grpcServer, ordersServer)

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		l.Error("Failed to listen:", err)
		os.Exit(1)
	}

	go func() {
		l.Info(fmt.Sprintf("gRPC Orders Service started on port %s", cfg.Port))
		if err := grpcServer.Serve(lis); err != nil {
			l.Error("gRPC server failed:", err)
		}
	}()

	// Ожидание сигнала для graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	l.Info("Shutting down gRPC server...")
	grpcServer.GracefulStop()

	l.Info("Server exited")
}
