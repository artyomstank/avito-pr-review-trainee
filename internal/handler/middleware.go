package handler

import (
	"avito/internal/logger"
	"avito/internal/metrics"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const (
	httpMethodPost = "POST"
	httpMethodGet  = "GET"
)

func MetricsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		m := metrics.Get()

		m.HTTPInFlightRequests.Inc()
		defer m.HTTPInFlightRequests.Dec()

		log := logger.GetLogger()

		c.Next()

		duration := time.Since(startTime).Seconds()
		handler := getHandlerName(c.Request.Method, c.Request.URL.Path)

		m.HTTPRequestDuration.Observe(duration)
		m.HTTPRequestsTotal.Inc()

		log.Info("HTTP request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("handler", handler),
			zap.Int("status", c.Writer.Status()),
			zap.Float64("duration_seconds", duration),
		)
	}
}

func getHandlerName(method, path string) string {
	m := map[string]map[string]string{
		httpMethodPost: {
			"/team/add":              "create_team",
			"/team/deactivate-users": "deactivate_team_users",
			"/users/setIsActive":     "set_user_active",
			"/pullRequest/create":    "create_pr",
			"/pullRequest/merge":     "merge_pr",
			"/pullRequest/reassign":  "reassign_reviewer",
		},
		httpMethodGet: {
			"/team/get":        "get_team",
			"/users/getReview": "get_user_prs",
			"/stats":           "get_stats",
			"/health":          "health_check",
		},
	}

	if handlers, ok := m[method]; ok {
		if handler, ok := handlers[path]; ok {
			return handler
		}
	}

	return "unknown"
}
