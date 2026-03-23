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

	isabellaID := "78e2d3cf-4002-4dd4-aed6-0b06331c313c"
	var classInstanceID uuid.UUID
	err = conn.QueryRow(ctx, "SELECT class_instance_id FROM students WHERE id = $1", isabellaID).Scan(&classInstanceID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Isabella Class Instance ID: %s\n", classInstanceID)

	// Check if she has any parent links
	rows, _ := conn.Query(ctx, "SELECT parent_id FROM parent_students WHERE student_id = $1", isabellaID)
	fmt.Println("Parent links:")
	for rows.Next() {
		var pID uuid.UUID
		rows.Scan(&pID)
		fmt.Printf("- %s\n", pID)
	}
	rows.Close()

	fmt.Println("\n--- Report Cards for Isabella ---")
	rcrows, _ := conn.Query(ctx, "SELECT id, term_id, days_present, total_days, status, overall_average FROM report_cards WHERE student_id = $1", isabellaID)
	for rcrows.Next() {
		var id, termID uuid.UUID
		var daysPresent, totalDays *int32
		var status string
		var avg interface{}
		rcrows.Scan(&id, &termID, &daysPresent, &totalDays, &status, &avg)
		dp, td := 0, 0
		if daysPresent != nil {
			dp = int(*daysPresent)
		}
		if totalDays != nil {
			td = int(*totalDays)
		}
		fmt.Printf("ID: %s, TermID: %s, Attendance: %d/%d, Status: %s, Avg: %v\n", id, termID, dp, td, status, avg)
	}
	rcrows.Close()
}
