package main

import (
	"log"
	"os"

	"github.com/mhilson/scholarhub-backend/internal/api"
)

func main() {
	server, err := api.NewServer()
	if err != nil {
		log.Fatal("cannot create server:", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	err = server.Start(":" + port)
	if err != nil {
		log.Fatal("cannot start server:", err)
	}
}
