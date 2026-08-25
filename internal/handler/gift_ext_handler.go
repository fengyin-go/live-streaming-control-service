package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerGiftExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/gifts/batch", s.batchCreateGifts)
	mux.HandleFunc("POST /api/gifts/{id}/toggle", s.toggleGift)
	mux.HandleFunc("GET /api/gifts/by-type", s.giftsByType)
	mux.HandleFunc("POST /api/gifts/combo", s.createGiftCombo)
}

type batchCreateGiftsRequest struct {
	Gifts []struct {
		Name    string `json:"name"`
		IconURL string `json:"icon_url"`
		Price   int    `json:"price"`
		Type    string `json:"type"`
		Enabled bool   `json:"enabled"`
	} `json:"gifts"`
}

func (s *Server) batchCreateGifts(w http.ResponseWriter, r *http.Request) {
	var req batchCreateGiftsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	inputs := make([]model.Gift, 0, len(req.Gifts))
	for _, g := range req.Gifts {
		inputs = append(inputs, model.Gift{Name: g.Name, IconURL: g.IconURL, Price: g.Price, Type: g.Type, Enabled: g.Enabled})
	}
	results, err := s.svc.BatchCreateGifts(inputs)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}

func (s *Server) toggleGift(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	gift, err := s.svc.ToggleGiftEnabled(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, gift)
}

func (s *Server) giftsByType(w http.ResponseWriter, r *http.Request) {
	giftType := r.URL.Query().Get("type")
	results := s.svc.GetGiftsByType(giftType)
	httpx.OK(w, results)
}

type createGiftComboRequest struct {
	RoomID   string `json:"room_id"`
	UserID   string `json:"user_id"`
	GiftID   string `json:"gift_id"`
	Quantity int    `json:"quantity"`
}

func (s *Server) createGiftCombo(w http.ResponseWriter, r *http.Request) {
	var req createGiftComboRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	results, err := s.svc.CreateGiftCombo(req.RoomID, req.UserID, req.GiftID, req.Quantity)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, results)
}
