package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

func (s *Service) SendGift(input model.GiftRecord) (*model.GiftRecord, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	room, err := s.store.GetRoom(input.RoomID)
	if err != nil {
		return nil, model.NewValidationError("room_id", "直播间不存在")
	}
	if room.Status != model.RoomStatusLive {
		return nil, model.NewValidationError("room_id", "直播间未开播")
	}
	user, err := s.store.GetUser(input.UserID)
	if err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if user.Status == model.UserStatusBanned {
		return nil, model.NewValidationError("user_id", "用户已被封禁")
	}
	gift, err := s.store.GetGift(input.GiftID)
	if err != nil {
		return nil, model.NewValidationError("gift_id", "礼物不存在")
	}
	if !gift.Enabled {
		return nil, model.NewValidationError("gift_id", "礼物已下架")
	}
	total := gift.Price * input.Quantity
	if err := user.Deduct(total); err != nil {
		return nil, err
	}
	now := time.Now()
	gr := &model.GiftRecord{
		ID:          idgen.Hex(),
		RoomID:      input.RoomID,
		UserID:      input.UserID,
		GiftID:      input.GiftID,
		Quantity:    input.Quantity,
		TotalAmount: total,
		CreatedAt:   now,
	}
	if err := s.store.UpdateUser(user); err != nil {
		return nil, err
	}
	if err := s.store.CreateGiftRecord(gr); err != nil {
		return nil, err
	}
	anchor, err := s.store.GetAnchor(room.AnchorID)
	if err == nil {
		anchor.TotalIncome += total
		anchor.UpdatedAt = now
		_ = s.store.UpdateAnchor(anchor)
	}
	s.log.Infof("送礼: user=%s gift=%s amount=%d", input.UserID, input.GiftID, total)
	return gr, nil
}

func (s *Service) GetGiftRecord(id string) (*model.GiftRecord, error) {
	return s.store.GetGiftRecord(id)
}

func (s *Service) ListGiftRecords(filter model.GiftRecordFilter, page, size int) ([]*model.GiftRecord, int, error) {
	all := s.store.ListGiftRecords()
	matched := make([]*model.GiftRecord, 0, len(all))
	for _, gr := range all {
		if filter.Match(gr) {
			matched = append(matched, gr)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.GiftRecord{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteGiftRecord(id string) error {
	return s.store.DeleteGiftRecord(id)
}
