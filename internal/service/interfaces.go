package service

import (
	"avito/internal/models"
	"context"
)

type Service interface {
	CreateTeam(ctx context.Context, team *models.Team) error
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)

	SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (*models.DeactivationResult, error)

	CreatePR(ctx context.Context, prRequest *models.CreatePRRequest) (*models.PullRequest, error)
	MergePR(ctx context.Context, prID string) (*models.PullRequest, error)
	ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) (*models.UserPRsResponse, error)

	GetStats(ctx context.Context) (*models.Statistics, error)
}

type ServiceError struct {
	Code    string
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}
