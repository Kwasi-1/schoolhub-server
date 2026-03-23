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

	classID := "a2dbfd94-53a6-4c9a-98e0-5bcc8564e595"

	fmt.Printf("Listing students for class: %s\n", classID)
	rows, _ := conn.Query(ctx, `
		SELECT
			s.id as student_id,
			u.first_name,
			u.last_name
		FROM students s
		JOIN users u ON s.user_id = u.id
		WHERE s.class_instance_id = $1
	`, classID)

	count := 0
	for rows.Next() {
		var sID uuid.UUID
		var fName, lName string
		rows.Scan(&sID, &fName, &lName)
		fmt.Printf("- %s %s (ID: %s)\n", fName, lName, sID)
		count++
	}
	rows.Close()
	fmt.Printf("Total students in class: %d\n", count)
}
