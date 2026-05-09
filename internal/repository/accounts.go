package repository

import (
	"context"
	"errors"
	"fmt"
	"quest1/internal/constant"

	"github.com/shopspring/decimal"
)

func (r *Repo) GetEligibleAccountTransaction(ctx context.Context, senderID, receiverID string, amount decimal.Decimal, minBalance float64) ([]Account, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `SELECT a_acc_id, a_balance, a_status FROM accounts WHERE ((a_acc_id = $1 AND a_balance - $3 >= $4) OR a_acc_id=$2) AND a_status = $5`
	rows, err := r.db.Query(ctx, query, senderID, receiverID, amount, minBalance, constant.StatusActive)
	if err != nil {
		return nil, fmt.Errorf("unable to query accounts: %w", err)
	}

	defer rows.Close()

	var accounts []Account
	for rows.Next() {
		var acc Account
		err := rows.Scan(&acc.AccountID, &acc.Balance, &acc.Status)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}

	return accounts, nil
}

func (r *Repo) GetAccount(ctx context.Context, accountID string) (Account, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `SELECT a_acc_id,a_name, a_balance, a_tier, a_status, a_currency FROM accounts WHERE a_acc_id = $1`
	rows, err := r.db.Query(ctx, query, accountID)
	if err != nil {
		return Account{}, fmt.Errorf("unable to query accounts: %w", err)
	}

	defer rows.Close()

	var acc Account
	if rows.Next() {
		err := rows.Scan(&acc.AccountID, &acc.Name, &acc.Balance, &acc.Tier, &acc.Status, &acc.Currency)
		if err != nil {
			return Account{}, err
		}
	}
	if acc.AccountID == "" {
		return Account{}, errors.New(constant.ErrAccountNotFound)
	}

	return acc, nil
}

func (r *Repo) GetAllAccount(ctx context.Context) ([]Account, error) {
	ctx, cancel := context.WithTimeout(ctx, constant.TimeoutDB)
	defer cancel()
	query := `SELECT a_acc_id,a_name, a_tier, a_status, a_currency FROM accounts`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return []Account{}, fmt.Errorf("unable to query accounts: %w", err)
	}

	defer rows.Close()

	var listAcc []Account
	for rows.Next() {
		var acc Account
		err := rows.Scan(&acc.AccountID, &acc.Name, &acc.Tier, &acc.Status, &acc.Currency)
		if err != nil {
			return []Account{}, err
		}
		listAcc = append(listAcc, acc)
	}

	if len(listAcc) == 0 {
		return []Account{}, errors.New(constant.ErrAccountNotFound)
	}

	return listAcc, nil
}
