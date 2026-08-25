package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

func (s *Service) CreateGift(input model.Gift) (*model.Gift, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	now := time.Now()
	g := &model.Gift{
		ID:        idgen.Hex(),
		Name:      input.Name,
		IconURL:   input.IconURL,
		Price:     input.Price,
		Type:      input.Type,
		Enabled:   input.Enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.store.CreateGift(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) GetGift(id string) (*model.Gift, error) {
	return s.store.GetGift(id)
}

func (s *Service) ListGifts(filter model.GiftFilter, page, size int) ([]*model.Gift, int, error) {
	all := s.store.ListGifts()
	matched := make([]*model.Gift, 0, len(all))
	for _, g := range all {
		if filter.Match(g) {
			matched = append(matched, g)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Gift{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateGift(id string, input model.Gift) (*model.Gift, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	g, err := s.store.GetGift(id)
	if err != nil {
		return nil, err
	}
	g.Name = input.Name
	g.IconURL = input.IconURL
	g.Price = input.Price
	g.Type = input.Type
	g.Enabled = input.Enabled
	g.UpdatedAt = time.Now()
	if err := s.store.UpdateGift(g); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Service) DeleteGift(id string) error {
	return s.store.DeleteGift(id)
}
