package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

func (s *Service) CreateAnchor(input model.Anchor) (*model.Anchor, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if _, err := s.store.GetAnchorByUserID(input.UserID); err == nil {
		return nil, model.NewValidationError("user_id", "该用户已是主播")
	}
	now := time.Now()
	a := &model.Anchor{
		ID:            idgen.Hex(),
		UserID:        input.UserID,
		Nickname:      input.Nickname,
		Status:        model.AnchorStatusUnverified,
		Level:         input.Level,
		FollowerCount: 0,
		TotalIncome:   0,
		Bio:           input.Bio,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.CreateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) GetAnchor(id string) (*model.Anchor, error) {
	return s.store.GetAnchor(id)
}

func (s *Service) ListAnchors(filter model.AnchorFilter, page, size int) ([]*model.Anchor, int, error) {
	all := s.store.ListAnchors()
	matched := make([]*model.Anchor, 0, len(all))
	for _, a := range all {
		if filter.Match(a) {
			matched = append(matched, a)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].FollowerCount > matched[j].FollowerCount
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Anchor{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateAnchor(id string, input model.Anchor) (*model.Anchor, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	a, err := s.store.GetAnchor(id)
	if err != nil {
		return nil, err
	}
	a.Nickname = input.Nickname
	a.Bio = input.Bio
	a.Level = input.Level
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) VerifyAnchor(id string) (*model.Anchor, error) {
	a, err := s.store.GetAnchor(id)
	if err != nil {
		return nil, err
	}
	if a.Status == model.AnchorStatusBanned {
		return nil, model.NewValidationError("status", "已封禁主播不能认证")
	}
	a.Status = model.AnchorStatusVerified
	a.UpdatedAt = time.Now()
	if err := s.store.UpdateAnchor(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *Service) DeleteAnchor(id string) error {
	return s.store.DeleteAnchor(id)
}
