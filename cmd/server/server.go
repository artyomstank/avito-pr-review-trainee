package server

import (
	"avito/internal/handler"
	"avito/internal/logger"
	"avito/internal/service"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

type Server struct {
	engine  *gin.Engine
	service service.Service
	log     *zap.Logger
}

func NewServer(svc service.Service) *Server {
	return &Server{
		service: svc,
		log:     logger.GetLogger(),
	}
}

func (s *Server) Setup() *gin.Engine {
	s.engine = gin.Default()

	s.engine.Use(handler.MetricsMiddleware())

	h := handler.NewHandler(s.service)

	s.engine.GET("/health", h.HealthCheck)

	teamsGroup := s.engine.Group("/team")
	teamsGroup.POST("/add", h.CreateTeam)
	teamsGroup.GET("/get", h.GetTeam)
	teamsGroup.POST("/deactivate-users", h.DeactivateTeamUsers)

	usersGroup := s.engine.Group("/users")
	usersGroup.POST("/setIsActive", h.SetUserActive)
	usersGroup.GET("/getReview", h.GetPRsByReviewer)

	prGroup := s.engine.Group("/pullRequest")
	prGroup.POST("/create", h.CreatePR)
	prGroup.POST("/merge", h.MergePR)
	prGroup.POST("/reassign", h.ReassignReviewer)

	s.engine.GET("/stats", h.GetStats)

	s.log.Info("Server routes configured successfully")
	return s.engine
}

func (s *Server) GetEngine() *gin.Engine {
	if s.engine == nil {
		s.Setup()
	}
	return s.engine
}

func (s *Server) StartMetricsServer() {
	go func() {
		s.log.Info("Prometheus metrics server starting on :9090")
		http.Handle("/metrics", promhttp.Handler())
		server := &http.Server{
			Addr:         ":9090",
			Handler:      nil,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		}
		if err := server.ListenAndServe(); err != nil {
			s.log.Error("Prometheus metrics server error", zap.Error(err))
		}
	}()
}

func (s *Server) Run(port string) error {
	engine := s.GetEngine()
	s.log.Info("Server starting", zap.String("port", port))
	return engine.Run(":" + port)
}
