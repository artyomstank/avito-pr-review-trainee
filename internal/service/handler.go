package service

import (
	"avito/internal/models"
	"context"

	"github.com/gin-gonic/gin"
)

type TeamHandler interface {
	CreateTeam(c *gin.Context)
	GetTeam(c *gin.Context)
	DeactivateTeamUsers(c *gin.Context)
}

type UserHandler interface {
	SetUserActive(c *gin.Context)
	GetPRsByReviewer(c *gin.Context)
}

type PRHandler interface {
	CreatePR(c *gin.Context)
	MergePR(c *gin.Context)
	ReassignReviewer(c *gin.Context)
}

type StatsHandler interface {
	GetStats(c *gin.Context)
}

type HealthHandler interface {
	HealthCheck(c *gin.Context)
}

type AllHandlers interface {
	TeamHandler
	UserHandler
	PRHandler
	StatsHandler
	HealthHandler
}

type HandlerService interface {
	CreateTeam(ctx context.Context, team *models.Team) error
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)

	SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) (*models.UserPRsResponse, error)

	CreatePR(ctx context.Context, prRequest *models.CreatePRRequest) (*models.PullRequest, error)
	MergePR(ctx context.Context, prID string) (*models.PullRequest, error)

	ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error)
	DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (*models.DeactivationResult, error)
	GetStats(ctx context.Context) (*models.Statistics, error)
}
