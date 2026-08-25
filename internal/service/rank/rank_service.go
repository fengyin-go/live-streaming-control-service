package rank

import (
	"sort"

	"live-streaming/internal/store"
)

type RankService struct {
	store store.Store
}

func NewRankService(st store.Store) *RankService {
	return &RankService{store: st}
}

type AnchorIncomeRank struct {
	AnchorID    string `json:"anchor_id"`
	Nickname    string `json:"nickname"`
	TotalIncome int    `json:"total_income"`
}

func (rs *RankService) GiftIncomeByAnchor(topN int) []AnchorIncomeRank {
	anchors := rs.store.ListAnchors()
	ranks := make([]AnchorIncomeRank, 0, len(anchors))
	for _, a := range anchors {
		income := rs.store.SumGiftAmountByAnchor(a.ID)
		ranks = append(ranks, AnchorIncomeRank{
			AnchorID:    a.ID,
			Nickname:    a.Nickname,
			TotalIncome: income,
		})
	}
	sort.Slice(ranks, func(i, j int) bool {
		return ranks[i].TotalIncome > ranks[j].TotalIncome
	})
	if topN > 0 && topN < len(ranks) {
		ranks = ranks[:topN]
	}
	return ranks
}

type RoomIncomeRank struct {
	RoomID      string `json:"room_id"`
	Title       string `json:"title"`
	AnchorID    string `json:"anchor_id"`
	TotalIncome int    `json:"total_income"`
}

func (rs *RankService) GiftIncomeByRoom(topN int) []RoomIncomeRank {
	rooms := rs.store.ListRooms()
	ranks := make([]RoomIncomeRank, 0, len(rooms))
	for _, r := range rooms {
		income := rs.store.SumGiftAmountByRoom(r.ID)
		ranks = append(ranks, RoomIncomeRank{
			RoomID:      r.ID,
			Title:       r.Title,
			AnchorID:    r.AnchorID,
			TotalIncome: income,
		})
	}
	sort.Slice(ranks, func(i, j int) bool {
		return ranks[i].TotalIncome > ranks[j].TotalIncome
	})
	if topN > 0 && topN < len(ranks) {
		ranks = ranks[:topN]
	}
	return ranks
}

type DanmakuActiveRank struct {
	RoomID       string `json:"room_id"`
	Title        string `json:"title"`
	DanmakuCount int    `json:"danmaku_count"`
}

func (rs *RankService) DanmakuActive(topN int) []DanmakuActiveRank {
	rooms := rs.store.ListRooms()
	ranks := make([]DanmakuActiveRank, 0, len(rooms))
	for _, r := range rooms {
		count := rs.store.CountDanmakuByRoom(r.ID)
		ranks = append(ranks, DanmakuActiveRank{
			RoomID:       r.ID,
			Title:        r.Title,
			DanmakuCount: count,
		})
	}
	sort.Slice(ranks, func(i, j int) bool {
		return ranks[i].DanmakuCount > ranks[j].DanmakuCount
	})
	if topN > 0 && topN < len(ranks) {
		ranks = ranks[:topN]
	}
	return ranks
}

type HotRoomRank struct {
	RoomID      string `json:"room_id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	ViewerCount int    `json:"viewer_count"`
	TotalIncome int    `json:"total_income"`
	Score       int    `json:"score"`
}

func (rs *RankService) HotRooms(topN int) []HotRoomRank {
	rooms := rs.store.ListRooms()
	ranks := make([]HotRoomRank, 0, len(rooms))
	for _, r := range rooms {
		income := rs.store.SumGiftAmountByRoom(r.ID)
		count := rs.store.CountDanmakuByRoom(r.ID)
		score := r.ViewerCount*2 + income/100 + count
		ranks = append(ranks, HotRoomRank{
			RoomID:      r.ID,
			Title:       r.Title,
			Category:    r.Category,
			ViewerCount: r.ViewerCount,
			TotalIncome: income,
			Score:       score,
		})
	}
	sort.Slice(ranks, func(i, j int) bool {
		return ranks[i].Score > ranks[j].Score
	})
	if topN > 0 && topN < len(ranks) {
		ranks = ranks[:topN]
	}
	return ranks
}

type FollowerRank struct {
	AnchorID      string `json:"anchor_id"`
	Nickname      string `json:"nickname"`
	FollowerCount int    `json:"follower_count"`
}

func (rs *RankService) FollowerTopN(topN int) []FollowerRank {
	anchors := rs.store.ListAnchors()
	ranks := make([]FollowerRank, 0, len(anchors))
	for _, a := range anchors {
		count := rs.store.CountFollowsByAnchor(a.ID)
		ranks = append(ranks, FollowerRank{
			AnchorID:      a.ID,
			Nickname:      a.Nickname,
			FollowerCount: count,
		})
	}
	sort.Slice(ranks, func(i, j int) bool {
		return ranks[i].FollowerCount > ranks[j].FollowerCount
	})
	if topN > 0 && topN < len(ranks) {
		ranks = ranks[:topN]
	}
	return ranks
}
