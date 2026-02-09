package store

import (
	"locker-system/internal/model"
	"sync"
)

type MemoryStore struct {
	lockers     map[string]*model.Locker
	accessCodes map[string]*model.AccessCode
	mu          sync.Mutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		lockers:     make(map[string]*model.Locker),
		accessCodes: make(map[string]*model.AccessCode),
	}
}

func (s *MemoryStore) AddLocker(locker *model.Locker) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lockers[locker.ID] = locker
}

func (s *MemoryStore) GetAvailableLocket(size model.LockerSize) *model.Locker {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, locker := range s.lockers {
		if locker.IsAvailable() && locker.Size >= size {
			return locker
		}
	}
	return nil
}

func (s *MemoryStore) SaveAccessCode(code *model.AccessCode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.accessCodes[code.Code] = code
}

func (s *MemoryStore) GetAccessCode(code string) *model.AccessCode {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.accessCodes[code]
}

func (s *MemoryStore) GetLockerByID(id string) *model.Locker {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lockers[id]
}
