package repository

import (
	"basic-service-for-training/internal/models"
	"errors"
	"sync"
)

type LogRepository struct {
	mu     sync.RWMutex
	logs   map[int]models.Log
	nextID int
}

func NewLogRepo() *LogRepository {
	return &LogRepository{
		logs:   make(map[int]models.Log),
		nextID: 1,
	}
}

func (r *LogRepository) Create(log models.Log) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	log.ID = r.nextID
	r.logs[log.ID] = log
	r.nextID++

	return log.ID
}

func (r *LogRepository) GetAll() []models.Log {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Log, 0, len(r.logs))
	for _, v := range r.logs {
		result = append(result, v)
	}
	return result
}

func (r *LogRepository) GetByID(id int) (models.Log, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	log, ok := r.logs[id]
	if !ok {
		return models.Log{}, errors.New("log entry not found")
	}
	return log, nil
}

func (r *LogRepository) Update(id int, log models.Log) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.logs[id]; !ok {
		return errors.New("log not found")
	}
	log.ID = id
	r.logs[id] = log
	return nil
}

func (r *LogRepository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.logs, id)
	return nil
}
