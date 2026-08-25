package service

import (
	"sort"

	"live-streaming/internal/model"
)

func (s *Service) BatchAuditDanmakus(ids []string, result string, auditor string) error {
	for _, id := range ids {
		_, err := s.AuditDanmaku(id, result, auditor)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GetDanmakuStatsByRoom(roomID string) map[string]int {
	all := s.store.ListDanmakus()
	stats := map[string]int{
		"total":    0,
		"approved": 0,
		"pending":  0,
		"rejected": 0,
	}
	for _, d := range all {
		if d.RoomID == roomID {
			stats["total"]++
			if d.Status == model.DanmakuStatusApproved {
				stats["approved"]++
			} else if d.Status == model.DanmakuStatusPending {
				stats["pending"]++
			} else if d.Status == model.DanmakuStatusRejected {
				stats["rejected"]++
			}
		}
	}
	return stats
}

func (s *Service) GetTopDanmakuUsers(roomID string, topN int) []struct {
	UserID string `json:"user_id"`
	Count  int    `json:"count"`
} {
	all := s.store.ListDanmakus()
	userCount := make(map[string]int)
	for _, d := range all {
		if d.RoomID == roomID && d.Status == model.DanmakuStatusApproved {
			userCount[d.UserID]++
		}
	}
	type pair struct {
		UserID string
		Count  int
	}
	pairs := make([]pair, 0, len(userCount))
	for uid, count := range userCount {
		pairs = append(pairs, pair{UserID: uid, Count: count})
	}
	sort.Slice(pairs, func(i, j int) bool {
		return pairs[i].Count > pairs[j].Count
	})
	if topN > 0 && topN < len(pairs) {
		pairs = pairs[:topN]
	}
	result := make([]struct {
		UserID string `json:"user_id"`
		Count  int    `json:"count"`
	}, 0, len(pairs))
	for _, p := range pairs {
		result = append(result, struct {
			UserID string `json:"user_id"`
			Count  int    `json:"count"`
		}{UserID: p.UserID, Count: p.Count})
	}
	return result
}

func (s *Service) CleanDanmakuByRoom(roomID string) error {
	all := s.store.ListDanmakus()
	for _, d := range all {
		if d.RoomID == roomID {
			_ = s.store.DeleteDanmaku(d.ID)
		}
	}
	return nil
}
