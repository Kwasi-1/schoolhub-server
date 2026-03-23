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

	fmt.Println("Listing all parents:")
	rows, _ := conn.Query(ctx, "SELECT p.id, u.first_name, u.last_name FROM parents p JOIN users u ON p.user_id = u.id;")
	for rows.Next() {
		var pID uuid.UUID
		var fName, lName string
		rows.Scan(&pID, &fName, &lName)
		fmt.Printf("- %s %s (ID: %s)\n", fName, lName, pID)
	}
	rows.Close()
}
