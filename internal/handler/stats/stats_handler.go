package stats

import (
	"net/http"

	"live-streaming/internal/config"
	"live-streaming/internal/service"
	statssvc "live-streaming/internal/service/stats"
	"live-streaming/pkg/httpx"
	"live-streaming/pkg/logger"
)

type Handler struct {
	svc      *service.Service
	log      *logger.Logger
	cfg      *config.Config
	statsSvc *statssvc.StatsService
}

func NewHandler(svc *service.Service, log *logger.Logger, cfg *config.Config) *Handler {
	return &Handler{
		svc:      svc,
		log:      log,
		cfg:      cfg,
		statsSvc: statssvc.NewStatsService(svc.Store()),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/stats/overview", h.overview)
	mux.HandleFunc("GET /api/stats/rooms", h.roomStats)
	mux.HandleFunc("GET /api/stats/anchors", h.anchorStats)
}

func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	result := h.statsSvc.PlatformOverview()
	httpx.OK(w, result)
}

func (h *Handler) roomStats(w http.ResponseWriter, r *http.Request) {
	result := h.statsSvc.RoomStatsList()
	httpx.OK(w, result)
}

func (h *Handler) anchorStats(w http.ResponseWriter, r *http.Request) {
	result := h.statsSvc.AnchorStatsList()
	httpx.OK(w, result)
}
