package main

import (
	"log"

	"mobin.dev/internal/app"
	"mobin.dev/internal/db/psql"
	"mobin.dev/pkg/config"
)

func main() {
	config.Load()

	db, err := psql.ConnectPgSql()

	if err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	}

	defer db.Close()

	appInstance := app.NewApp(db)
	appInstance.Run()

}
