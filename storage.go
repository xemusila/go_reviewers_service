package main

import "fmt"

type TeamStore interface {
    CreateTeam(team *Team) error
	TeamGet(name string) (*Team, error)
}

var teamStore TeamStore

type MemoryTeamStore struct {
    teams map[string]*Team
}

func NewMemoryTeamStore() *MemoryTeamStore {
    return &MemoryTeamStore{
        teams: make(map[string]*Team),
    }
}

func (s *MemoryTeamStore) CreateTeam(team *Team) error {
    if _, ok := s.teams[team.TeamName]; ok {
        return fmt.Errorf("team exists")
    }
    s.teams[team.TeamName] = team
    return nil
}

func (s *MemoryTeamStore) TeamGet(name string) (*Team, error) {
	team, ok := s.teams[name]
    if !ok {
        return nil, fmt.Errorf("team not found")
    }
	return team, nil
}