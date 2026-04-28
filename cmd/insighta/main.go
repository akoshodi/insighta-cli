package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/akoshodi/insighta-cli/internal/api"
	"github.com/akoshodi/insighta-cli/internal/auth"
	"github.com/akoshodi/insighta-cli/internal/config"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	client := api.NewClient(cfg)

	switch os.Args[1] {
	case "login":
		if err := auth.Login(cfg, client); err != nil {
			fmt.Fprintf(os.Stderr, "login failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Login successful!")
	case "logout":
		if err := client.Logout(); err != nil {
			fmt.Fprintf(os.Stderr, "logout failed: %v\n", err)
			os.Exit(1)
		}
		if err := cfg.DeleteCredentials(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: failed to delete credentials: %v\n", err)
		}
		fmt.Println("Logged out successfully")
	case "whoami":
		me, err := client.WhoAmI()
		if err != nil {
			fmt.Fprintf(os.Stderr, "whoami failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("User: %s\n", me.Username)
		fmt.Printf("Email: %s\n", me.Email)
		fmt.Printf("Role: %s\n", me.Role)
	case "profiles":
		handleProfiles(client, os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`Insighta CLI v1.0

Usage:
  insighta [command] [options]

Commands:
  login                    Authenticate with GitHub (opens browser)
  logout                   Revoke current session
  whoami                   Display current user info

Profiles:
  profiles list            List all profiles
    --page <n>             Page number (default: 1)
    --limit <n>            Results per page (default: 10)

  profiles get <id>        Get profile by ID

  profiles search <query>  Search profiles with natural language
    --page <n>             Page number (default: 1)
    --limit <n>            Results per page (default: 10)

  profiles create          Create new profile (admin only)
    --name <name>          Profile name
    --gender <male|female> Gender
    --country <code>       Country code (e.g., NG, US)
    --age <n>              Age in years

  profiles export          Export profiles to CSV
    --filter <query>       Optional filter
    --output <file>        Output filename (default: profiles.csv)

Examples:
  insighta login
  insighta whoami
  insighta profiles list --limit 20
  insighta profiles search "young males from Nigeria"
  insighta profiles export --output my_profiles.csv
  insighta profiles create --name "John Doe" --gender male --country NG --age 25
`)
}

func handleProfiles(client *api.Client, args []string) {
	if len(args) == 0 {
		printUsage()
		os.Exit(1)
	}

	switch args[0] {
	case "list":
		page := 1
		limit := 10
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "--page" {
				if p, err := strconv.Atoi(args[i+1]); err == nil {
					page = p
				}
			} else if args[i] == "--limit" {
				if l, err := strconv.Atoi(args[i+1]); err == nil {
					limit = l
				}
			}
		}
		profiles, err := client.ListProfiles(page, limit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "profiles list failed: %v\n", err)
			os.Exit(1)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tGENDER\tAGE\tCOUNTRY\tCREATED")
		for _, p := range profiles {
			createdAt := p.CreatedAt
			if len(createdAt) > 10 {
				createdAt = createdAt[:10]
			}
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\t%s\n", p.ID, p.Name, p.Gender, p.Age, p.CountryID, createdAt)
		}
		w.Flush()
	case "get":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: insighta profiles get <id>")
			os.Exit(1)
		}
		p, err := client.GetProfile(args[1])
		if err != nil {
			fmt.Fprintf(os.Stderr, "profiles get failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("ID: %s\n", p.ID)
		fmt.Printf("Name: %s\n", p.Name)
		fmt.Printf("Gender: %s (%.2f)\n", p.Gender, p.GenderProbability)
		fmt.Printf("Age: %d\n", p.Age)
		fmt.Printf("Country: %s (%.2f)\n", p.CountryID, p.CountryProbability)
		fmt.Printf("Created: %s\n", p.CreatedAt)
	case "search":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: insighta profiles search <query>")
			os.Exit(1)
		}
		query := strings.Join(args[1:], " ")
		page := 1
		limit := 10
		for i := 1; i < len(args)-1; i++ {
			if args[i] == "--page" {
				if p, err := strconv.Atoi(args[i+1]); err == nil {
					page = p
				}
			} else if args[i] == "--limit" {
				if l, err := strconv.Atoi(args[i+1]); err == nil {
					limit = l
				}
			}
		}
		profiles, err := client.SearchProfiles(query, page, limit)
		if err != nil {
			fmt.Fprintf(os.Stderr, "profiles search failed: %v\n", err)
			os.Exit(1)
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tGENDER\tAGE\tCOUNTRY")
		for _, p := range profiles {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n", p.ID, p.Name, p.Gender, p.Age, p.CountryID)
		}
		w.Flush()
	case "create":
		var name, gender, country string
		var age int
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "--name" {
				name = args[i+1]
			} else if args[i] == "--gender" {
				gender = args[i+1]
			} else if args[i] == "--country" {
				country = args[i+1]
			} else if args[i] == "--age" {
				if a, err := strconv.Atoi(args[i+1]); err == nil {
					age = a
				}
			}
		}
		if name == "" || gender == "" || country == "" || age == 0 {
			fmt.Println("usage: insighta profiles create --name <name> --gender <male|female> --country <code> --age <n>")
			os.Exit(1)
		}
		p, err := client.CreateProfile(&api.Profile{Name: name, Gender: gender, CountryID: country, Age: age})
		if err != nil {
			fmt.Fprintf(os.Stderr, "create failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Created profile: %s (%s)\n", p.ID, p.Name)
	case "export":
		var filter, output string
		for i := 0; i < len(args)-1; i++ {
			if args[i] == "--filter" {
				filter = args[i+1]
			} else if args[i] == "--output" {
				output = args[i+1]
			}
		}
		if output == "" {
			output = "profiles.csv"
		}
		csv, err := client.ExportCSV(filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "export failed: %v\n", err)
			os.Exit(1)
		}
		if err := os.WriteFile(output, []byte(csv), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "failed to write file: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Exported to %s\n", output)
	default:
		fmt.Printf("Unknown profiles command: %s\n", args[0])
		printUsage()
		os.Exit(1)
	}
}
