//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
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

	// 1. Seed Modules
	modules := []string{
		"admin",
		"teacher",
		"student",
		"parent",
		"librarian",
		"accountant",
		"secretary",
		"attendance",
		"past_questions",
		"grading",
	}

	fmt.Println("Seeding modules...")
	for _, m := range modules {
		var id string
		err := conn.QueryRow(ctx, `
			INSERT INTO modules (name, is_active)
			VALUES ($1, true)
			ON CONFLICT (name) DO UPDATE SET is_active = true
			RETURNING id
		`, m).Scan(&id)

		if err != nil {
			fmt.Printf("Failed to seed module %s: %v\n", m, err)
		} else {
			fmt.Printf("Seeded module: %s (ID: %s)\n", m, id)
		}
	}

	// 2. Seed Pricing
	fmt.Println("Seeding pricing...")
	// Clear existing pricing to ensure clean state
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

	// Maintenance (Recurring prices for One-Time schools)
	maintenancePrices := map[string]float64{
		"monthly": 1000.00,
		"yearly":  5000.00,
		"6_months": 3000.00,
	}

	for interval, amount := range maintenancePrices {
		_, err = conn.Exec(ctx, `
			INSERT INTO module_pricing (item_name, interval, amount, max_modules)
			VALUES ($1, $2, $3, $4)
		`, "maintenance", interval, amount, 0)
		if err != nil {
			log.Printf("Failed to seed maintenance pricing for %s: %v\n", interval, err)
		}
	}

	// 3. Create or Get School "Milson High"
	schoolName := "Milson High"
	var schoolID string
	err = conn.QueryRow(ctx, "SELECT id FROM schools WHERE name = $1 LIMIT 1", schoolName).Scan(&schoolID)
	if err != nil {
		if err == pgx.ErrNoRows {
			err = conn.QueryRow(ctx, `
				INSERT INTO schools (name, status)
				VALUES ($1, 'active')
				RETURNING id
			`, schoolName).Scan(&schoolID)
			if err != nil {
				log.Fatalf("Failed to create school: %v", err)
			}
			fmt.Printf("Created School: %s (ID: %s)\n", schoolName, schoolID)

			var subID string
			err = conn.QueryRow(ctx, `
				INSERT INTO subscriptions (school_id, interval, status, start_date, expiry_date, base_amount, total_amount, type)
				VALUES ($1, 'yearly', 'active', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP + INTERVAL '1 year', 11999.00, 11999.00, 'base')
				RETURNING id
			`, schoolID).Scan(&subID)
			if err != nil {
				log.Printf("Failed to create default subscription: %v\n", err)
			} else {
				// Insert Standard Tier subscription items (linking to only 4 core modules)
				activeModules := []string{"admin", "teacher", "student", "parent"}
				for _, mName := range activeModules {
					_, err = conn.Exec(ctx, `
						INSERT INTO subscribed_items (subscription_id, module_id)
						SELECT $1, id FROM modules WHERE name = $2
					`, subID, mName)
					if err != nil {
						log.Printf("Failed to link module %s to subscription: %v\n", mName, err)
					}
				}
				fmt.Printf("Created Default 'Standard' Subscription for School (ID: %s) with 4 items\n", subID)
			}
		} else {
			log.Fatalf("Failed to query school: %v", err)
		}
	} else {
		fmt.Printf("Found existing School: %s (ID: %s)\n", schoolName, schoolID)
	}

	// 4. Upsert Admin Users
	passwordRaw := "Mhacwilson?47"
	hashedPassword, err := hashPassword(passwordRaw)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Super Admin: Kelvin
	firstName := "Kelvin"
	lastName := "Mhacwilson"
	email := "kelvinmhacwilson@gmail.com"
	gender := "male"
	role := "super_admin"
	status := "active"
	phone := []string{"0545751547"}

	var userID string
	err = conn.QueryRow(ctx, `
		INSERT INTO users (
			first_name, last_name, email, gender, role, status, phone, password, school_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, NULL
		) 
		ON CONFLICT (email) DO UPDATE SET 
			role = EXCLUDED.role,
			password = EXCLUDED.password,
			school_id = NULL
		RETURNING id
	`, firstName, lastName, email, gender, role, status, phone, hashedPassword).Scan(&userID)

	if err != nil {
		log.Fatalf("Failed to upsert user Kelvin: %v", err)
	}
	fmt.Printf("Upserted User: %s %s (Role: %s, ID: %s)\n", firstName, lastName, role, userID)

	// Admin: Isabella
	firstNameIsabella := "Isabella"
	lastNameIsabella := "Mhacwilson"
	emailIsabella := "isabellamhacwilson@gmail.com"
	genderIsabella := "male"
	roleIsabella := "admin"

	var userIsabellaID string
	err = conn.QueryRow(ctx, `
		INSERT INTO users (
			first_name, last_name, email, gender, role, status, phone, password, school_id
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9
		) 
		ON CONFLICT (email) DO UPDATE SET 
			role = EXCLUDED.role,
			password = EXCLUDED.password,
			school_id = EXCLUDED.school_id
		RETURNING id
	`, firstNameIsabella, lastNameIsabella, emailIsabella, genderIsabella, roleIsabella, status, phone, hashedPassword, schoolID).Scan(&userIsabellaID)

	if err != nil {
		log.Fatalf("Failed to upsert user Isabella: %v", err)
	}
	fmt.Printf("Upserted User: %s %s (Role: %s, ID: %s)\n", firstNameIsabella, lastNameIsabella, roleIsabella, userIsabellaID)

	fmt.Println("Seed completed successfully!")
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
