package domain

import (
	"errors"
	"quest1/internal/util/validator"

	"github.com/shopspring/decimal"
)

type CreateTransactionRequest struct {
	ReferenceID string          `json:"reference_id"`
	SenderID    string          `json:"sender_id"`
	ReceiverID  string          `json:"receiver_id"`
	Amount      decimal.Decimal `json:"amount"`
	Currency    string          `json:"currency"`

	// temp
	ExternalID string `json:"-"`
}

func (r *CreateTransactionRequest) Validate() error {

	if !validator.RequiredString(r.ReferenceID) {
		return errors.New("reference_id is required")
	}
	if !validator.RequiredString(r.SenderID) {
		return errors.New("sender_id is required")
	}
	if !validator.RequiredString(r.ReceiverID) {
		return errors.New("receiver_id is required")
	}

	if r.SenderID == r.ReceiverID {
		return errors.New("sender_id and receiver_id cannot be the same")
	}

	if !validator.RequiredString(r.Currency) {
		return errors.New("currency is required")
	}

	if !validator.IsCurrency(r.Currency) {
		return errors.New("currency is not supported")
	}

	if !validator.IsPositiveTwoDecimal(r.Amount) {
		return errors.New("amount must be greater than 0 and decimal must be less than or equal to 2")
	}

	return nil
}

type CreateTransactionResponse struct {
	ReferenceID string `json:"reference_id"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
}

type RecentTransaction struct {
	TransactionReferenceID      string  `json:"transaction_reference_id"`
	TransactionStatus           string  `json:"transaction_status"`
	TransactionCreatedAt        string  `json:"transaction_created_at"`
	TransactionAmount           float64 `json:"transaction_amount"`
	TransactionErrorMessage     string  `json:"transaction_error_message"`
	TransactionHistoryType      string  `json:"transaction_history_type"`
	TransactionHistoryCreatedAt string  `json:"transaction_history_created_at"`
}
