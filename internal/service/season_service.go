package service

import (
	"sort"
	"time"

	"leaderboard/internal/model"
	"leaderboard/pkg/idgen"
)

func (s *Service) CreateSeason(season model.Season) (*model.Season, error) {
	now := time.Now()
	season.ID = idgen.Hex()
	season.CreatedAt = now
	season.UpdatedAt = now
	season.DeriveStatus(now)
	if err := season.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateSeason(&season); err != nil {
		return nil, err
	}
	return &season, nil
}

func (s *Service) GetSeason(id string) (*model.Season, error) {
	return s.store.GetSeason(id)
}

func (s *Service) ListSeasons(page, size int) ([]*model.Season, int, error) {
	all := s.store.ListSeasons()
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.After(all[j].CreatedAt)
	})
	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []*model.Season{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (s *Service) UpdateSeason(id string, input model.Season) (*model.Season, error) {
	existing, err := s.store.GetSeason(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if !input.StartAt.IsZero() {
		existing.StartAt = input.StartAt
	}
	if !input.EndAt.IsZero() {
		existing.EndAt = input.EndAt
	}
	if input.Status != "" {
		existing.Status = input.Status
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateSeason(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteSeason(id string) error {
	for _, b := range s.store.ListBoards() {
		if b.SeasonID == id {
			return model.NewValidationError("season_id", "赛季下仍有榜单，无法删除")
		}
	}
	return s.store.DeleteSeason(id)
}
