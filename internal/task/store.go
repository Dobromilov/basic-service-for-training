package task

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

var (
	ErrNotFound = errors.New("task not found")
	ErrNoTitle  = errors.New("title is required")
)

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Task
}

func NewStore() *Store {
	return &Store{
		nextID: 1,
		items:  make(map[int]Task),
	}
}

func (s *Store) Create(req CreateRequest) (Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return Task{}, ErrNoTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	item := Task{
		ID:    s.nextID,
		Title: title,
		Due:   strings.TrimSpace(req.Due),
	}
	s.items[item.ID] = item
	s.nextID++

	return item, nil
}

func (s *Store) All() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]Task, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})
	return items
}

func (s *Store) Get(id int) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	return item, nil
}

func (s *Store) Update(id int, req UpdateRequest) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return Task{}, ErrNoTitle
		}
		item.Title = title
	}
	if req.Due != nil {
		item.Due = strings.TrimSpace(*req.Due)
	}
	s.items[id] = item
	return item, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}
