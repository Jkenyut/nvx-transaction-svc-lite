package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/shopspring/decimal"
)

type RepoPort interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	GetEligibleAccountTransaction(ctx context.Context, senderID string, ReceiverID string, amount decimal.Decimal, minBalance float64) ([]Account, error)
	GetAccount(ctx context.Context, accountID string) (Account, error)
	GetAllAccount(ctx context.Context) ([]Account, error)
	GetTransaction(ctx context.Context, referenceID string) (Transaction, error)
	InsertTransaction(ctx context.Context, tx pgx.Tx, v Transaction) (bool, error)
	UpdateStatusTransactionTx(ctx context.Context, tx pgx.Tx, referenceID string, statusCurrent, statusNew string) (bool, error)
	UpdateStatusTransaction(ctx context.Context, referenceID string, statusCurrent, statusNew string, failReason string) (bool, error)
	InsertTransactionHistory(ctx context.Context, tx pgx.Tx, v TransactionHistory) error
	GetPendingTransactions(ctx context.Context) ([]Transaction, error)
	GetRecentTransactions(ctx context.Context, code string, n int) ([]RecentTransaction, error)
	UpdateDebitCreditTransaction(ctx context.Context, tx pgx.Tx, senderID, receiverID string, amount decimal.Decimal, minBalance float64) error
}

type Repo struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) RepoPort {
	return &Repo{db: db}
}

func logError(mainFunc, subFunc string, err error) {
	fmt.Printf("%s.%s: %v\n", mainFunc, subFunc, err)
}
