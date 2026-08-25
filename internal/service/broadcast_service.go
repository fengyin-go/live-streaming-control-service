package service

import (
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

type Broadcast struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	Content   string    `json:"content"`
	Type      string    `json:"type"`
	SenderID  string    `json:"sender_id"`
	CreatedAt time.Time `json:"created_at"`
}

var broadcasts = make(map[string]*Broadcast)

func (s *Service) CreateBroadcast(roomID, senderID, content, broadcastType string) (*Broadcast, error) {
	if roomID == "" {
		return nil, model.NewValidationError("room_id", "房间 ID 不能为空")
	}
	if content == "" {
		return nil, model.NewValidationError("content", "内容不能为空")
	}
	if _, err := s.store.GetRoom(roomID); err != nil {
		return nil, model.NewValidationError("room_id", "直播间不存在")
	}
	if broadcastType == "" {
		broadcastType = "notice"
	}
	b := &Broadcast{
		ID:        idgen.Hex(),
		RoomID:    roomID,
		Content:   content,
		Type:      broadcastType,
		SenderID:  senderID,
		CreatedAt: time.Now(),
	}
	broadcasts[b.ID] = b
	return b, nil
}

func (s *Service) ListBroadcastsByRoom(roomID string) []*Broadcast {
	result := make([]*Broadcast, 0)
	for _, b := range broadcasts {
		if b.RoomID == roomID {
			result = append(result, b)
		}
	}
	return result
}

func (s *Service) DeleteBroadcast(id string) error {
	if _, ok := broadcasts[id]; !ok {
		return model.NewValidationError("id", "广播不存在")
	}
	delete(broadcasts, id)
	return nil
}
