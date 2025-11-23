package repository

import (
	"context"
)

<<<<<<< HEAD
// Repository defines all data access operations
type Repository interface {
	// Teams
	CreateTeam(ctx context.Context, team *models.Team) error
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	TeamExists(ctx context.Context, teamName string) (bool, error)

	// Users
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, userID string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	GetActiveUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error)
	GetUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error)
	DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (int64, error)

	// Pull Requests
	CreatePR(ctx context.Context, pr *models.PullRequest) error
	GetPR(ctx context.Context, prID string) (*models.PullRequest, error)
	UpdatePR(ctx context.Context, pr *models.PullRequest) error
	PRExists(ctx context.Context, prID string) (bool, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) ([]*models.PullRequest, error)
	GetOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]*models.PullRequest, error)

	// Statistics
	GetPRStats(ctx context.Context) (*models.PRStatistics, error)
	GetReviewerStats(ctx context.Context) (*models.ReviewerStatistics, error)
	GetTeamStats(ctx context.Context) (*models.TeamStatistics, error)

	// Connection management
=======
type Repository interface {
>>>>>>> cc056ed (final commit /w README)
	Close() error
	Ping(ctx context.Context) error
}
