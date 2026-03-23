//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhilson/scholarhub-backend/internal/util"
)

func main() {
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	}

	conn, err := pgxpool.New(context.Background(), dbURL)
	if err != nil {
		log.Fatal("Unable to connect to database:", err)
	}
	defer conn.Close()

	customID := "11028"
	inputPassword := "password"

	var id, passwordHash, status, role string
	var failedAttempts int

	err = conn.QueryRow(context.Background(), "SELECT id, password, status, role, failed_attempts FROM users WHERE custom_id = $1", customID).Scan(&id, &passwordHash, &status, &role, &failedAttempts)
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}

	fmt.Printf("User Found: ID=%s, Role=%s, Status=%s, FailedAttempts=%d\n", id, role, status, failedAttempts)
	fmt.Printf("Stored Hash: %s\n", passwordHash)

	// Check password
	err = util.CheckPassword(inputPassword, passwordHash)
	if err != nil {
		fmt.Printf("Password check failed: %v\n", err)

		// Try to see if it matches "password" hashed freshly
		newHash, _ := util.HashPassword("password")
		fmt.Printf("Fresh hash of 'password': %s\n", newHash)
	} else {
		fmt.Println("Password check PASSED")
	}
}
