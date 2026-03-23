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

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(ctx)

	var schoolID string
	err = conn.QueryRow(ctx, "SELECT id FROM schools WHERE name = 'Mhilson' LIMIT 1").Scan(&schoolID)
	if err != nil {
		log.Fatalf("Failed to find school Mhilson: %v", err)
	}

	fmt.Printf("Found School Mhilson: %s\n", schoolID)

	tag, err := conn.Exec(ctx, "UPDATE classes SET school_id = $1 WHERE school_id IS NULL", schoolID)
	if err != nil {
		log.Fatalf("Failed to update classes: %v", err)
	}

	fmt.Printf("Updated %d classes with school_id %s\n", tag.RowsAffected(), schoolID)
}
