package service

// SeasonStats 赛季汇总统计结果。
type SeasonStats struct {
	SeasonID   string `json:"season_id"`
	BoardCount int    `json:"board_count"`
	EntryCount int    `json:"entry_count"`
	TotalScore int64  `json:"total_score"`
	TopPlayer  string `json:"top_player"`
	TopScore   int64  `json:"top_score"`
}

// SeasonStats 汇总指定赛季下所有榜单与条目的统计信息。
func (s *Service) SeasonStats(seasonID string) (*SeasonStats, error) {
	if _, err := s.store.GetSeason(seasonID); err != nil {
		return nil, err
	}
	boardIDs := make(map[string]bool)
	for _, b := range s.store.ListBoards() {
		if b.SeasonID == seasonID {
			boardIDs[b.ID] = true
		}
	}
	stats := &SeasonStats{SeasonID: seasonID, BoardCount: len(boardIDs)}
	for _, e := range s.store.ListEntries() {
		if !boardIDs[e.BoardID] {
			continue
		}
		stats.EntryCount++
		stats.TotalScore += e.Score
		if stats.EntryCount == 1 || e.Score > stats.TopScore {
			stats.TopScore = e.Score
			stats.TopPlayer = e.Player
		}
	}
	return stats, nil
}
