package service

import (
	"sort"
	"time"

	"leaderboard/internal/model"
	"leaderboard/pkg/idgen"
)

func (s *Service) CreateBoard(board model.Board) (*model.Board, error) {
	if err := board.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetSeason(board.SeasonID); err != nil {
		return nil, model.NewValidationError("season_id", "关联的赛季不存在")
	}
	now := time.Now()
	board.ID = idgen.Hex()
	board.CreatedAt = now
	board.UpdatedAt = now
	if err := s.store.CreateBoard(&board); err != nil {
		return nil, err
	}
	return &board, nil
}

func (s *Service) GetBoard(id string) (*model.Board, error) {
	return s.store.GetBoard(id)
}

func (s *Service) ListBoards(filter model.BoardFilter, page, size int) ([]*model.Board, int, error) {
	all := s.store.ListBoards()
	matched := make([]*model.Board, 0, len(all))
	for _, b := range all {
		if filter.Match(b) {
			matched = append(matched, b)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Board{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateBoard(id string, input model.Board) (*model.Board, error) {
	existing, err := s.store.GetBoard(id)
	if err != nil {
		return nil, err
	}
	if input.Name != "" {
		existing.Name = input.Name
	}
	if input.Type != "" {
		existing.Type = input.Type
	}
	if input.Status != "" {
		existing.Status = input.Status
	}
	if input.SeasonID != "" {
		if _, err := s.store.GetSeason(input.SeasonID); err != nil {
			return nil, model.NewValidationError("season_id", "关联的赛季不存在")
		}
		existing.SeasonID = input.SeasonID
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateBoard(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteBoard(id string) error {
	for _, e := range s.store.ListEntries() {
		if e.BoardID == id {
			return model.NewValidationError("board_id", "榜单下仍有参赛条目，无法删除")
		}
	}
	return s.store.DeleteBoard(id)
}
