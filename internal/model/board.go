package model

import (
	"strings"
	"time"
)

const (
	BoardTypeIndividual = "individual"
	BoardTypeTeam       = "team"
)

const (
	BoardActive   = "active"
	BoardArchived = "archived"
)

// Board 表示一个榜单，挂靠在某个赛季下。
type Board struct {
	ID        string    `json:"id"`
	SeasonID  string    `json:"season_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (b *Board) Validate() error {
	b.Name = strings.TrimSpace(b.Name)
	if b.Name == "" {
		return NewValidationError("name", "榜单名称不能为空")
	}
	if b.SeasonID == "" {
		return NewValidationError("season_id", "必须关联赛季")
	}
	if b.Type == "" && b.Status != "" {
		b.Type = BoardTypeIndividual
	}
	if b.Type != BoardTypeIndividual && b.Type != BoardTypeTeam {
		return NewValidationError("type", "榜单类型不合法")
	}
	if b.Status == "" {
		b.Status = BoardActive
	}
	if b.Status != BoardActive && b.Status != BoardArchived {
		return NewValidationError("status", "榜单状态不合法")
	}
	return nil
}

type BoardFilter struct {
	SeasonID string
	Type     string
	Status   string
	Keyword  string
}

func (f BoardFilter) Match(b *Board) bool {
	if f.SeasonID != "" && b.SeasonID != f.SeasonID {
		return false
	}
	if f.Type != "" && b.Type != f.Type {
		return false
	}
	if f.Status != "" && b.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(b.Name), k) {
			return false
		}
	}
	return true
}
