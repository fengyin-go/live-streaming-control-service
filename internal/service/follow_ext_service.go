package service

import (
	"sort"

	"live-streaming/internal/model"
)

func (s *Service) BatchFollow(userID string, anchorIDs []string) ([]*model.Follow, error) {
	results := make([]*model.Follow, 0, len(anchorIDs))
	for _, anchorID := range anchorIDs {
		f, err := s.Follow(userID, anchorID)
		if err != nil {
			return results, err
		}
		results = append(results, f)
	}
	return results, nil
}

func (s *Service) BatchUnfollow(userID string, anchorIDs []string) error {
	for _, anchorID := range anchorIDs {
		if err := s.Unfollow(userID, anchorID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetFollowersByAnchor(anchorID string) []*model.User {
	all := s.store.ListFollows()
	userIDs := make([]string, 0)
	for _, f := range all {
		if f.AnchorID == anchorID {
			userIDs = append(userIDs, f.UserID)
		}
	}
	users := make([]*model.User, 0, len(userIDs))
	for _, uid := range userIDs {
		if u, err := s.store.GetUser(uid); err == nil {
			users = append(users, u)
		}
	}
	return users
}

func (s *Service) GetFollowingByUser(userID string) []*model.Anchor {
	all := s.store.ListFollows()
	anchorIDs := make([]string, 0)
	for _, f := range all {
		if f.UserID == userID {
			anchorIDs = append(anchorIDs, f.AnchorID)
		}
	}
	anchors := make([]*model.Anchor, 0, len(anchorIDs))
	for _, aid := range anchorIDs {
		if a, err := s.store.GetAnchor(aid); err == nil {
			anchors = append(anchors, a)
		}
	}
	return anchors
}

func (s *Service) GetMutualFollows(userID string) []string {
	following := s.GetFollowingByUser(userID)
	mutual := make([]string, 0)
	for _, a := range following {
		if s.IsFollowing(a.UserID, userID) {
			mutual = append(mutual, a.UserID)
		}
	}
	return mutual
}

func (s *Service) GetTopFollowedAnchors(topN int) []struct {
	AnchorID      string `json:"anchor_id"`
	Nickname      string `json:"nickname"`
	FollowerCount int    `json:"follower_count"`
} {
	anchors := s.store.ListAnchors()
	type pair struct {
		AnchorID      string
		Nickname      string
		FollowerCount int
	}
	pairs := make([]pair, 0, len(anchors))
	for _, a := range anchors {
		count := s.store.CountFollowsByAnchor(a.ID)
		pairs = append(pairs, pair{AnchorID: a.ID, Nickname: a.Nickname, FollowerCount: count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].FollowerCount > pairs[j].FollowerCount
	})
	if topN > 0 && topN < len(pairs) {
		pairs = pairs[:topN]
	}
	result := make([]struct {
		AnchorID      string `json:"anchor_id"`
		Nickname      string `json:"nickname"`
		FollowerCount int    `json:"follower_count"`
	}, 0, len(pairs))
	for _, p := range pairs {
		result = append(result, struct {
			AnchorID      string `json:"anchor_id"`
			Nickname      string `json:"nickname"`
			FollowerCount int    `json:"follower_count"`
		}{AnchorID: p.AnchorID, Nickname: p.Nickname, FollowerCount: p.FollowerCount})
	}
	return result
}
