package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"fmt"
)

// LikeService - сервис для работы с лайками.
type LikeService struct {
	repo *repository.LikeRepo
}

// NewLikeService создает новый сервис лайков.
func NewLikeService(repo *repository.LikeRepo) *LikeService {
	return &LikeService{repo: repo}
}

// GetAll возвращает все лайки.
func (s *LikeService) GetAll() []models.Like {
	return s.repo.GetAll()
}

// GetByID возвращает лайк по ID.
func (s *LikeService) GetByID(id int) (models.Like, error) {
	like, exists := s.repo.GetByID(id)
	if !exists {
		return models.Like{}, fmt.Errorf("like with ID %d not found", id)
	}
	return like, nil
}

// Create создает новый лайк.
func (s *LikeService) Create(like models.Like) (models.Like, error) {
	if like.User == "" {
		return models.Like{}, fmt.Errorf("user is required")
	}
	if like.Target == "" {
		return models.Like{}, fmt.Errorf("target is required")
	}
	
	return s.repo.Create(like)
}

// Update обновляет лайк.
func (s *LikeService) Update(id int, like models.Like) (models.Like, error) {
	return s.repo.Update(id, like)
}

// Delete удаляет лайк.
func (s *LikeService) Delete(id int) error {
	return s.repo.Delete(id)
}
