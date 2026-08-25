// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"live-streaming/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// Room
	CreateRoom(r *model.Room) error
	GetRoom(id string) (*model.Room, error)
	ListRooms() []*model.Room
	UpdateRoom(r *model.Room) error
	DeleteRoom(id string) error

	// Anchor
	CreateAnchor(a *model.Anchor) error
	GetAnchor(id string) (*model.Anchor, error)
	GetAnchorByUserID(userID string) (*model.Anchor, error)
	ListAnchors() []*model.Anchor
	UpdateAnchor(a *model.Anchor) error
	DeleteAnchor(id string) error

	// Danmaku
	CreateDanmaku(d *model.Danmaku) error
	GetDanmaku(id string) (*model.Danmaku, error)
	ListDanmakus() []*model.Danmaku
	UpdateDanmaku(d *model.Danmaku) error
	DeleteDanmaku(id string) error
	CountDanmakuByRoom(roomID string) int

	// Gift
	CreateGift(g *model.Gift) error
	GetGift(id string) (*model.Gift, error)
	ListGifts() []*model.Gift
	UpdateGift(g *model.Gift) error
	DeleteGift(id string) error

	// GiftRecord
	CreateGiftRecord(gr *model.GiftRecord) error
	GetGiftRecord(id string) (*model.GiftRecord, error)
	ListGiftRecords() []*model.GiftRecord
	UpdateGiftRecord(gr *model.GiftRecord) error
	DeleteGiftRecord(id string) error
	SumGiftAmountByRoom(roomID string) int
	SumGiftAmountByAnchor(anchorID string) int

	// Follow
	CreateFollow(f *model.Follow) error
	GetFollow(id string) (*model.Follow, error)
	GetFollowByUserAndAnchor(userID, anchorID string) (*model.Follow, error)
	ListFollows() []*model.Follow
	DeleteFollow(id string) error
	CountFollowsByAnchor(anchorID string) int

	// User
	CreateUser(u *model.User) error
	GetUser(id string) (*model.User, error)
	ListUsers() []*model.User
	UpdateUser(u *model.User) error
	DeleteUser(id string) error

	// AuditLog
	CreateAuditLog(a *model.AuditLog) error
	GetAuditLog(id string) (*model.AuditLog, error)
	ListAuditLogs() []*model.AuditLog
	DeleteAuditLog(id string) error
}
