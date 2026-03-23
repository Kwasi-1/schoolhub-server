//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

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

	fmt.Println("--- Terms ---")
	rows, err := conn.Query(ctx, `SELECT id, name, start_date, end_date, is_active FROM terms`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	for rows.Next() {
		var id interface{}
		var name string
		var startDate, endDate interface{}
		var isActive bool
		rows.Scan(&id, &name, &startDate, &endDate, &isActive)
		fmt.Printf("ID: %v, Name: %s, Start: %v, End: %v, Active: %v\n", id, name, startDate, endDate, isActive)
	}
}
