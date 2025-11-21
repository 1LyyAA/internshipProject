package store

import (
	"fmt"
	"myproject/util"
	"sync"
)

type TeamMember struct {
	UserID   string `json:"user_id"`
	UserName string `json:"username"`
	IsActive bool   `json:"is_active"`
}

type Team struct {
	TeamName string   `json:"team_name"`
	Members  []TeamMember `json:"members"`
}



type TeamStore struct {
	mutex sync.RWMutex
	Teams map[string]Team
}

func (t *TeamStore) AddTeam(team Team) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()

	if _, exists := t.Teams[team.TeamName]; exists {
		return &util.Error{
			Code:    util.TeamExistsCode,
			Message: fmt.Sprintf("Team %s already exists", team.TeamName),
		}
	}

	t.Teams[team.TeamName] = team
	return nil
}

func (t *TeamStore) GetTeam(teamName string) (Team, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	team, exists := t.Teams[teamName]

	if !exists {
		return Team{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("Team %s not found", teamName),
		}
	}
	return team, nil
}

func (t *TeamStore) RemoveTeam(teamName string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.Teams, teamName)
}