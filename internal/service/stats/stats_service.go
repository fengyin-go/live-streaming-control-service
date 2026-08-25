package stats

import (
	"live-streaming/internal/model"
	"live-streaming/internal/store"
)

type StatsService struct {
	store store.Store
}

func NewStatsService(st store.Store) *StatsService {
	return &StatsService{store: st}
}

type PlatformStats struct {
	TotalRooms       int `json:"total_rooms"`
	LiveRooms        int `json:"live_rooms"`
	TotalAnchors     int `json:"total_anchors"`
	TotalUsers       int `json:"total_users"`
	TotalDanmakus    int `json:"total_danmakus"`
	TotalGiftRecords int `json:"total_gift_records"`
	TotalGiftAmount  int `json:"total_gift_amount"`
	TotalFollows     int `json:"total_follows"`
}

func (ss *StatsService) PlatformOverview() PlatformStats {
	rooms := ss.store.ListRooms()
	liveCount := 0
	for _, r := range rooms {
		if r.Status == model.RoomStatusLive {
			liveCount++
		}
	}
	giftRecords := ss.store.ListGiftRecords()
	totalAmount := 0
	for _, gr := range giftRecords {
		totalAmount += gr.TotalAmount
	}
	return PlatformStats{
		TotalRooms:       len(rooms),
		LiveRooms:        liveCount,
		TotalAnchors:     len(ss.store.ListAnchors()),
		TotalUsers:       len(ss.store.ListUsers()),
		TotalDanmakus:    len(ss.store.ListDanmakus()),
		TotalGiftRecords: len(giftRecords),
		TotalGiftAmount:  totalAmount,
		TotalFollows:     len(ss.store.ListFollows()),
	}
}

type RoomStats struct {
	RoomID       string `json:"room_id"`
	Title        string `json:"title"`
	DanmakuCount int    `json:"danmaku_count"`
	GiftAmount   int    `json:"gift_amount"`
	GiftCount    int    `json:"gift_count"`
}

func (ss *StatsService) RoomStatsList() []RoomStats {
	rooms := ss.store.ListRooms()
	records := ss.store.ListGiftRecords()
	result := make([]RoomStats, 0, len(rooms))
	for _, r := range rooms {
		amount := 0
		count := 0
		for _, gr := range records {
			if gr.RoomID == r.ID {
				amount += gr.TotalAmount
				count++
			}
		}
		result = append(result, RoomStats{
			RoomID:       r.ID,
			Title:        r.Title,
			DanmakuCount: ss.store.CountDanmakuByRoom(r.ID),
			GiftAmount:   amount,
			GiftCount:    count,
		})
	}
	return result
}

type AnchorStats struct {
	AnchorID      string `json:"anchor_id"`
	Nickname      string `json:"nickname"`
	FollowerCount int    `json:"follower_count"`
	TotalIncome   int    `json:"total_income"`
	LiveCount     int    `json:"live_count"`
}

func (ss *StatsService) AnchorStatsList() []AnchorStats {
	anchors := ss.store.ListAnchors()
	rooms := ss.store.ListRooms()
	result := make([]AnchorStats, 0, len(anchors))
	for _, a := range anchors {
		liveCount := 0
		for _, r := range rooms {
			if r.AnchorID == a.ID {
				liveCount++
			}
		}
		result = append(result, AnchorStats{
			AnchorID:      a.ID,
			Nickname:      a.Nickname,
			FollowerCount: ss.store.CountFollowsByAnchor(a.ID),
			TotalIncome:   ss.store.SumGiftAmountByAnchor(a.ID),
			LiveCount:     liveCount,
		})
	}
	return result
}
