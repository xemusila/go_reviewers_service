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
    PullRequestReassign(pr_id string, old_user_id string) (*PullRequest, string, error)
    GetReview(userID string) ([]*PullRequestShort, error)
}

var teamStore Store
var (
    ErrStorePRExists = errors.New("pull request exists")
    ErrStoreAuthorOrTeamNF = errors.New("author or team not found")
    ErrStorePRNotFound = errors.New("pull request not found")
    ErrStorePRUserNotFound = errors.New("pull request or user not found")
    ErrStorePRWasMerged = errors.New("cannot reassign on merged PR")
    ErrStorePRReviewerNotAssigned = errors.New("reviewer is not assigned to this PR")
    ErrStorePRNoCandidate = errors.New("no active replacement candidate in team")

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

func contains(slice []string, v string) bool {
    for _, s := range slice {
        if s == v {
            return true
        }
    }
    return false
}

func remove(slice []string, v string) []string {
    res := slice[:0]
    for _, s := range slice {
        if s != v {
            res = append(res, s)
        }
    }
    return res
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

func (s *MemoryStore) PullRequestReassign(pr_id string, old_user_id string) (*PullRequest, string, error) {
    pr, ok1 := s.pullRequests[pr_id]
    user, ok2 := s.users[old_user_id]
    if !ok1 || !ok2 {
        return nil, "", ErrStorePRUserNotFound
    }

    if pr.Status == PRStatusMerged {
        return nil, "", ErrStorePRWasMerged
    }

    if !contains(pr.AssignedReviewers, old_user_id) {
        return nil, "", ErrStorePRReviewerNotAssigned
    }

    team := s.teams[user.TeamName]
    var new_reviewer_id string

    for _, m := range team.Members {
        if m.UserID == pr.AuthorID {
            continue
        }
        if u, ok := s.users[m.UserID]; ok && !u.IsActive {
            continue
        }
        if contains(pr.AssignedReviewers, m.UserID) {
            continue
        }

        pr.AssignedReviewers = remove(pr.AssignedReviewers, old_user_id)
        pr.AssignedReviewers = append(pr.AssignedReviewers, m.UserID)
        new_reviewer_id = m.UserID
        break
    }

    if new_reviewer_id == "" {
        return nil, "", ErrStorePRNoCandidate
    }

    return pr, new_reviewer_id, nil

}

func (s *MemoryStore) GetReview(userID string) ([]*PullRequestShort, error) {
    var prs []*PullRequestShort

    for _, pr := range s.pullRequests {
        if contains(pr.AssignedReviewers, userID) {
            pr_short := &PullRequestShort{ 
                PullRequestID: pr.PullRequestID,
                PullRequestName: pr.PullRequestName,
                AuthorID: pr.AuthorID,
                Status: pr.Status,
            }
            prs = append(prs, pr_short)
        }
    }
    
    return prs, nil
}