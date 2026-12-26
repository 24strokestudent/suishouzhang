package store

import (
	"context"
	"errors"
	db "suishouzhang/db/sqlc"

	"github.com/lib/pq"
)

type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

var ErrCategoryExists = errors.New("该分类已存在")
var ErrCategoryNotFound = errors.New("该分类不存在")
var ErrCategoryInUse = errors.New("该分类下还有记录，无法删除")

func CreateCategory(userID int64, name, categoryType string) (Category, error) {
	var pqErr *pq.Error
	cat, err := DB.CreateCategory(context.Background(), db.CreateCategoryParams{
		UserID: userID,
		Name:   name,
		Type:   categoryType,
	})
	if err != nil {

		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return Category{}, ErrCategoryExists

		}
		return Category{}, err

	}
	return Category{
		ID:   cat.ID,
		Name: cat.Name,
		Type: cat.Type,
	}, nil

}
func ListCategories(userID int64, categoryType string) ([]Category, error) {
	var rows []db.Category
	var err error
	if categoryType == "" {
		rows, err = DB.ListCategories(context.Background(), userID)
		if err != nil {
			return nil, err

		}
	} else {
		rows, err = DB.ListCategoriesByType(context.Background(), db.ListCategoriesByTypeParams{
			UserID: userID,
			Type:   "categoryType",
		})
		if err != nil {
			return nil, err

		}
	}
	items := make([]Category, 0, len(rows))
	for _, row := range rows {
		items = append(items, Category{
			ID:   row.ID,
			Name: row.Name,
			Type: row.Type,
		})

	}
	return items, nil

}
