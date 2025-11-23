package repository

import (
	"avito/internal/models"
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Close() error {
	r.pool.Close()
	return nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.pool.Ping(ctx)
}

func (r *PostgresRepository) CreateTeam(ctx context.Context, team *models.Team) error {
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

func (r *PostgresRepository) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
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

func (r *PostgresRepository) TeamExists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)
    `, teamName).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user *models.User) error {
	_, err := r.pool.Exec(ctx, `
        INSERT INTO users (id, username, team_name, is_active) 
        VALUES ($1, $2, $3, $4)
    `, user.UserID, user.Username, user.TeamName, user.IsActive)
	return err
}

func (r *PostgresRepository) GetUser(ctx context.Context, userID string) (*models.User, error) {
	var user models.User
	err := r.pool.QueryRow(ctx, `
        SELECT id, username, team_name, is_active 
        FROM users WHERE id = $1
    `, userID).Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &user, err
}

func (r *PostgresRepository) UpdateUser(ctx context.Context, user *models.User) error {
	_, err := r.pool.Exec(ctx, `
        UPDATE users 
        SET username = $1, team_name = $2, is_active = $3 
        WHERE id = $4
    `, user.Username, user.TeamName, user.IsActive, user.UserID)
	return err
}

func (r *PostgresRepository) GetActiveUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT id, username, team_name, is_active 
        FROM users 
        WHERE team_name = $1 AND is_active = true
        ORDER BY id
    `, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return users, nil
}

