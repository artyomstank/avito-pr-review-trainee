package service

import (
	"avito/internal/metrics"
	"avito/internal/models"
	"context"
	"math/rand"
	"time"
)

type PRRepository interface {
	CreatePR(ctx context.Context, pr *models.PullRequest) error
	GetPR(ctx context.Context, prID string) (*models.PullRequest, error)
	UpdatePR(ctx context.Context, pr *models.PullRequest) error
	PRExists(ctx context.Context, prID string) (bool, error)
	GetPRsByReviewer(ctx context.Context, reviewerID string) ([]*models.PullRequest, error)
	GetOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]*models.PullRequest, error)
}

type StatsRepository interface {
	GetPRStats(ctx context.Context) (*models.PRStatistics, error)
	GetReviewerStats(ctx context.Context) (*models.ReviewerStatistics, error)
	GetTeamStats(ctx context.Context) (*models.TeamStatistics, error)
}

type AllRepositories interface {
	TeamRepository
	UserRepository
	PRRepository
	StatsRepository
}

type PRService struct {
	repo AllRepositories
	rand *rand.Rand
}

func NewPRService(repo AllRepositories) *PRService {
	return &PRService{
		repo: repo,
		rand: rand.New(rand.NewSource(time.Now().UnixNano())), //nolint:gosec // required for random reviewer selection
	}
}

func (s *PRService) CreateTeam(ctx context.Context, team *models.Team) error {

	exists, err := s.repo.TeamExists(ctx, team.TeamName)
	if err != nil {
		return err
	}
	if exists {
		return &ServiceError{Code: "TEAM_EXISTS", Message: "team_name already exists"}
	}

	return s.repo.CreateTeam(ctx, team)
}

func (s *PRService) GetTeam(ctx context.Context, teamName string) (*models.Team, error) {
	team, err := s.repo.GetTeam(ctx, teamName)
	if err != nil {
		return nil, err
	}
	if team == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "team not found"}
	}
	return team, nil
}

func (s *PRService) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	user, err := s.repo.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "user not found"}
	}

	user.IsActive = isActive
	if err := s.repo.UpdateUser(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *PRService) CreatePR(ctx context.Context, prRequest *models.CreatePRRequest) (*models.PullRequest, error) {

	exists, err := s.repo.PRExists(ctx, prRequest.PullRequestID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, &ServiceError{Code: "PR_EXISTS", Message: "PR id already exists"}
	}

	author, err := s.repo.GetUser(ctx, prRequest.AuthorID)
	if err != nil {
		return nil, err
	}
	if author == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "author not found"}
	}

	pr := &models.PullRequest{
		PullRequestID:   prRequest.PullRequestID,
		PullRequestName: prRequest.PullRequestName,
		AuthorID:        prRequest.AuthorID,
		Status:          models.PRStatusOpen,
	}

	activeUsers, err := s.repo.GetActiveUsersByTeam(ctx, author.TeamName)
	if err != nil {
		return nil, err
	}

	var candidates []string
	for _, user := range activeUsers {

		if user.UserID != author.UserID && user.IsActive {
			candidates = append(candidates, user.UserID)
		}
	}

	if len(candidates) > 0 {
		s.rand.Shuffle(len(candidates), func(i, j int) {
			candidates[i], candidates[j] = candidates[j], candidates[i]
		})

		maxReviewers := minNum(2, len(candidates))
		pr.AssignedReviewers = candidates[:maxReviewers]

		for i := 0; i < len(pr.AssignedReviewers); i++ {
			if pr.AssignedReviewers[i] == author.UserID {
				pr.AssignedReviewers = append(pr.AssignedReviewers[:i], pr.AssignedReviewers[i+1:]...)
				i--
			}
		}
	}

	if err := s.repo.CreatePR(ctx, pr); err != nil {
		return nil, err
	}

	metrics.Get().PRsCreatedTotal.Inc()

	return pr, nil
}

