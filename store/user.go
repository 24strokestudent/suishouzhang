package store

import (
	"context"
	"database/sql"
	"errors"
	db "suishouzhang/db/sqlc"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

func CreateUser(username, password string) (User, error) {
	var pqErr *pq.Error
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err

	}
	user, err := DB.CreateUser(context.Background(), db.CreateUserParams{
		Username:     username,
		PasswordHash: string(hash),
	})

	if err != nil {
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return User{}, ErrUserExists

		}

		return User{}, err
	}
	return User{
		Userid:   user.ID,
		Username: user.Username,
		Password: user.PasswordHash,
	}, nil

}
func GetUserByName(username string) (User, error) {
	user, err := DB.GetUserByName(context.Background(), username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return User{}, ErrUserNotFound
		}
		return User{}, err

	}
	return User{
		Userid:   user.ID,
		Username: user.Username,
		Password: user.PasswordHash,
	}, nil

}
