package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerAnchorRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/anchors", s.createAnchor)
	mux.HandleFunc("GET /api/anchors", s.listAnchors)
	mux.HandleFunc("GET /api/anchors/{id}", s.getAnchor)
	mux.HandleFunc("PUT /api/anchors/{id}", s.updateAnchor)
	mux.HandleFunc("POST /api/anchors/{id}/verify", s.verifyAnchor)
	mux.HandleFunc("DELETE /api/anchors/{id}", s.deleteAnchor)
}

type createAnchorRequest struct {
	UserID   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Level    int    `json:"level"`
	Bio      string `json:"bio"`
}

func (s *Server) createAnchor(w http.ResponseWriter, r *http.Request) {
	var req createAnchorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	anchor, err := s.svc.CreateAnchor(model.Anchor{UserID: req.UserID, Nickname: req.Nickname, Level: req.Level, Bio: req.Bio})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, anchor)
}

func (s *Server) listAnchors(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AnchorFilter{
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
		MinLevel: 0,
	}
	items, total, err := s.svc.ListAnchors(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	anchor, err := s.svc.GetAnchor(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}

type updateAnchorRequest struct {
	Nickname string `json:"nickname"`
	Level    int    `json:"level"`
	Bio      string `json:"bio"`
}

func (s *Server) updateAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateAnchorRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	anchor, err := s.svc.UpdateAnchor(id, model.Anchor{Nickname: req.Nickname, Level: req.Level, Bio: req.Bio})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}

func (s *Server) verifyAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	anchor, err := s.svc.VerifyAnchor(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}

func (s *Server) deleteAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAnchor(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
