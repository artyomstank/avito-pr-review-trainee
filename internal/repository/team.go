package repository

import (
	"avito/internal/models"
	"context"
)

type TeamRepositoryImpl struct {
	*PostgresRepository
}

func (r *TeamRepositoryImpl) CreateTeam(ctx context.Context, team *models.Team) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	_, err = tx.Exec(ctx, "INSERT INTO teams (name) VALUES ($1)", team.TeamName)
	if err != nil {
		return err
	}

	for _, member := range team.Members {
		_, err = tx.Exec(ctx, `
            INSERT INTO users (id, username, is_active, team_name) 
            VALUES ($1, $2, $3, $4)
            ON CONFLICT (id) DO UPDATE SET 
                username = EXCLUDED.username,
                is_active = EXCLUDED.is_active,
                team_name = EXCLUDED.team_name
        `, member.UserID, member.Username, member.IsActive, team.TeamName)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *TeamRepositoryImpl) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	var team models.Team
	team.TeamName = teamName

	rows, err := r.pool.Query(ctx, `
        SELECT u.id, u.username, u.is_active 
        FROM users u
        WHERE u.team_name = $1
        ORDER BY u.id
    `, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var member models.TeamMember
		if err := rows.Scan(&member.UserID, &member.Username, &member.IsActive); err != nil {
			return nil, err
		}
		team.Members = append(team.Members, member)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return &team, nil
}

func (r *TeamRepositoryImpl) TeamExists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)", teamName).Scan(&exists)
	return exists, err
}
