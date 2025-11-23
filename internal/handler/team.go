package handler

import (
	"avito/internal/models"
	"avito/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateTeam(c *gin.Context) {
	var request models.CreateTeamRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	team := &models.Team{
		TeamName: request.TeamName,
		Members:  request.Members,
	}

	if err := h.svc.CreateTeam(c.Request.Context(), team); err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			switch serviceErr.Code {
			case "TEAM_EXISTS":
				c.JSON(http.StatusBadRequest, createErrorResponse(serviceErr.Code, serviceErr.Message))
			default:
				c.JSON(http.StatusInternalServerError, createErrorResponse(serviceErr.Code, serviceErr.Message))
			}
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{"team": team})
}

func (h *Handler) GetTeam(c *gin.Context) {
	teamName := c.Query("team_name")
	if teamName == "" {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", "team_name is required"))
		return
	}

	team, err := h.svc.GetTeam(c.Request.Context(), teamName)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			c.JSON(http.StatusNotFound, createErrorResponse(serviceErr.Code, serviceErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, team)
}

func (h *Handler) DeactivateTeamUsers(c *gin.Context) {
	var request models.DeactivateTeamUsersRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", err.Error()))
		return
	}

	if request.TeamName == "" {
		c.JSON(http.StatusBadRequest, createErrorResponse("INVALID_REQUEST", "team_name is required"))
		return
	}

	result, err := h.svc.DeactivateTeamUsers(c.Request.Context(), request.TeamName, request.UserIDs)
	if err != nil {
		if serviceErr, ok := err.(*service.ServiceError); ok {
			c.JSON(http.StatusInternalServerError, createErrorResponse(serviceErr.Code, serviceErr.Message))
			return
		}
		c.JSON(http.StatusInternalServerError, createErrorResponse("INTERNAL_ERROR", err.Error()))
		return
	}

	c.JSON(http.StatusOK, result)
}
