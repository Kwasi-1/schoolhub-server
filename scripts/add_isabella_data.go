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
	sessionID := "6267c4e9-ad94-4f4d-9242-28eb32477125"

	fmt.Println("Manually inserting attendance record for Isabella...")
	_, err = conn.Exec(ctx, `
		INSERT INTO attendance_records (session_id, student_id, status, remarks)
		VALUES ($1, $2, 'present', 'Manual insertion for testing')
		ON CONFLICT (session_id, student_id) DO UPDATE SET status = 'present'
	`, sessionID, isabellaID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully inserted record.")

	// Also link Isabella to her parent
	parentUserID := "f713f6db-eb22-4b31-902f-5a60776efd3e"

	// Ensure guardian exists
	var guardianID uuid.UUID
	err = conn.QueryRow(ctx, "INSERT INTO guardians (user_id) VALUES ($1) ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id RETURNING id", parentUserID).Scan(&guardianID)
	if err != nil {
		// Try fetching if it already exists but ON CONFLICT didn't work as expected
		err = conn.QueryRow(ctx, "SELECT id FROM guardians WHERE user_id = $1", parentUserID).Scan(&guardianID)
		if err != nil {
			log.Fatal(err)
		}
	}
	fmt.Printf("Guardian ID: %s for User: %s\n", guardianID, parentUserID)

	// Link student to guardian
	_, err = conn.Exec(ctx, "INSERT INTO guardian_students (guardian_id, student_id) VALUES ($1, $2) ON CONFLICT DO NOTHING", guardianID, isabellaID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Successfully linked student to guardian.")
}
