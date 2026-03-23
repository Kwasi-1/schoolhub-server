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

	fmt.Printf("Checking sessions for class: %s\n", classID)
	rows, _ := conn.Query(ctx, "SELECT id, subject_id, date, is_finalized FROM attendance_sessions WHERE class_instance_id = $1", classID)
	for rows.Next() {
		var id uuid.UUID
		var subID *uuid.UUID
		var date any
		var finalized bool
		rows.Scan(&id, &subID, &date, &finalized)
		fmt.Printf("Session ID: %s, Sub: %v, Date: %v, Finalized: %v\n", id, subID, date, finalized)

		// Check records for this session
		recRows, _ := conn.Query(ctx, "SELECT student_id, status FROM attendance_records WHERE session_id = $1", id)
		for recRows.Next() {
			var sID uuid.UUID
			var status string
			recRows.Scan(&sID, &status)
			fmt.Printf("  -> Student: %s, Status: %s\n", sID, status)
		}
		recRows.Close()
	}
	rows.Close()
}
