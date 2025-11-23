package repository

import (
	"avito/internal/models"
	"context"
	"time"
)

type PRRepositoryImpl struct {
	*PostgresRepository
}

func (r *PRRepositoryImpl) CreatePR(ctx context.Context, pr *models.PullRequest) error {
	query := `
        INSERT INTO pull_requests (id, name, author_id, status, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `
	now := time.Now()
	_, err := r.pool.Exec(ctx, query, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, pr.Status, now)
	if err != nil {
		return err
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err = r.pool.Exec(ctx,
			`INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)`,
			pr.PullRequestID, reviewerID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *PRRepositoryImpl) GetPR(ctx context.Context, prID string) (*models.PullRequest, error) {
	query := `
        SELECT id, name, author_id, status, created_at, merged_at
        FROM pull_requests WHERE id = $1
    `

	var pr models.PullRequest
	err := r.pool.QueryRow(ctx, query, prID).Scan(
		&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID,
		&pr.Status, &pr.CreatedAt, &pr.MergedAt)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT reviewer_id FROM pr_reviewers WHERE pr_id = $1`, prID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var reviewerID string
		if err := rows.Scan(&reviewerID); err != nil {
			return nil, err
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, reviewerID)
	}

	return &pr, rows.Err()
}

func (r *PRRepositoryImpl) UpdatePR(ctx context.Context, pr *models.PullRequest) error {
	query := `
        UPDATE pull_requests
        SET status = $2, merged_at = $3
        WHERE id = $1
    `
	_, err := r.pool.Exec(ctx, query, pr.PullRequestID, pr.Status, pr.MergedAt)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, `DELETE FROM pr_reviewers WHERE pr_id = $1`, pr.PullRequestID)
	if err != nil {
		return err
	}

	for _, reviewerID := range pr.AssignedReviewers {
		_, err = r.pool.Exec(ctx,
			`INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)`,
			pr.PullRequestID, reviewerID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (r *PRRepositoryImpl) PRExists(ctx context.Context, prID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE id = $1)`, prID).Scan(&exists)
	return exists, err
}

func (r *PRRepositoryImpl) GetPRsByReviewer(ctx context.Context, reviewerID string) ([]*models.PullRequest, error) {
	query := `
        SELECT pr.id, pr.name, pr.author_id, pr.status, pr.created_at, pr.merged_at
        FROM pull_requests pr
        JOIN pr_reviewers rev ON pr.id = rev.pr_id
        WHERE rev.reviewer_id = $1
        ORDER BY pr.created_at DESC
    `

	rows, err := r.pool.Query(ctx, query, reviewerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID,
			&pr.Status, &pr.CreatedAt, &pr.MergedAt); err != nil {
			return nil, err
		}

		revRows, err := r.pool.Query(ctx,
			`SELECT reviewer_id FROM pr_reviewers WHERE pr_id = $1`, pr.PullRequestID)
		if err != nil {
			return nil, err
		}

		for revRows.Next() {
			var revID string
			if err := revRows.Scan(&revID); err != nil {
				revRows.Close()
				return nil, err
			}
			pr.AssignedReviewers = append(pr.AssignedReviewers, revID)
		}
		revRows.Close()

		prs = append(prs, &pr)
	}

	return prs, rows.Err()
}

func (r *PRRepositoryImpl) GetOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]*models.PullRequest, error) {
	query := `
        SELECT DISTINCT pr.id, pr.name, pr.author_id, pr.status, pr.created_at, pr.merged_at
        FROM pull_requests pr
        JOIN pr_reviewers rev ON pr.id = rev.pr_id
        WHERE rev.reviewer_id = ANY($1) AND pr.status = 'OPEN'
        ORDER BY pr.created_at DESC
    `

	rows, err := r.pool.Query(ctx, query, reviewerIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []*models.PullRequest
	prMap := make(map[string]*models.PullRequest)

	for rows.Next() {
		var pr models.PullRequest
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID,
			&pr.Status, &pr.CreatedAt, &pr.MergedAt); err != nil {
			return nil, err
		}

		revRows, err := r.pool.Query(ctx,
			`SELECT reviewer_id FROM pr_reviewers WHERE pr_id = $1`, pr.PullRequestID)
		if err != nil {
			return nil, err
		}

		for revRows.Next() {
			var revID string
			if err := revRows.Scan(&revID); err != nil {
				revRows.Close()
				return nil, err
			}
			pr.AssignedReviewers = append(pr.AssignedReviewers, revID)
		}
		revRows.Close()

		prMap[pr.PullRequestID] = &pr
	}

	for _, pr := range prMap {
		prs = append(prs, pr)
	}

	return prs, rows.Err()
}
