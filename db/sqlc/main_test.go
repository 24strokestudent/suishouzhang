package db

import (
	"database/sql"
	"log"
	"os"
	"testing"

	_ "github.com/lib/pq"
	"suishouzhang/util"
)

const defaultDBSource = "postgresql://root:secret@localhost:5432/suishouzhang?sslmode=disable"

var (
	testQueries *Queries
	testDB      *sql.DB
)

func TestMain(m *testing.M) {
	dbSource := os.Getenv("DB_URL")
	if dbSource == "" {
		dbSource = defaultDBSource
	}

	var err error
	testDB, err = sql.Open("postgres", dbSource)
	if err != nil {
		log.Fatal("cannot open db:", err)
	}
	if err = testDB.Ping(); err != nil {
		log.Fatal("cannot ping db:", err)
	}

	testQueries = New(testDB)
	os.Exit(m.Run())
}

func randomName(prefix string) string {
	return prefix + "_" + util.RandomString(8)
}
