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

func createRandomCategory(t *testing.T, userID int64, catType string) Category {
	t.Helper()

	arg := CreateCategoryParams{
		UserID: userID,
		Name:   randomName("cat"),
		Type:   catType,
	}

	cat, err := testQueries.CreateCategory(context.Background(), arg)
	require.NoError(t, err)
	require.NotZero(t, cat.ID)
	require.Equal(t, arg.UserID, cat.UserID)
	require.Equal(t, arg.Name, cat.Name)
	require.Equal(t, arg.Type, cat.Type)

	return cat
}

func TestCreateCategoryConstraints(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)

	sharedName := randomName("food")
	_, err := testQueries.CreateCategory(context.Background(), CreateCategoryParams{
		UserID: user1.ID,
		Name:   sharedName,
		Type:   "expense",
	})
	require.NoError(t, err)

	// 同一用户、同一类型下重名必须报 23505
	_, err = testQueries.CreateCategory(context.Background(), CreateCategoryParams{
		UserID: user1.ID,
		Name:   sharedName,
		Type:   "expense",
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, pq.ErrorCode("23505"), pqErr.Code)

	// 同一用户、不同类型允许同名
	_, err = testQueries.CreateCategory(context.Background(), CreateCategoryParams{
		UserID: user1.ID,
		Name:   sharedName,
		Type:   "income",
	})
	require.NoError(t, err)

	// 不同用户、同一类型也允许同名
	_, err = testQueries.CreateCategory(context.Background(), CreateCategoryParams{
		UserID: user2.ID,
		Name:   sharedName,
		Type:   "expense",
	})
	require.NoError(t, err)
}

func TestGetCategoryAndAntiIDOR(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	cat := createRandomCategory(t, user1.ID, "expense")

	got, err := testQueries.GetCategory(context.Background(), GetCategoryParams{
		ID:     cat.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, cat, got)

	// 防越权：user2 查 user1 的分类必须返回 sql.ErrNoRows
	_, err = testQueries.GetCategory(context.Background(), GetCategoryParams{
		ID:     cat.ID,
		UserID: user2.ID,
	})
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestListCategoriesAndByType(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)

	inc := createRandomCategory(t, user1.ID, "income")
	exp1 := createRandomCategory(t, user1.ID, "expense")
	exp2 := createRandomCategory(t, user1.ID, "expense")
	_ = createRandomCategory(t, user2.ID, "expense")

	all, err := testQueries.ListCategories(context.Background(), user1.ID)
	require.NoError(t, err)
	require.Equal(t, []Category{inc, exp1, exp2}, all)

	expenses, err := testQueries.ListCategoriesByType(context.Background(), ListCategoriesByTypeParams{
		UserID: user1.ID,
		Type:   "expense",
	})
	require.NoError(t, err)
	require.Equal(t, []Category{exp1, exp2}, expenses)

	incomes, err := testQueries.ListCategoriesByType(context.Background(), ListCategoriesByTypeParams{
		UserID: user1.ID,
		Type:   "income",
	})
	require.NoError(t, err)
	require.Equal(t, []Category{inc}, incomes)
}

func TestUpdateCategoryName(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	cat := createRandomCategory(t, user1.ID, "expense")
	newName := randomName("renamed")

	// 防越权：user2 不能改 user1 的分类名
	_, err := testQueries.UpdateCategoryName(context.Background(), UpdateCategoryNameParams{
		ID:     cat.ID,
		UserID: user2.ID,
		Name:   newName,
	})
	require.ErrorIs(t, err, sql.ErrNoRows)

	updated, err := testQueries.UpdateCategoryName(context.Background(), UpdateCategoryNameParams{
		ID:     cat.ID,
		UserID: user1.ID,
		Name:   newName,
	})
	require.NoError(t, err)
	require.Equal(t, cat.ID, updated.ID)
	require.Equal(t, cat.UserID, updated.UserID)
	require.Equal(t, cat.Type, updated.Type)
	require.Equal(t, newName, updated.Name)
}

func TestDeleteCategory(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	cat := createRandomCategory(t, user1.ID, "expense")

	// 防越权：user2 删 user1 的分类应影响 0 行
	n, err := testQueries.DeleteCategory(context.Background(), DeleteCategoryParams{
		ID:     cat.ID,
		UserID: user2.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), n)

	// 名下仍有记账记录时，外键必须拦住删除 (23503)
	rec := createRandomRecord(t, user1.ID, cat.ID, "expense", 3250, time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC), "午饭")
	_, err = testQueries.DeleteCategory(context.Background(), DeleteCategoryParams{
		ID:     cat.ID,
		UserID: user1.ID,
	})
	require.Error(t, err)
	var pqErr *pq.Error
	require.True(t, errors.As(err, &pqErr))
	require.Equal(t, pq.ErrorCode("23503"), pqErr.Code)

	// 先删记录后再删分类应成功影响 1 行
	deletedRec, err := testQueries.DeleteRecord(context.Background(), DeleteRecordParams{
		ID:     rec.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), deletedRec)

	n, err = testQueries.DeleteCategory(context.Background(), DeleteCategoryParams{
		ID:     cat.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), n)

	// 再次删除不存在的分类应返回 0 行
	n, err = testQueries.DeleteCategory(context.Background(), DeleteCategoryParams{
		ID:     cat.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), n)
}
