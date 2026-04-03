package repository

import (
	"basic-service-for-training/internal/models"
	"fmt"
	"sync"
)

// OrderRepo - репозиторий для работы с заказами
type OrderRepo struct {
	orders map[int]models.Order
	nextID int
	mu     sync.RWMutex
}

// NewOrderRepo создает новый репозиторий заказов
func NewOrderRepo() *OrderRepo {
	return &OrderRepo{
		orders: make(map[int]models.Order),
		nextID: 1,
	}
}

// GetAll возвращает все заказы
func (r *OrderRepo) GetAll() []models.Order {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	orders := make([]models.Order, 0, len(r.orders))
	for _, order := range r.orders {
		orders = append(orders, order)
	}
	return orders
}

// GetByID возвращает заказ по ID
func (r *OrderRepo) GetByID(id int) (models.Order, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	order, exists := r.orders[id]
	return order, exists
}

// Create создает новый заказ
func (r *OrderRepo) Create(order models.Order) (models.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	order.ID = r.nextID
	r.nextID++
	r.orders[order.ID] = order
	
	return order, nil
}

// Update обновляет заказ
func (r *OrderRepo) Update(id int, order models.Order) (models.Order, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.orders[id]; !exists {
		return models.Order{}, fmt.Errorf("order with ID %d not found", id)
	}
	
	order.ID = id
	r.orders[id] = order
	
	return order, nil
}

// Delete удаляет заказ
func (r *OrderRepo) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.orders[id]; !exists {
		return fmt.Errorf("order with ID %d not found", id)
	}
	
	delete(r.orders, id)
	return nil
}
