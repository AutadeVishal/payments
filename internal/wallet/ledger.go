package wallet

//this is service layer for wallet : accounts ,balances and ledger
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
	Entries []Entry `json:"entries"`
}

func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(ctx)
	//we pass the transaction to the function which returns a Query Object that uses the transaction instead of the pool
	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// records transaction and all its entries atomically .
func (s *Store) PostTransaction(ctx context.Context, nt NewTransaction) (Transaction, error) {
	var posted Transaction
	// we use a transaction to ensure that either all entries are recorded or none are
	//this q is passed to function in inTx function
	err := s.inTx(ctx, func(q *walletdb.Queries) error {
		journal, err := q.CreateTransaction(ctx, nt.Description)
		if err != nil {
			return fmt.Errorf("insert transaction: %w", err)
		}
		posted.Transaction = journal
		for _, p := range nt.Postings {
			entry, err := q.CreatedEntry(ctx, walletdb.CreatedEntryParams{
				TransactionID: journal.ID,
				AccountID:     p.AccountID,
				Direction:     p.Direction,
				Amount:        p.Amount,
				Currency:      p.Currency,
			})
			if err != nil {
				return fmt.Errorf("insert entry: %w", err)
			}
			posted.Entries = append(posted.Entries, entry)
		}
		return nil
	})
	if err != nil {
		return Transaction{}, fmt.Errorf("post transaction: %w", err)
	}
	return posted, nil
}
