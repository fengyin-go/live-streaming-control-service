package service

import (
	"sort"
	"time"

	"live-streaming/internal/model"
	"live-streaming/pkg/idgen"
)

type RoomSchedule struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	Weekday   int       `json:"weekday"`
	StartTime string    `json:"start_time"`
	EndTime   string    `json:"end_time"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var schedules = make(map[string]*RoomSchedule)

func (s *Service) CreateRoomSchedule(roomID string, weekday int, startTime, endTime string, enabled bool) (*RoomSchedule, error) {
	if roomID == "" {
		return nil, model.NewValidationError("room_id", "房间 ID 不能为空")
	}
	if _, err := s.store.GetRoom(roomID); err != nil {
		return nil, model.NewValidationError("room_id", "直播间不存在")
	}
	if weekday < 0 || weekday > 6 {
		return nil, model.NewValidationError("weekday", "星期不合法")
	}
	if startTime == "" || endTime == "" {
		return nil, model.NewValidationError("time", "时间不能为空")
	}
	now := time.Now()
	sched := &RoomSchedule{
		ID:        idgen.Hex(),
		RoomID:    roomID,
		Weekday:   weekday,
		StartTime: startTime,
		EndTime:   endTime,
		Enabled:   enabled,
		CreatedAt: now,
		UpdatedAt: now,
	}
	schedules[sched.ID] = sched
	return sched, nil
}

func (s *Service) ListRoomSchedules(roomID string) []*RoomSchedule {
	result := make([]*RoomSchedule, 0)
	for _, sc := range schedules {
		if sc.RoomID == roomID {
			result = append(result, sc)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Weekday < result[j].Weekday
	})
	return result
}

func (s *Service) UpdateRoomSchedule(id string, weekday int, startTime, endTime string, enabled bool) (*RoomSchedule, error) {
	sc, ok := schedules[id]
	if !ok {
		return nil, model.NewValidationError("id", "排期不存在")
	}
	if weekday >= 0 && weekday <= 6 {
		sc.Weekday = weekday
	}
	if startTime != "" {
		sc.StartTime = startTime
	}
	if endTime != "" {
		sc.EndTime = endTime
	}
	sc.Enabled = enabled
	sc.UpdatedAt = time.Now()
	schedules[id] = sc
	return sc, nil
}

func (s *Service) DeleteRoomSchedule(id string) error {
	if _, ok := schedules[id]; !ok {
		return model.NewValidationError("id", "排期不存在")
	}
	delete(schedules, id)
	return nil
}

func (s *Service) GetTodaySchedules() []*RoomSchedule {
	weekday := int(time.Now().Weekday())
	result := make([]*RoomSchedule, 0)
	for _, sc := range schedules {
		if sc.Weekday == weekday && sc.Enabled {
			result = append(result, sc)
		}
	}
	return result
}
