package handler

import (
	"avito/internal/models"
	"avito/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreatePR(c *gin.Context) {
	var request models.CreatePRRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	pr, err := h.svc.CreatePR(c.Request.Context(), &request)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			switch serviceErr.Code {
			case "PR_EXISTS":
				c.JSON(http.StatusConflict, createErrorResponse(serviceErr.Code, serviceErr.Message))
			case "NOT_FOUND":
				c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			default:
				c.JSON(http.StatusInternalServerError, createErrorResponse(serviceErr.Code, serviceErr.Message))
			}
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{"pr": pr})
}

func (h *Handler) MergePR(c *gin.Context) {
	var request models.MergePRRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	pr, err := h.svc.MergePR(c.Request.Context(), request.PullRequestID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{"pr": pr})
}

func (h *Handler) ReassignReviewer(c *gin.Context) {
	var request models.ReassignReviewerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	pr, newReviewerID, err := h.svc.ReassignReviewer(c.Request.Context(), request.PullRequestID, request.OldUserID)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			switch serviceErr.Code {
			case "PR_MERGED", "NOT_ASSIGNED", "NO_CANDIDATE":
				c.JSON(http.StatusConflict, createErrorResponse(serviceErr.Code, serviceErr.Message))
			case "NOT_FOUND":
				c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			default:
				c.JSON(http.StatusInternalServerError, createErrorResponse(serviceErr.Code, serviceErr.Message))
			}
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	response := models.ReassignReviewerResponse{
		PR:         pr,
		ReplacedBy: newReviewerID,
	}

	c.JSON(http.StatusOK, response)
}
