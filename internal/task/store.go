package task

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound = errors.New("task not found")
	ErrNoTitle  = errors.New("title is required")
)

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Task
	now    func() time.Time
}

func NewStore() *Store {
	return &Store{
		nextID: 1,
		items:  make(map[int]Task),
		now:    time.Now,
	}
}

func (s *Store) Create(req CreateRequest) (Task, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return Task{}, ErrNoTitle
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now().UTC()
	task := Task{
		ID:        s.nextID,
		Title:     title,
		Due:       strings.TrimSpace(req.Due),
		Done:      false,
		CreatedAt: now,
		UpdatedAt: now,
	}

	s.items[task.ID] = task
	s.nextID++

	return task, nil
}

func (s *Store) All() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]Task, 0, len(s.items))
	for _, task := range s.items {
		tasks = append(tasks, task)
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].ID < tasks[j].ID
	})

	return tasks
}

func (s *Store) Get(id int) (Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}

	return task, nil
}

func (s *Store) Update(id int, req UpdateRequest) (Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.items[id]
	if !ok {
		return Task{}, ErrNotFound
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return Task{}, ErrNoTitle
		}
		task.Title = title
	}

	if req.Due != nil {
		task.Due = strings.TrimSpace(*req.Due)
	}

	if req.Done != nil {
		task.Done = *req.Done
	}

	task.UpdatedAt = s.now().UTC()
	s.items[id] = task

	return task, nil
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
