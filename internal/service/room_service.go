package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

func (s *Service) CreateRoom(input model.Room) (*model.Room, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	r := &model.Room{
		ID:        idgen.Hex(),
		Title:     input.Title,
		Category:  input.Category,
		AnchorID:  input.AnchorID,
		Status:    model.RoomStatusPending,
		CoverURL:  input.CoverURL,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := s.store.GetAnchor(input.AnchorID); err != nil {
		return nil, model.NewValidationError("anchor_id", "主播不存在")
	}
	if err := s.store.CreateRoom(r); err != nil {
		return nil, err
	}
	s.log.Infof("创建直播间: %s", r.ID)
	return r, nil
}

func (s *Service) GetRoom(id string) (*model.Room, error) {
	return s.store.GetRoom(id)
}

func (s *Service) ListRooms(filter model.RoomFilter, page, size int) ([]*model.Room, int, error) {
	all := s.store.ListRooms()
	matched := make([]*model.Room, 0, len(all))
	for _, r := range all {
		if filter.Match(r) {
			matched = append(matched, r)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Room{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateRoom(id string, input model.Room) (*model.Room, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	r, err := s.store.GetRoom(id)
	if err != nil {
		return nil, err
	}
	if r.Status == model.RoomStatusEnded {
		return nil, model.NewValidationError("status", "已结束的直播间不能修改")
	}
	r.Title = input.Title
	r.Category = input.Category
	r.CoverURL = input.CoverURL
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoom(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *Service) DeleteRoom(id string) error {
	return s.store.DeleteRoom(id)
}

func (s *Service) StartLive(id string) (*model.Room, error) {
	r, err := s.store.GetRoom(id)
	if err != nil {
		return nil, err
	}
	if !model.RoomCanTransition(r.Status, model.RoomStatusLive) {
		return nil, model.NewValidationError("status", "当前状态不能开播")
	}
	r.Status = model.RoomStatusLive
	r.StartedAt = time.Now()
	r.ViewerCount = 0
	r.TotalDanmaku = 0
	r.TotalGift = 0
	r.TotalIncome = 0
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoom(r); err != nil {
		return nil, err
	}
	s.log.Infof("开播: %s", id)
	return r, nil
}

func (s *Service) EndLive(id string) (*model.Room, error) {
	r, err := s.store.GetRoom(id)
	if err != nil {
		return nil, err
	}
	if !model.RoomCanTransition(r.Status, model.RoomStatusEnded) {
		return nil, model.NewValidationError("status", "当前状态不能下播")
	}
	r.Status = model.RoomStatusEnded
	r.EndedAt = time.Now()
	r.TotalDanmaku = s.store.CountDanmakuByRoom(id)
	r.TotalIncome = s.store.SumGiftAmountByRoom(id)
	r.ViewerCount = 0
	r.UpdatedAt = time.Now()
	if err := s.store.UpdateRoom(r); err != nil {
		return nil, err
	}
	s.log.Infof("下播: %s, 弹幕=%d, 收入=%d", id, r.TotalDanmaku, r.TotalIncome)
	return r, nil
}
