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

	fmt.Println("Searching for Isabella...")
	rows, _ := conn.Query(ctx, "SELECT s.id, u.first_name, u.last_name FROM students s JOIN users u ON s.user_id = u.id WHERE u.first_name ILIKE '%Isabella%';")
	var studentID uuid.UUID
	var firstName, lastName string
	found := false
	for rows.Next() {
		rows.Scan(&studentID, &firstName, &lastName)
		fmt.Printf("Found Student: %s %s (ID: %s)\n", firstName, lastName, studentID)
		found = true
	}
	rows.Close()

	if !found {
		fmt.Println("Isabella not found.")
		return
	}

	fmt.Printf("\nChecking attendance records for student ID: %s\n", studentID)
	rows, _ = conn.Query(ctx, "SELECT ar.id, ar.status, s.date, sub.name FROM attendance_records ar JOIN attendance_sessions s ON ar.session_id = s.id LEFT JOIN subjects sub ON s.subject_id = sub.id WHERE ar.student_id = $1;", studentID)
	recCount := 0
	for rows.Next() {
		var arID uuid.UUID
		var status string
		var date any
		var subName *string
		rows.Scan(&arID, &status, &date, &subName)
		sub := "General"
		if subName != nil {
			sub = *subName
		}
		fmt.Printf("Record ID: %s, Status: %s, Date: %v, Subject: %s\n", arID, status, date, sub)
		recCount++
	}
	rows.Close()
	fmt.Printf("Total Isabella records: %d\n", recCount)

	fmt.Println("\nChecking all recent attendance records...")
	rows, _ = conn.Query(ctx, "SELECT ar.student_id, u.first_name, ar.status FROM attendance_records ar JOIN students s ON ar.student_id = s.id JOIN users u ON s.user_id = u.id ORDER BY ar.created_at DESC LIMIT 10;")
	for rows.Next() {
		var sID uuid.UUID
		var fName, status string
		rows.Scan(&sID, &fName, &status)
		fmt.Printf("Student: %s (%s), Status: %s\n", fName, sID, status)
	}
	rows.Close()
}
