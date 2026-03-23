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
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:Kelvin@localhost:5432/scholarhub?sslmode=disable"
	}

	conn, err := pgx.Connect(context.Background(), dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer conn.Close(context.Background())

	var studentCount int
	err = conn.QueryRow(context.Background(), "SELECT COUNT(*) FROM students").Scan(&studentCount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total students: %d\n", studentCount)

	var feeStructureCount int
	err = conn.QueryRow(context.Background(), "SELECT COUNT(*) FROM fee_structures").Scan(&feeStructureCount)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total fee structures: %d\n", feeStructureCount)

	rows, err := conn.Query(context.Background(), `
		SELECT 
			s.id as student_id,
			u.first_name,
			u.last_name,
			(
				(SELECT COALESCE(SUM(COALESCE(sf.amount_due, fs.amount)), 0)::DECIMAL(10,2)
				 FROM fee_structures fs
				 LEFT JOIN student_fees sf ON sf.student_id = s.id AND sf.fee_structure_id = fs.id
				 WHERE fs.school_id = c.school_id
				   AND fs.status = 'approved'
				   AND (fs.class_id = c.id OR fs.class_id IS NULL)
				   AND (sf.status IS NULL OR sf.status = 'pending')
				) - 
				(SELECT COALESCE(SUM(p.amount), 0)::DECIMAL(10,2)
				 FROM payments p
				 WHERE p.student_id = s.id AND p.status = 'completed')
			)::FLOAT as total_unpaid
		FROM students s
		JOIN users u ON s.user_id = u.id
		JOIN class_instances ci ON s.class_instance_id = ci.id
		JOIN classes c ON ci.class_id = c.id
	`)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	fmt.Println("\nVirtual Unpaid Students Check:")
	for rows.Next() {
		var id, fname, lname, unpaid interface{}
		err = rows.Scan(&id, &fname, &lname, &unpaid)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Student: %s %s, Total Unpaid: %v\n", fname, lname, unpaid)
	}

	rows2, err := conn.Query(context.Background(), "SELECT id, name, amount, class_id, status FROM fee_structures")
	if err != nil {
		log.Fatal(err)
	}
	defer rows2.Close()

	fmt.Println("\nFee Structures Sample:")
	for rows2.Next() {
		var id, name, amount, classID, status interface{}
		err = rows2.Scan(&id, &name, &amount, &classID, &status)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Fee: %s, Amount: %v, ClassID: %v, Status: %v\n", name, amount, classID, status)
	}
}
