package main

import (
    "time"
    "errors"
)


type Store interface {
    CreateTeam(team *Team) error
	TeamGet(name string) (*Team, error)
	UserSetIsActive(userRequest *SetUserIsActiveRequest) (*User, error)
    PullRequestCreate(pr *PullRequestShort) (*PullRequest, error)
    PullRequestMerge(prID string) (*PullRequest, error)
}

var teamStore Store
var (
    ErrStorePRExists = errors.New("pull request exists")
    ErrStoreAuthorOrTeamNF = errors.New("author or team not found")
    ErrStorePRNotFound = errors.New("pull request not found")

    ErrStoreTeamExists = errors.New("team exists")
	ErrStoreTeamNotFound = errors.New("team not found")
	ErrStoreUserNotFound = errors.New("user not found")
)

type MemoryStore struct {
    teams map[string]*Team
	users map[string]*User
    pullRequests map[string]*PullRequest
}

func NewMemoryStore() *MemoryStore {
    return &MemoryStore{
        teams: make(map[string]*Team),
		users: make(map[string]*User),
        pullRequests: make(map[string]*PullRequest),
    }
}

func (s *MemoryStore) CreateTeam(team *Team) error {
    if _, ok := s.teams[team.TeamName]; ok {
        return ErrStoreTeamExists
    }

    s.teams[team.TeamName] = team
    for _, m := range team.Members {
        u, ok := s.users[m.UserID]
        if !ok {
            u = &User{UserID: m.UserID}
            s.users[m.UserID] = u
        }

        u.UserName = m.UserName
        u.TeamName = team.TeamName
        u.IsActive = m.IsActive
    }

    return nil
}


func (s *MemoryStore) TeamGet(name string) (*Team, error) {
	team, ok := s.teams[name]
    if !ok {
        return nil, ErrStoreTeamNotFound
    }
	return team, nil
}

func (s *MemoryStore) UserSetIsActive(userRequest *SetUserIsActiveRequest) (*User, error) {
	user, ok := s.users[userRequest.UserID]
	if !ok {
		return nil, ErrStoreUserNotFound
	}
	user.IsActive = userRequest.IsActive
	return user, nil
}

func (s *MemoryStore) PullRequestCreate(pr *PullRequestShort) (*PullRequest, error) {
    if _, ok := s.pullRequests[pr.PullRequestID]; ok {
        return nil, ErrStorePRExists
    }

    author, ok := s.users[pr.AuthorID]
    if !ok {
        return nil, ErrStoreAuthorOrTeamNF
    }

    team, ok := s.teams[author.TeamName]
    if !ok {
        return nil, ErrStoreAuthorOrTeamNF
    }

    created := time.Now().UTC()
    newPR := &PullRequest{
        PullRequestID: pr.PullRequestID,
        PullRequestName: pr.PullRequestName,
        AuthorID: pr.AuthorID,
        Status: PRStatusOpen,
        AssignedReviewers: []string{},
        CreatedAt: &created,
        MergedAt: nil,
    }

    for _, m := range team.Members {
        if m.UserID == pr.AuthorID {
            continue
        }
        if u, ok := s.users[m.UserID]; ok && !u.IsActive {
            continue
        }
        newPR.AssignedReviewers = append(newPR.AssignedReviewers, m.UserID)
        if len(newPR.AssignedReviewers) == 2 {
            break
        }
    }

    s.pullRequests[pr.PullRequestID] = newPR
    return newPR, nil
}

func (s *MemoryStore) PullRequestMerge(prID string) (*PullRequest, error) {
    pr, ok := s.pullRequests[prID]
    if !ok {
        return nil, ErrStorePRNotFound
    }

    if pr.Status != PRStatusMerged {
        merged := time.Now().UTC()
        pr.Status = PRStatusMerged
        pr.MergedAt = &merged
    }

    return pr, nil
}