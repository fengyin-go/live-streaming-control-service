package handler

import (
	"net/http"
	"strconv"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerDanmakuExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/danmakus/batch-audit", s.batchAuditDanmakus)
	mux.HandleFunc("GET /api/danmakus/stats", s.danmakuStats)
	mux.HandleFunc("GET /api/danmakus/top-users", s.topDanmakuUsers)
	mux.HandleFunc("POST /api/danmakus/clean", s.cleanDanmaku)
}

type batchAuditRequest struct {
	IDs     []string `json:"ids"`
	Result  string   `json:"result"`
	Auditor string   `json:"auditor"`
}

func (s *Server) batchAuditDanmakus(w http.ResponseWriter, r *http.Request) {
	var req batchAuditRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchAuditDanmakus(req.IDs, req.Result, req.Auditor); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) danmakuStats(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room_id")
	stats := s.svc.GetDanmakuStatsByRoom(roomID)
	httpx.OK(w, stats)
}

func (s *Server) topDanmakuUsers(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room_id")
	topN, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if topN <= 0 {
		topN = 10
	}
	results := s.svc.GetTopDanmakuUsers(roomID, topN)
	httpx.OK(w, results)
}

type cleanDanmakuRequest struct {
	RoomID string `json:"room_id"`
}

func (s *Server) cleanDanmaku(w http.ResponseWriter, r *http.Request) {
	var req cleanDanmakuRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.CleanDanmakuByRoom(req.RoomID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
