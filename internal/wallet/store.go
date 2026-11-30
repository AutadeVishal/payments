// this is wallet repo layer  : accounts ,balances and ledger
package wallet

import (
	"context"
	"errors"
	"fmt"
	"math"
	"uuid"

	"github.com/AutadeVishal/payments/internal/wallet/walletdb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type (
	Account        = walletdb.Account
	AccountBalance = walletdb.AccountBalance
	Entry          = walletdb.Entry
	NewAccount     = walletdb.CreateAccountParams
	Direction      = walletdb.EntryDirection
)

const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit
)

var ErrAccountNotFound = errors.New("wallet: account not found")

// store is wallets data access layer ,often called a repository .It
// it wraps the sqlc queries and owns database transactions
type Store struct {
	pool *pgxpool.Pool
	q    *walletdb.Queries
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: walletdb.New(pool)}
}

// Opens a new Account .Owner Id is null for system accounts
func (s *Store) CreateAccount(ctx context.Context, arg NewAccount) (Account, error) {
	acc, err := s.q.CreateAccount(ctx, arg)
	if err != nil {
		return Account{}, fmt.Errorf("wallet: failed to create account: %w", err)
	}
	return acc, nil
}

// account returns the account with the given id
func (s *Store) Account(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.q.GetAccount(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrAccountNotFound
	}

	if err != nil {
		return Account{}, fmt.Errorf("wallet: failed to get account: %w", err)
	}
	return acc, nil
}

// balance returns the account balance with the given id
func (s *Store) Balance(ctx context.Context, id uuid.UUID) (AccountBalance, error) {
	b, err := s.q.GetAccountBalance(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AccountBalance{}, ErrAccountNotFound
	}
	if err != nil {
		return AccountBalance{}, fmt.Errorf("wallet: failed to get account balance: %w", err)
	}
	return b, nil
}

//Returns a Page of account's entries,newest first ,
//0 passed for first page  and id of the last entry we received

func (s *Store) Entries(ctx context.Context, id uuid.UUID, before int64, limit int32) ([]Entry, error) {
	if before <= 0 {
		before = math.MaxInt64
	}
	entries, err := s.q.ListEntriesByAccount(ctx, walletdb.ListEntriesByAccountParams{
		AccountID: id,
		BeforeID:  before,
		PageSize:  limit,
	})
	if err != nil {
		return nil, fmt.Errorf("wallet: failed to list entries: %w", err)
	}
	return entries, nil
}
