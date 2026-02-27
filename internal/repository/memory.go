package repository

import (
	"basic-service-for-training/internal/models"
	"errors"
	"sync"
)

type MemoryRepo struct {
	mu      sync.RWMutex
	reviews map[int]models.Review
	nextID  int
}

func NewMemoryRepo() *MemoryRepo {
	repo := &MemoryRepo{
		reviews: make(map[int]models.Review),
	}

	repo.seedData()
	return repo
}

func (m *MemoryRepo) seedData() {
	m.reviews[1] = models.Review{
		ID:      1,
		Author:  "Алексей",
		Content: "Отличный сервис, мне очень понравилось!",
		Rating:  5,
	}
	m.reviews[2] = models.Review{
		ID:      2,
		Author:  "Мария",
		Content: "Быстрая доставка, но упаковка могла быть лучше.",
		Rating:  4,
	}
	m.nextID = 3
}

func (m *MemoryRepo) Create(rev models.Review) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	rev.ID = m.nextID
	m.reviews[rev.ID] = rev
	m.nextID++

	return rev.ID
}

func (m *MemoryRepo) GetAll() []models.Review {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]models.Review, 0, len(m.reviews))
	for _, v := range m.reviews {
		result = append(result, v)
	}
	return result
}

func (m *MemoryRepo) GetByID(id int) (models.Review, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rev, ok := m.reviews[id]
	if !ok {
		return models.Review{}, errors.New("review not found")
	}
	return rev, nil
}

func (m *MemoryRepo) Delete(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.reviews, id)
}
