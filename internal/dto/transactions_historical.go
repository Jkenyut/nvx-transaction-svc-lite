package dto

import (
	"quest1/internal/repository"
	"quest1/internal/util"

	"github.com/shopspring/decimal"
)

func ToModelTransactionHistory(accountID string, amount decimal.Decimal, currency string, typeTrx string, referenceID string) repository.TransactionHistory {
	return repository.TransactionHistory{
		Code:        util.V7(),
		AccountID:   accountID,
		Amount:      amount.InexactFloat64(),
		Type:        typeTrx,
		Currency:    currency,
		ReferenceID: referenceID,
		CreatedAt:   util.NowUTC(),
	}
}
