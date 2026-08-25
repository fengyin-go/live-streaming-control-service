package service

import (
	"live-streaming/internal/config"
	"live-streaming/internal/store"
	"live-streaming/pkg/logger"
)

type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}

func (s *Service) Store() store.Store {
	return s.store
}
