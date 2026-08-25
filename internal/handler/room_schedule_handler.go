package handler

import (
	"net/http"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerRoomScheduleRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/room-schedules", s.createRoomSchedule)
	mux.HandleFunc("GET /api/room-schedules", s.listRoomSchedules)
	mux.HandleFunc("PUT /api/room-schedules/{id}", s.updateRoomSchedule)
	mux.HandleFunc("DELETE /api/room-schedules/{id}", s.deleteRoomSchedule)
	mux.HandleFunc("GET /api/room-schedules/today", s.getTodaySchedules)
}

type createRoomScheduleRequest struct {
	RoomID    string `json:"room_id"`
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Enabled   bool   `json:"enabled"`
}

func (s *Server) createRoomSchedule(w http.ResponseWriter, r *http.Request) {
	var req createRoomScheduleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sched, err := s.svc.CreateRoomSchedule(req.RoomID, req.Weekday, req.StartTime, req.EndTime, req.Enabled)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, sched)
}

func (s *Server) listRoomSchedules(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room_id")
	results := s.svc.ListRoomSchedules(roomID)
	httpx.OK(w, results)
}

type updateRoomScheduleRequest struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Enabled   bool   `json:"enabled"`
}

func (s *Server) updateRoomSchedule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateRoomScheduleRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	sched, err := s.svc.UpdateRoomSchedule(id, req.Weekday, req.StartTime, req.EndTime, req.Enabled)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, sched)
}

func (s *Server) deleteRoomSchedule(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteRoomSchedule(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) getTodaySchedules(w http.ResponseWriter, r *http.Request) {
	results := s.svc.GetTodaySchedules()
	httpx.OK(w, results)
}
