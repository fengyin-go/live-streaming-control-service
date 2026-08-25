package export

import (
	"encoding/json"

	"live-streaming/internal/model"
	"live-streaming/internal/store"
)

type ExportService struct {
	store store.Store
}

func NewExportService(st store.Store) *ExportService {
	return &ExportService{store: st}
}

type RoomExport struct {
	Room         *model.Room `json:"room"`
	DanmakuCount int         `json:"danmaku_count"`
	GiftAmount   int         `json:"gift_amount"`
}

type ExportData struct {
	Rooms     []RoomExport        `json:"rooms"`
	Anchors   []*model.Anchor     `json:"anchors"`
	Users     []*model.User       `json:"users"`
	Gifts     []*model.Gift       `json:"gifts"`
	Records   []*model.GiftRecord `json:"gift_records"`
	Danmakus  []*model.Danmaku    `json:"danmakus"`
	Follows   []*model.Follow     `json:"follows"`
	AuditLogs []*model.AuditLog   `json:"audit_logs"`
}

func (es *ExportService) FullExport() ([]byte, error) {
	data := ExportData{
		Anchors:   es.store.ListAnchors(),
		Users:     es.store.ListUsers(),
		Gifts:     es.store.ListGifts(),
		Records:   es.store.ListGiftRecords(),
		Danmakus:  es.store.ListDanmakus(),
		Follows:   es.store.ListFollows(),
		AuditLogs: es.store.ListAuditLogs(),
	}
	rooms := es.store.ListRooms()
	roomExports := make([]RoomExport, 0, len(rooms))
	for _, r := range rooms {
		roomExports = append(roomExports, RoomExport{
			Room:         r,
			DanmakuCount: es.store.CountDanmakuByRoom(r.ID),
			GiftAmount:   es.store.SumGiftAmountByRoom(r.ID),
		})
	}
	data.Rooms = roomExports
	return json.MarshalIndent(data, "", "  ")
}

type RoomSummaryExport struct {
	RoomID       string `json:"room_id"`
	Title        string `json:"title"`
	AnchorID     string `json:"anchor_id"`
	Status       string `json:"status"`
	DanmakuCount int    `json:"danmaku_count"`
	GiftAmount   int    `json:"gift_amount"`
}

func (es *ExportService) RoomSummary() ([]byte, error) {
	rooms := es.store.ListRooms()
	summary := make([]RoomSummaryExport, 0, len(rooms))
	for _, r := range rooms {
		summary = append(summary, RoomSummaryExport{
			RoomID:       r.ID,
			Title:        r.Title,
			AnchorID:     r.AnchorID,
			Status:       r.Status,
			DanmakuCount: es.store.CountDanmakuByRoom(r.ID),
			GiftAmount:   es.store.SumGiftAmountByRoom(r.ID),
		})
	}
	return json.MarshalIndent(summary, "", "  ")
}

type AnchorSummaryExport struct {
	AnchorID      string `json:"anchor_id"`
	Nickname      string `json:"nickname"`
	FollowerCount int    `json:"follower_count"`
	TotalIncome   int    `json:"total_income"`
}

func (es *ExportService) AnchorSummary() ([]byte, error) {
	anchors := es.store.ListAnchors()
	summary := make([]AnchorSummaryExport, 0, len(anchors))
	for _, a := range anchors {
		summary = append(summary, AnchorSummaryExport{
			AnchorID:      a.ID,
			Nickname:      a.Nickname,
			FollowerCount: es.store.CountFollowsByAnchor(a.ID),
			TotalIncome:   es.store.SumGiftAmountByAnchor(a.ID),
		})
	}
	return json.MarshalIndent(summary, "", "  ")
}
