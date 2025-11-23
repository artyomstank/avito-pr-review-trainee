package repository

import (
	"avito/internal/models"
	"context"
)

type UserRepositoryImpl struct {
	*PostgresRepository
}

func (r *UserRepositoryImpl) CreateUser(ctx context.Context, user *models.User) error {
	query := `
        INSERT INTO users (id, username, is_active, team_name) 
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (id) DO UPDATE SET 
            username = EXCLUDED.username,
            is_active = EXCLUDED.is_active,
            team_name = EXCLUDED.team_name
    `
	_, err := r.pool.Exec(ctx, query, user.UserID, user.Username, user.IsActive, user.TeamName)
	return err
}

func (r *UserRepositoryImpl) GetUser(ctx context.Context, userID string) (*models.User, error) {
	query := `SELECT id, username, is_active, team_name FROM users WHERE id = $1`

	var user models.User
	err := r.pool.QueryRow(ctx, query, userID).Scan(&user.UserID, &user.Username, &user.IsActive, &user.TeamName)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepositoryImpl) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
        UPDATE users 
        SET username = $2, is_active = $3, team_name = $4
        WHERE id = $1
    `
	_, err := r.pool.Exec(ctx, query, user.UserID, user.Username, user.IsActive, user.TeamName)
	return err
}

func (r *UserRepositoryImpl) GetActiveUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error) {
	query := `
        SELECT id, username, is_active, team_name 
        FROM users 
        WHERE team_name = $1 AND is_active = true
        ORDER BY id
    `

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.IsActive, &user.TeamName); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	return users, rows.Err()
}

func (r *UserRepositoryImpl) GetUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error) {
	query := `
        SELECT id, username, is_active, team_name 
        FROM users 
        WHERE team_name = $1
        ORDER BY id
    `

	rows, err := r.pool.Query(ctx, query, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.IsActive, &user.TeamName); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	return users, rows.Err()
}

func (r *UserRepositoryImpl) DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (int64, error) {
	query := `UPDATE users SET is_active = false WHERE team_name = $1 AND id = ANY($2)`

	result, err := r.pool.Exec(ctx, query, teamName, userIDs)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}
