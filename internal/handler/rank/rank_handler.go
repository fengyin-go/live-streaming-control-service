package rank

import (
	"net/http"
	"strconv"

	"live-streaming/internal/config"
	"live-streaming/internal/service"
	ranksvc "live-streaming/internal/service/rank"
	"live-streaming/pkg/httpx"
	"live-streaming/pkg/logger"
)

type Handler struct {
	svc     *service.Service
	log     *logger.Logger
	cfg     *config.Config
	rankSvc *ranksvc.RankService
}

func NewHandler(svc *service.Service, log *logger.Logger, cfg *config.Config) *Handler {
	return &Handler{
		svc:     svc,
		log:     log,
		cfg:     cfg,
		rankSvc: ranksvc.NewRankService(svc.Store()),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/rank/gift-income-anchor", h.giftIncomeByAnchor)
	mux.HandleFunc("GET /api/rank/gift-income-room", h.giftIncomeByRoom)
	mux.HandleFunc("GET /api/rank/danmaku-active", h.danmakuActive)
	mux.HandleFunc("GET /api/rank/hot-rooms", h.hotRooms)
	mux.HandleFunc("GET /api/rank/followers", h.followerRank)
}

func parseTopN(r *http.Request, defaultN int) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("n"))
	if n <= 0 {
		n = defaultN
	}
	if n > 100 {
		n = 100
	}
	return n
}

func (h *Handler) giftIncomeByAnchor(w http.ResponseWriter, r *http.Request) {
	n := parseTopN(r, 10)
	result := h.rankSvc.GiftIncomeByAnchor(n)
	httpx.OK(w, result)
}

func (h *Handler) giftIncomeByRoom(w http.ResponseWriter, r *http.Request) {
	n := parseTopN(r, 10)
	result := h.rankSvc.GiftIncomeByRoom(n)
	httpx.OK(w, result)
}

func (h *Handler) danmakuActive(w http.ResponseWriter, r *http.Request) {
	n := parseTopN(r, 10)
	result := h.rankSvc.DanmakuActive(n)
	httpx.OK(w, result)
}

func (h *Handler) hotRooms(w http.ResponseWriter, r *http.Request) {
	n := parseTopN(r, 10)
	result := h.rankSvc.HotRooms(n)
	httpx.OK(w, result)
}

func (h *Handler) followerRank(w http.ResponseWriter, r *http.Request) {
	n := parseTopN(r, 10)
	result := h.rankSvc.FollowerTopN(n)
	httpx.OK(w, result)
}
