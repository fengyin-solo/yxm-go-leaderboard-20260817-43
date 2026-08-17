package service

import (
	"testing"
	"time"

	"leaderboard/internal/config"
	"leaderboard/internal/model"
	"leaderboard/internal/store"
	"leaderboard/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100, TopN: 10}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func mustCreateSeason(t *testing.T, s *Service, name string) *model.Season {
	t.Helper()
	season, err := s.CreateSeason(model.Season{
		Name:    name,
		StartAt: time.Now().Add(-24 * time.Hour),
		EndAt:   time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("创建赛季失败: %v", err)
	}
	return season
}

func mustCreateBoard(t *testing.T, s *Service, seasonID, name string) *model.Board {
	t.Helper()
	board, err := s.CreateBoard(model.Board{
		SeasonID: seasonID,
		Name:     name,
		Type:     model.BoardTypeIndividual,
	})
	if err != nil {
		t.Fatalf("创建榜单失败: %v", err)
	}
	return board
}

func mustCreateEntry(t *testing.T, s *Service, boardID, player string) *model.Entry {
	t.Helper()
	entry, err := s.CreateEntry(model.Entry{BoardID: boardID, Player: player})
	if err != nil {
		t.Fatalf("创建条目失败: %v", err)
	}
	return entry
}

func TestCreateSeasonValidatesTimeRange(t *testing.T) {
	s := newTestService()
	_, err := s.CreateSeason(model.Season{
		Name:    "非法赛季",
		StartAt: time.Now(),
		EndAt:   time.Now().Add(-time.Hour),
	})
	if err == nil {
		t.Fatal("结束时间早于开始时间应返回错误")
	}
	if !model.IsValidationError(err) {
		t.Fatalf("应为校验错误，实际: %v", err)
	}
}

func TestCreateBoardRequiresExistingSeason(t *testing.T) {
	s := newTestService()
	_, err := s.CreateBoard(model.Board{SeasonID: "missing", Name: "孤儿榜单"})
	if err == nil {
		t.Fatal("关联不存在的赛季应返回错误")
	}
}

func TestCreateEntryRequiresExistingBoard(t *testing.T) {
	s := newTestService()
	_, err := s.CreateEntry(model.Entry{BoardID: "missing", Player: "Alice"})
	if err == nil {
		t.Fatal("关联不存在的榜单应返回错误")
	}
}

func TestAddScoreAndRanking(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "2026 春季赛")
	board := mustCreateBoard(t, s, season.ID, "个人积分榜")

	a := mustCreateEntry(t, s, board.ID, "Alice")
	b := mustCreateEntry(t, s, board.ID, "Bob")
	c := mustCreateEntry(t, s, board.ID, "Carol")

	if _, err := s.AddScore(a.ID, 30); err != nil {
		t.Fatalf("Alice 加分失败: %v", err)
	}
	if _, err := s.AddScore(b.ID, 100); err != nil {
		t.Fatalf("Bob 加分失败: %v", err)
	}
	if _, err := s.AddScore(c.ID, 50); err != nil {
		t.Fatalf("Carol 加分失败: %v", err)
	}

	gotA, _ := s.GetEntry(a.ID)
	gotB, _ := s.GetEntry(b.ID)
	gotC, _ := s.GetEntry(c.ID)

	if gotB.Score != 100 || gotB.Rank != 1 {
		t.Fatalf("Bob 应为第 1 名(100 分)，实际 score=%d rank=%d", gotB.Score, gotB.Rank)
	}
	if gotC.Score != 50 || gotC.Rank != 2 {
		t.Fatalf("Carol 应为第 2 名(50 分)，实际 score=%d rank=%d", gotC.Score, gotC.Rank)
	}
	if gotA.Score != 30 || gotA.Rank != 3 {
		t.Fatalf("Alice 应为第 3 名(30 分)，实际 score=%d rank=%d", gotA.Score, gotA.Rank)
	}

	// 扣分后名次应变化
	if _, err := s.AddScore(b.ID, -80); err != nil {
		t.Fatalf("Bob 扣分失败: %v", err)
	}
	gotB, _ = s.GetEntry(b.ID)
	gotC, _ = s.GetEntry(c.ID)
	if gotB.Score != 20 || gotB.Rank != 3 {
		t.Fatalf("Bob 扣分后应为第 3 名(20 分)，实际 score=%d rank=%d", gotB.Score, gotB.Rank)
	}
	if gotC.Score != 50 || gotC.Rank != 1 {
		t.Fatalf("Carol 应升至第 1 名，实际 rank=%d", gotC.Rank)
	}
}

