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
	godotenv.Load()
	databaseURL := os.Getenv("DATABASE_URL")
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	rows, err := conn.Query(ctx, "SELECT email, role, school_id FROM users WHERE role = 'admin' LIMIT 5")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("--- Admins ---")
	for rows.Next() {
		var email, role string
		var schoolID *string
		err := rows.Scan(&email, &role, &schoolID)
		if err != nil {
			log.Fatal(err)
		}
		sid := "NULL"
		if schoolID != nil {
			sid = *schoolID
		}
		fmt.Printf("Email: %-30s Role: %-10s SchoolID: %s\n", email, role, sid)
	}
}
