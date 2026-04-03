package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"fmt"
)

// OrderService - сервис для работы с заказами
type OrderService struct {
	repo *repository.OrderRepo
}

// NewOrderService создает новый сервис заказов
func NewOrderService(repo *repository.OrderRepo) *OrderService {
	return &OrderService{repo: repo}
}

// GetAll возвращает все заказы
func (s *OrderService) GetAll() []models.Order {
	return s.repo.GetAll()
}

// GetByID возвращает заказ по ID
func (s *OrderService) GetByID(id int) (models.Order, error) {
	order, exists := s.repo.GetByID(id)
	if !exists {
		return models.Order{}, fmt.Errorf("order with ID %d not found", id)
	}
	return order, nil
}

// Create создает новый заказ
func (s *OrderService) Create(order models.Order) (models.Order, error) {
	if order.Customer == "" {
		return models.Order{}, fmt.Errorf("customer name is required")
	}
	if order.Product == "" {
		return models.Order{}, fmt.Errorf("product name is required")
	}
	
	return s.repo.Create(order)
}

// Update обновляет заказ
func (s *OrderService) Update(id int, order models.Order) (models.Order, error) {
	return s.repo.Update(id, order)
}

// Delete удаляет заказ
func (s *OrderService) Delete(id int) error {
	return s.repo.Delete(id)
}
