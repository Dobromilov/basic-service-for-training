package grpcserver

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/service"
	"basic-service-for-training/proto/orders/v1"
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
)

type OrdersServer struct {
	orderv1.UnimplementedOrdersServiceServer
	orderService *service.OrderService
}

func NewOrdersServer(orderService *service.OrderService) *OrdersServer {
	return &OrdersServer{
		orderService: orderService,
	}
}

func (s *OrdersServer) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.OrderResponse, error) {
	order, err := s.orderService.GetByID(int(req.GetId()))
	if err != nil {
		return nil, fmt.Errorf("order not found: %w", err)
	}

	return &orderv1.OrderResponse{
		Order: modelToProto(order),
	}, nil
}

func (s *OrdersServer) GetAllOrders(ctx context.Context, req *orderv1.GetAllOrdersRequest) (*orderv1.OrdersListResponse, error) {
	orders := s.orderService.GetAll()
	protoOrders := make([]*orderv1.Order, 0, len(orders))

	for _, order := range orders {
		protoOrders = append(protoOrders, modelToProto(order))
	}

	return &orderv1.OrdersListResponse{
		Orders: protoOrders,
	}, nil
}

func (s *OrdersServer) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.OrderResponse, error) {
	order := models.Order{
		Customer: req.GetCustomer(),
		Product:  req.GetProduct(),
		Quantity: int(req.GetQuantity()),
		Priority: int(req.GetPriority()),
	}

	createdOrder, err := s.orderService.Create(order)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	return &orderv1.OrderResponse{
		Order: modelToProto(createdOrder),
	}, nil
}

func (s *OrdersServer) UpdateOrder(ctx context.Context, req *orderv1.UpdateOrderRequest) (*orderv1.OrderResponse, error) {
	order := models.Order{
		Customer: req.GetCustomer(),
		Product:  req.GetProduct(),
		Quantity: int(req.GetQuantity()),
		Priority: int(req.GetPriority()),
	}

	updatedOrder, err := s.orderService.Update(int(req.GetId()), order)
	if err != nil {
		return nil, fmt.Errorf("failed to update order: %w", err)
	}

	return &orderv1.OrderResponse{
		Order: modelToProto(updatedOrder),
	}, nil
}

func (s *OrdersServer) DeleteOrder(ctx context.Context, req *orderv1.DeleteOrderRequest) (*orderv1.OrdersListResponse, error) {
	err := s.orderService.Delete(int(req.GetId()))
	if err != nil {
		return nil, fmt.Errorf("failed to delete order: %w", err)
	}

	orders := s.orderService.GetAll()
	protoOrders := make([]*orderv1.Order, 0, len(orders))

	for _, order := range orders {
		protoOrders = append(protoOrders, modelToProto(order))
	}

	return &orderv1.OrdersListResponse{
		Orders: protoOrders,
	}, nil
}

func (s *OrdersServer) Subscribe(req *orderv1.SubscribeRequest, stream grpc.ServerStreamingServer[orderv1.OrderUpdate]) error {
	intervalMs := req.GetIntervalMs()
	if intervalMs <= 0 {
		intervalMs = 1000
	}

	interval := time.Duration(intervalMs) * time.Millisecond
	ctx := stream.Context()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	sequence := int64(0)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			orders := s.orderService.GetAll()
			for _, order := range orders {
				update := &orderv1.OrderUpdate{
					Order:     modelToProto(order),
					Action:    "snapshot",
					Timestamp: time.Now().UnixMilli(),
				}
				if err := stream.Send(update); err != nil {
					return fmt.Errorf("failed to send update: %w", err)
				}
				sequence++
			}
		}
	}
}

func modelToProto(order models.Order) *orderv1.Order {
	return &orderv1.Order{
		Id:       int32(order.ID),
		Customer: order.Customer,
		Product:  order.Product,
		Quantity: int32(order.Quantity),
		Priority: int32(order.Priority),
	}
}
