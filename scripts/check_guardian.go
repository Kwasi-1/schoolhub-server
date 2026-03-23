//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable" // Adjust if needed
	ctx := context.Background()

	dbpool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer dbpool.Close()

	// 1. Get latest guardians
	rows, err := dbpool.Query(ctx, `
		SELECT g.id, u.first_name, u.last_name, u.email, g.created_at
		FROM guardians g
		JOIN users u ON g.user_id = u.id
		ORDER BY g.created_at DESC
		LIMIT 5
	`)
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	defer rows.Close()

	fmt.Println("Latest Guardians:")
	for rows.Next() {
		var id string
		var fname, lname, email string
		var createdAt interface{}
		err = rows.Scan(&id, &fname, &lname, &email, &createdAt)
		if err != nil {
			log.Fatalf("Scan failed: %v", err)
		}
		fmt.Printf("- %s %s (%s) [ID: %s]\n", fname, lname, email, id)

		// 2. Check linked students for this guardian
		studentRows, err := dbpool.Query(ctx, `
            SELECT s.id, u.first_name, u.last_name
            FROM guardian_students gs
            JOIN students s ON gs.student_id = s.id
            JOIN users u ON s.user_id = u.id
            WHERE gs.guardian_id = $1
        `, id)
		if err != nil {
			fmt.Printf("  Error querying students: %v\n", err)
			continue
		}

		foundStudents := false
		for studentRows.Next() {
			foundStudents = true
			var sid, sfname, slname string
			studentRows.Scan(&sid, &sfname, &slname)
			fmt.Printf("  -> Linked Student: %s %s [ID: %s]\n", sfname, slname, sid)
		}
		studentRows.Close()
		if !foundStudents {
			fmt.Println("  -> NO LINKED STUDENTS")
		}
		fmt.Println()
	}
}
