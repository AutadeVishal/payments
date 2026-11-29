package wallet

import (
	"context"
	"fmt"
	"uuid"

	"github.com/AutadeVishal/payments/internal/wallet/walletdb"
)

// It is one line of a transaction ; money in or out of one account
type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

// a transaction we want to record
type NewTransaction struct {
	Description string
	Postings    []Posting
}

// Posted transaction entry with its entries
type Transaction struct {
	walletdb.Transaction
	Entries []Entry `json:"entries`
}

func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
