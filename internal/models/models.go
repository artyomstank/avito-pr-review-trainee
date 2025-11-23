package models

type DeactivateTeamUsersRequest struct {
	TeamName string   `json:"team_name"`
	UserIDs  []string `json:"user_ids"`
}

type DeactivationResult struct {
	TeamName            string `json:"team_name"`
	DeactivatedCount    int64  `json:"deactivated_count"`
	ReassignedPRCount   int64  `json:"reassigned_pr_count"`
	FailedReassignCount int64  `json:"failed_reassign_count"`
}
