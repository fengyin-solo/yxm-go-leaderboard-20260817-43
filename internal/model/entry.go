package model

import (
	"strings"
	"time"
)

// Entry 表示榜单中的一个参赛条目，Score 为其当前积分。
type Entry struct {
	ID        string    `json:"id"`
	BoardID   string    `json:"board_id"`
	Player    string    `json:"player"`
	Score     int64     `json:"score"`
	Rank      int       `json:"rank"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (e *Entry) Validate() error {
	e.Player = strings.TrimSpace(e.Player)
	if e.Player == "" {
		return NewValidationError("player", "玩家名称不能为空")
	}
	if e.BoardID == "" {
		return NewValidationError("board_id", "必须关联榜单")
	}
	return nil
}

type EntryFilter struct {
	BoardID string
	Keyword string
}

func (f EntryFilter) Match(e *Entry) bool {
	if f.BoardID != "" && e.BoardID == f.BoardID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(e.Player), k) {
			return false
		}
	}
	return true
}
