package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerGiftRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/gifts", s.createGift)
	mux.HandleFunc("GET /api/gifts", s.listGifts)
	mux.HandleFunc("GET /api/gifts/{id}", s.getGift)
	mux.HandleFunc("PUT /api/gifts/{id}", s.updateGift)
	mux.HandleFunc("DELETE /api/gifts/{id}", s.deleteGift)
}

type createGiftRequest struct {
	Name    string `json:"name"`
	IconURL string `json:"icon_url"`
	Price   int    `json:"price"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

func (s *Server) createGift(w http.ResponseWriter, r *http.Request) {
	var req createGiftRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	gift, err := s.svc.CreateGift(model.Gift{Name: req.Name, IconURL: req.IconURL, Price: req.Price, Type: req.Type, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, gift)
}

func (s *Server) listGifts(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.GiftFilter{
		Type:    r.URL.Query().Get("type"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	enabledStr := r.URL.Query().Get("enabled")
	if enabledStr == "true" {
		t := true
		filter.Enabled = &t
	} else if enabledStr == "false" {
		f := false
		filter.Enabled = &f
	}
	items, total, err := s.svc.ListGifts(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getGift(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	gift, err := s.svc.GetGift(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, gift)
}

type updateGiftRequest struct {
	Name    string `json:"name"`
	IconURL string `json:"icon_url"`
	Price   int    `json:"price"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

func (s *Server) updateGift(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req updateGiftRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	gift, err := s.svc.UpdateGift(id, model.Gift{Name: req.Name, IconURL: req.IconURL, Price: req.Price, Type: req.Type, Enabled: req.Enabled})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, gift)
}

func (s *Server) deleteGift(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteGift(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
