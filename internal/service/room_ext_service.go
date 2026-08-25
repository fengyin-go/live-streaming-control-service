package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

func (s *Service) BatchCreateRooms(inputs []model.Room) ([]*model.Room, error) {
	results := make([]*model.Room, 0, len(inputs))
	for _, input := range inputs {
		r, err := s.CreateRoom(input)
		if err != nil {
			return results, err
		}
		results = append(results, r)
	}
	return results, nil
}

func (s *Service) BatchDeleteRooms(ids []string) error {
	for _, id := range ids {
		if err := s.store.DeleteRoom(id); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) EnterRoom(roomID, userID string) (*model.Room, error) {
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户 ID 不能为空")
	}
	r, err := s.store.GetRoom(roomID)
	if err != nil {
		return nil, err
	}
	if r.Status != model.RoomStatusLive {
		return nil, model.NewValidationError("status", "直播间未开播")
	}
	user, err := s.store.GetUser(userID)
	if err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if user.Status == model.UserStatusBanned {
		return nil, model.NewValidationError("user_id", "用户已被封禁")
	}
	r.ViewerCount++
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoom(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) LeaveRoom(roomID string) (*model.Room, error) {
	r, err := s.store.GetRoom(roomID)
	if err != nil {
		return nil, err
	}
	if r.ViewerCount > 0 {
		r.ViewerCount--
	}
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoom(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) ListRoomCategories() []string {
	rooms := s.store.ListRooms()
	categoryMap := make(map[string]bool)
	for _, r := range rooms {
		categoryMap[r.Category] = true
	}
	categories := make([]string, 0, len(categoryMap))
	for c := range categoryMap {
		categories = append(categories, c)
	}
	sort.Strings(categories)
	return categories
}

func (s *Service) CloneRoom(id string, newTitle string) (*model.Room, error) {
	r, err := s.store.GetRoom(id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	clone := &model.Room{
		ID:        idgen.Hex(),
		Title:     newTitle,
		Category:  r.Category,
		AnchorID:  r.AnchorID,
		Status:    model.RoomStatusPending,
		CoverURL:  r.CoverURL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateRoom(clone); err != nil {
		return nil, err
	}
	return clone, nil
}
