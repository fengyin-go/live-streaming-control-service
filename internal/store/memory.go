package store

import (
	"sync"

	"live-streaming/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	rooms       map[string]*model.Room
	anchors     map[string]*model.Anchor
	danmakus    map[string]*model.Danmaku
	gifts       map[string]*model.Gift
	giftRecords map[string]*model.GiftRecord
	follows     map[string]*model.Follow
	users       map[string]*model.User
	auditLogs   map[string]*model.AuditLog
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		rooms:       make(map[string]*model.Room),
		anchors:     make(map[string]*model.Anchor),
		danmakus:    make(map[string]*model.Danmaku),
		gifts:       make(map[string]*model.Gift),
		giftRecords: make(map[string]*model.GiftRecord),
		follows:     make(map[string]*model.Follow),
		users:       make(map[string]*model.User),
		auditLogs:   make(map[string]*model.AuditLog),
	}
}

var _ Store = (*MemoryStore)(nil)
