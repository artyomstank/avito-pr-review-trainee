package models

type Statistics struct {
	PRStats       *PRStatistics       `json:"pr_stats"`
	ReviewerStats *ReviewerStatistics `json:"reviewer_stats"`
	TeamStats     *TeamStatistics     `json:"team_stats"`
}

type PRStatistics struct {
	TotalPRs     int64   `json:"total_prs"`
	OpenPRs      int64   `json:"open_prs"`
	MergedPRs    int64   `json:"merged_prs"`
	MergeRatio   float64 `json:"merge_ratio"`
	AvgReviewers float64 `json:"avg_reviewers"`
	MaxReviewers int     `json:"max_reviewers"`
	MinReviewers int     `json:"min_reviewers"`
}

type ReviewerStatistics struct {
	TotalAssignments      int64            `json:"total_assignments"`
	AssignmentsByUser     map[string]int64 `json:"assignments_by_user"`
	AvgAssignmentsPerUser float64          `json:"avg_assignments_per_user"`
	MostFrequentReviewer  string           `json:"most_frequent_reviewer"`
	MaxAssignments        int64            `json:"max_assignments"`
}

type TeamStatistics struct {
	TotalTeams      int64   `json:"total_teams"`
	TotalUsers      int64   `json:"total_users"`
	ActiveUsers     int64   `json:"active_users"`
	InactiveUsers   int64   `json:"inactive_users"`
	ActiveUserRatio float64 `json:"active_user_ratio"`
	AvgTeamSize     float64 `json:"avg_team_size"`
	MaxTeamSize     int     `json:"max_team_size"`
	MinTeamSize     int     `json:"min_team_size"`
}

type StatisticsResponse struct {
	Data      *Statistics `json:"data"`
	Timestamp string      `json:"timestamp"`
}
