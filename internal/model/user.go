package model

import (
	"strings"
	"time"
)

const (
	UserStatusActive = "active"
	UserStatusBanned = "banned"
)

type User struct {
	ID        string    `json:"id"`
	Nickname  string    `json:"nickname"`
	Level     int       `json:"level"`
	Exp       int       `json:"exp"`
	Balance   int       `json:"balance"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) Validate() error {
	u.Nickname = strings.TrimSpace(u.Nickname)
	if u.Nickname == "" {
		return NewValidationError("nickname", "昵称不能为空")
	}
	if u.Level < 0 {
		u.Level = 0
	}
	if u.Exp < 0 {
		u.Exp = 0
	}
	if u.Balance < 0 {
		u.Balance = 0
	}
	if u.Status == "" {
		u.Status = UserStatusActive
	}
	if u.Status != UserStatusActive && u.Status != UserStatusBanned {
		return NewValidationError("status", "用户状态不合法")
	}
	return nil
}

func (u *User) Deduct(amount int) error {
	if amount <= 0 {
		return NewValidationError("amount", "扣减金额必须大于 0")
	}
	if u.Balance < amount {
		return NewValidationError("balance", "余额不足")
	}
	u.Balance -= amount
	u.Exp += amount / 10
	if u.Exp >= u.Level*100+100 {
		u.Level++
	}
	return nil
}

type UserFilter struct {
	Status   string
	Keyword  string
	MinLevel int
}

func (f UserFilter) Match(u *User) bool {
	if f.Status != "" && u.Status != f.Status {
		return false
	}
	if f.MinLevel > 0 && u.Level < f.MinLevel {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(u.Nickname), k) {
			return false
		}
	}
	return true
}
