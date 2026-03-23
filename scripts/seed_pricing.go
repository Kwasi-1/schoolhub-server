//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type TierPricing struct {
	TierName   string
	MaxModules int
	Prices     map[string]float64
}

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgresql://postgres:Kelvin@localhost:5432/lms?sslmode=disable"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(ctx)

	fmt.Println("Connected to database successfully")

	// Clear existing pricing
	_, err = conn.Exec(ctx, "TRUNCATE TABLE module_pricing")
	if err != nil {
		log.Fatalf("Failed to clear module_pricing: %v", err)
	}

	tiers := []TierPricing{
		{
			TierName:   "Standard",
			MaxModules: 5,
			Prices: map[string]float64{
				"5_months": 4999.00,
				"yearly":   9999.00,
				"2_years":  15999.00,
				"one_time": 29999.00,
			},
		},
		{
			TierName:   "Pro",
			MaxModules: 7,
			Prices: map[string]float64{
				"5_months": 5999.00,
				"yearly":   10999.00,
				"2_years":  16999.00,
				"one_time": 30999.00,
			},
		},
		{
			TierName:   "Max",
			MaxModules: 10,
			Prices: map[string]float64{
				"5_months": 6999.00,
				"yearly":   11999.00,
				"2_years":  17999.00,
				"one_time": 31999.00,
			},
		},
	}

	// Modules (0 price)
	modules := []string{
		"admin", "teacher", "student", "parent", "librarian",
		"accountant", "secretary", "attendance",
		"past_questions", "grading",
	}

	intervals := []string{"5_months", "yearly", "2_years", "one_time"}

	// Insert Tiers
	for _, tier := range tiers {
		for interval, amount := range tier.Prices {
			_, err = conn.Exec(ctx, `
				INSERT INTO module_pricing (item_name, interval, amount, max_modules)
				VALUES ($1, $2, $3, $4)
			`, tier.TierName, interval, amount, tier.MaxModules)
			if err != nil {
				log.Printf("Failed to seed pricing for %s (%s): %v\n", tier.TierName, interval, err)
			}
		}
	}

	// Insert Modules with GH₵ 0
	for _, mName := range modules {
		for _, interval := range intervals {
			_, err = conn.Exec(ctx, `
				INSERT INTO module_pricing (item_name, interval, amount, max_modules)
				VALUES ($1, $2, $3, $4)
			`, mName, interval, 0, 0)
			if err != nil {
				log.Printf("Failed to seed pricing for %s (%s): %v\n", mName, interval, err)
			}
		}
	}

	// Maintenance (Recurring prices for One-Time schools)
	_, _ = conn.Exec(ctx, `INSERT INTO module_pricing (item_name, interval, amount, max_modules) VALUES ($1, $2, $3, $4)`, "maintenance", "monthly", 1000.00, 0)
	_, _ = conn.Exec(ctx, `INSERT INTO module_pricing (item_name, interval, amount, max_modules) VALUES ($1, $2, $3, $4)`, "maintenance", "yearly", 10000.00, 0)
	_, _ = conn.Exec(ctx, `INSERT INTO module_pricing (item_name, interval, amount, max_modules) VALUES ($1, $2, $3, $4)`, "maintenance", "one_time", 5000.00, 0)

	fmt.Println("Tier pricing seed completed successfully!")
}
