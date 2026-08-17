package store

import (
	"testing"
	"time"

	"leaderboard/internal/model"
)

func newSeason() *model.Season {
	return &model.Season{
		ID:        "s1",
		Name:      "2026 春季赛",
		StartAt:   time.Now().Add(-24 * time.Hour),
		EndAt:     time.Now().Add(24 * time.Hour),
		Status:    model.SeasonActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func newBoard() *model.Board {
	return &model.Board{
		ID:        "b1",
		SeasonID:  "s1",
		Name:      "个人积分榜",
		Type:      model.BoardTypeIndividual,
		Status:    model.BoardActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func newEntry() *model.Entry {
	return &model.Entry{
		ID:        "e1",
		BoardID:   "b1",
		Player:    "Alice",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

func TestSeasonCRUD(t *testing.T) {
	s := NewMemoryStore()
	season := newSeason()

	if err := s.CreateSeason(season); err != nil {
		t.Fatalf("CreateSeason 失败: %v", err)
	}
	if err := s.CreateSeason(season); err != ErrConflict {
		t.Fatalf("重复创建应返回 ErrConflict，实际: %v", err)
	}
	got, err := s.GetSeason("s1")
	if err != nil {
		t.Fatalf("GetSeason 失败: %v", err)
	}
	if got.Name != "2026 春季赛" {
		t.Fatalf("Name 不匹配: %s", got.Name)
	}
	if _, err := s.GetSeason("missing"); err != ErrNotFound {
		t.Fatalf("查询不存在记录应返回 ErrNotFound，实际: %v", err)
	}

	season.Name = "改名"
	if err := s.UpdateSeason(season); err != nil {
		t.Fatalf("UpdateSeason 失败: %v", err)
	}
	if len(s.ListSeasons()) != 1 {
		t.Fatalf("ListSeasons 数量应为 1")
	}
	if err := s.UpdateSeason(&model.Season{ID: "missing"}); err != ErrNotFound {
		t.Fatalf("更新不存在记录应返回 ErrNotFound，实际: %v", err)
	}

	if err := s.DeleteSeason("s1"); err != nil {
		t.Fatalf("DeleteSeason 失败: %v", err)
	}
	if _, err := s.GetSeason("s1"); err != ErrNotFound {
		t.Fatalf("删除后应返回 ErrNotFound")
	}
	if err := s.DeleteSeason("s1"); err != ErrNotFound {
		t.Fatalf("删除不存在记录应返回 ErrNotFound，实际: %v", err)
	}
}

func TestBoardCRUD(t *testing.T) {
	s := NewMemoryStore()
	board := newBoard()

	if err := s.CreateBoard(board); err != nil {
		t.Fatalf("CreateBoard 失败: %v", err)
	}
	if _, err := s.GetBoard("b1"); err != nil {
		t.Fatalf("GetBoard 失败: %v", err)
	}
	if len(s.ListBoards()) != 1 {
		t.Fatalf("ListBoards 数量应为 1")
	}
	board.Status = model.BoardArchived
	if err := s.UpdateBoard(board); err != nil {
		t.Fatalf("UpdateBoard 失败: %v", err)
	}
	if err := s.DeleteBoard("b1"); err != nil {
		t.Fatalf("DeleteBoard 失败: %v", err)
	}
	if _, err := s.GetBoard("b1"); err != ErrNotFound {
		t.Fatalf("删除后应返回 ErrNotFound")
	}
}

func TestEntryCRUD(t *testing.T) {
	s := NewMemoryStore()
	entry := newEntry()

	if err := s.CreateEntry(entry); err != nil {
		t.Fatalf("CreateEntry 失败: %v", err)
	}
	if err := s.CreateEntry(entry); err != ErrConflict {
		t.Fatalf("重复创建应返回 ErrConflict，实际: %v", err)
	}
	if _, err := s.GetEntry("e1"); err != nil {
		t.Fatalf("GetEntry 失败: %v", err)
	}
	if len(s.ListEntries()) != 1 {
		t.Fatalf("ListEntries 数量应为 1")
	}
	entry.Score = 100
	if err := s.UpdateEntry(entry); err != nil {
		t.Fatalf("UpdateEntry 失败: %v", err)
	}
	if err := s.DeleteEntry("e1"); err != nil {
		t.Fatalf("DeleteEntry 失败: %v", err)
	}
	if _, err := s.GetEntry("e1"); err != ErrNotFound {
		t.Fatalf("删除后应返回 ErrNotFound")
	}
}
