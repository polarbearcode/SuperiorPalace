package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

func LoadEnv() {
	if _, err := os.Stat(".env"); err == nil {
		// .env exists, attempt to load it
		err := godotenv.Load(".env")
		if err != nil {
			log.Fatalf("Error loading .env file: %v", err)
		}
		log.Println(".env file loaded successfully")
	} else if os.IsNotExist(err) {
		// .env file does not exist, skipping
		log.Println(".env file not found, skipping loading (using environment variables)")
	} else {
		// Some other error (permissions, etc.)
		log.Fatalf("Error checking .env file: %v", err)
	}
}