package store

import "leaderboard/internal/model"

func (s *MemoryStore) CreateEntry(entry *model.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[entry.ID]; ok {
		return ErrConflict
	}
	s.entries[entry.ID] = entry
	return nil
}

func (s *MemoryStore) GetEntry(id string) (*model.Entry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return entry, nil
}

func (s *MemoryStore) ListEntries() []*model.Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Entry, 0, len(s.entries))
	for _, entry := range s.entries {
		if entry.Score <= 0 {
			continue
		}
		list = append(list, entry)
	}
	return list
}

func (s *MemoryStore) UpdateEntry(entry *model.Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[entry.ID]; !ok {
		return ErrNotFound
	}
	s.entries[entry.ID] = entry
	return nil
}

func (s *MemoryStore) DeleteEntry(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.entries[id]; !ok {
		return ErrNotFound
	}
	delete(s.entries, id)
	return nil
}
