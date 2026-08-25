// Package handler 实现 HTTP 处理器层。
package handler

import (
	"errors"
	"net/http"
	"runtime/debug"
	"time"

	"live-streaming/internal/config"
	"live-streaming/internal/handler/export"
	"live-streaming/internal/handler/rank"
	"live-streaming/internal/handler/stats"
	"live-streaming/internal/model"
	"live-streaming/internal/service"
	"live-streaming/internal/store"
	"live-streaming/pkg/httpx"
	"live-streaming/pkg/logger"
)

type Server struct {
	svc          *service.Service
	log          *logger.Logger
	cfg          *config.Config
	rankHandler  *rank.Handler
	statsHandler *stats.Handler
	exportHdl    *export.Handler
}

func NewServer(svc *service.Service, log *logger.Logger, cfg *config.Config) *Server {
	return &Server{
		svc:          svc,
		log:          log,
		cfg:          cfg,
		rankHandler:  rank.NewHandler(svc, log, cfg),
		statsHandler: stats.NewHandler(svc, log, cfg),
		exportHdl:    export.NewHandler(svc, log, cfg),
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	s.registerRoomRoutes(mux)
	s.registerRoomExtRoutes(mux)
	s.registerRoomScheduleRoutes(mux)
	s.registerAnchorRoutes(mux)
	s.registerAnchorExtRoutes(mux)
	s.registerDanmakuRoutes(mux)
	s.registerDanmakuExtRoutes(mux)
	s.registerGiftRoutes(mux)
	s.registerGiftExtRoutes(mux)
	s.registerGiftRecordRoutes(mux)
	s.registerFollowRoutes(mux)
	s.registerFollowExtRoutes(mux)
	s.registerUserRoutes(mux)
	s.registerUserExtRoutes(mux)
	s.registerAuditLogRoutes(mux)
	s.registerBroadcastRoutes(mux)
	s.rankHandler.RegisterRoutes(mux)
	s.statsHandler.RegisterRoutes(mux)
	s.exportHdl.RegisterRoutes(mux)
	return s.loggingMiddleware(s.recoveryMiddleware(s.authMiddleware(s.rateLimitMiddleware(mux))))
}

func (s *Server) maxPageSize() int {
	if s.cfg != nil && s.cfg.MaxPageSize > 0 {
		return s.cfg.MaxPageSize
	}
	return 100
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		s.log.Infof("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Errorf("panic: %v\n%s", rec, debug.Stack())
				httpx.InternalError(w, "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case model.IsValidationError(err):
		httpx.BadRequest(w, err.Error())
	case errors.Is(err, store.ErrNotFound):
		httpx.NotFound(w, err.Error())
	case errors.Is(err, store.ErrConflict):
		httpx.Conflict(w, err.Error())
	default:
		httpx.InternalError(w, err.Error())
	}
}
