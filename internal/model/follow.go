package model

import (
	"strings"
	"time"
)

type Follow struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	AnchorID   string    `json:"anchor_id"`
	FollowedAt time.Time `json:"followed_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (f *Follow) Validate() error {
	f.UserID = strings.TrimSpace(f.UserID)
	f.AnchorID = strings.TrimSpace(f.AnchorID)
	if f.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	if f.AnchorID == "" {
		return NewValidationError("anchor_id", "主播 ID 不能为空")
	}
	if f.UserID == f.AnchorID {
		return NewValidationError("user_id", "不能关注自己")
	}
	return nil
}

type FollowFilter struct {
	UserID   string
	AnchorID string
}

func (f FollowFilter) Match(fl *Follow) bool {
	if f.UserID != "" && fl.UserID != f.UserID {
		return false
	}
	if f.AnchorID != "" && fl.AnchorID != f.AnchorID {
		return false
	}
	return true
}
