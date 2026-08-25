package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerRoomExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rooms/batch", s.batchCreateRooms)
	mux.HandleFunc("POST /api/rooms/batch-delete", s.batchDeleteRooms)
	mux.HandleFunc("POST /api/rooms/{id}/enter", s.enterRoom)
	mux.HandleFunc("POST /api/rooms/{id}/leave", s.leaveRoom)
	mux.HandleFunc("GET /api/rooms/categories", s.listCategories)
	mux.HandleFunc("POST /api/rooms/{id}/clone", s.cloneRoom)
}

type batchCreateRoomsRequest struct {
	Rooms []struct {
		Title    string `json:"title"`
		Category string `json:"category"`
		AnchorID string `json:"anchor_id"`
		CoverURL string `json:"cover_url"`
	} `json:"rooms"`
}

func (s *Server) batchCreateRooms(w http.ResponseWriter, r *http.Request) {
	var req batchCreateRoomsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	inputs := make([]model.Room, 0, len(req.Rooms))
	for _, room := range req.Rooms {
		inputs = append(inputs, model.Room{Title: room.Title, Category: room.Category, AnchorID: room.AnchorID, CoverURL: room.CoverURL})
	}
	results, err := s.svc.BatchCreateRooms(inputs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}

type batchDeleteRoomsRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchDeleteRooms(w http.ResponseWriter, r *http.Request) {
	var req batchDeleteRoomsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchDeleteRooms(req.IDs); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type enterRoomRequest struct {
	UserID string `json:"user_id"`
}

func (s *Server) enterRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req enterRoomRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	room, err := s.svc.EnterRoom(id, req.UserID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}

func (s *Server) leaveRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	room, err := s.svc.LeaveRoom(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}

func (s *Server) listCategories(w http.ResponseWriter, r *http.Request) {
	cats := s.svc.ListRoomCategories()
	httpx.OK(w, cats)
}

type cloneRoomRequest struct {
	NewTitle string `json:"new_title"`
}

func (s *Server) cloneRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req cloneRoomRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	room, err := s.svc.CloneRoom(id, req.NewTitle)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, room)
}
