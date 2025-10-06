package main

import (
	"encoding/json"
	"fmt"
	"menu/config"
	"os"
	"time"

	"github.com/supabase-community/supabase-go"
)

// For adding in the menu categories. Should only run once.
func seedMenuCategories() error {

	seedName := "seed_menu_categories"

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
		return fmt.Errorf("%s: failed to check seed existence: %v", seedName, err)
	}
	if seedExists {
		fmt.Printf("%s: seed has already been run, skipping\n", seedName)
		return nil
	}

	// Seed data
	menuCategories := []map[string]interface{}{
		{"menu_order": 1, "name": "Special Dinner"},
		{"menu_order": 2, "category_letter": "A", "name": "餐前美食 Appetizer"},
		{"menu_order": 3, "category_letter": "B", "name": "湯類 Soup"},
		{"menu_order": 4, "category_letter": "C", "name": "雲吞類 Wonton"},
		{"menu_order": 5, "category_letter": "D", "name": "木須類 Mu Shu"},
		{"menu_order": 6, "category_letter": "E", "name": "芙蓉蛋類 Egg Fu Young"},
		{"menu_order": 7, "category_letter": "F", "name": "豆腐蔬菜類 Tofu & Vegetable"},
		{"menu_order": 8, "category_letter": "G", "name": "海鮮類 Seafood"},
		{"menu_order": 9, "category_letter": "H", "name": "鴿、鴨類 Duck & Squab"},
		{"menu_order": 10, "category_letter": "I", "name": "豬類 Pork"},
		{"menu_order": 11, "category_letter": "J", "name": "雞類 Chicken"},
		{"menu_order": 12, "category_letter": "K", "name": "牛類 Beef"},
		{"menu_order": 13, "category_letter": "L", "name": "鐵板類 Sizzling Platter"},
		{"menu_order": 14, "category_letter": "M", "name": "煲仔類 Clay Pot"},
		{"menu_order": 15, "category_letter": "N", "name": "炒粉/麵/飯 Chow Fun / Chow Mein/ Fried Rice"},
		{"menu_order": 16, "category_letter": "O", "name": "碟頭飯 Rice Plate"},
		{"menu_order": 17, "category_letter": "P", "name": "飲品 Beverage"},
		{"menu_order": 18, "category_letter": "Q", "name": "經濟家常小菜 Economy Family Meals"},
		{"menu_order": 19, "category_letter": "R", "name": "廚師推介 Chef's Special"},


	}

	// Insert menu categories
	if err := addMenuCategories(client, menuCategories); err != nil {
		return fmt.Errorf("%s: failed to add menu categories: %v", seedName, err)
	}

	recordSeedRun(client, seedName)

	return nil

}

func checkIfSeedExists(client *supabase.Client, seedName string) (bool, error) {
	// struct mirrors seed table columns 
	var existingSeed []struct {
		NAME  string    `json:"name"`
		RUN_AT time.Time `json:"run_at"`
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

func addMenuCategories(client *supabase.Client, categories []map[string]interface{}) error {
	_, _, err := client.From("MenuCategories").Insert(categories, false, "", "*", "").Execute()
	return err
}

func run() error {
    // actual app logic here
	seedMenuCategories()
    return nil
}


func main() {
    if err := run(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}