package handler

import (
	"net/http"

	"live-streaming/pkg/httpx"
)

func (s *Server) registerAnchorExtRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/anchors/{id}/ban", s.banAnchor)
	mux.HandleFunc("POST /api/anchors/{id}/unban", s.unbanAnchor)
	mux.HandleFunc("GET /api/anchors/by-level", s.anchorsByLevel)
	mux.HandleFunc("POST /api/anchors/batch-verify", s.batchVerifyAnchors)
	mux.HandleFunc("POST /api/anchors/{id}/transfer", s.transferAnchorIncome)
}

func (s *Server) banAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	anchor, err := s.svc.BanAnchor(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}

func (s *Server) unbanAnchor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	anchor, err := s.svc.UnbanAnchor(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}

func (s *Server) anchorsByLevel(w http.ResponseWriter, r *http.Request) {
	minLevel := 0
	if v := r.URL.Query().Get("min_level"); v != "" {
		minLevel = 0
	}
	results := s.svc.GetAnchorsByLevel(minLevel)
	httpx.OK(w, results)
}

type batchVerifyAnchorsRequest struct {
	IDs []string `json:"ids"`
}

func (s *Server) batchVerifyAnchors(w http.ResponseWriter, r *http.Request) {
	var req batchVerifyAnchorsRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	if err := s.svc.BatchVerifyAnchors(req.IDs); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}

type transferIncomeRequest struct {
	Amount int `json:"amount"`
}

func (s *Server) transferAnchorIncome(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req transferIncomeRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	anchor, err := s.svc.TransferAnchorIncome(id, req.Amount)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, anchor)
}
