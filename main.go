package main

import (
	"log"
	"os"

	"github.com/carloshss0/video_encoder/framework/database"
	"github.com/joho/godotenv"
	logrus "github.com/sirupsen/logrus"
)

func main() {
	_ = godotenv.Load("../.env")

	env := os.Getenv("ENV")
	if env == "" {
		env = database.EnvDev
	}

	db, err := database.Connect(database.Config{
		Env:         env,
		DbType:      os.Getenv("DB_TYPE"),
		Dsn:         os.Getenv("DSN"),
		DbTypeTest:  os.Getenv("DB_TYPE_TEST"),
		DsnTest:     os.Getenv("DSN_TEST"),
		Debug:       os.Getenv("DEBUG") == "true",
		AutoMigrate: os.Getenv("AUTO_MIGRATE_DB") == "true",
	})

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	logrus.Info("Starting encoder")
}
