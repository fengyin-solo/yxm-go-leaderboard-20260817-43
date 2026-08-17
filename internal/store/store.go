// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"leaderboard/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateSeason(s *model.Season) error
	GetSeason(id string) (*model.Season, error)
	ListSeasons() []*model.Season
	UpdateSeason(s *model.Season) error
	DeleteSeason(id string) error

	CreateBoard(b *model.Board) error
	GetBoard(id string) (*model.Board, error)
	ListBoards() []*model.Board
	UpdateBoard(b *model.Board) error
	DeleteBoard(id string) error

	CreateEntry(e *model.Entry) error
	GetEntry(id string) (*model.Entry, error)
	ListEntries() []*model.Entry
	UpdateEntry(e *model.Entry) error
	DeleteEntry(id string) error
}
