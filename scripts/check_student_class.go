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
	dbURL := "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	ctx := context.Background()

	dbpool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer dbpool.Close()

	// Query for student "Isabella"
	studentName := "Isabella"

	rows, err := dbpool.Query(ctx, `
		SELECT s.id, u.first_name, u.last_name, s.class_instance_id
		FROM students s
		JOIN users u ON s.user_id = u.id
        WHERE u.first_name LIKE $1
	`, "%"+studentName+"%")
	if err != nil {
		log.Fatalf("Query failed: %v", err)
	}
	defer rows.Close()

	fmt.Println("Checking Student Class Links:")
	for rows.Next() {
		var id string
		var ciID *string
		var fname, lname string
		err = rows.Scan(&id, &fname, &lname, &ciID)
		if err != nil {
			log.Fatalf("Scan failed: %v", err)
		}
		fmt.Printf("- Student: %s %s [ID: %s]\n", fname, lname, id)

		if ciID == nil {
			fmt.Println("  -> [ERROR] Class Instance ID is NULL!")
			continue
		}
		fmt.Printf("  -> Class Instance ID: %s\n", *ciID)

		// Check Class Instance
		var ciName string
		var classID *string
		err = dbpool.QueryRow(ctx, "SELECT custom_name, class_id FROM class_instances WHERE id = $1", *ciID).Scan(&ciName, &classID)
		if err != nil {
			fmt.Printf("  -> [ERROR] Class Instance query failed (Does it exist?): %v\n", err)
			continue
		}
		fmt.Printf("  -> Class Instance: %s\n", ciName)

		if classID == nil {
			fmt.Println("  -> [ERROR] Class ID on Instance is NULL!")
			continue
		}

		// Check Class
		var cCode, cName string
		err = dbpool.QueryRow(ctx, "SELECT code, name FROM classes WHERE id = $1", *classID).Scan(&cCode, &cName)
		if err != nil {
			fmt.Printf("  -> [ERROR] Class query failed (Does it exist?): %v\n", err)
			continue
		}
		fmt.Printf("  -> Class: %s - %s\n", cCode, cName)
		fmt.Println("  -> [SUCCESS] All joins valid.")
	}
}