func (r *PostgresRepository) GetUsersByTeam(ctx context.Context, teamName string) ([]*models.User, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT id, username, team_name, is_active 
        FROM users 
        WHERE team_name = $1
        ORDER BY id
    `, teamName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.UserID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return users, nil
}

func (r *PostgresRepository) CreatePR(ctx context.Context, pr *models.PullRequest) error {
	_, err := r.pool.Exec(ctx, `
        INSERT INTO pull_requests (id, title, author_id, status, reviewers, created_at) 
        VALUES ($1, $2, $3, $4, $5, $6)
    `, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, pr.AssignedReviewers, time.Now())
	return err
}

func (r *PostgresRepository) GetPR(ctx context.Context, prID string) (*models.PullRequest, error) {
	var pr models.PullRequest
	var createdAt time.Time
	var mergedAt *time.Time

	err := r.pool.QueryRow(ctx, `
        SELECT id, title, author_id, status, reviewers, created_at, merged_at 
        FROM pull_requests WHERE id = $1
    `, prID).Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.AssignedReviewers, &createdAt, &mergedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	pr.CreatedAt = &createdAt
	pr.MergedAt = mergedAt

	return &pr, nil
}

func (r *PostgresRepository) UpdatePR(ctx context.Context, pr *models.PullRequest) error {
	_, err := r.pool.Exec(ctx, `
        UPDATE pull_requests 
        SET title = $1, status = $2, reviewers = $3, merged_at = $4
        WHERE id = $5
    `, pr.PullRequestName, pr.Status, pr.AssignedReviewers, pr.MergedAt, pr.PullRequestID)
	return err
}

func (r *PostgresRepository) PRExists(ctx context.Context, prID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `
        SELECT EXISTS(SELECT 1 FROM pull_requests WHERE id = $1)
    `, prID).Scan(&exists)
	return exists, err
}

func (r *PostgresRepository) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]*models.PullRequest, error) {
	rows, err := r.pool.Query(ctx, `
        SELECT id, title, author_id, status, reviewers, created_at, merged_at 
        FROM pull_requests 
        WHERE $1 = ANY(reviewers)
        ORDER BY created_at DESC
    `, reviewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		var createdAt time.Time
		var mergedAt *time.Time

		err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.AssignedReviewers, &createdAt, &mergedAt)
		if err != nil {
			return nil, err
		}

		pr.CreatedAt = &createdAt
		pr.MergedAt = mergedAt

		prs = append(prs, &pr)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return prs, nil
}

func (r *PostgresRepository) GetPRStats(ctx context.Context) (*models.PRStatistics, error) {
	stats := &models.PRStatistics{}

	var openCount int64
	var mergedCount int64
	var totalCount int64

	err := r.pool.QueryRow(ctx, `
		SELECT 
			COUNT(*),
			COALESCE(SUM(CASE WHEN status = 'OPEN' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN status = 'MERGED' THEN 1 ELSE 0 END), 0)
		FROM pull_requests
	`).Scan(&totalCount, &openCount, &mergedCount)

	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	stats.TotalPRs = totalCount
	stats.OpenPRs = openCount
	stats.MergedPRs = mergedCount

	if totalCount > 0 {
		stats.MergeRatio = float64(mergedCount) / float64(totalCount)
	}

	var avgReviewers float64
	var maxReviewers int
	var minReviewers int

	// For average, we'll calculate based on cardinality
	err = r.pool.QueryRow(ctx, `
		SELECT 
			COALESCE(AVG(COALESCE(cardinality(reviewers), 0)), 0)::float8,
			COALESCE(MAX(COALESCE(cardinality(reviewers), 0)), 0)::integer,
			COALESCE(MIN(COALESCE(cardinality(reviewers), 0)), 0)::integer
		FROM pull_requests
	`).Scan(&avgReviewers, &maxReviewers, &minReviewers)

	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	stats.AvgReviewers = avgReviewers
	stats.MaxReviewers = maxReviewers
	stats.MinReviewers = minReviewers

	return stats, nil
}

func (r *PostgresRepository) GetReviewerStats(ctx context.Context) (*models.ReviewerStatistics, error) {
	stats := &models.ReviewerStatistics{
		AssignmentsByUser: make(map[string]int64),
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, reviewers FROM pull_requests WHERE reviewers IS NOT NULL
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totalAssignments int64 = 0
	maxAssignments := int64(0)
	reviewerCount := int64(0)
	mostFrequentReviewer := ""

	for rows.Next() {
		var prID string
		var reviewers []string

		if err := rows.Scan(&prID, &reviewers); err != nil {
			return nil, err
		}

		for _, reviewer := range reviewers {
			stats.AssignmentsByUser[reviewer]++
			totalAssignments++
		}
	}
	for reviewer, count := range stats.AssignmentsByUser {
		if count > maxAssignments {
			maxAssignments = count
			mostFrequentReviewer = reviewer
		}
		reviewerCount++
	}

	stats.TotalAssignments = totalAssignments
	stats.MaxAssignments = maxAssignments
	stats.MostFrequentReviewer = mostFrequentReviewer

	if reviewerCount > 0 {
		stats.AvgAssignmentsPerUser = float64(totalAssignments) / float64(reviewerCount)
	}

	return stats, nil
}

func (r *PostgresRepository) GetTeamStats(ctx context.Context) (*models.TeamStatistics, error) {
	stats := &models.TeamStatistics{}
	err := r.pool.QueryRow(ctx, `
		SELECT 
			(SELECT COUNT(*) FROM teams),
			(SELECT COUNT(*) FROM users),
			(SELECT COUNT(*) FROM users WHERE is_active = true),
			(SELECT COUNT(*) FROM users WHERE is_active = false)
	`).Scan(&stats.TotalTeams, &stats.TotalUsers, &stats.ActiveUsers, &stats.InactiveUsers)

	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	if stats.TotalUsers > 0 {
		stats.ActiveUserRatio = float64(stats.ActiveUsers) / float64(stats.TotalUsers)
	}
	stats.AvgTeamSize = float64(stats.TotalUsers) / float64(stats.TotalTeams+1) // +1 to avoid divide by zero
	stats.MaxTeamSize = int(stats.TotalUsers)
	stats.MinTeamSize = 1

	return stats, nil
}

func (r *PostgresRepository) DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (int64, error) {
	if len(userIDs) == 0 {
		return 0, nil
	}

	query := `
		UPDATE users 
		SET is_active = false 
		WHERE team_name = $1 AND id = ANY($2::text[])
		RETURNING id
	`

	result, err := r.pool.Exec(ctx, query, teamName, userIDs)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected(), nil
}

func (r *PostgresRepository) GetOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]*models.PullRequest, error) {
	if len(reviewerIDs) == 0 {
		return []*models.PullRequest{}, nil
	}

	rows, err := r.pool.Query(ctx, `
		SELECT pr.id, pr.name, pr.author_id, pr.status, pr.assigned_reviewers, pr.created_at, pr.merged_at
		FROM pull_requests pr
		WHERE pr.status = $1
		  AND pr.assigned_reviewers && $2::text[]
		ORDER BY pr.created_at DESC
	`, string(models.PRStatusOpen), reviewerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		var reviewers []string
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &reviewers, &pr.CreatedAt, &pr.MergedAt); err != nil {
			return nil, err
		}
		pr.AssignedReviewers = reviewers
		prs = append(prs, &pr)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return prs, nil
}
