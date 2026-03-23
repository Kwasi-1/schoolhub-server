//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func main() {
	dbURL := "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	if os.Getenv("DB_URL") != "" {
		dbURL = os.Getenv("DB_URL")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	parentUserID := "f713f6db-eb22-4b31-902f-5a60776efd3e"
	var parentID uuid.UUID
	err = conn.QueryRow(ctx, "SELECT id FROM parents WHERE user_id = $1", parentUserID).Scan(&parentID)
	if err != nil {
		fmt.Printf("Parent entry NOT found for user %s: %v\n", parentUserID, err)
	} else {
		fmt.Printf("Parent ID: %s for user %s\n", parentID, parentUserID)
	}
}
