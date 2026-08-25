package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerFollowRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/follows", s.createFollow)
	mux.HandleFunc("GET /api/follows", s.listFollows)
	mux.HandleFunc("GET /api/follows/check", s.checkFollow)
	mux.HandleFunc("DELETE /api/follows", s.deleteFollow)
}

type createFollowRequest struct {
	UserID   string `json:"user_id"`
	AnchorID string `json:"anchor_id"`
}

func (s *Server) createFollow(w http.ResponseWriter, r *http.Request) {
	var req createFollowRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	f, err := s.svc.Follow(req.UserID, req.AnchorID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, f)
}

func (s *Server) listFollows(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.FollowFilter{
		UserID:   r.URL.Query().Get("user_id"),
		AnchorID: r.URL.Query().Get("anchor_id"),
	}
	items, total, err := s.svc.ListFollows(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) checkFollow(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	anchorID := r.URL.Query().Get("anchor_id")
	following := s.svc.IsFollowing(userID, anchorID)
	httpx.OK(w, map[string]bool{"following": following})
}

type deleteFollowRequest struct {
	UserID   string `json:"user_id"`
	AnchorID string `json:"anchor_id"`
}

func (s *Server) deleteFollow(w http.ResponseWriter, r *http.Request) {
	var req deleteFollowRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.Unfollow(req.UserID, req.AnchorID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
