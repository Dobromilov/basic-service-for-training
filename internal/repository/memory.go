package repository

import (
	"basic-service-for-training/internal/models"
	"errors"
	"sync"
)

type Repository struct {
	mu     sync.RWMutex
	tasks  map[int]models.Task
	nextID int
}

func NewRepo() *Repository {
	return &Repository{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

func (r *Repository) Create(task models.Task) int {
	r.mu.Lock()
	defer r.mu.Unlock()

	task.ID = r.nextID
	r.tasks[task.ID] = task
	r.nextID++

	return task.ID
}

func (r *Repository) GetAll() []models.Task {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]models.Task, 0, len(r.tasks))
	for _, v := range r.tasks {
		result = append(result, v)
	}
	return result
}

func (r *Repository) GetByID(id int) (models.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	task, ok := r.tasks[id]
	if !ok {
		return models.Task{}, errors.New("task not found")
	}
	return task, nil
}

func (r *Repository) Update(id int, task models.Task) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.tasks[id]; !ok {
		return errors.New("task not found")
	}
	task.ID = id
	r.tasks[id] = task
	return nil
}

func (r *Repository) Delete(id int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.tasks, id)
	return nil
}
