package repository

import (
	"basic-service-for-training/internal/models"
	"errors"
	"sync"
)

type MemoryRepo struct {
	mu      sync.RWMutex
	Tickets map[int]models.Ticket
	nextID  int
}

func NewMemoryRepo() *MemoryRepo {
	repo := &MemoryRepo{
		Tickets: make(map[int]models.Ticket),
	}

	repo.seedData()
	return repo
}

func (m *MemoryRepo) seedData() {
	m.Tickets[1] = models.Ticket{
		ID:     1,
		Name:   "Алексей",
		Status: models.StatusDone,
	}
	m.Tickets[2] = models.Ticket{
		ID:     2,
		Name:   "Мария",
		Status: models.StatusNew,
	}
	m.nextID = 3
}

func (m *MemoryRepo) Create(rev models.Ticket) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	rev.ID = m.nextID
	m.Tickets[rev.ID] = rev
	m.nextID++

	return rev.ID
}

func (m *MemoryRepo) GetAll() []models.Ticket {
	m.mu.Lock()
	defer m.mu.Unlock()

	result := make([]models.Ticket, 0, len(m.Tickets))
	for _, v := range m.Tickets {
		result = append(result, v)
	}
	return result
}

func (m *MemoryRepo) GetByID(id int) (models.Ticket, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rev, ok := m.Tickets[id]
	if !ok {
		return models.Ticket{}, errors.New("Ticket not found")
	}
	return rev, nil
}

func (m *MemoryRepo) Delete(id int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Tickets, id)
}

func (m *MemoryRepo) UpdateStatus(id int, status models.Status) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	rev, ok := m.Tickets[id]
	if !ok {
		return errors.New("Ticket not found")
	}

	rev.Status = status
	m.Tickets[id] = rev
	return nil
}
