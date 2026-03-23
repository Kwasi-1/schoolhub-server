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

	fmt.Printf("--- Attendance Sessions for Class: %s ---\n", classID)
	rows, err := conn.Query(ctx, `
		SELECT id, date, subject_id, is_finalized 
		FROM attendance_sessions 
		WHERE class_instance_id = $1
		ORDER BY date DESC
	`, classID)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	sessionIDs := []uuid.UUID{}
	for rows.Next() {
		var id uuid.UUID
		var date interface{}
		var subjectID *uuid.UUID
		var finalized bool
		rows.Scan(&id, &date, &subjectID, &finalized)
		fmt.Printf("ID: %s, Date: %v, SubID: %v, Finalized: %v\n", id, date, subjectID, finalized)
		sessionIDs = append(sessionIDs, id)
	}

	fmt.Printf("\n--- Attendance Records for Sessions ---\n")
	for _, sID := range sessionIDs {
		fmt.Printf("Session %s:\n", sID)
		rrows, err := conn.Query(ctx, `
			SELECT ar.student_id, u.first_name, u.last_name, ar.status
			FROM attendance_records ar
			JOIN students s ON ar.student_id = s.id
			JOIN users u ON s.user_id = u.id
			WHERE ar.session_id = $1
		`, sID)
		if err != nil {
			log.Fatal(err)
		}
		for rrows.Next() {
			var stID uuid.UUID
			var fName, lName, status string
			rrows.Scan(&stID, &fName, &lName, &status)
			fmt.Printf("  - %s %s (%s): %s\n", fName, lName, stID, status)
		}
		rrows.Close()
	}
}
