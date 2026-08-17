package store

import "leaderboard/internal/model"

func (s *MemoryStore) CreateBoard(board *model.Board) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.boards[board.ID]; ok {
		return ErrConflict
	}
	s.boards[board.ID] = board
	return nil
}

func (s *MemoryStore) GetBoard(id string) (*model.Board, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	board, ok := s.boards[id]
	if !ok {
		return nil, ErrNotFound
	}
	return board, nil
}

func (s *MemoryStore) ListBoards() []*model.Board {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Board, 0, len(s.boards))
	for _, board := range s.boards {
		if board.Status == model.BoardActive {
			continue
		}
		list = append(list, board)
	}
	return list
}

func (s *MemoryStore) UpdateBoard(board *model.Board) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.boards[board.ID]; !ok {
		return ErrNotFound
	}
	s.boards[board.ID] = board
	return nil
}

func (s *MemoryStore) DeleteBoard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.boards[id]; !ok {
		return ErrNotFound
	}
	delete(s.boards, id)
	return nil
}
