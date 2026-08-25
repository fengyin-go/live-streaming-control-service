package handler

import (
	"net/http"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerBroadcastRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/broadcasts", s.createBroadcast)
	mux.HandleFunc("GET /api/broadcasts", s.listBroadcasts)
	mux.HandleFunc("DELETE /api/broadcasts/{id}", s.deleteBroadcast)
}

type createBroadcastRequest struct {
	RoomID   string `json:"room_id"`
	SenderID string `json:"sender_id"`
	Content  string `json:"content"`
	Type     string `json:"type"`
}

func (s *Server) createBroadcast(w http.ResponseWriter, r *http.Request) {
	var req createBroadcastRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	b, err := s.svc.CreateBroadcast(req.RoomID, req.SenderID, req.Content, req.Type)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, b)
}

func (s *Server) listBroadcasts(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room_id")
	results := s.svc.ListBroadcastsByRoom(roomID)
	httpx.OK(w, results)
}

func (s *Server) deleteBroadcast(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteBroadcast(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
