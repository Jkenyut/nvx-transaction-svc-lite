package service

import (
	"context"
	"errors"
	"time"

	"quest1/internal/constant"
	"quest1/internal/domain"
	"quest1/internal/dto"
	"quest1/internal/repository"
	"quest1/internal/util"
)

func (s *TransactionService) CreateTransactionRequest(ctx context.Context, req domain.CreateTransactionRequest) domain.Response {

	var (
		committed = false
	)
	ctx, cancel := context.WithTimeout(ctx, time.Duration(constant.TimeoutAPI))
	defer cancel()

	if err := req.Validate(); err != nil {
		logError(req.ExternalID, "CreateTransactionRequest", "Validate", err)
		return util.BadRequest(ctx, err.Error())
	}

	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		logError(req.ExternalID, "CreateTransactionRequest", "BeginTx", err)
		return util.ServerBusy(ctx)
	}

	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	model := dto.ToModelTransactions(req)
	inserted, err := s.repo.InsertTransaction(ctx, tx, model)
	if err != nil {
		logError(req.ExternalID, "CreateTransactionRequest", "InsertTransaction", err)
		return util.ServerBusy(ctx)
	}

	model.Status = constant.StatusPending

	if !inserted {
		transaction, err := s.repo.GetTransaction(ctx, req.ReferenceID)
		if err != nil {
			logError(req.ExternalID, "CreateTransactionRequest", "GetTransaction", err)
			return util.ServerBusy(ctx)
		}
		return util.Accepted(ctx, "Transaction already exists", dto.ToResponseTransactions(transaction))
	}

	accounts, err := s.repo.GetEligibleAccountTransaction(ctx, req.SenderID, req.ReceiverID, req.Amount, constant.MinBalance)
	if err != nil {
		logError(req.ExternalID, "CreateTransactionRequest", "GetEligibleAccountTransaction", err)
		return util.ServerBusy(ctx)
	}

	var sender, receiver repository.Account
	for _, acc := range accounts {
		if acc.AccountID == req.SenderID {
			sender = acc
		} else {
			receiver = acc
		}
	}

	if sender.AccountID == "" {
		return util.BadRequest(ctx, constant.ErrAccountSenderNotEligible)
	}

	if receiver.AccountID == "" {
		return util.BadRequest(ctx, constant.ErrAccountReceiverNotFound)
	}

	if err := tx.Commit(ctx); err != nil {
		logError(req.ExternalID, "CreateTransactionRequest", "Commit", err)
		return util.ServerBusy(ctx)
	}

	committed = true

	for i := 1; i <= constant.MaxRetryPublish; i++ {
		err := s.pub.PublishSendMoney(ctx, domain.MessageTrx{Data: req, ExternalID: req.ExternalID})
		if err != nil {
			logError(req.ExternalID, "CreateTransactionRequest", "PublishSendMoney", err)
			if i < constant.MaxRetryPublish {
				time.Sleep(util.Backoff(i))
				continue
			}
			return util.ServerBusy(ctx)
		}
		break
	}

	return util.Accepted(ctx, "Transaction created", dto.ToResponseTransactions(model))

}

