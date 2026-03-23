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

	fmt.Println("Searching for users with role 'parent':")
	rows, _ := conn.Query(ctx, "SELECT id, first_name, last_name, role FROM users WHERE role = 'parent';")
	for rows.Next() {
		var uID uuid.UUID
		var fName, lName, role string
		rows.Scan(&uID, &fName, &lName, &role)
		fmt.Printf("- %s %s (ID: %s, Role: %s)\n", fName, lName, uID, role)
	}
	rows.Close()

	fmt.Println("\nSearching for users with role 'student':")
	rows, _ = conn.Query(ctx, "SELECT id, first_name, last_name, role FROM users WHERE role = 'student' LIMIT 5;")
	for rows.Next() {
		var uID uuid.UUID
		var fName, lName, role string
		rows.Scan(&uID, &fName, &lName, &role)
		fmt.Printf("- %s %s (ID: %s, Role: %s)\n", fName, lName, uID, role)
	}
	rows.Close()
}
