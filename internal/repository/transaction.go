package repository

import (
	"context"
	"errors"
	"fmt"
	"quest1/internal/constant"
	"quest1/internal/util"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/shopspring/decimal"
)

func (r *Repo) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.BeginTx(ctx, pgx.TxOptions{
		IsoLevel: pgx.ReadCommitted,
	})
}
func (r *Repo) InsertTransaction(ctx context.Context, tx pgx.Tx, v Transaction) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		INSERT INTO transactions (t_code, t_reference_id, t_external_id, t_status, t_amount, t_currency, t_sender_acc_id, t_receiver_acc_id, t_error_message, t_created_at, t_updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (t_reference_id) DO NOTHING
	`
	res, err := tx.Exec(ctx, query, v.Code, v.ReferenceID, v.ExternalID, constant.StatusPending, v.Amount, v.Currency, v.SenderAccID, v.ReceiverAccID, v.ErrorMessage, v.CreatedAt, v.UpdatedAt)
	if err != nil {
		return false, fmt.Errorf("transaction insert: %w", err)
	}

	return res.RowsAffected() > 0, nil
}

func (r *Repo) UpdateStatusTransactionTx(ctx context.Context, tx pgx.Tx, referenceID string, statusCurrent, statusNew string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		UPDATE transactions SET t_status = $3, t_updated_at = $4 WHERE t_reference_id = $1 AND t_status = $2
	`
	res, err := tx.Exec(ctx, query, referenceID, statusCurrent, statusNew, util.NowUTC())
	if err != nil {
		return false, fmt.Errorf("transaction update: %w", err)
	}

	return res.RowsAffected() > 0, nil
}

func (r *Repo) UpdateStatusTransaction(ctx context.Context, referenceID string, statusCurrent, statusNew string, failReason string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		UPDATE transactions SET t_status = $3, t_error_message = $4, t_updated_at = $5 WHERE t_reference_id = $1 AND t_status = $2
	`
	res, err := r.db.Exec(ctx, query, referenceID, statusCurrent, statusNew, failReason, util.NowUTC())
	if err != nil {
		return false, fmt.Errorf("transaction update: %w", err)
	}

	return res.RowsAffected() > 0, nil
}

func (r *Repo) GetTransaction(ctx context.Context, referenceID string) (Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		SELECT t_reference_id, t_status, t_error_message, t_created_at
		FROM transactions
		WHERE t_reference_id = $1
	`
	row, err := r.db.Query(ctx, query, referenceID)
	if err != nil {
		return Transaction{}, fmt.Errorf("transaction get: %w", err)
	}
	defer row.Close()

	var t Transaction
	if row.Next() {
		if err := row.Scan(&t.ReferenceID, &t.Status, &t.ErrorMessage, &t.CreatedAt); err != nil {
			return Transaction{}, fmt.Errorf("transaction get: %w", err)
		}
	}

	if t.ReferenceID == "" {
		return Transaction{}, errors.New(constant.ErrTransactionNotFound)
	}
	return t, nil
}

func (r *Repo) InsertTransactionHistory(ctx context.Context, tx pgx.Tx, v TransactionHistory) error {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		INSERT INTO transactions_historical (th_code, th_acc_id, th_amount, th_type, th_currency, th_reference_id, th_created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (th_reference_id, th_acc_id, th_type) DO NOTHING
	`
	rows, err := tx.Exec(ctx, query, v.Code, v.AccountID, v.Amount, v.Type, v.Currency, v.ReferenceID, v.CreatedAt)
	if err != nil {
		return fmt.Errorf("transaction history insert: %w", err)
	}
	if rows.RowsAffected() == 0 {
		return errors.New(constant.ErrTransactionHistoryAlreadyExists)
	}
	return nil
}

func (r *Repo) GetPendingTransactions(ctx context.Context) ([]Transaction, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `
		SELECT t_reference_id, t_external_id, t_amount, t_currency, t_sender_acc_id, t_receiver_acc_id
		FROM transactions
		WHERE t_status = $1 AND t_created_at < $2
		ORDER BY t_created_at ASC
		LIMIT 100
	`
	rows, err := r.db.Query(ctx, query, constant.StatusPending, util.NowUTC().Add(-1*time.Minute))
	if err != nil {
		return nil, fmt.Errorf("transaction get: %w", err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.ReferenceID, &t.ExternalID, &t.Amount, &t.Currency, &t.SenderAccID, &t.ReceiverAccID); err != nil {
			return nil, err
		}
		transactions = append(transactions, t)
	}
	return transactions, nil
}

func (r *Repo) GetRecentTransactions(ctx context.Context, code string, n int) ([]RecentTransaction, error) {
	rows, err := r.db.Query(ctx, `
		SELECT t_reference_id, t_status, t_created_at,t_amount,t_error_message,
			coalesce(th_type::text,'') as th_type,  coalesce(th_created_at,'0001-01-01') as th_created_at
		FROM   transactions t
		LEFT  JOIN   transactions_historical th ON t.t_reference_id = th.th_reference_id
            AND th.th_acc_id = $1
		WHERE  (t.t_sender_acc_id = $1 OR t.t_receiver_acc_id = $1)
		ORDER  BY t.t_created_at DESC
		LIMIT  $2
	`, code, n)
	if err != nil {
		return nil, fmt.Errorf("recent transaction %s: %w", code, err)
	}
	defer rows.Close()

	var entries []RecentTransaction
	for rows.Next() {
		var e RecentTransaction
		if err := rows.Scan(&e.TransactionReferenceID, &e.TransactionStatus, &e.TransactionCreatedAt, &e.TransactionAmount, &e.TransactionErrorMessage, &e.TransactionHistoryType, &e.TransactionHistoryCreatedAt); err != nil {
			return nil, err
		}
		entries = append(entries, e)
	}
	return entries, nil
}

func (r *Repo) UpdateDebitCreditTransaction(ctx context.Context, tx pgx.Tx, senderID, receiverID string, amount decimal.Decimal, minBalance float64) error {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()

	res, err := tx.Exec(ctx, `
        UPDATE accounts
        SET a_balance = a_balance + CASE
                WHEN a_acc_id = $1 THEN -$3
                WHEN a_acc_id = $2 THEN  $3
            END,
            a_updated_at = $4
        WHERE a_acc_id IN ($1, $2)
          AND a_status = $5
          AND (a_acc_id != $1 OR a_balance - $3 >= $6)
    `, senderID, receiverID, amount, util.NowUTC(), constant.StatusActive, minBalance)
	if err != nil {
		return fmt.Errorf("debit credit: %w", err)
	}

	if res.RowsAffected() != 2 {
		checkCtx, cancel := context.WithTimeout(context.Background(), constant.TimeoutDB)
		defer cancel()

		var senderExists, receiverExists bool
		if err := r.db.QueryRow(checkCtx,
			"SELECT EXISTS(SELECT 1 FROM accounts WHERE a_acc_id=$1 AND a_status=$2)",
			senderID, constant.StatusActive).Scan(&senderExists); err != nil {
			return err
		}
		if err := r.db.QueryRow(checkCtx,
			"SELECT EXISTS(SELECT 1 FROM accounts WHERE a_acc_id=$1 AND a_status=$2)",
			receiverID, constant.StatusActive).Scan(&receiverExists); err != nil {
			return err
		}

		if !senderExists {
			return errors.New(constant.ErrAccountSenderNotFound)
		}
		if !receiverExists {
			return errors.New(constant.ErrAccountReceiverNotFound)
		}
		return errors.New(constant.ErrInsufficientBalance)
	}
	return nil
}
