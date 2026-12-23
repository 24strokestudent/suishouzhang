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

var tokenMap = make(map[string]string)
var tokenLock sync.RWMutex
var ErrUserExists = errors.New("用户已存在")
var ErrUserNotFound = errors.New("用户不存在")
var ErrTokenNotFound = errors.New("token 无效或已过期")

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
