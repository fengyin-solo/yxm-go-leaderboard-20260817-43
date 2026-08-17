package store

import (
	"sync"

	"leaderboard/internal/model"
)

// MemoryStore 基于内存 map 的 Store 实现。
type MemoryStore struct {
	mu      sync.RWMutex
	seasons map[string]*model.Season
	boards  map[string]*model.Board
	entries map[string]*model.Entry
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		seasons: make(map[string]*model.Season),
		boards:  make(map[string]*model.Board),
		entries: make(map[string]*model.Entry),
	}
}

var _ Store = (*MemoryStore)(nil)
