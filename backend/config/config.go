package config

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/supabase-community/supabase-go"
)

func EnableCORS(w http.ResponseWriter, r *http.Request) bool {
    w.Header().Set("Access-Control-Allow-Origin", "*") // or "*" for all origins
    w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
    w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

    if r.Method == http.MethodOptions {
        // Preflight request, return OK without further handling
        w.WriteHeader(http.StatusNoContent)
        return false
    }
    return true
}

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

func ConnectToDB() (*supabase.Client, error) {
	LoadEnv()

	// Set up connection to Supabase
	API_KEY := os.Getenv("DB_API_KEY")

	if API_KEY == "" {
		return nil, fmt.Errorf("error creating Supabase connection: DB_API_KEY environment variable is not set")
	}

	DB_URL := os.Getenv("DB_URL")

	if DB_URL == "" {
		return nil, fmt.Errorf("error creating Supabase connection: DB_URL environment variable is not set")
	}

	client, err := supabase.NewClient(DB_URL, API_KEY, &supabase.ClientOptions{})

	if err != nil {
		return nil, fmt.Errorf("failed to create Supabase client: %v", err)
	}

	return client, nil
}

