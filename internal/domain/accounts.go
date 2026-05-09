package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	AccountCode string          `json:"account_code"`
	AccountID   string          `json:"account_id"`
	Name        string          `json:"name"`
	Balance     decimal.Decimal `json:"balance"`
	Status      string          `json:"status"`
	Tier        string          `json:"tier"`
	Currency    string          `json:"currency"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
