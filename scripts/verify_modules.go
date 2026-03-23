//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	databaseURL := os.Getenv("DATABASE_URL")
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	// Get a school ID from the database
	var schoolID uuid.UUID
	err = conn.QueryRow(ctx, "SELECT id FROM schools LIMIT 1").Scan(&schoolID)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Testing for school: %s\n", schoolID)

	rows, err := conn.Query(ctx, "SELECT module_name, is_enabled FROM school_modules WHERE school_id = $1", schoolID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("--- Modules Status ---")
	for rows.Next() {
		var name string
		var enabled bool
		err := rows.Scan(&name, &enabled)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Module: %-15s Enabled: %v\n", name, enabled)
	}
}