func (s *TransactionService) ProcessSendMoney(ctx context.Context, req domain.MessageTrx) (error, bool) {
	var (
		retryProcess = true
		markAsFailed = false
		committed    = false
		failReason   = ""
	)

	if err := req.Data.Validate(); err != nil {
		return err, false
	}

	trxReq := req.Data
	tx, err := s.repo.BeginTx(ctx)
	if err != nil {
		logError(req.ExternalID, "Process", "BeginTx", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	defer func() {
		if !committed {
			_ = tx.Rollback(ctx) // rollback everything
			if markAsFailed {
				_, updateErr := s.repo.UpdateStatusTransaction(ctx, trxReq.ReferenceID, constant.StatusPending, constant.StatusFailed, failReason)
				if updateErr != nil {
					logError(req.ExternalID, "Process", "UpdateStatusTransaction", updateErr)
				}
			}
		}
	}()

	// Idempotency check with key reference_id
	inserted, err := s.repo.UpdateStatusTransactionTx(ctx, tx, trxReq.ReferenceID, constant.StatusPending, constant.StatusProcessing)
	if err != nil {
		failReason = err.Error()
		logError(req.ExternalID, "Process", "UpdateStatusTransactionTx", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	if !inserted {
		failReason = constant.ErrAlreadyProcessed
		logError(req.ExternalID, "Process", "UpdateStatusTransactionTx", errors.New(constant.ErrAlreadyProcessed))
		retryProcess = false
		return nil, retryProcess
	}

	if err := s.repo.UpdateDebitCreditTransaction(ctx, tx, trxReq.SenderID, trxReq.ReceiverID, trxReq.Amount, constant.MinBalance); err != nil {
		failReason = err.Error()
		if err.Error() == constant.ErrInsufficientBalance ||
			err.Error() == constant.ErrAccountSenderNotFound ||
			err.Error() == constant.ErrAccountReceiverNotFound {
			retryProcess = false
			markAsFailed = true
			return err, retryProcess
		}
		logError(req.ExternalID, "Process", "UpdateDebitCreditTransaction", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	if err := s.repo.InsertTransactionHistory(ctx, tx, dto.ToModelTransactionHistory(trxReq.SenderID, trxReq.Amount.Neg(), trxReq.Currency, constant.TypeDebit, trxReq.ReferenceID)); err != nil {
		failReason = err.Error()
		if err.Error() == constant.ErrTransactionHistoryAlreadyExists {
			retryProcess = false
			return err, retryProcess
		}
		logError(req.ExternalID, "Process", "InsertTransactionHistory", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	if err := s.repo.InsertTransactionHistory(ctx, tx, dto.ToModelTransactionHistory(trxReq.ReceiverID, trxReq.Amount, trxReq.Currency, constant.TypeCredit, trxReq.ReferenceID)); err != nil {
		failReason = err.Error()
		if err.Error() == constant.ErrTransactionHistoryAlreadyExists {
			retryProcess = false
			return err, retryProcess
		}
		logError(req.ExternalID, "Process", "InsertTransactionHistory", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	_, err = s.repo.UpdateStatusTransactionTx(ctx, tx, trxReq.ReferenceID, constant.StatusProcessing, constant.StatusSuccess)
	if err != nil {
		failReason = err.Error()
		logError(req.ExternalID, "Process", "UpdateStatusTransactionTx", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	if err := tx.Commit(ctx); err != nil {
		failReason = err.Error()
		logError(req.ExternalID, "Process", "Commit", err)
		return errors.New(constant.ErrServerBusy), retryProcess
	}

	committed = true
	retryProcess = false
	return nil, retryProcess
}

func (s *TransactionService) BackgroundPublishSendMoney(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		for range ticker.C {
			select {
			case <-ticker.C:
				listPendingTransactions, err := s.repo.GetPendingTransactions(ctx)
				if err != nil {
					logError("", "BackgroundPublishSendMoney", "GetPendingTransactions", err)
					continue
				}
				for _, o := range listPendingTransactions {
					if err := s.pub.PublishSendMoney(ctx, domain.MessageTrx{Data: dto.ToCreateTransactionRequest(o), ExternalID: o.ExternalID}); err != nil {
						logError(o.ExternalID, "BackgroundPublishSendMoney", "PublishSendMoney", err)
						continue
					}
				}
			case <-ctx.Done():
				return
			}
		}
	}
}

func (s *TransactionService) GetSnapShot(ctx context.Context, req domain.StreamSnapshotRequest) (domain.NotificationSnapshot, error) {
	if err := req.Validate(); err != nil {
		return domain.NotificationSnapshot{}, err
	}

	balance, err := s.repo.GetAccount(ctx, req.AccountID)
	if err != nil {
		return domain.NotificationSnapshot{}, err
	}
	entries, err := s.repo.GetRecentTransactions(ctx, req.AccountID, req.Limit)
	if err != nil {
		return domain.NotificationSnapshot{}, err
	}

	var recentTransactions []domain.RecentTransaction
	for _, entry := range entries {
		recentTransactions = append(recentTransactions, dto.ToRecentTransaction(entry))
	}

	return dto.ToSnapshot(balance, recentTransactions), nil
}

func (s *TransactionService) GetAllAccount(ctx context.Context) (domain.Response, error) {

	accounts, err := s.repo.GetAllAccount(ctx)
	if err != nil {
		logError("", "GetAllAccount", "GetAllAccount", err)
		if err.Error() == constant.ErrAccountNotFound {
			return util.NotFound(ctx, constant.ErrAccountNotFound), err
		}
		return util.ServerBusy(ctx), err
	}

	var listAccount []domain.GetAllAccount
	for _, entry := range accounts {
		listAccount = append(listAccount, dto.ToGetAllAccount(entry))
	}

	return util.OK(ctx, "accounts retrieved successfully", listAccount), nil
}
