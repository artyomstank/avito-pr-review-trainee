package service

import (
	"avito/internal/models"
	"context"
)

type TeamRepository interface {
	CreateTeam(ctx context.Context, team *models.Team) error
	GetTeam(ctx context.Context, teamName string) (*models.Team, error)
	TeamExists(ctx context.Context, teamName string) (bool, error)
}

type TeamService struct {
	teamRepo TeamRepository
}

func NewTeamService(repo TeamRepository) *TeamService {
	return &TeamService{
		teamRepo: repo,
	}
}

func (s *TeamService) CreateTeam(ctx context.Context, team *models.Team) error {
	exists, err := s.teamRepo.TeamExists(ctx, team.TeamName)
	if err != nil {
		return err
	}
	if exists {
		return &ServiceError{Code: "TEAM_EXISTS", Message: "team_name already exists"}
	}

	return s.teamRepo.CreateTeam(ctx, team)
}

func (s *TeamService) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	team, err := s.teamRepo.GetTeam(ctx, teamName)
	if err != nil {
		return nil, err
	}
	if team == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "team not found"}
	}
	return team, nil
}
