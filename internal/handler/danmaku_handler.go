package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerDanmakuRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/danmakus", s.createDanmaku)
	mux.HandleFunc("GET /api/danmakus", s.listDanmakus)
	mux.HandleFunc("GET /api/danmakus/{id}", s.getDanmaku)
	mux.HandleFunc("POST /api/danmakus/{id}/audit", s.auditDanmaku)
	mux.HandleFunc("DELETE /api/danmakus/{id}", s.deleteDanmaku)
}

type createDanmakuRequest struct {
	RoomID  string `json:"room_id"`
	UserID  string `json:"user_id"`
	Content string `json:"content"`
	Color   string `json:"color"`
}

func (s *Server) createDanmaku(w http.ResponseWriter, r *http.Request) {
	var req createDanmakuRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.SendDanmaku(model.Danmaku{RoomID: req.RoomID, UserID: req.UserID, Content: req.Content, Color: req.Color})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, d)
}

func (s *Server) listDanmakus(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 50, s.maxPageSize())
	filter := model.DanmakuFilter{
		RoomID:  r.URL.Query().Get("room_id"),
		UserID:  r.URL.Query().Get("user_id"),
		Status:  r.URL.Query().Get("status"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListDanmakus(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDanmaku(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	d, err := s.svc.GetDanmaku(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

type auditDanmakuRequest struct {
	Result  string `json:"result"`
	Auditor string `json:"auditor"`
}

func (s *Server) auditDanmaku(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req auditDanmakuRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	d, err := s.svc.AuditDanmaku(id, req.Result, req.Auditor)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, d)
}

func (s *Server) deleteDanmaku(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteDanmaku(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
