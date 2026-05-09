package dto

import (
	"quest1/internal/domain"
	"quest1/internal/repository"
	"quest1/internal/util"

	"github.com/shopspring/decimal"
)

func ToModelTransactions(v domain.CreateTransactionRequest) repository.Transaction {
	return repository.Transaction{
		Code:          util.V7(),
		ReferenceID:   v.ReferenceID,
		ExternalID:    v.ExternalID,
		Amount:        v.Amount.InexactFloat64(),
		Currency:      v.Currency,
		SenderAccID:   v.SenderID,
		ReceiverAccID: v.ReceiverID,
		ErrorMessage:  "",
		CreatedAt:     util.NowUTC(),
		UpdatedAt:     util.NowUTC(),
	}
}

func ToResponseTransactions(v repository.Transaction) domain.CreateTransactionResponse {
	return domain.CreateTransactionResponse{
		ReferenceID: v.ReferenceID,
		Status:      v.Status,
		CreatedAt:   util.DateTimeSecToStringUTC(v.CreatedAt),
	}
}

func ToCreateTransactionRequest(v repository.Transaction) domain.CreateTransactionRequest {
	return domain.CreateTransactionRequest{
		ReferenceID: v.ReferenceID,
		ExternalID:  v.ExternalID,
		Amount:      decimal.NewFromFloat(v.Amount),
		Currency:    v.Currency,
		SenderID:    v.SenderAccID,
		ReceiverID:  v.ReceiverAccID,
	}
}

func ToRecentTransaction(v repository.RecentTransaction) domain.RecentTransaction {
	return domain.RecentTransaction{
		TransactionReferenceID:      v.TransactionReferenceID,
		TransactionStatus:           v.TransactionStatus,
		TransactionCreatedAt:        util.DateTimeSecToStringUTC(v.TransactionCreatedAt),
		TransactionAmount:           v.TransactionAmount,
		TransactionErrorMessage:     v.TransactionErrorMessage,
		TransactionHistoryType:      v.TransactionHistoryType,
		TransactionHistoryCreatedAt: util.DateTimeSecToStringUTC(v.TransactionHistoryCreatedAt),
	}
}

func ToSnapshot(v repository.Account, entries []domain.RecentTransaction) domain.NotificationSnapshot {
	return domain.NotificationSnapshot{
		AccountID: v.AccountID,
		Balance:   v.Balance,
		Entries:   entries,
	}
}
