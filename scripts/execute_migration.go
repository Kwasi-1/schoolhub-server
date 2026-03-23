//go:build ignore
package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide the migration file path")
	}
	migrationFile := os.Args[1]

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

	content, err := ioutil.ReadFile(migrationFile)
	if err != nil {
		log.Fatalf("Error reading migration file: %v", err)
	}

	fmt.Printf("Executing migration: %s\n", migrationFile)
	_, err = conn.Exec(ctx, string(content))
	if err != nil {
		log.Fatalf("Error executing migration: %v", err)
	}

	fmt.Println("Migration executed successfully.")
}
