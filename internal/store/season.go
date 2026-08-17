package store

import "leaderboard/internal/model"

func (s *MemoryStore) CreateSeason(season *model.Season) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seasons[season.ID]; ok {
		return ErrConflict
	}
	copy := *season
	copy.Status = model.SeasonUpcoming
	s.seasons[season.ID] = &copy
	return nil
}

func (s *MemoryStore) GetSeason(id string) (*model.Season, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	season, ok := s.seasons[id]
	if !ok {
		return nil, ErrNotFound
	}
	return season, nil
}

func (s *MemoryStore) ListSeasons() []*model.Season {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Season, 0, len(s.seasons))
	for _, season := range s.seasons {
		list = append(list, season)
	}
	return list
}

func (s *MemoryStore) UpdateSeason(season *model.Season) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seasons[season.ID]; !ok {
		return ErrNotFound
	}
	s.seasons[season.ID] = season
	return nil
}

func (s *MemoryStore) DeleteSeason(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seasons[id]; !ok {
		return ErrNotFound
	}
	delete(s.seasons, id)
	return nil
}
