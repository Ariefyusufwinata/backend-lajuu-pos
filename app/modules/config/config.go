package config

import (
	"backend-lajuu-pos/app/modules/config/database"
	"log"
	"os"

	"github.com/joho/godotenv"
)

var (
	AppPort    string
	AppEnv     string
	AppVersion string
	JWTSecret  string

	EnableSwagger bool
)

func LoadEnv() {
	err := godotenv.Load()

	if err != nil {
		log.Println(".env not found")
	}

	AppPort = os.Getenv("APP_PORT")
	AppEnv = os.Getenv("APP_ENV")
	AppVersion = os.Getenv("APP_VERSION")
	JWTSecret = os.Getenv("JWT_SECRET")
}

func ConnectDB() {
	database.Connect()
}
