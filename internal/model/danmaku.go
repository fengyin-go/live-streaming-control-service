package model

import (
	"strings"
	"time"
)

const (
	DanmakuStatusPending  = "pending"
	DanmakuStatusApproved = "approved"
	DanmakuStatusRejected = "rejected"
)

type Danmaku struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	Color     string    `json:"color"`
	Timestamp time.Time `json:"timestamp"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

func (d *Danmaku) Validate() error {
	d.RoomID = strings.TrimSpace(d.RoomID)
	d.UserID = strings.TrimSpace(d.UserID)
	d.Content = strings.TrimSpace(d.Content)
	if d.RoomID == "" {
		return NewValidationError("room_id", "房间 ID 不能为空")
	}
	if d.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	if d.Content == "" {
		return NewValidationError("content", "弹幕内容不能为空")
	}
	if len(d.Content) > 200 {
		return NewValidationError("content", "弹幕内容不能超过 200 字")
	}
	if d.Color == "" {
		d.Color = "#FFFFFF"
	}
	if d.Status == "" {
		d.Status = DanmakuStatusPending
	}
	if d.Status != DanmakuStatusPending && d.Status != DanmakuStatusApproved && d.Status != DanmakuStatusRejected {
		return NewValidationError("status", "弹幕状态不合法")
	}
	return nil
}

type DanmakuFilter struct {
	RoomID  string
	UserID  string
	Status  string
	Keyword string
}

func (f DanmakuFilter) Match(d *Danmaku) bool {
	if f.RoomID != "" && d.RoomID != f.RoomID {
		return false
	}
	if f.UserID != "" && d.UserID != f.UserID {
		return false
	}
	if f.Status != "" && d.Status != f.Status {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(d.Content), k) {
			return false
		}
	}
	return true
}
