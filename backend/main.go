package main

import (
	"encoding/json"
	"fmt"
	"menu/config"
	"os"
	"time"

	"github.com/supabase-community/supabase-go"
)

// For adding in the menu categories and items. Should only run once.
func seedMenu() error {

	seedName := "seed_menu"

	config.LoadEnv()

	// Set up connection to Supabase
	API_KEY := os.Getenv("DB_API_KEY")

	if API_KEY == "" {
		return fmt.Errorf("%s: DB_API_KEY environment variable is not set", seedName)
	}

	DB_URL := os.Getenv("DB_URL")

	if DB_URL == "" {
		return fmt.Errorf("%s: DB_URL environment variable is not set", seedName)
	}

	client, err := supabase.NewClient(DB_URL, API_KEY, &supabase.ClientOptions{})

	if err != nil {
		return fmt.Errorf("%s: failed to create Supabase client: %v", seedName, err)
	}


	// Query seed table to see if seed needs to be run
	seedExists, err := checkIfSeedExists(client, seedName)
	if err != nil {
		fmt.Printf("%s: failed to check seed existence: %v", seedName, err)
		return fmt.Errorf("%s: failed to check seed existence: %v", seedName, err)
	}
	if seedExists {
		fmt.Printf("%s: seed has already been run, skipping\n", seedName)
		return nil
	}

	

	// Insert menu categories
	if err := addMenuCategories(client, MenuCategories); err != nil {
		fmt.Printf("%s: failed to add menu categories: %v", seedName, err)
		return fmt.Errorf("%s: failed to add menu categories: %v", seedName, err)
	}

	//  Insert menu items
	if err := addMenuItems(client, MenuItems); err != nil {
		return fmt.Errorf("%s: failed to add menu items: %v", seedName, err)
	}

	recordSeedRun(client, seedName)

	return nil

}

func checkIfSeedExists(client *supabase.Client, seedName string) (bool, error) {
	// struct mirrors seed table columns 
	var existingSeed []struct {
		NAME  string    `json:"name"`
		RUN_AT string `json:"run_at"`
	}

	raw, _, err := client.From("seeds").Select("*", "", false).Eq("name", seedName).Execute()
	if err != nil {
		return false, fmt.Errorf("failed to query seeds table: %v", err)
	}

	if err := json.Unmarshal(raw, &existingSeed); err != nil {
		return false, fmt.Errorf("failed to unmarshal seeds query result: %v", err)
	}

	return len(existingSeed) > 0, nil
}

func recordSeedRun(client *supabase.Client, seedName string) error {
	// Insert a record into the seeds table to indicate this seed has been run
	_, _, err := client.From("seeds").Insert(map[string]interface{}{
		"name":   seedName,
		"run_at": time.Now(),
	}, false, "", "*", "").Execute()

	return err
}

func addMenuCategories(client *supabase.Client, categories []MenuCategory) error {
	_, _, err := client.From("menucategories").Insert(categories, false, "", "*", "").Execute()
	return err
}

func addMenuItems(client *supabase.Client, items []MenuItem) error {
	_, _, err := client.From("menuitems").Insert(items, false, "", "*", "").Execute()
	return err
}


func run() error {
    // actual app logic here
	seedMenu()
    return nil
}


func main() {
    if err := run(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}