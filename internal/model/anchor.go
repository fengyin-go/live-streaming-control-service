package model

import (
	"strings"
	"time"
)

const (
	AnchorStatusUnverified = "unverified"
	AnchorStatusVerified   = "verified"
	AnchorStatusBanned     = "banned"
)

type Anchor struct {
	ID            string    `json:"id"`
	UserID        string    `json:"user_id"`
	Nickname      string    `json:"nickname"`
	Status        string    `json:"status"`
	Level         int       `json:"level"`
	FollowerCount int       `json:"follower_count"`
	TotalIncome   int       `json:"total_income"`
	Bio           string    `json:"bio"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (a *Anchor) Validate() error {
	a.Nickname = strings.TrimSpace(a.Nickname)
	a.UserID = strings.TrimSpace(a.UserID)
	a.Bio = strings.TrimSpace(a.Bio)
	if a.Nickname == "" {
		return NewValidationError("nickname", "昵称不能为空")
	}
	if a.UserID == "" {
		return NewValidationError("user_id", "用户 ID 不能为空")
	}
	if a.Status == "" {
		a.Status = AnchorStatusUnverified
	}
	if a.Status != AnchorStatusUnverified && a.Status != AnchorStatusVerified && a.Status != AnchorStatusBanned {
		return NewValidationError("status", "认证状态不合法")
	}
	if a.Level < 0 {
		a.Level = 0
	}
	if a.FollowerCount < 0 {
		a.FollowerCount = 0
	}
	if a.TotalIncome < 0 {
		a.TotalIncome = 0
	}
	return nil
}

type AnchorFilter struct {
	Status   string
	Keyword  string
	MinLevel int
}

func (f AnchorFilter) Match(a *Anchor) bool {
	if f.Status != "" && a.Status != f.Status {
		return false
	}
	if f.MinLevel > 0 && a.Level < f.MinLevel {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(a.Nickname), k) {
			return false
		}
	}
	return true
}
