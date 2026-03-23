//go:build ignore
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

func main() {
	termID := "e54b3105-5dde-44b5-bef5-4d7e0718e284"
	classInstanceID := "a2dbfd94-53a6-4c9a-98e0-5bcc8564e595"

	url := "http://localhost:8010/api/v1/admin/report-cards/generate"

	reqBody, _ := json.Marshal(map[string]string{
		"term_id":           termID,
		"class_instance_id": classInstanceID,
	})

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqBody))
	if err != nil {
		log.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")
	// Note: We might need an admin token here, but for local dev with bypassed middleware it might work
	// or we can just use the Service directly if we want to be sure.
	// Let's try the API first.

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Status: %s\nBody: %s\n", resp.Status, string(body))
}
