package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerUserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/users", s.createUser)
	mux.HandleFunc("GET /api/users", s.listUsers)
	mux.HandleFunc("GET /api/users/{id}", s.getUser)
	mux.HandleFunc("PUT /api/users/{id}", s.updateUser)
	mux.HandleFunc("POST /api/users/{id}/recharge", s.rechargeUser)
	mux.HandleFunc("DELETE /api/users/{id}", s.deleteUser)
}

type createUserRequest struct {
	Nickname string `json:"nickname"`
	Level    int    `json:"level"`
	Exp      int    `json:"exp"`
	Balance  int    `json:"balance"`
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	user, err := s.svc.CreateUser(model.User{Nickname: req.Nickname, Level: req.Level, Exp: req.Exp, Balance: req.Balance})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, user)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.UserFilter{
		Status:   r.URL.Query().Get("status"),
		Keyword:  r.URL.Query().Get("keyword"),
		MinLevel: 0,
	}
	items, total, err := s.svc.ListUsers(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	user, err := s.svc.GetUser(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

type updateUserRequest struct {
	Nickname string `json:"nickname"`
	Status   string `json:"status"`
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateUserRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	user, err := s.svc.UpdateUser(id, model.User{Nickname: req.Nickname, Status: req.Status})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

type rechargeRequest struct {
	Amount int `json:"amount"`
}

func (s *Server) rechargeUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req rechargeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	user, err := s.svc.RechargeUser(id, req.Amount)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, user)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteUser(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
