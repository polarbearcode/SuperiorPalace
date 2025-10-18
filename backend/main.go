package main

import (
	"encoding/json"
	"fmt"
	"log"
	"menu/config"
	"net/http"
	"os"
	"time"

	"github.com/supabase-community/supabase-go"
)

// For adding in the menu categories and items. Should only run once.
func seedMenu() error {

	seedName := "seed_menu"

	

	client, err := config.ConnectToDB()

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

// Check if a seed with the given name exists in the seeds table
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

// Record that a seed has been run by inserting into the seeds table
func recordSeedRun(client *supabase.Client, seedName string) error {
	// Insert a record into the seeds table to indicate this seed has been run
	_, _, err := client.From("seeds").Insert(map[string]interface{}{
		"name":   seedName,
		"run_at": time.Now(),
	}, false, "", "*", "").Execute()

	return err
}

// Add menu categories to the menucategories table
func addMenuCategories(client *supabase.Client, categories []MenuCategory) error {
	_, _, err := client.From("menucategories").Insert(categories, false, "", "*", "").Execute()
	return err
}

// Add menu items to the menuitems table
func addMenuItems(client *supabase.Client, items []MenuItem) error {
	_, _, err := client.From("menuitems").Insert(items, false, "", "*", "").Execute()
	return err
}

// Handles the frontend call to pull in menu categories and the menu items
func handleFrontendDataPull(w http.ResponseWriter, r *http.Request) {

	if !config.EnableCORS(w, r) {
		return
	}
	w.Header().Set("Content-Type", "application/json")	

	client, err := config.ConnectToDB()

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to connect to database: %v", err), http.StatusInternalServerError)
		return
	}
	

	var menuCategories []MenuCategory
	var menuItems []MenuItem

	// Fetch menu categories
	categoryRows, _, err := client.From("menucategories").Select("*", "", false).Execute()

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to fetch menu categories: %v", err), http.StatusInternalServerError)
		return
	}
	if err := json.Unmarshal(categoryRows, &menuCategories); err != nil {
		http.Error(w, fmt.Sprintf("failed to unmarshal menu categories: %v", err), http.StatusInternalServerError)
		return
	}

	// Fetch menu items
	itemRows, _, err := client.From("menuitems").Select("*", "", false).Execute()

	if err != nil {	
		http.Error(w, fmt.Sprintf("failed to fetch menu items: %v", err), http.StatusInternalServerError)
		return
	}
	if err := json.Unmarshal(itemRows, &menuItems); err != nil {
		http.Error(w, fmt.Sprintf("failed to unmarshal menu items: %v", err), http.StatusInternalServerError)
		return
	}

	jsonData, err := json.Marshal(struct {
		Categories []MenuCategory `json:"categories"`
		Items      []MenuItem     `json:"items"`
	}{
		Categories: menuCategories,
		Items:      menuItems,
	})

	if err != nil {
		http.Error(w, fmt.Sprintf("failed to marshal menu data to JSON: %v", err), http.StatusInternalServerError)
		return
	}

	w.Write(jsonData)
}

func run() error {
    // actual app logic here
	seedMenu()
	http.HandleFunc("/api/", handleFrontendDataPull)
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
    return nil
}


func main() {
    if err := run(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}