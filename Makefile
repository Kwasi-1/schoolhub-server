-include .env
DB_URL ?= $(DATABASE_URL)
# Run the server
server:
	go run main.go

# Build the application
build:
	go build -o bin/server main.go

# Run database migrations up
migrateup:
	migrate -path migration -database "$(DB_URL)" -verbose up

# Run database migrations down
migratedown:
	migrate -path migration -database "$(DB_URL)" -verbose down

# Create a new migration
createmigration:
	migrate create -ext sql -dir migration -seq $(name)

# Generate SQLC code
sqlc:
	sqlc generate

# Generate Mocks
mock:
	go run go.uber.org/mock/mockgen -package mockdb -destination db/mock/store.go github.com/mhilson/scholarhub-backend/db/sqlc Querier

# Run tests
test:
	go test -v ./...

# Tidy dependencies
tidy:
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/

dev:
	$(shell go env GOPATH)/bin/air

# Truncate all tables but preserve users specified in PRESERVE_EMAILS env var
truncate:
	go run scripts/truncate.go

.PHONY: run build migrateup migratedown createmigration sqlc test tidy clean dev truncate
