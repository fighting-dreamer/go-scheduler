package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	Conn *pgxpool.Pool
	*Queries
}

func NewStore(db *pgxpool.Pool) *Store {
	return &Store{
		Queries: New(db),
		Conn:    db,
	}
}

// execWithTx executes a function within a database transaction.
// It begins a transaction, creates a new Queries object with that transaction,
// and then calls the provided function. If the function returns an error,
// the transaction is rolled back. Otherwise, the transaction is committed.
func (s *Store) execWithTx(ctx context.Context, fn func(q *Queries) error) error {
	tx, err := s.Conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) // Rollback is a no-op if the transaction is already committed.

	q := s.WithTx(tx)
	if err := fn(q); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
