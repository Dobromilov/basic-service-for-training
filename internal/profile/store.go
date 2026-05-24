package profile

import (
	"errors"
	"sort"
	"strings"
	"sync"
)

var (
	ErrNotFound = errors.New("profile not found")
	ErrNoName   = errors.New("name is required")
)

type Store struct {
	mu     sync.RWMutex
	nextID int
	items  map[int]Profile
}

func NewStore() *Store {
	return &Store{
		nextID: 1,
		items:  make(map[int]Profile),
	}
}

func (s *Store) Create(req CreateRequest) (Profile, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return Profile{}, ErrNoName
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	item := Profile{
		ID:    s.nextID,
		Name:  name,
		Phone: strings.TrimSpace(req.Phone),
	}
	s.items[item.ID] = item
	s.nextID++

	return item, nil
}

func (s *Store) All() []Profile {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]Profile, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].ID < items[j].ID
	})

	return items
}

func (s *Store) Get(id int) (Profile, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	item, ok := s.items[id]
	if !ok {
		return Profile{}, ErrNotFound
	}
	return item, nil
}

func (s *Store) Update(id int, req UpdateRequest) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, ok := s.items[id]
	if !ok {
		return Profile{}, ErrNotFound
	}

	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return Profile{}, ErrNoName
		}
		item.Name = name
	}
	if req.Phone != nil {
		item.Phone = strings.TrimSpace(*req.Phone)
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
