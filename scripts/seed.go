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

func main() {
	if err := godotenv.Load("../.env"); err != nil {
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: .env file not found, using environment variables")
		}
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(ctx)

	fmt.Println("Connected to database successfully")

	// 1. Create or Get School "Mhilson"
	schoolName := "Milson High"
	var schoolID string
	err = conn.QueryRow(ctx, "SELECT id FROM schools WHERE name = $1 LIMIT 1", schoolName).Scan(&schoolID)
	if err != nil {
		if err == pgx.ErrNoRows {
			err = conn.QueryRow(ctx, `
				INSERT INTO schools (name, status, subscription_active)
				VALUES ($1, 'active', true)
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
				// Insert Max Tier subscription item
				_, _ = conn.Exec(ctx, `
					INSERT INTO subscription_items (subscription_id, item_name, amount)
					VALUES ($1, 'Max', 11999.00)
				`, subID)
				fmt.Printf("Created Default 'Max' Subscription for School (ID: %s)\n", subID)
			}
		} else {
			log.Fatalf("Failed to query school: %v", err)
		}
	} else {
		fmt.Printf("Found existing School: %s (ID: %s)\n", schoolName, schoolID)
	}

	// 2. Enable Modules for the School
	modules := []string{"admin", "teacher", "student", "parent", "secretary"}
	for _, module := range modules {
		_, err = conn.Exec(ctx, `
			INSERT INTO school_modules (school_id, module_name, is_enabled)
			VALUES ($1, $2, true)
			ON CONFLICT (school_id, module_name) DO NOTHING
		`, schoolID, module)
		if err != nil {
			log.Printf("Failed to enable module %s: %v\n", module, err)
		}
	}
	fmt.Println("Enabled all modules for the school")

	// 3. Enable Features for the School
	features := []string{"grading", "attendance", "fees_management"}
	for _, feature := range features {
		_, err = conn.Exec(ctx, `
			INSERT INTO school_features (school_id, feature_name, is_enabled)
			VALUES ($1, $2, true)
			ON CONFLICT (school_id, feature_name) DO NOTHING
		`, schoolID, feature)
		if err != nil {
			log.Printf("Failed to enable feature %s: %v\n", feature, err)
		}
	}
	fmt.Println("Enabled features for the school")

	passwordRaw := "Mhacwilson?47"
	hashedPassword, err := HashPassword(passwordRaw)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// 4. Upsert Super Admin User (Kelvin)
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

	// 5. Upsert Admin User (Isabella)
	firstNameIsabella := "Isabella"
	lastNameIsabella := "Mhacwilson"
	emailIsabella := "isabellamhacwilson@gmail.com"
	genderIsabella := "male" // As requested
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

// HashPassword returns the bcrypt hash of the password
func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("failed to hash password: %w", err)
	}
	return string(hashedPassword), nil
}
