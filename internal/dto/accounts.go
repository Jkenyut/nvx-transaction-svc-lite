package dto

import (
	"quest1/internal/domain"
	"quest1/internal/repository"
	"quest1/internal/util"
)

func ToAccountModel(account domain.Account) repository.Account {
	return repository.Account{
		Code:      util.V7(),
		AccountID: account.AccountID,
		Name:      account.Name,
		Balance:   account.Balance.InexactFloat64(),
		Status:    account.Status,
		Tier:      account.Tier,
		Currency:  account.Currency,
		CreatedAt: util.NowUTC(),
		UpdatedAt: util.NowUTC(),
	}
}

func ToGetAllAccount(account repository.Account) domain.GetAllAccount {
	return domain.GetAllAccount{
		AccountID: account.AccountID,
		Name:      account.Name,
		Tier:      account.Tier,
		Status:    account.Status,
		Currency:  account.Currency,
	}
}
