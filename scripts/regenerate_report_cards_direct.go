//go:build ignore
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
	"github.com/mhilson/scholarhub-backend/internal/service/grading"
	"github.com/mhilson/scholarhub-backend/internal/service/report_card"
)

func main() {
	dbURL := "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	if os.Getenv("DB_URL") != "" {
		dbURL = os.Getenv("DB_URL")
	}

	ctx := context.Background()
	connPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer connPool.Close()

	dbStore := db.NewStore(connPool)
	gradingService := grading.NewService(dbStore)
	reportCardService := report_card.NewService(dbStore, gradingService)

	termID, _ := uuid.Parse("e54b3105-5dde-44b5-bef5-4d7e0718e284")

	fmt.Printf("Regenerating report cards for Term: %s (Bulk)\n", termID)

	err = reportCardService.GenerateReportCards(ctx, report_card.GenerateReportCardRequest{
		TermID:          termID,
		ClassInstanceID: nil, // Bulk
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Success!")
}
