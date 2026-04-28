package commands

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/akoshodi/insighta-cli/internal/api"
	"github.com/akoshodi/insighta-cli/internal/config"
)

func ListProfiles(cfg *config.Config, page, limit int) error {
	client := api.NewClient(cfg)

	profiles, err := client.ListProfiles(page, limit)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tGENDER\tAGE\tCOUNTRY\tCREATED")

	for _, p := range profiles {
		createdAt := p.CreatedAt
		if len(createdAt) > 10 {
			createdAt = createdAt[:10]
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\n",
			p.ID, p.Name, p.Gender, p.Age, p.CountryID, createdAt)
	}

	w.Flush()
	return nil
}

func GetProfile(cfg *config.Config, id string) error {
	client := api.NewClient(cfg)

	profile, err := client.GetProfile(id)
	if err != nil {
		return err
	}

	fmt.Printf("ID: %s\n", profile.ID)
	fmt.Printf("Name: %s\n", profile.Name)
	fmt.Printf("Gender: %s (%.2f)\n", profile.Gender, profile.GenderProbability)
	fmt.Printf("Age: %d\n", profile.Age)
	fmt.Printf("Country: %s (%.2f)\n", profile.CountryID, profile.CountryProbability)
	fmt.Printf("Created: %s\n", profile.CreatedAt)

	return nil
}

func SearchProfiles(cfg *config.Config, query string, page, limit int) error {
	client := api.NewClient(cfg)

	profiles, err := client.SearchProfiles(query, page, limit)
	if err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tGENDER\tAGE\tCOUNTRY")

	for _, p := range profiles {
		fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n",
			p.ID, p.Name, p.Gender, p.Age, p.CountryID)
	}

	w.Flush()
	return nil
}

func CreateProfile(cfg *config.Config, name, gender, country string, age int) error {
	client := api.NewClient(cfg)

	profile, err := client.CreateProfile(&api.Profile{
		Name:      name,
		Gender:    gender,
		CountryID: country,
		Age:       age,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Created profile: %s (%s)\n", profile.ID, profile.Name)
	return nil
}

func ExportProfiles(cfg *config.Config, filter, filename string) error {
	client := api.NewClient(cfg)

	csv, err := client.ExportCSV(filter)
	if err != nil {
		return err
	}

	if filename == "" {
		filename = "profiles.csv"
	}

	if err := os.WriteFile(filename, []byte(csv), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	fmt.Printf("Exported %d profiles to %s\n", strings.Count(csv, "\n")-1, filename)
	return nil
}

func Logout(cfg *config.Config) error {
	client := api.NewClient(cfg)

	if err := client.Logout(); err != nil {
		return err
	}

	if err := cfg.DeleteCredentials(); err != nil {
		return err
	}

	fmt.Println("Logged out successfully")
	return nil
}

func parseArgs(args []string, defaults map[string]interface{}) map[string]interface{} {
	parsed := make(map[string]interface{})

	// Copy defaults
	for k, v := range defaults {
		parsed[k] = v
	}

	// Parse flags
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--") {
			key := strings.TrimPrefix(args[i], "--")
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "--") {
				value := args[i+1]
				if num, err := strconv.Atoi(value); err == nil {
					parsed[key] = num
				} else {
					parsed[key] = value
				}
				i++
			}
		}
	}

	return parsed
}

func GetInt(m map[string]interface{}, key string, def int) int {
	if v, ok := m[key].(int); ok {
		return v
	}
	return def
}

func GetString(m map[string]interface{}, key string, def string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return def
}
