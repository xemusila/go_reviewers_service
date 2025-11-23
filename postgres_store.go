package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) CreateTeam(team *Team) error {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var tmp string
	err = tx.QueryRow(ctx, `
        SELECT team_name
        FROM teams
        WHERE team_name = $1
    `, team.TeamName).Scan(&tmp)

	if err == nil {
		return ErrStoreTeamExists
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO teams (team_name)
        VALUES ($1)
    `, team.TeamName)
	if err != nil {
		return fmt.Errorf("insert team: %w", err)
	}

	for _, m := range team.Members {
		_, err = tx.Exec(ctx, `
            INSERT INTO users (user_id, username, team_name, is_active)
            VALUES ($1, $2, $3, $4)
            ON CONFLICT (user_id) DO UPDATE
                SET username = EXCLUDED.username,
                    team_name = EXCLUDED.team_name,
                    is_active = EXCLUDED.is_active
        `, m.UserID, m.UserName, team.TeamName, m.IsActive)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", m.UserID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}

func (s *PostgresStore) TeamGet(name string) (*Team, error) {
	ctx := context.Background()

	var createdAt time.Time
	err := s.db.QueryRow(ctx, `
        SELECT created_at
        FROM teams
        WHERE team_name = $1
    `, name).Scan(&createdAt)
	if err != nil {
		return nil, ErrStoreTeamNotFound
	}

	team := &Team{
		TeamName: name,
		Members:  []TeamMember{},
	}

	rows, err := s.db.Query(ctx, `
        SELECT user_id, username, is_active
        FROM users
        WHERE team_name = $1
        ORDER BY user_id
    `, name)
	if err != nil {
		return nil, fmt.Errorf("get team members: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var m TeamMember
		if err := rows.Scan(&m.UserID, &m.UserName, &m.IsActive); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		team.Members = append(team.Members, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return team, nil
}

func (s *PostgresStore) UserSetIsActive(req *SetUserIsActiveRequest) (*User, error) {
	ctx := context.Background()

	var u User
	err := s.db.QueryRow(ctx, `
        UPDATE users
        SET is_active = $2
        WHERE user_id = $1
        RETURNING user_id, username, team_name, is_active
    `, req.UserID, req.IsActive).
		Scan(&u.UserID, &u.UserName, &u.TeamName, &u.IsActive)

	if err != nil {
		return nil, ErrStoreUserNotFound
	}

	return &u, nil
}

func (s *PostgresStore) PullRequestCreate(pr *PullRequestShort) (*PullRequest, error) {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var tmp string
	err = tx.QueryRow(ctx, `
        SELECT pull_request_id
        FROM pull_requests
        WHERE pull_request_id = $1
    `, pr.PullRequestID).Scan(&tmp)
	if err == nil {
		return nil, ErrStorePRExists
	}

	var teamName string
	err = tx.QueryRow(ctx, `
        SELECT team_name
        FROM users
        WHERE user_id = $1
    `, pr.AuthorID).Scan(&teamName)
	if err != nil {
		return nil, ErrStoreAuthorOrTeamNF
	}

	rows, err := tx.Query(ctx, `
        SELECT user_id
        FROM users
        WHERE team_name = $1
          AND user_id <> $2
          AND is_active = true
        ORDER BY user_id
        LIMIT 2
    `, teamName, pr.AuthorID)
	if err != nil {
		return nil, fmt.Errorf("select reviewers: %w", err)
	}
	defer rows.Close()

	reviewers := []string{}
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, fmt.Errorf("scan reviewer: %w", err)
		}
		reviewers = append(reviewers, uid)
	}

	created := time.Now().UTC()

	_, err = tx.Exec(ctx, `
        INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status, created_at)
        VALUES ($1, $2, $3, $4, $5)
    `, pr.PullRequestID, pr.PullRequestName, pr.AuthorID, PRStatusOpen, created)
	if err != nil {
		return nil, fmt.Errorf("insert pr: %w", err)
	}

	for _, r := range reviewers {
		_, err = tx.Exec(ctx, `
            INSERT INTO pull_request_reviewers (pull_request_id, user_id)
            VALUES ($1, $2)
        `, pr.PullRequestID, r)
		if err != nil {
			return nil, fmt.Errorf("insert pr reviewer: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &PullRequest{
		PullRequestID: pr.PullRequestID,
		PullRequestName: pr.PullRequestName,
		AuthorID: pr.AuthorID,
		Status: PRStatusOpen,
		AssignedReviewers: reviewers,
		CreatedAt: &created,
		MergedAt: nil,
	}, nil
}

func (s *PostgresStore) PullRequestMerge(prID string) (*PullRequest, error) {
	ctx := context.Background()

	merged := time.Now().UTC()

	var pr PullRequest
	err := s.db.QueryRow(ctx, `
        UPDATE pull_requests
        SET status = $2,
            merged_at = COALESCE(merged_at, $3)
        WHERE pull_request_id = $1
        RETURNING pull_request_id, pull_request_name, author_id, status, created_at, merged_at
    `, prID, PRStatusMerged, merged).
		Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt)
	if err != nil {
		return nil, ErrStorePRNotFound
	}

	rows, err := s.db.Query(ctx, `
        SELECT user_id
        FROM pull_request_reviewers
        WHERE pull_request_id = $1
    `, prID)
	if err != nil {
		return nil, fmt.Errorf("get pr reviewers: %w", err)
	}
	defer rows.Close()

	pr.AssignedReviewers = []string{}
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, fmt.Errorf("scan reviewer: %w", err)
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, uid)
	}

	return &pr, nil
}

func (s *PostgresStore) PullRequestReassign(prID string, oldUserID string) (*PullRequest, string, error) {
	ctx := context.Background()

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var prRow PullRequest
	err = tx.QueryRow(ctx, `
        SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
        FROM pull_requests
        WHERE pull_request_id = $1
    `, prID).
		Scan(&prRow.PullRequestID, &prRow.PullRequestName, &prRow.AuthorID, &prRow.Status, &prRow.CreatedAt, &prRow.MergedAt)
	if err != nil {
		return nil, "", ErrStorePRUserNotFound
	}

	if prRow.Status == PRStatusMerged {
		return nil, "", ErrStorePRWasMerged
	}

	var teamName string
	err = tx.QueryRow(ctx, `
        SELECT team_name
        FROM users
        WHERE user_id = $1
    `, oldUserID).Scan(&teamName)
	if err != nil {
		return nil, "", ErrStorePRUserNotFound
	}

	var tmp string
	err = tx.QueryRow(ctx, `
        SELECT user_id
        FROM pull_request_reviewers
        WHERE pull_request_id = $1 AND user_id = $2
    `, prID, oldUserID).Scan(&tmp)
	if err != nil {
		return nil, "", ErrStorePRReviewerNotAssigned
	}

	rows, err := tx.Query(ctx, `
        SELECT user_id
        FROM pull_request_reviewers
        WHERE pull_request_id = $1
    `, prID)
	if err != nil {
		return nil, "", fmt.Errorf("get current reviewers: %w", err)
	}
	defer rows.Close()

	current := map[string]struct{}{}
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, "", fmt.Errorf("scan reviewer: %w", err)
		}
		current[uid] = struct{}{}
	}

	var newReviewerID string
	candRows, err := tx.Query(ctx, `
        SELECT user_id
        FROM users
        WHERE team_name = $1
          AND is_active = true
        ORDER BY user_id
    `, teamName)
	if err != nil {
		return nil, "", fmt.Errorf("select candidates: %w", err)
	}
	defer candRows.Close()

	for candRows.Next() {
		var uid string
		if err := candRows.Scan(&uid); err != nil {
			return nil, "", fmt.Errorf("scan candidate: %w", err)
		}
		if uid == prRow.AuthorID {
			continue
		}
		if uid == oldUserID {
			continue
		}
		if _, used := current[uid]; used {
			continue
		}
		newReviewerID = uid
		break
	}

	if newReviewerID == "" {
		return nil, "", ErrStorePRNoCandidate
	}

	_, err = tx.Exec(ctx, `
        DELETE FROM pull_request_reviewers
        WHERE pull_request_id = $1 AND user_id = $2
    `, prID, oldUserID)
	if err != nil {
		return nil, "", fmt.Errorf("delete old reviewer: %w", err)
	}

	_, err = tx.Exec(ctx, `
        INSERT INTO pull_request_reviewers (pull_request_id, user_id)
        VALUES ($1, $2)
    `, prID, newReviewerID)
	if err != nil {
		return nil, "", fmt.Errorf("insert new reviewer: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, "", fmt.Errorf("commit tx: %w", err)
	}

	return s.PullRequestMergeView(prID)
}

func (s *PostgresStore) PullRequestMergeView(prID string) (*PullRequest, string, error) {
	ctx := context.Background()

	var pr PullRequest
	err := s.db.QueryRow(ctx, `
        SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
        FROM pull_requests
        WHERE pull_request_id = $1
    `, prID).
		Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt)
	if err != nil {
		return nil, "", ErrStorePRNotFound
	}

	rows, err := s.db.Query(ctx, `
        SELECT user_id
        FROM pull_request_reviewers
        WHERE pull_request_id = $1
    `, prID)
	if err != nil {
		return nil, "", fmt.Errorf("get reviewers: %w", err)
	}
	defer rows.Close()

	pr.AssignedReviewers = []string{}
	for rows.Next() {
		var uid string
		if err := rows.Scan(&uid); err != nil {
			return nil, "", err
		}
		pr.AssignedReviewers = append(pr.AssignedReviewers, uid)
	}

	return &pr, "", nil
}

func (s *PostgresStore) GetReview(userID string) ([]*PullRequestShort, error) {
	ctx := context.Background()

	rows, err := s.db.Query(ctx, `
        SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
        FROM pull_requests pr
        JOIN pull_request_reviewers r
          ON pr.pull_request_id = r.pull_request_id
        WHERE r.user_id = $1
        ORDER BY pr.created_at DESC
    `, userID)
	if err != nil {
		return nil, fmt.Errorf("get review prs: %w", err)
	}
	defer rows.Close()

	var result []*PullRequestShort
	for rows.Next() {
		pr := &PullRequestShort{}
		if err := rows.Scan(&pr.PullRequestID, &pr.PullRequestName, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		result = append(result, pr)
	}

	return result, nil
}
