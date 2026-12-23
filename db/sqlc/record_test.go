package db

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func dateUTC(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func createRandomRecord(t *testing.T, userID, categoryID int64, recType string, amountCents int64, occurredOn time.Time, note string) Record {
	t.Helper()

	arg := CreateRecordParams{
		UserID:      userID,
		CategoryID:  categoryID,
		AmountCents: amountCents,
		Type:        recType,
		OccurredOn:  occurredOn,
		Note:        note,
	}

	rec, err := testQueries.CreateRecord(context.Background(), arg)
	require.NoError(t, err)
	require.NotZero(t, rec.ID)
	require.NotZero(t, rec.CreatedAt)
	require.Equal(t, arg.UserID, rec.UserID)
	require.Equal(t, arg.CategoryID, rec.CategoryID)
	require.Equal(t, arg.AmountCents, rec.AmountCents)
	require.Equal(t, arg.Type, rec.Type)
	require.Equal(t, arg.OccurredOn.Format("2006-01-02"), rec.OccurredOn.Format("2006-01-02"))
	require.Equal(t, arg.Note, rec.Note)

	return rec
}

func TestCreateAndGetRecordJoinAndAntiIDOR(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	cat := createRandomCategory(t, user1.ID, "expense")
	rec := createRandomRecord(t, user1.ID, cat.ID, "expense", 3250, dateUTC(2026, 12, 19), "午饭")

	got, err := testQueries.GetRecord(context.Background(), GetRecordParams{
		ID:     rec.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, rec.ID, got.ID)
	require.Equal(t, cat.Name, got.CategoryName)
	require.Equal(t, int64(3250), got.AmountCents)

	// 分类改名后，JOIN 查询应自动带出新名称
	newCatName := randomName("food_new")
	_, err = testQueries.UpdateCategoryName(context.Background(), UpdateCategoryNameParams{
		ID:     cat.ID,
		UserID: user1.ID,
		Name:   newCatName,
	})
	require.NoError(t, err)

	gotAfterRename, err := testQueries.GetRecord(context.Background(), GetRecordParams{
		ID:     rec.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, newCatName, gotAfterRename.CategoryName)

	// 防越权：user2 查 user1 的记录必须返回 sql.ErrNoRows
	_, err = testQueries.GetRecord(context.Background(), GetRecordParams{
		ID:     rec.ID,
		UserID: user2.ID,
	})
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestUpdateAndDeleteRecord(t *testing.T) {
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	cat1 := createRandomCategory(t, user1.ID, "expense")
	cat2 := createRandomCategory(t, user1.ID, "income")
	rec := createRandomRecord(t, user1.ID, cat1.ID, "expense", 1000, dateUTC(2026, 12, 1), "早饭")

	// 防越权：user2 不能改 user1 的记录
	_, err := testQueries.UpdateRecord(context.Background(), UpdateRecordParams{
		ID:          rec.ID,
		UserID:      user2.ID,
		CategoryID:  cat2.ID,
		AmountCents: 9999,
		Type:        "income",
		OccurredOn:  dateUTC(2026, 12, 2),
		Note:        "越权修改",
	})
	require.ErrorIs(t, err, sql.ErrNoRows)

	updated, err := testQueries.UpdateRecord(context.Background(), UpdateRecordParams{
		ID:          rec.ID,
		UserID:      user1.ID,
		CategoryID:  cat2.ID,
		AmountCents: 8800,
		Type:        "income",
		OccurredOn:  dateUTC(2026, 12, 10),
		Note:        "报销",
	})
	require.NoError(t, err)
	require.Equal(t, cat2.ID, updated.CategoryID)
	require.Equal(t, int64(8800), updated.AmountCents)
	require.Equal(t, "income", updated.Type)
	require.Equal(t, "2026-12-10", updated.OccurredOn.Format("2006-01-02"))
	require.Equal(t, "报销", updated.Note)

	// 防越权：user2 删除 user1 的记录必须影响 0 行
	n, err := testQueries.DeleteRecord(context.Background(), DeleteRecordParams{
		ID:     rec.ID,
		UserID: user2.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), n)

	// user1 自己删除应影响 1 行，再删影响 0 行
	n, err = testQueries.DeleteRecord(context.Background(), DeleteRecordParams{
		ID:     rec.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), n)

	n, err = testQueries.DeleteRecord(context.Background(), DeleteRecordParams{
		ID:     rec.ID,
		UserID: user1.ID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), n)
}

func TestListRecordsAndCountFilters(t *testing.T) {
	ctx := context.Background()
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	catFood := createRandomCategory(t, user1.ID, "expense")
	catRent := createRandomCategory(t, user1.ID, "expense")
	catSalary := createRandomCategory(t, user1.ID, "income")
	catOtherUser := createRandomCategory(t, user2.ID, "expense")

	// user1: 12月 3 条 + 11月 1 条 + 1月(次年) 1 条，user2: 12月 1 条
	rNov := createRandomRecord(t, user1.ID, catFood.ID, "expense", 1500, dateUTC(2026, 11, 30), "11月尾")
	rDec1 := createRandomRecord(t, user1.ID, catFood.ID, "expense", 3200, dateUTC(2026, 12, 1), "12月初")
	rDec2 := createRandomRecord(t, user1.ID, catSalary.ID, "income", 800000, dateUTC(2026, 12, 15), "工资")
	rDec3 := createRandomRecord(t, user1.ID, catRent.ID, "expense", 250000, dateUTC(2026, 12, 15), "房租")
	_ = createRandomRecord(t, user1.ID, catFood.ID, "expense", 900, dateUTC(2027, 1, 1), "次年元旦边界")
	_ = createRandomRecord(t, user2.ID, catOtherUser.ID, "expense", 99999, dateUTC(2026, 12, 15), "别人的")

	// 1. 不传任何筛选：只返回 user1 的全部 5 条，按 occurred_on DESC, id DESC 排序
	all, err := testQueries.ListRecords(ctx, ListRecordsParams{
		UserID: user1.ID,
		Limit:  10,
		Offset: 0,
	})
	require.NoError(t, err)
	require.Len(t, all, 5)
	require.Equal(t, rDec3.ID, all[1].ID) // 同一天 12-15，后插入的 rDec3 排在 rDec2 前面
	require.Equal(t, rDec2.ID, all[2].ID)
	require.Equal(t, rDec1.ID, all[3].ID)
	require.Equal(t, rNov.ID, all[4].ID)

	totalAll, err := testQueries.CountRecords(ctx, CountRecordsParams{UserID: user1.ID})
	require.NoError(t, err)
	require.Equal(t, int64(5), totalAll)

	// 2. 月份左闭右开区间 [2026-12-01, 2027-01-01)：应含 12-01 与 12-15，不含 11-30 和 2027-01-01
	start := sql.NullTime{Time: dateUTC(2026, 12, 1), Valid: true}
	end := sql.NullTime{Time: dateUTC(2027, 1, 1), Valid: true}
	decItems, err := testQueries.ListRecords(ctx, ListRecordsParams{
		UserID:    user1.ID,
		StartDate: start,
		EndDate:   end,
		Limit:     10,
		Offset:    0,
	})
	require.NoError(t, err)
	require.Len(t, decItems, 3)

	decTotal, err := testQueries.CountRecords(ctx, CountRecordsParams{
		UserID:    user1.ID,
		StartDate: start,
		EndDate:   end,
	})
	require.NoError(t, err)
	require.Equal(t, int64(3), decTotal)

	// 3. 组合筛选：12 月 + expense + catFood + 分页
	expType := sql.NullString{String: "expense", Valid: true}
	foodID := sql.NullInt64{Int64: catFood.ID, Valid: true}
	filtered, err := testQueries.ListRecords(ctx, ListRecordsParams{
		UserID:     user1.ID,
		StartDate:  start,
		EndDate:    end,
		Type:       expType,
		CategoryID: foodID,
		Limit:      10,
		Offset:     0,
	})
	require.NoError(t, err)
	require.Len(t, filtered, 1)
	require.Equal(t, rDec1.ID, filtered[0].ID)
	require.Equal(t, catFood.Name, filtered[0].CategoryName)

	filteredTotal, err := testQueries.CountRecords(ctx, CountRecordsParams{
		UserID:     user1.ID,
		StartDate:  start,
		EndDate:    end,
		Type:       expType,
		CategoryID: foodID,
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), filteredTotal)

	// 4. 分页 offset 测试
	page2, err := testQueries.ListRecords(ctx, ListRecordsParams{
		UserID:    user1.ID,
		StartDate: start,
		EndDate:   end,
		Limit:     2,
		Offset:    2,
	})
	require.NoError(t, err)
	require.Len(t, page2, 1)
	require.Equal(t, rDec1.ID, page2[0].ID)
}

func TestGetMonthlySummary(t *testing.T) {
	ctx := context.Background()
	user1 := createRandomUser(t)
	user2 := createRandomUser(t)
	catInc := createRandomCategory(t, user1.ID, "income")
	catExp := createRandomCategory(t, user1.ID, "expense")
	catOther := createRandomCategory(t, user2.ID, "income")

	// 空月份必须通过 COALESCE 返回 0, 0 而不是报错/NULL
	empty, err := testQueries.GetMonthlySummary(ctx, GetMonthlySummaryParams{
		UserID:       user1.ID,
		OccurredOn:   dateUTC(2025, 1, 1),
		OccurredOn_2: dateUTC(2025, 2, 1),
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), empty.IncomeCents)
	require.Equal(t, int64(0), empty.ExpenseCents)

	// 验证整数“分”累加精确（10 + 20 = 30 分，避开浮点误差）及边界月份排除
	createRandomRecord(t, user1.ID, catInc.ID, "income", 800000, dateUTC(2026, 12, 1), "工资")
	createRandomRecord(t, user1.ID, catExp.ID, "expense", 10, dateUTC(2026, 12, 5), "0.10元")
	createRandomRecord(t, user1.ID, catExp.ID, "expense", 20, dateUTC(2026, 12, 31), "0.20元")
	createRandomRecord(t, user1.ID, catExp.ID, "expense", 50000, dateUTC(2027, 1, 1), "下月不应计入")
	createRandomRecord(t, user2.ID, catOther.ID, "income", 999999, dateUTC(2026, 12, 15), "别人的不应计入")

	summary, err := testQueries.GetMonthlySummary(ctx, GetMonthlySummaryParams{
		UserID:       user1.ID,
		OccurredOn:   dateUTC(2026, 12, 1),
		OccurredOn_2: dateUTC(2027, 1, 1),
	})
	require.NoError(t, err)
	require.Equal(t, int64(800000), summary.IncomeCents)
	require.Equal(t, int64(30), summary.ExpenseCents)
}
