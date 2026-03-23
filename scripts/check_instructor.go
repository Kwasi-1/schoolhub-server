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
	sessionID := "6267c4e9-ad94-4f4d-9242-28eb32477125"

	var instructorID uuid.UUID
	err = conn.QueryRow(ctx, "SELECT instructor_id FROM class_instances WHERE id = $1", classID).Scan(&instructorID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Class Instructor ID: %s\n", instructorID)

	var sessionInstructorID uuid.UUID
	err = conn.QueryRow(ctx, "SELECT instructor_id FROM attendance_sessions WHERE id = $1", sessionID).Scan(&sessionInstructorID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Session Instructor ID: %s\n", sessionInstructorID)

	if instructorID == sessionInstructorID {
		fmt.Println("Instructor IDs MATCH.")
	} else {
		fmt.Println("Instructor IDs MISMATCH!")
	}
}
