package config

import (
	"log"
	"os"
	"sync"

	"github.com/joho/godotenv"
	"mobin.dev/pkg/constants"
)

type cnf struct {
	// App Internals
	PORT   string
	AppEnv string

	// PostGres config
	PGHost     string
	PGPort     string
	PGUser     string
	PGPassword string
	PGDBName   string
}

var (
	config cnf
	once   sync.Once
	loaded bool
)

func Load() {

	once.Do(func() {
		env := os.Getenv("APP_ENV")

		if env == "" {
			env = constants.DEVELOPMENT
		}

		envPath := "envs/.env." + env
		err := godotenv.Load(envPath)

		if err != nil {
			log.Fatalf("Error loading %s file", envPath)
		}

		config = cnf{
			PORT: os.Getenv("PORT"),

			// Postgres Db Related Config
			PGHost:     os.Getenv("PG_HOST"),
			PGPort:     os.Getenv("PG_DB_PORT"),
			PGUser:     os.Getenv("PG_DB_USER"),
			PGPassword: os.Getenv("PG_PASSWORD"),
			PGDBName:   os.Getenv("PG_DBNAME"),
		}

		loaded = true
	})
}

func ensureLoaded() {
	if !loaded {
		log.Fatal("❌ config.Load() was not called before using Config")
	}
}

func Get() cnf {
	ensureLoaded()
	return config
}

func (c *cnf) IsDevelopmentMode() bool {
	ensureLoaded()
	return c.AppEnv == constants.DEVELOPMENT
}

func (c *cnf) IsProductionMode() bool {
	ensureLoaded()
	return c.AppEnv == constants.PRODUCTION
}

func (c *cnf) IsTestMode() bool {
	ensureLoaded()
	return c.AppEnv == constants.TEST
}