func (s *PRService) MergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	pr, err := s.repo.GetPR(ctx, prID)
	if err != nil {
		return nil, err
	}
	if pr == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	if pr.Status == models.PRStatusMerged {
		return pr, nil
	}

	pr.Status = models.PRStatusMerged
	now := time.Now()
	pr.MergedAt = &now

	if err := s.repo.UpdatePR(ctx, pr); err != nil {
		return nil, err
	}

	metrics.Get().PRsMergedTotal.Inc()

	return pr, nil
}

func (s *PRService) ReassignReviewer(ctx context.Context, prID, oldReviewerID string) (*models.PullRequest, string, error) {

	pr, err := s.repo.GetPR(ctx, prID)
	if err != nil {
		return nil, "", err
	}
	if pr == nil {
		return nil, "", &ServiceError{Code: "NOT_FOUND", Message: "PR not found"}
	}

	if pr.Status == models.PRStatusMerged {
		return nil, "", &ServiceError{Code: "PR_MERGED", Message: "cannot reassign on merged PR"}
	}

	if !contains(pr.AssignedReviewers, oldReviewerID) {
		return nil, "", &ServiceError{Code: "NOT_ASSIGNED", Message: "reviewer is not assigned to this PR"}
	}

	oldReviewer, err := s.repo.GetUser(ctx, oldReviewerID)
	if err != nil {
		return nil, "", err
	}
	if oldReviewer == nil {
		return nil, "", &ServiceError{Code: "NOT_FOUND", Message: "old reviewer not found"}
	}

	candidates, err := s.findReplacementCandidates(ctx, oldReviewerID, pr, oldReviewer.TeamName)
	if err != nil {
		return nil, "", err
	}

	if len(candidates) == 0 {
		return nil, "", &ServiceError{Code: "NO_CANDIDATE", Message: "no active replacement candidate in team"}
	}

	newReviewerID := candidates[s.rand.Intn(len(candidates))]
	for i, reviewer := range pr.AssignedReviewers {
		if reviewer == oldReviewerID {
			pr.AssignedReviewers[i] = newReviewerID
			break
		}
	}

	if err := s.repo.UpdatePR(ctx, pr); err != nil {
		return nil, "", err
	}

	metrics.Get().PRsReassignedTotal.Inc()
	return pr, newReviewerID, nil
}

func (s *PRService) findReplacementCandidates(ctx context.Context, oldReviewerID string, pr *models.PullRequest, teamName string) ([]string, error) {
	activeUsers, err := s.repo.GetActiveUsersByTeam(ctx, teamName)
	if err != nil {
		return nil, err
	}

	var candidates []string
	for _, user := range activeUsers {
		if user.UserID != oldReviewerID &&
			user.UserID != pr.AuthorID &&
			!contains(pr.AssignedReviewers, user.UserID) {
			candidates = append(candidates, user.UserID)
		}
	}
	return candidates, nil
}

func (s *PRService) GetPRsByReviewer(ctx context.Context, reviewerID string) (*models.UserPRsResponse, error) {

	user, err := s.repo.GetUser(ctx, reviewerID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, &ServiceError{Code: "NOT_FOUND", Message: "user not found"}
	}

	prs, err := s.repo.GetPRsByReviewer(ctx, reviewerID)
	if err != nil {
		return nil, err
	}

	response := &models.UserPRsResponse{
		UserID: reviewerID,
	}

	for _, pr := range prs {
		response.PullRequests = append(response.PullRequests, models.PullRequestShort{
			PullRequestID:   pr.PullRequestID,
			PullRequestName: pr.PullRequestName,
			AuthorID:        pr.AuthorID,
			Status:          pr.Status,
		})
	}

	return response, nil
}

func (s *PRService) GetOpenPRsByReviewers(ctx context.Context, reviewerIDs []string) ([]*models.PullRequest, error) {
	return s.repo.GetOpenPRsByReviewers(ctx, reviewerIDs)
}

func (s *PRService) UpdatePR(ctx context.Context, pr *models.PullRequest) error {
	return s.repo.UpdatePR(ctx, pr)
}

