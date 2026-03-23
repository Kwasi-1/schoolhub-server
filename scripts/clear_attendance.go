//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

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

	tables := []string{
		"attendance_records",
		"attendance_sessions",
		"attendance_audit_logs",
	}

	for _, table := range tables {
		fmt.Printf("Clearing table: %s\n", table)
		_, err := conn.Exec(ctx, fmt.Sprintf("TRUNCATE TABLE %s CASCADE", table))
		if err != nil {
			fmt.Printf("Error clearing %s: %v\n", table, err)
		} else {
			fmt.Printf("Successfully cleared %s\n", table)
		}
	}

	fmt.Println("Attendance data cleared successfully.")
}
