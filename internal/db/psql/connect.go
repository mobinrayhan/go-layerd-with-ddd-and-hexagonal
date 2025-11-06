package psql

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"mobin.dev/pkg/config"
)

func ConnectPgSql() (*sql.DB, error) {
	cnf := config.Get()

	psqlInfo := fmt.Sprintf("host=%s port=%s user=%s "+
		"password=%s dbname=%s sslmode=disable",
		cnf.PGHost, cnf.PGPort, cnf.PGUser, cnf.PGPassword, cnf.PGDBName)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to connect Postgres: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping Postgres: %w", err)
	}

	fmt.Println("Connect Postgres Successfully!")
	return db, nil
}
