package service

import (
	"sort"
	"strings"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

var sensitiveWords = []string{
	"脏话", "暴力", "赌博", "毒品", "色情", "诈骗", "反动", "攻击", "死亡", "自杀",
	"fuck", "shit", "damn", "ass", "bitch", "傻逼", "他妈", "去死", "垃圾", "废物",
}

func (s *Service) CheckSensitiveWords(content string) (bool, string) {
	lower := strings.ToLower(content)
	for _, word := range sensitiveWords {
		if strings.Contains(lower, strings.ToLower(word)) {
			return true, word
		}
	}
	return false, ""
}

func (s *Service) SendDanmaku(input model.Danmaku) (*model.Danmaku, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetRoom(input.RoomID); err != nil {
		return nil, model.NewValidationError("room_id", "直播间不存在")
	}
	if _, err := s.store.GetUser(input.UserID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	now := time.Now()
	d := &model.Danmaku{
		ID:        idgen.Hex(),
		RoomID:    input.RoomID,
		UserID:    input.UserID,
		Content:   input.Content,
		Color:     input.Color,
		Timestamp: now,
		Status:    model.DanmakuStatusApproved,
		CreatedAt: now,
	}
	hit, word := s.CheckSensitiveWords(input.Content)
	if hit {
		d.Status = model.DanmakuStatusPending
		if err := s.store.CreateDanmaku(d); err != nil {
			return nil, err
		}
		log := &model.AuditLog{
			ID:        idgen.Hex(),
			DanmakuID: d.ID,
			Result:    model.AuditResultRejected,
			Auditor:   "system",
			HitWord:   word,
			CreatedAt: now,
		}
		_ = s.store.CreateAuditLog(log)
		return d, model.NewValidationError("content", "弹幕包含敏感词: "+word)
	}
	if err := s.store.CreateDanmaku(d); err != nil {
		return nil, err
	}
	return d, nil
}

func (s *Service) GetDanmaku(id string) (*model.Danmaku, error) {
	return s.store.GetDanmaku(id)
}

func (s *Service) ListDanmakus(filter model.DanmakuFilter, page, size int) ([]*model.Danmaku, int, error) {
	all := s.store.ListDanmakus()
	matched := make([]*model.Danmaku, 0, len(all))
	for _, d := range all {
		if filter.Match(d) {
			matched = append(matched, d)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].Timestamp.After(matched[j].Timestamp)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Danmaku{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) AuditDanmaku(danmakuID string, result string, auditor string) (*model.Danmaku, error) {
	if result != model.AuditResultApproved && result != model.AuditResultRejected {
		return nil, model.NewValidationError("result", "审核结果不合法")
	}
	if auditor == "" {
		return nil, model.NewValidationError("auditor", "审核人不能为空")
	}
	d, err := s.store.GetDanmaku(danmakuID)
	if err != nil {
		return nil, err
	}
	d.Status = result
	if err := s.store.UpdateDanmaku(d); err != nil {
		return nil, err
	}
	log := &model.AuditLog{
		ID:        idgen.Hex(),
		DanmakuID: danmakuID,
		Result:    result,
		Auditor:   auditor,
		CreatedAt: time.Now(),
	}
	_ = s.store.CreateAuditLog(log)
	return d, nil
}

func (s *Service) DeleteDanmaku(id string) error {
	return s.store.DeleteDanmaku(id)
}
