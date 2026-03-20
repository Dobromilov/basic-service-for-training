package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"errors"
)

type Service struct {
	repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetList() []models.Task {
	return s.repo.GetAll()
}

func (s *Service) GetByID(id int) (models.Task, error) {
	return s.repo.GetByID(id)
}

func (s *Service) Create(task models.Task) (models.Task, error) {
	if task.Name == "" {
		return models.Task{}, errors.New("task name is required")
	}
	if task.Completed == "" {
		task.Completed = "False"
	}

	id := s.repo.Create(task)
	return s.repo.GetByID(id)
}

func (s *Service) Update(id int, task models.Task) (models.Task, error) {
	// Проверяем, существует ли задача
	existing, err := s.repo.GetByID(id)
	if err != nil {
		return models.Task{}, err
	}

	// Обновляем только если поля переданы
	if task.Name != "" {
		existing.Name = task.Name
	}
	if task.Completed != "" {
		existing.Completed = task.Completed
	}

	err = s.repo.Update(id, existing)
	if err != nil {
		return models.Task{}, err
	}

	return existing, nil
}

func (s *Service) Delete(id int) error {
	return s.repo.Delete(id)
}
