package store

import (
	"fmt"
	"myproject/util"
	"sync"
)

type User struct {
	TeamMember
	TeamName string `json:"team_name"`
}

type UserStore struct {
	mutex sync.RWMutex
	Users map[string]User
}

func (u *UserStore) AddUser(user User) error {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if sameUser, exists := u.Users[user.UserID]; exists {
		return &util.Error{
			Code:    util.UserExistsCode,
			Message: fmt.Sprintf("User %s already exists in team %s", sameUser.UserID, sameUser.TeamName),
		}
	}
	u.Users[user.UserID] = user
	return nil
}

func (u *UserStore) GetUser(userID string) (User, error) {
	u.mutex.RLock()
	defer u.mutex.RUnlock()
	user, exists := u.Users[userID]
	if !exists {
		return User{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("User %s not found", userID),
		}
	}
	return user, nil
}

func (u *UserStore) RemoveUser(userID string) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	delete(u.Users, userID)
}

func (u *UserStore) SetUserActiveFlag(userID string, isActive bool) (User, error) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	user, exists := u.Users[userID]
	if !exists {
		return User{}, &util.Error{
			Code:    util.NotFoundCode,
			Message: fmt.Sprintf("User %s not found", userID),
		}
	}
	
	user.IsActive = isActive
	u.Users[userID] = user
	return user, nil
}

type SetIsActiveResponse struct {
	User User `json:"user"`
}

type SetIsActiveRequest struct {
	UserID   string `json:"user_id"`
	IsActive bool   `json:"is_active"`
}