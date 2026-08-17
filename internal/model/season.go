package model

import (
	"strings"
	"time"
)

const (
	SeasonUpcoming = "upcoming"
	SeasonActive   = "active"
	SeasonFinished = "finished"
)

// Season 表示一个竞赛赛季，榜单归属于某个赛季。
type Season struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	StartAt   time.Time `json:"start_at"`
	EndAt     time.Time `json:"end_at"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *Season) Validate() error {
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" {
		return NewValidationError("name", "赛季名称不能为空")
	}
	if s.EndAt.Before(s.StartAt) || s.EndAt.Equal(s.StartAt) {
		return NewValidationError("end_at", "结束时间必须晚于开始时间")
	}
	if s.Status == "" {
		s.Status = SeasonUpcoming
	}
	switch s.Status {
	case SeasonUpcoming, SeasonActive, SeasonFinished:
	default:
		return NewValidationError("status", "赛季状态不合法")
	}
	return nil
}

// DeriveStatus 根据当前时间自动推导赛季状态。
func (s *Season) DeriveStatus(now time.Time) {
	switch {
	case now.Before(s.StartAt):
		s.Status = SeasonUpcoming
	case now.After(s.EndAt) || now.Equal(s.EndAt):
		s.Status = SeasonFinished
	default:
		s.Status = SeasonActive
	}
}
