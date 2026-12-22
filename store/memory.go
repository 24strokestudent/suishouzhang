package store

import (
	"errors"
	"sync"
)

type User struct {
	Userid   int64
	Username string
	Password string
}

var usersMap = make(map[string]User)
var usersLock sync.RWMutex
var tokenMap = make(map[string]string)
var tokenLock sync.RWMutex
var ErrUserExists = errors.New("用户已存在")
var ErrUserNotFound = errors.New("用户不存在")
var ErrTokenNotFound = errors.New("token 无效或已过期")

func CreateUser(username string, password string) (User, error) {
	usersLock.Lock()
	defer usersLock.Unlock()
	if _, ok := usersMap[username]; ok {
		return User{}, ErrUserExists

	}
	user := User{
		Username: username,
		Password: password,
		Userid:   (int64(len(usersMap) + 1)),
	}
	usersMap[username] = user
	return user, nil

}

func GetUserByName(username string) (User, error) {
	usersLock.RLock()
	defer usersLock.RUnlock()
	user, ok := usersMap[username]
	if !ok {
		return User{}, ErrUserNotFound

	}
	return user, nil

}
func SaveToken(username, token string) error {
	tokenLock.Lock()
	defer tokenLock.Unlock()
	tokenMap[token] = username
	return nil

}
func DeleteToken(token string) (string, error) {
	tokenLock.Lock()
	defer tokenLock.Unlock()
	user, ok := tokenMap[token]
	if !ok {
		return "", ErrTokenNotFound

	}
	delete(tokenMap, token)
	return user, nil

}
func GetUsername(token string) (string, error) {
	tokenLock.RLock()
	defer tokenLock.RUnlock()
	user, ok := tokenMap[token]
	if !ok {
		return "", ErrTokenNotFound
	}
	return user, nil

}
