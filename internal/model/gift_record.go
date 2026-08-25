package model

import (
	"strings"
	"time"
)

type GiftRecord struct {
	ID          string    `json:"id"`
	RoomID      string    `json:"room_id"`
	UserID      string    `json:"user_id"`
	GiftID      string    `json:"gift_id"`
	Quantity    int       `json:"quantity"`
	TotalAmount int       `json:"total_amount"`
	CreatedAt   time.Time `json:"created_at"`
}

func (g *GiftRecord) Validate() error {
	g.RoomID = strings.TrimSpace(g.RoomID)
	g.UserID = strings.TrimSpace(g.UserID)
	g.GiftID = strings.TrimSpace(g.GiftID)
	if g.RoomID == "" {
		return NewValidationError("room_id", "房间 ID 不能为空")
	}
	if g.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	if g.GiftID == "" {
		return NewValidationError("gift_id", "礼物 ID 不能为空")
	}
	if g.Quantity <= 0 {
		return NewValidationError("quantity", "数量必须大于 0")
	}
	if g.TotalAmount < 0 {
		return NewValidationError("total_amount", "总金额不能为负")
	}
	return nil
}

type GiftRecordFilter struct {
	RoomID string
	UserID string
	GiftID string
}

func (f GiftRecordFilter) Match(g *GiftRecord) bool {
	if f.RoomID != "" && g.RoomID != f.RoomID {
		return false
	}
	if f.UserID != "" && g.UserID != f.UserID {
		return false
	}
	if f.GiftID != "" && g.GiftID != f.GiftID {
		return false
	}
	return true
}
