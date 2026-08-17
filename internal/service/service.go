package service

import (
	"leaderboard/internal/config"
	"leaderboard/internal/store"
	"leaderboard/pkg/logger"
)

// Service 聚合业务逻辑，依赖 Store 接口与配置。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}
