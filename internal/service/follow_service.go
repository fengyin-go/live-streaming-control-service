package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/internal/store"
	"live-streaming/pkg/idgen"
)

func (s *Service) Follow(userID, anchorID string) (*model.Follow, error) {
	if userID == "" {
		return nil, model.NewValidationError("user_id", "用户 ID 不能为空")
	}
	if anchorID == "" {
		return nil, model.NewValidationError("anchor_id", "主播 ID 不能为空")
	}
	if userID == anchorID {
		return nil, model.NewValidationError("user_id", "不能关注自己")
	}
	if _, err := s.store.GetUser(userID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if _, err := s.store.GetAnchor(anchorID); err != nil {
		return nil, model.NewValidationError("anchor_id", "主播不存在")
	}
	if _, err := s.store.GetFollowByUserAndAnchor(userID, anchorID); err == nil {
		return nil, store.ErrConflict
	}
	now := time.Now()
	f := &model.Follow{
		ID:         idgen.Hex(),
		UserID:     userID,
		AnchorID:   anchorID,
		FollowedAt: now,
		CreatedAt:  now,
	}
	if err := s.store.CreateFollow(f); err != nil {
		return nil, err
	}
	anchor, _ := s.store.GetAnchor(anchorID)
	if anchor != nil {
		anchor.FollowerCount = s.store.CountFollowsByAnchor(anchorID)
		anchor.UpdatedAt = now
		_ = s.store.UpdateAnchor(anchor)
	}
	return f, nil
}

func (s *Service) Unfollow(userID, anchorID string) error {
	f, err := s.store.GetFollowByUserAndAnchor(userID, anchorID)
	if err != nil {
		return err
	}
	if err := s.store.DeleteFollow(f.ID); err != nil {
		return err
	}
	anchor, _ := s.store.GetAnchor(anchorID)
	if anchor != nil {
		anchor.FollowerCount = s.store.CountFollowsByAnchor(anchorID)
		anchor.UpdatedAt = time.Now()
		_ = s.store.UpdateAnchor(anchor)
	}
	return nil
}

func (s *Service) GetFollow(id string) (*model.Follow, error) {
	return s.store.GetFollow(id)
}

func (s *Service) ListFollows(filter model.FollowFilter, page, size int) ([]*model.Follow, int, error) {
	all := s.store.ListFollows()
	matched := make([]*model.Follow, 0, len(all))
	for _, f := range all {
		if filter.Match(f) {
			matched = append(matched, f)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].FollowedAt.After(matched[j].FollowedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Follow{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) IsFollowing(userID, anchorID string) bool {
	_, err := s.store.GetFollowByUserAndAnchor(userID, anchorID)
	return err == nil
}
