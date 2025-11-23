package handler

import (
	"avito/internal/models"
	"avito/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) SetUserActive(c *gin.Context) {
	var request models.SetUserActiveRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	user, err := h.svc.SetUserActive(c.Request.Context(), request.UserID, request.IsActive)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) GetPRsByReviewer(c *gin.Context) {
	userID := c.Query("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", "user_id is required"))
		return
	}

	response, err := h.svc.GetPRsByReviewer(c.Request.Context(), userID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, response)
}
