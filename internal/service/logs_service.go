package service

import (
	"basic-service-for-training/internal/models"
	"basic-service-for-training/internal/repository"
	"errors"
)

type LogService struct {
	repo *repository.LogRepository
}

func NewLogService(repo *repository.LogRepository) *LogService {
	return &LogService{repo: repo}
}

func (s *LogService) UpdateLog(id int, log models.Log) error {
	return s.repo.Update(id, log)
}

func (s *LogService) DeleteLog(id int) error {
	return s.repo.Delete(id)
}

func (s *LogService) CreateLog(log models.Log) (models.Log, error) {
	if log.Name == "" {
		return models.Log{}, errors.New("log message (name) is required")
	}
	if log.Level == "" {
		log.Level = "info"
	}

	id := s.repo.Create(log)
	return s.repo.GetByID(id)
}

func (s *LogService) GetList() []models.Log {
	return s.repo.GetAll()
}
