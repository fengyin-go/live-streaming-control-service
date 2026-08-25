package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerRoomRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rooms", s.createRoom)
	mux.HandleFunc("GET /api/rooms", s.listRooms)
	mux.HandleFunc("GET /api/rooms/{id}", s.getRoom)
	mux.HandleFunc("PUT /api/rooms/{id}", s.updateRoom)
	mux.HandleFunc("DELETE /api/rooms/{id}", s.deleteRoom)
	mux.HandleFunc("POST /api/rooms/{id}/start", s.startLive)
	mux.HandleFunc("POST /api/rooms/{id}/end", s.endLive)
}

type createRoomRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	AnchorID string `json:"anchor_id"`
	CoverURL string `json:"cover_url"`
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	room, err := s.svc.CreateRoom(model.Room{Title: req.Title, Category: req.Category, AnchorID: req.AnchorID, CoverURL: req.CoverURL})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, room)
}

func (s *Server) listRooms(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.RoomFilter{
		Category: r.URL.Query().Get("category"),
		Status:   r.URL.Query().Get("status"),
		AnchorID: r.URL.Query().Get("anchor_id"),
		Keyword:  r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListRooms(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	room, err := s.svc.GetRoom(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}

type updateRoomRequest struct {
	Title    string `json:"title"`
	Category string `json:"category"`
	CoverURL string `json:"cover_url"`
}

func (s *Server) updateRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateRoomRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	room, err := s.svc.UpdateRoom(id, model.Room{Title: req.Title, Category: req.Category, CoverURL: req.CoverURL})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}

func (s *Server) deleteRoom(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteRoom(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

func (s *Server) startLive(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	room, err := s.svc.StartLive(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}

func (s *Server) endLive(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	room, err := s.svc.EndLive(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, room)
}
