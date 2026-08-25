package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
)

func (s *Service) BanAnchor(id string) (*model.Anchor, error) {
	a, err := s.store.GetAnchor(id)
	if err != nil {
		return nil, err
	}
	a.Status = model.AnchorStatusBanned
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) UnbanAnchor(id string) (*model.Anchor, error) {
	a, err := s.store.GetAnchor(id)
	if err != nil {
		return nil, err
	}
	a.Status = model.AnchorStatusUnverified
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAnchorsByLevel(minLevel int) []*model.Anchor {
	all := s.store.ListAnchors()
	matched := make([]*model.Anchor, 0)
	for _, a := range all {
		if a.Level >= minLevel {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Level > matched[j].Level
	})
	return matched
}

func (s *Service) BatchVerifyAnchors(ids []string) error {
	for _, id := range ids {
		_, err := s.VerifyAnchor(id)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) TransferAnchorIncome(anchorID string, amount int) (*model.Anchor, error) {
	if amount <= 0 {
		return nil, model.NewValidationError("amount", "金额必须大于 0")
	}
	a, err := s.store.GetAnchor(anchorID)
	if err != nil {
		return nil, err
	}
	if a.TotalIncome < amount {
		return nil, model.NewValidationError("amount", "收入不足")
	}
	a.TotalIncome -= amount
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}
