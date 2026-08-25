package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
)

func (s *Service) BatchCreateGifts(inputs []model.Gift) ([]*model.Gift, error) {
	results := make([]*model.Gift, 0, len(inputs))
	for _, input := range inputs {
		g, err := s.CreateGift(input)
		if err != nil {
			return results, err
		}
		results = append(results, g)
	}
	return results, nil
}

func (s *Service) ToggleGiftEnabled(id string) (*model.Gift, error) {
	g, err := s.store.GetGift(id)
	if err != nil {
		return nil, err
	}
	g.Enabled = !g.Enabled
	g.UpdatedAt = time.Now()
	if err := s.store.UpdateGift(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) GetGiftsByType(giftType string) []*model.Gift {
	all := s.store.ListGifts()
	matched := make([]*model.Gift, 0)
	for _, g := range all {
		if g.Type == giftType {
			matched = append(matched, g)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Price > matched[j].Price
	})
	return matched
}

func (s *Service) CreateGiftCombo(roomID, userID, giftID string, quantity int) ([]*model.GiftRecord, error) {
	if quantity <= 0 {
		return nil, model.NewValidationError("quantity", "数量必须大于 0")
	}
	results := make([]*model.GiftRecord, 0, quantity)
	for i := 0; i < quantity; i++ {
		gr, err := s.SendGift(model.GiftRecord{RoomID: roomID, UserID: userID, GiftID: giftID, Quantity: 1})
		if err != nil {
			return results, err
		}
		results = append(results, gr)
	}
	return results, nil
}
