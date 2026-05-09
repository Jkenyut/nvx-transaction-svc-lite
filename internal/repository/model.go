package repository

import (
	"time"
)

type Account struct {
	Code      string    `db:"a_code"`
	AccountID string    `db:"a_acc_id"`
	Name      string    `db:"a_name"`
	Balance   float64   `db:"a_balance"`
	Status    string    `db:"a_status"`
	Tier      string    `db:"a_tier"`
	Currency  string    `db:"a_currency"`
	CreatedAt time.Time `db:"a_created_at"`
	UpdatedAt time.Time `db:"a_updated_at"`
}

type Transaction struct {
	ID            int64     `db:"t_id"`
	Code          string    `db:"t_code"`
	ReferenceID   string    `db:"t_reference_id"`
	ExternalID    string    `db:"t_external_id"`
	Status        string    `db:"t_status"`
	Amount        float64   `db:"t_amount"`
	Currency      string    `db:"t_currency"`
	SenderAccID   string    `db:"t_sender_acc_id"`
	ReceiverAccID string    `db:"t_receiver_acc_id"`
	ErrorMessage  string    `db:"t_error_message"`
	CreatedAt     time.Time `db:"t_created_at"`
	UpdatedAt     time.Time `db:"t_updated_at"`
}

type TransactionHistory struct {
	ID          int64     `db:"th_id"`
	Code        string    `db:"th_code"`
	AccountID   string    `db:"th_acc_id"`
	Amount      float64   `db:"th_amount"`
	Type        string    `db:"th_type"`
	Currency    string    `db:"th_currency"`
	ReferenceID string    `db:"th_reference_id"`
	CreatedAt   time.Time `db:"th_created_at"`
}

type RecentTransaction struct {
	TransactionReferenceID      string    `db:"t_reference_id"`
	TransactionStatus           string    `db:"t_status"`
	TransactionCreatedAt        time.Time `db:"t_created_at"` // transaction request time
	TransactionAmount           float64   `db:"t_amount"`
	TransactionErrorMessage     string    `db:"t_error_message"`
	TransactionHistoryType      string    `db:"th_type"`
	TransactionHistoryCreatedAt time.Time `db:"th_created_at"` // history success process time
}
