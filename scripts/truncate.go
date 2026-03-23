//go:build ignore

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using environment variables")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	// Get preserved emails from environment variable
	preserveEmailsStr := os.Getenv("PRESERVE_EMAILS")
	var preserveEmails []string
	if preserveEmailsStr != "" {
		preserveEmails = strings.Split(preserveEmailsStr, ",")
		for i, email := range preserveEmails {
			preserveEmails[i] = strings.TrimSpace(email)
		}
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer pool.Close()

	fmt.Println("Connected to database successfully")
	fmt.Printf("Preserving users with emails: %v\n", preserveEmails)

	// Start transaction
	tx, err := pool.Begin(ctx)
	if err != nil {
		log.Fatalf("Failed to begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	// Build the WHERE clause for preserved users
	var preserveCondition string
	if len(preserveEmails) > 0 {
		quotedEmails := make([]string, len(preserveEmails))
		for i, email := range preserveEmails {
			quotedEmails[i] = fmt.Sprintf("'%s'", email)
		}
		preserveCondition = fmt.Sprintf("WHERE email NOT IN (%s)", strings.Join(quotedEmails, ", "))
	}

	// Tables to truncate in order (respecting foreign key constraints)
	// We'll delete from child tables first, then parent tables
	truncateQueries := []struct {
		description string
		query       string
	}{
		// Delete submissions first (they reference assignments/quizzes and students)
		{"Deleting quiz submissions", "DELETE FROM quiz_submissions"},
		{"Deleting assignment submissions", "DELETE FROM assignment_submissions"},

		// Delete resources (references subjects, class_instances, teachers)
		{"Deleting resources", "DELETE FROM resources"},

		// Delete quizzes and assignments (they reference subjects)
		{"Deleting quizzes", "DELETE FROM quizzes"},
		{"Deleting assignments", "DELETE FROM assignments"},

		// Delete subjects (references class_instances and teachers)
		{"Deleting subjects", "DELETE FROM subjects"},

		// Delete guardian-student links
		{"Deleting guardian-student links", "DELETE FROM guardian_students"},

		// Delete students (references users and class_instances)
		{"Deleting students", "DELETE FROM students"},

		// Delete guardians (references users)
		{"Deleting guardians", "DELETE FROM guardians"},

		// Delete class instances (references classes, terms, teachers)
		{"Deleting class instances", "DELETE FROM class_instances"},

		// Delete teachers (references users)
		{"Deleting teachers", "DELETE FROM teachers"},

		// Delete classes
		{"Deleting classes", "DELETE FROM classes"},

		// Delete terms (references academic_years)
		{"Deleting terms", "DELETE FROM terms"},

		// Delete academic years
		{"Deleting academic years", "DELETE FROM academic_years"},

		// Delete activities (references users)
		{"Deleting activities", "DELETE FROM activities"},
	}

	// Execute truncate queries
	for _, tq := range truncateQueries {
		fmt.Printf("%s...\n", tq.description)
		_, err := tx.Exec(ctx, tq.query)
		if err != nil {
			log.Fatalf("Failed to execute '%s': %v", tq.description, err)
		}
	}

	// Delete users that are not in the preserve list
	if preserveCondition != "" {
		fmt.Printf("Deleting users (preserving: %v)...\n", preserveEmails)
		deleteUsersQuery := fmt.Sprintf("DELETE FROM users %s", preserveCondition)
		result, err := tx.Exec(ctx, deleteUsersQuery)
		if err != nil {
			log.Fatalf("Failed to delete users: %v", err)
		}
		fmt.Printf("Deleted %d users\n", result.RowsAffected())
	} else {
		fmt.Println("Warning: No PRESERVE_EMAILS set, skipping user deletion to prevent data loss")
		fmt.Println("Set PRESERVE_EMAILS in .env to specify which users to keep")
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("Failed to commit transaction: %v", err)
	}

	fmt.Println("\nDatabase truncation completed successfully!")
	fmt.Println("Preserved users remain in the database.")
}
