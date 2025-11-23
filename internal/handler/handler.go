package handler

import (
	"avito/internal/models"
	"avito/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc service.HandlerService
}

func NewHandler(svc service.HandlerService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) PrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
}

func (h *Handler) SetupRoutes(router *gin.Engine) {
	router.POST("/team/add", h.CreateTeam)
	router.GET("/team/get", h.GetTeam)
	router.POST("/team/deactivate-users", h.DeactivateTeamUsers)

	router.POST("/users/setIsActive", h.SetUserActive)
	router.GET("/users/getReview", h.GetPRsByReviewer)

	router.POST("/pullRequest/create", h.CreatePR)
	router.POST("/pullRequest/merge", h.MergePR)
	router.POST("/pullRequest/reassign", h.ReassignReviewer)

	router.GET("/stats", h.GetStats)

	router.GET("/health", h.HealthCheck)
}

func createErrorResponse(code, message string) models.ErrorResponse {
	var response models.ErrorResponse
	response.Error.Code = code
	response.Error.Message = message
	return response
}
