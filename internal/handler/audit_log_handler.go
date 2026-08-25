package handler

import (
	"net/http"

	"live-streaming/internal/model"
	"live-streaming/pkg/httpx"
)

func (s *Server) registerAuditLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/audit-logs", s.listAuditLogs)
	mux.HandleFunc("GET /api/audit-logs/{id}", s.getAuditLog)
	mux.HandleFunc("DELETE /api/audit-logs/{id}", s.deleteAuditLog)
}

func (s *Server) listAuditLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.AuditLogFilter{
		DanmakuID: r.URL.Query().Get("danmaku_id"),
		Result:    r.URL.Query().Get("result"),
		Auditor:   r.URL.Query().Get("auditor"),
	}
	items, total, err := s.svc.ListAuditLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getAuditLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	log, err := s.svc.GetAuditLog(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, log)
}

func (s *Server) deleteAuditLog(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.svc.DeleteAuditLog(id); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
