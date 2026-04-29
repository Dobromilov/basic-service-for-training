package repository

import (
	"basic-service-for-training/internal/models"
	"fmt"
	"sync"
)

// LikeRepo - репозиторий для работы с лайками.
type LikeRepo struct {
	likes map[int]models.Like
	nextID int
	mu     sync.RWMutex
}

// NewLikeRepo создает новый репозиторий лайков.
func NewLikeRepo() *LikeRepo {
	return &LikeRepo{
		likes: make(map[int]models.Like),
		nextID: 1,
	}
}

// GetAll возвращает все лайки.
func (r *LikeRepo) GetAll() []models.Like {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	likes := make([]models.Like, 0, len(r.likes))
	for _, like := range r.likes {
		likes = append(likes, like)
	}
	return likes
}

// GetByID возвращает лайк по ID.
func (r *LikeRepo) GetByID(id int) (models.Like, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	like, exists := r.likes[id]
	return like, exists
}

// Create создает новый лайк.
func (r *LikeRepo) Create(like models.Like) (models.Like, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	like.ID = r.nextID
	r.nextID++
	r.likes[like.ID] = like
	
	return like, nil
}

// Update обновляет лайк.
func (r *LikeRepo) Update(id int, like models.Like) (models.Like, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.likes[id]; !exists {
		return models.Like{}, fmt.Errorf("like with ID %d not found", id)
	}
	
	like.ID = id
	r.likes[id] = like
	
	return like, nil
}

// Delete удаляет лайк.
func (r *LikeRepo) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if _, exists := r.likes[id]; !exists {
		return fmt.Errorf("like with ID %d not found", id)
	}
	
	delete(r.likes, id)
	return nil
}