func minNum(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func (s *PRService) GetStats(ctx context.Context) (*models.Statistics, error) {
	prStats, err := s.repo.GetPRStats(ctx)
	if err != nil {
		return nil, &ServiceError{Code: "STATS_ERROR", Message: "Failed to get PR statistics"}
	}

	reviewerStats, err := s.repo.GetReviewerStats(ctx)
	if err != nil {
		return nil, &ServiceError{Code: "STATS_ERROR", Message: "Failed to get reviewer statistics"}
	}

	teamStats, err := s.repo.GetTeamStats(ctx)
	if err != nil {
		return nil, &ServiceError{Code: "STATS_ERROR", Message: "Failed to get team statistics"}
	}

	return &models.Statistics{
		PRStats:       prStats,
		ReviewerStats: reviewerStats,
		TeamStats:     teamStats,
	}, nil
}

func (s *PRService) DeactivateTeamUsers(ctx context.Context, teamName string, userIDs []string) (*models.DeactivationResult, error) {
	result := &models.DeactivationResult{
		TeamName: teamName,
	}

	if len(userIDs) == 0 {
		return result, nil
	}

	openPRs, err := s.repo.GetOpenPRsByReviewers(ctx, userIDs)
	if err != nil {
		return nil, &ServiceError{Code: "DB_ERROR", Message: "Failed to fetch open PRs"}
	}

	deactivatedCount, err := s.repo.DeactivateTeamUsers(ctx, teamName, userIDs)
	if err != nil {
		return nil, &ServiceError{Code: "DB_ERROR", Message: "Failed to deactivate users"}
	}
	result.DeactivatedCount = deactivatedCount

	activeUsers, err := s.repo.GetActiveUsersByTeam(ctx, teamName)
	if err != nil {
		return nil, &ServiceError{Code: "DB_ERROR", Message: "Failed to fetch active users"}
	}

	deactivatedSet := s.makeDeactivatedSet(userIDs)
	availableUsers := s.filterAvailableUsers(activeUsers, deactivatedSet)

	for _, pr := range openPRs {
		if !s.hasDeactivatedReviewers(pr, deactivatedSet) {
			continue
		}

		if err := s.reassignPRReviewers(ctx, pr, availableUsers, deactivatedSet, result); err != nil {
			result.FailedReassignCount++
		}
	}

	return result, nil
}

func (s *PRService) makeDeactivatedSet(userIDs []string) map[string]bool {
	set := make(map[string]bool)
	for _, uid := range userIDs {
		set[uid] = true
	}
	return set
}

func (s *PRService) filterAvailableUsers(activeUsers []*models.User, deactivatedSet map[string]bool) []*models.User {
	var available []*models.User
	for _, user := range activeUsers {
		if !deactivatedSet[user.UserID] {
			available = append(available, user)
		}
	}
	return available
}

func (s *PRService) hasDeactivatedReviewers(pr *models.PullRequest, deactivatedSet map[string]bool) bool {
	for _, reviewer := range pr.AssignedReviewers {
		if deactivatedSet[reviewer] {
			return true
		}
	}
	return false
}

func (s *PRService) reassignPRReviewers(ctx context.Context, pr *models.PullRequest, availableUsers []*models.User, deactivatedSet map[string]bool, result *models.DeactivationResult) error {
	newReviewers := make([]string, 0, len(pr.AssignedReviewers))
	for _, reviewer := range pr.AssignedReviewers {
		if !deactivatedSet[reviewer] {
			newReviewers = append(newReviewers, reviewer)
		}
	}

	for i := 0; i < len(availableUsers) && len(newReviewers) < 2; i++ {
		candidate := availableUsers[i]
		if candidate.UserID != pr.AuthorID && !contains(newReviewers, candidate.UserID) {
			newReviewers = append(newReviewers, candidate.UserID)
		}
	}

	if len(newReviewers) > 0 {
		pr.AssignedReviewers = newReviewers
		if err := s.repo.UpdatePR(ctx, pr); err != nil {
			return err
		}
		result.ReassignedPRCount++
	} else {
		result.FailedReassignCount++
	}
	return nil
}
