package export

import (
	"net/http"

	"live-streaming/internal/config"
	"live-streaming/internal/service"
	exportsvc "live-streaming/internal/service/export"
	"live-streaming/pkg/httpx"
	"live-streaming/pkg/logger"
)

type Handler struct {
	svc       *service.Service
	log       *logger.Logger
	cfg       *config.Config
	exportSvc *exportsvc.ExportService
}

func NewHandler(svc *service.Service, log *logger.Logger, cfg *config.Config) *Handler {
	return &Handler{
		svc:       svc,
		log:       log,
		cfg:       cfg,
		exportSvc: exportsvc.NewExportService(svc.Store()),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/export/full", h.fullExport)
	mux.HandleFunc("GET /api/export/rooms", h.roomSummary)
	mux.HandleFunc("GET /api/export/anchors", h.anchorSummary)
}

func (h *Handler) fullExport(w http.ResponseWriter, r *http.Request) {
	data, err := h.exportSvc.FullExport()
	if err != nil {
		httpx.InternalError(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=export.json")
	w.Write(data)
}

func (h *Handler) roomSummary(w http.ResponseWriter, r *http.Request) {
	data, err := h.exportSvc.RoomSummary()
	if err != nil {
		httpx.InternalError(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=rooms.json")
	w.Write(data)
}

func (h *Handler) anchorSummary(w http.ResponseWriter, r *http.Request) {
	data, err := h.exportSvc.AnchorSummary()
	if err != nil {
		httpx.InternalError(w, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=anchors.json")
	w.Write(data)
}
