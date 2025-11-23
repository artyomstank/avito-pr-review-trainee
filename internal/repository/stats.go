package repository

import (
	"avito/internal/models"
	"context"
)

type StatsRepositoryImpl struct {
	*PostgresRepository
}

func (r *StatsRepositoryImpl) GetPRStats(ctx context.Context) (*models.PRStatistics, error) {
	query := `
        SELECT
            COUNT(*) as total,
            COALESCE(SUM(CASE WHEN status = 'OPEN' THEN 1 ELSE 0 END), 0) as open,
            COALESCE(SUM(CASE WHEN status = 'MERGED' THEN 1 ELSE 0 END), 0) as merged,
            COALESCE(AVG(reviewer_count), 0) as avg_reviewers,
            COALESCE(MAX(reviewer_count), 0) as max_reviewers,
            COALESCE(MIN(reviewer_count), 0) as min_reviewers
        FROM (
            SELECT pr.id, pr.status, COUNT(rev.reviewer_id) as reviewer_count
            FROM pull_requests pr
            LEFT JOIN pr_reviewers rev ON pr.id = rev.pr_id
            GROUP BY pr.id, pr.status
        ) subquery
    `

	stats := &models.PRStatistics{}
	var totalPRs, openPRs, mergedPRs int64

	err := r.pool.QueryRow(ctx, query).Scan(
		&totalPRs, &openPRs, &mergedPRs,
		&stats.AvgReviewers, &stats.MaxReviewers, &stats.MinReviewers)
	if err != nil {
		return nil, err
	}

	stats.TotalPRs = totalPRs
	stats.OpenPRs = openPRs
	stats.MergedPRs = mergedPRs

	if totalPRs > 0 {
		stats.MergeRatio = float64(mergedPRs) / float64(totalPRs)
	}

	return stats, nil
}

func (r *StatsRepositoryImpl) GetReviewerStats(ctx context.Context) (*models.ReviewerStatistics, error) {
	query := `
        SELECT
            COUNT(*) as total_assignments,
            COALESCE(AVG(assignment_count), 0) as avg_per_user,
            MAX(assignment_count) as max_assignments
        FROM (
            SELECT reviewer_id, COUNT(*) as assignment_count
            FROM pr_reviewers
            GROUP BY reviewer_id
        ) subquery
    `

	stats := &models.ReviewerStatistics{
		AssignmentsByUser: make(map[string]int64),
	}

	var totalAssignments int64
	err := r.pool.QueryRow(ctx, query).Scan(
		&totalAssignments, &stats.AvgAssignmentsPerUser, &stats.MaxAssignments)
	if err != nil {
		return nil, err
	}

	stats.TotalAssignments = totalAssignments

	userQuery := `
        SELECT reviewer_id, COUNT(*) as count
        FROM pr_reviewers
        GROUP BY reviewer_id
        ORDER BY count DESC
    `

	rows, err := r.pool.Query(ctx, userQuery)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var reviewerID string
		var count int64
		if err := rows.Scan(&reviewerID, &count); err != nil {
			return nil, err
		}
		stats.AssignmentsByUser[reviewerID] = count

		if stats.MostFrequentReviewer == "" {
			stats.MostFrequentReviewer = reviewerID
		}
	}

	return stats, rows.Err()
}

func (r *StatsRepositoryImpl) GetTeamStats(ctx context.Context) (*models.TeamStatistics, error) {
	query := `
        SELECT
            (SELECT COUNT(*) FROM teams) as total_teams,
            (SELECT COUNT(*) FROM users) as total_users,
            (SELECT COUNT(*) FROM users WHERE is_active = true) as active_users,
            (SELECT COUNT(*) FROM users WHERE is_active = false) as inactive_users,
            COALESCE(AVG(team_size), 0) as avg_team_size,
            COALESCE(MAX(team_size), 0) as max_team_size,
            COALESCE(MIN(team_size), 0) as min_team_size
        FROM (
            SELECT team_name, COUNT(*) as team_size
            FROM users
            GROUP BY team_name
        ) subquery
    `

	stats := &models.TeamStatistics{}
	var totalTeams, totalUsers, activeUsers, inactiveUsers int64

	err := r.pool.QueryRow(ctx, query).Scan(
		&totalTeams, &totalUsers, &activeUsers, &inactiveUsers,
		&stats.AvgTeamSize, &stats.MaxTeamSize, &stats.MinTeamSize)
	if err != nil {
		return nil, err
	}

	stats.TotalTeams = totalTeams
	stats.TotalUsers = totalUsers
	stats.ActiveUsers = activeUsers
	stats.InactiveUsers = inactiveUsers

	if totalUsers > 0 {
		stats.ActiveUserRatio = float64(activeUsers) / float64(totalUsers)
	}

	return stats, nil
}
