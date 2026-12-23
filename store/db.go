package store

import (
	"database/sql"
	db "suishouzhang/db/sqlc"

	_ "github.com/lib/pq"
)

var DB *db.Queries

func InitDB(datasource string) error {
	conn, err := sql.Open("postgres", datasource)
	if err != nil {
		return err
	}
	err = conn.Ping()
	if err != nil {
		return err
	}
	DB = db.New(conn)
	return nil

}
