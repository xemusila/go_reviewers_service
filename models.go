package main

import "time"

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code string `json:"code"`
	Message string `json:"message"`
}

type TeamMember struct {
	UserID string `json:"user_id"`
	UserName string `json:"username"`
	IsActive bool `json:"is_active"`
}

type Team struct {
	TeamName string `json:"team_name"`
	Members []TeamMember `json:"members"`
}

type User struct {
	UserID string `json:"user_id"`
	UserName string `json:"username"`
	TeamName string `json:"team_name"`
	IsActive bool `json:"is_active"`
}

type PullRequest struct {
	PullRequestID string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
	Status string `json:"status"`
	AssignedReviewers []string `json:"assigned_reviewers"`
	CreatedAt *time.Time `json:"createdAt"`
	MergedAt *time.Time `json:"mergedAt"`
}

type PullRequestShort struct {
	PullRequestID string `json:"pull_request_id"`
	PullRequestName string `json:"pull_request_name"`
	AuthorID string `json:"author_id"`
	Status string `json:"status"`
}

type SetUserIsActiveRequest struct {
    UserID string `json:"user_id"`
    IsActive bool `json:"is_active"`
}

const (
	ErrTeamExists = "TEAM_EXISTS"
	ErrPRExists = "PR_EXISTS"
    ErrPRMerged = "PR_MERGED"
    ErrNotAssigned = "NOT_ASSIGNED"
    ErrNoCandidate = "NO_CANDIDATE"
    ErrNotFound = "NOT_FOUND"

	PRStatusOpen = "OPEN"
	PRStatusMerged = "MERGED"

	ErrBadRequest = "BAD_REQUEST"
	ErrInternal = "INTERNAL_ERROR"
)