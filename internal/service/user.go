package service

import (
	"avito/internal/models"
	"context"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, userID string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	GetActiveUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error)
	GetUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error)
	DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (int64, error)
}
