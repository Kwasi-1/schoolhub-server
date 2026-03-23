package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	db "github.com/mhilson/scholarhub-backend/db/sqlc"
)

// Store provides all functions to execute db queries and transactions
type Store struct {
	*db.Queries
	connPool *pgxpool.Pool
}

// NewStore creates a new store
func NewStore(connPool *pgxpool.Pool) *Store {
	return &Store{
		connPool: connPool,
		Queries:  db.New(connPool),
	}
}

// ExecTx executes a function within a database transaction
func (s *Store) ExecTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := s.connPool.Begin(ctx)
	if err != nil {
		return err
	}

	q := db.New(tx)
	err = fn(q)
	if err != nil {
		if rbErr := tx.Rollback(ctx); rbErr != nil {
			return rbErr
		}
		return err
	}

	return tx.Commit(ctx)
}

// Pool returns the connection pool
func (s *Store) Pool() *pgxpool.Pool {
	return s.connPool
}
