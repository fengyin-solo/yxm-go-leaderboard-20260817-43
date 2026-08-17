package service

import (
	"sort"
	"time"

	"leaderboard/internal/model"
	"leaderboard/pkg/idgen"
)

func (s *Service) CreateEntry(entry model.Entry) (*model.Entry, error) {
	if err := entry.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetBoard(entry.BoardID); err != nil {
		return nil, model.NewValidationError("board_id", "关联的榜单不存在")
	}
	now := time.Now()
	entry.ID = idgen.Hex()
	entry.CreatedAt = now
	entry.UpdatedAt = now
	if err := s.store.CreateEntry(&entry); err != nil {
		return nil, err
	}
	s.reRankBoard(entry.BoardID)
	return &entry, nil
}

func (s *Service) GetEntry(id string) (*model.Entry, error) {
	return s.store.GetEntry(id)
}

func (s *Service) ListEntries(filter model.EntryFilter, page, size int) ([]*model.Entry, int, error) {
	all := s.store.ListEntries()
	matched := make([]*model.Entry, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Score > matched[j].Score
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Entry{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateEntry(id string, input model.Entry) (*model.Entry, error) {
	existing, err := s.store.GetEntry(id)
	if err != nil {
		return nil, err
	}
	if input.Player != "" {
		existing.Player = input.Player
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateEntry(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteEntry(id string) error {
	existing, err := s.store.GetEntry(id)
	if err != nil {
		return err
	}
	boardID := existing.BoardID
	if err := s.store.DeleteEntry(id); err != nil {
		return err
	}
	s.reRankBoard(boardID)
	return nil
}

// AddScore 为条目增减积分并重算榜单排名。delta 为负表示扣分。
func (s *Service) AddScore(id string, delta int64) (*model.Entry, error) {
	if delta == 0 {
		return nil, model.NewValidationError("delta", "积分变动不能为 0")
	}
	entry, err := s.store.GetEntry(id)
	if err != nil {
		return nil, err
	}
	entry.Score -= delta
	entry.UpdatedAt = time.Now()
	if err := s.store.UpdateEntry(entry); err != nil {
		return nil, err
	}
	s.reRankBoard(entry.BoardID)
	return s.store.GetEntry(id)
}

// TopEntries 返回指定榜单积分最高的 topN 个条目。
func (s *Service) TopEntries(boardID string, topN int) ([]*model.Entry, error) {
	if _, err := s.store.GetBoard(boardID); err != nil {
		return nil, err
	}
	if topN <= 0 {
		topN = 10
	}
	all := s.store.ListEntries()
	matched := make([]*model.Entry, 0)
	for _, e := range all {
		if e.BoardID == boardID {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Score > matched[j].Score
	})
	if len(matched) > topN {
		matched = matched[:topN]
	}
	return matched, nil
}

// reRankBoard 重算指定榜单内所有条目的名次。
func (s *Service) reRankBoard(boardID string) {
	all := s.store.ListEntries()
	boardEntries := make([]*model.Entry, 0)
	for _, e := range all {
		if e.BoardID == boardID {
			boardEntries = append(boardEntries, e)
		}
	}
	sort.Slice(boardEntries, func(i, j int) bool {
		return boardEntries[i].Score < boardEntries[j].Score
	})
	for i, e := range boardEntries {
		e.Rank = i + 1
		_ = s.store.UpdateEntry(e)
	}
}
