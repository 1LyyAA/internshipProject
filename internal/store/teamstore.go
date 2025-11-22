package store

import (
	"fmt"
	"app/internal/util"
	"sync"
	"app/internal/domain"
)

type InMemTeamStore struct {
	mutex sync.RWMutex
	Users map[string]domain.User
	Teams map[string]domain.Team
}

func NewInMemTeamStore() *InMemTeamStore {
	return &InMemTeamStore{
		Users: make(map[string]domain.User),
		Teams: make(map[string]domain.Team),
	}
}

func (t *InMemTeamStore) AddTeam(team domain.Team) error {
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

func (t *InMemTeamStore) GetTeam(teamName string) (domain.Team, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	team, exists := t.Teams[teamName]

	if !exists {
		return domain.Team{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("Team %s not found", teamName),
		}
	}
	return team, nil
}


func (t *InMemTeamStore) RemoveTeam(teamName string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.Teams, teamName)
}

func (t *InMemTeamStore) GetUser(userID string) (domain.User, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	user, exists := t.Users[userID]
	if !exists {
		return domain.User{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("User %s not found", userID),
		}
	}
	return user, nil
}

func (t *InMemTeamStore) SetUserActiveFlag(userID string, isActive bool) (domain.User, error) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	user, exists := t.Users[userID]
	if !exists {
		return domain.User{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("User %s not found", userID),
		}
	}
	
	user.IsActive = isActive
	t.Users[userID] = user
	return user, nil
}

func (t *InMemTeamStore) GetUserReviews(userID string) ([]domain.PullRequestShort, error) {
	t.mutex.RLock()
	defer t.mutex.RUnlock()
	user, exists := t.Users[userID]
	if !exists {
		return nil, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("User %s not found", userID),
		}
	}
	var reviews []domain.PullRequestShort
	
	return reviews, nil
}

/////////////////////////////////////////////////////////////////////////////////////////
func (t *InMemTeamStore) addUser(user domain.User) error {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if sameUser, exists := t.Users[user.UserID]; exists {
		return &util.Error{
			Code:    util.UserExistsCode,
			Message: fmt.Sprintf("User %s already exists in team %s", sameUser.UserID, sameUser.TeamName),
		}
	}
	t.Users[user.UserID] = user
	return nil
}


func (t *InMemTeamStore) removeUser(userID string) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	delete(t.Users, userID)
}





	// var addedUsers []string
	// for _, member := range team.Members {
	// 	user := domain.User{
	// 		TeamMember: member,
	// 		TeamName:   team.TeamName,
	// 	}
	// 	if err := UserStore.AddUser(user); err != nil {
	// 		TeamStore.RemoveTeam(team.TeamName)
	// 		for _, userID := range addedUsers {
	// 			UserStore.RemoveUser(userID)
	// 		}

	// 		w.WriteHeader(http.StatusBadRequest)
				
	// 		return
	// 	}
	// 	addedUsers = append(addedUsers, member.UserID)
	// }