func TestAddScoreRejectsZero(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "赛季")
	board := mustCreateBoard(t, s, season.ID, "榜单")
	entry := mustCreateEntry(t, s, board.ID, "Alice")

	if _, err := s.AddScore(entry.ID, 0); err == nil {
		t.Fatal("积分变动为 0 应返回错误")
	}
}

func TestTopEntries(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "赛季")
	board := mustCreateBoard(t, s, season.ID, "榜单")

	e1 := mustCreateEntry(t, s, board.ID, "A")
	e2 := mustCreateEntry(t, s, board.ID, "B")
	e3 := mustCreateEntry(t, s, board.ID, "C")
	_, _ = s.AddScore(e1.ID, 10)
	_, _ = s.AddScore(e2.ID, 60)
	_, _ = s.AddScore(e3.ID, 30)

	top, err := s.TopEntries(board.ID, 2)
	if err != nil {
		t.Fatalf("TopEntries 失败: %v", err)
	}
	if len(top) != 2 {
		t.Fatalf("应返回 2 条，实际 %d", len(top))
	}
	if top[0].Player != "B" || top[1].Player != "C" {
		t.Fatalf("TOP 顺序错误: %s, %s", top[0].Player, top[1].Player)
	}
}

func TestSeasonStats(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "赛季")
	board := mustCreateBoard(t, s, season.ID, "榜单")
	e1 := mustCreateEntry(t, s, board.ID, "A")
	e2 := mustCreateEntry(t, s, board.ID, "B")
	_, _ = s.AddScore(e1.ID, 40)
	_, _ = s.AddScore(e2.ID, 70)

	stats, err := s.SeasonStats(season.ID)
	if err != nil {
		t.Fatalf("SeasonStats 失败: %v", err)
	}
	if stats.BoardCount != 1 {
		t.Fatalf("榜单数应为 1，实际 %d", stats.BoardCount)
	}
	if stats.EntryCount != 2 {
		t.Fatalf("条目数应为 2，实际 %d", stats.EntryCount)
	}
	if stats.TotalScore != 110 {
		t.Fatalf("总积分应为 110，实际 %d", stats.TotalScore)
	}
	if stats.TopPlayer != "B" || stats.TopScore != 70 {
		t.Fatalf("最高分玩家应为 B(70)，实际 %s(%d)", stats.TopPlayer, stats.TopScore)
	}
}

func TestDeleteSeasonWithBoards(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "赛季")
	mustCreateBoard(t, s, season.ID, "榜单")

	if err := s.DeleteSeason(season.ID); err == nil {
		t.Fatal("存在榜单的赛季应拒绝删除")
	}
}

func TestDeleteBoardWithEntries(t *testing.T) {
	s := newTestService()
	season := mustCreateSeason(t, s, "赛季")
	board := mustCreateBoard(t, s, season.ID, "榜单")
	mustCreateEntry(t, s, board.ID, "Alice")

	if err := s.DeleteBoard(board.ID); err == nil {
		t.Fatal("存在条目的榜单应拒绝删除")
	}
}

func TestListBoardsFilter(t *testing.T) {
	s := newTestService()
	s1 := mustCreateSeason(t, s, "赛季一")
	s2 := mustCreateSeason(t, s, "赛季二")
	mustCreateBoard(t, s, s1.ID, "榜单A")
	mustCreateBoard(t, s, s2.ID, "榜单B")

	items, total, err := s.ListBoards(model.BoardFilter{SeasonID: s1.ID}, 1, 10)
	if err != nil {
		t.Fatalf("ListBoards 失败: %v", err)
	}
	if total != 1 || len(items) != 1 || items[0].Name != "榜单A" {
		t.Fatalf("按赛季筛选结果错误: total=%d len=%d", total, len(items))
	}
}
