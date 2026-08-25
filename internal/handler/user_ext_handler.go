package handler

import (
	"net/http"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerUserExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/users/{id}/ban", s.banUser)
	mux.HandleFunc("POST /api/users/{id}/unban", s.unbanUser)
	mux.HandleFunc("POST /api/users/batch-ban", s.batchBanUsers)
	mux.HandleFunc("POST /api/users/{id}/upgrade", s.upgradeUser)
	mux.HandleFunc("GET /api/users/by-nickname", s.getUserByNickname)
}

func (s *Server) banUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := s.svc.BanUser(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

func (s *Server) unbanUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := s.svc.UnbanUser(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

type batchBanRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchBanUsers(w http.ResponseWriter, r *http.Request) {
	var req batchBanRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchBanUsers(req.IDs); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) upgradeUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := s.svc.UpgradeUserLevel(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

func (s *Server) getUserByNickname(w http.ResponseWriter, r *http.Request) {
	nickname := r.URL.Query().Get("nickname")
	user, err := s.svc.GetUserByNickname(nickname)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}
