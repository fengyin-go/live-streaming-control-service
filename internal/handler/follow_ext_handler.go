package handler

import (
	"net/http"
	"strconv"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerFollowExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/follows/batch", s.batchFollow)
	mux.HandleFunc("POST /api/follows/batch-unfollow", s.batchUnfollow)
	mux.HandleFunc("GET /api/follows/followers", s.getFollowers)
	mux.HandleFunc("GET /api/follows/following", s.getFollowing)
	mux.HandleFunc("GET /api/follows/mutual", s.getMutualFollows)
	mux.HandleFunc("GET /api/follows/top", s.getTopFollowed)
}

type batchFollowRequest struct {
	UserID    string   `json:"user_id"`
	AnchorIDs []string `json:"anchor_ids"`
}

func (s *Server) batchFollow(w http.ResponseWriter, r *http.Request) {
	var req batchFollowRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	results, err := s.svc.BatchFollow(req.UserID, req.AnchorIDs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}

type batchUnfollowRequest struct {
	UserID    string   `json:"user_id"`
	AnchorIDs []string `json:"anchor_ids"`
}

func (s *Server) batchUnfollow(w http.ResponseWriter, r *http.Request) {
	var req batchUnfollowRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchUnfollow(req.UserID, req.AnchorIDs); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) getFollowers(w http.ResponseWriter, r *http.Request) {
	anchorID := r.URL.Query().Get("anchor_id")
	results := s.svc.GetFollowersByAnchor(anchorID)
	httpx.OK(w, results)
}

func (s *Server) getFollowing(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	results := s.svc.GetFollowingByUser(userID)
	httpx.OK(w, results)
}

func (s *Server) getMutualFollows(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	results := s.svc.GetMutualFollows(userID)
	httpx.OK(w, results)
}

func (s *Server) getTopFollowed(w http.ResponseWriter, r *http.Request) {
	topN, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if topN <= 0 {
		topN = 10
	}
	results := s.svc.GetTopFollowedAnchors(topN)
	httpx.OK(w, results)
}
