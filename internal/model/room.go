package model

import (
	"strings"
	"time"
)

const (
	RoomStatusPending = "pending"
	RoomStatusLive    = "live"
	RoomStatusEnded   = "ended"
)

var roomTransitions = map[string]map[string]bool{
	RoomStatusPending: {RoomStatusLive: true},
	RoomStatusLive:    {RoomStatusEnded: true},
	RoomStatusEnded:   {},
}

func RoomCanTransition(from, to string) bool {
	if m, ok := roomTransitions[from]; ok {
		return m[to]
	}
	return false
}

type Room struct {
	ID           string    `json:"id"`
	Title        string    `json:"title"`
	Category     string    `json:"category"`
	AnchorID     string    `json:"anchor_id"`
	Status       string    `json:"status"`
	ViewerCount  int       `json:"viewer_count"`
	CoverURL     string    `json:"cover_url"`
	StartedAt    time.Time `json:"started_at"`
	EndedAt      time.Time `json:"ended_at"`
	TotalDanmaku int       `json:"total_danmaku"`
	TotalGift    int       `json:"total_gift"`
	TotalIncome  int       `json:"total_income"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (r *Room) Validate() error {
	r.Title = strings.TrimSpace(r.Title)
	r.Category = strings.TrimSpace(r.Category)
	r.AnchorID = strings.TrimSpace(r.AnchorID)
	if r.Title == "" {
		return NewValidationError("title", "直播间标题不能为空")
	}
	if r.Category == "" {
		return NewValidationError("category", "分类不能为空")
	}
	if r.AnchorID == "" {
		return NewValidationError("anchor_id", "主播 ID 不能为空")
	}
	if r.Status == "" {
		r.Status = RoomStatusPending
	}
	if r.Status != RoomStatusPending && r.Status != RoomStatusLive && r.Status != RoomStatusEnded {
		return NewValidationError("status", "直播间状态不合法")
	}
	return nil
}

type RoomFilter struct {
	Category string
	Status   string
	AnchorID string
	Keyword  string
}

func (f RoomFilter) Match(r *Room) bool {
	if f.Category != "" && r.Category != f.Category {
		return false
	}
	if f.Status != "" && r.Status != f.Status {
		return false
	}
	if f.AnchorID != "" && r.AnchorID != f.AnchorID {
		return false
	}
	if f.Keyword != "" {
		k := strings.ToLower(strings.TrimSpace(f.Keyword))
		if k != "" && !strings.Contains(strings.ToLower(r.Title), k) {
			return false
		}
	}
	return true
}
