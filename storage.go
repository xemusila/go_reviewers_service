package main

import "fmt"

type Store interface {
    CreateTeam(team *Team) error
	TeamGet(name string) (*Team, error)
	UserSetIsActive(userRequest *SetUserIsActiveRequest) (*User, error)
}

var teamStore Store

type MemoryStore struct {
    teams map[string]*Team
	users map[string]*User
}

func NewMemoryStore() *MemoryStore {
    return &MemoryStore{
        teams: make(map[string]*Team),
		users: make(map[string]*User),
    }
}

func (s *MemoryStore) CreateTeam(team *Team) error {
    if _, ok := s.teams[team.TeamName]; ok {
        return fmt.Errorf("team exists")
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
        return nil, fmt.Errorf("team not found")
    }
	return team, nil
}

func (s *MemoryStore) UserSetIsActive(userRequest *SetUserIsActiveRequest) (*User, error) {
	user, ok := s.users[userRequest.UserID]
	if !ok {
		return nil, fmt.Errorf("user not found")
	}
	user.IsActive = userRequest.IsActive
	return user, nil
}