package db

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
)

func createRandomUser(t *testing.T) User {
	t.Helper()

	arg := CreateUserParams{
		Username:     randomName("u"),
		PasswordHash: "$2a$10$" + randomName("hash"),
	}

	user, err := testQueries.CreateUser(context.Background(), arg)
	require.NoError(t, err)
	require.NotEmpty(t, user)
	require.NotZero(t, user.ID)
	require.NotZero(t, user.CreatedAt)
	require.Equal(t, arg.Username, user.Username)
	require.Equal(t, arg.PasswordHash, user.PasswordHash)

	return user
}

func TestCreateUser(t *testing.T) {
	user1 := createRandomUser(t)

	// 重复用户名必须触发 PostgreSQL 唯一约束错误 (23505)
	_, err := testQueries.CreateUser(context.Background(), CreateUserParams{
		Username:     user1.Username,
		PasswordHash: "$2a$10$anotherhash",
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, pq.ErrorCode("23505"), pqErr.Code)
}

func TestGetUser(t *testing.T) {
	user1 := createRandomUser(t)

	user2, err := testQueries.GetUser(context.Background(), user1.ID)
	require.NoError(t, err)
	require.Equal(t, user1.ID, user2.ID)
	require.Equal(t, user1.Username, user2.Username)
	require.Equal(t, user1.PasswordHash, user2.PasswordHash)
	require.WithinDuration(t, user1.CreatedAt, user2.CreatedAt, time.Second)

	// 不存在的 ID 应返回 sql.ErrNoRows
	_, err = testQueries.GetUser(context.Background(), -1)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestGetUserByName(t *testing.T) {
	user1 := createRandomUser(t)

	user2, err := testQueries.GetUserByName(context.Background(), user1.Username)
	require.NoError(t, err)
	require.Equal(t, user1.ID, user2.ID)
	require.Equal(t, user1.Username, user2.Username)
	require.Equal(t, user1.PasswordHash, user2.PasswordHash)
	require.WithinDuration(t, user1.CreatedAt, user2.CreatedAt, time.Second)

	// 不存在的用户名应返回 sql.ErrNoRows
	_, err = testQueries.GetUserByName(context.Background(), randomName("missing"))
	require.ErrorIs(t, err, sql.ErrNoRows)
}
