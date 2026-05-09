package service

import (
	"context"
	"fmt"
	"quest1/internal/client/rabbitmq/publisher"
	"quest1/internal/domain"
	"quest1/internal/repository"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"
)

type TransactionPort interface {
	CreateTransactionRequest(ctx context.Context, req domain.CreateTransactionRequest) domain.Response
	ProcessSendMoney(ctx context.Context, req domain.MessageTrx) (error, bool)
	BackgroundPublishSendMoney(ctx context.Context)
	GetSnapShot(ctx context.Context, req domain.StreamSnapshotRequest) (domain.NotificationSnapshot, error)
	GetAllAccount(ctx context.Context) (domain.Response, error)
}

type TransactionService struct {
	repo repository.RepoPort
	pub  publisher.PublisherPort
	ctx  context.Context
}

func NewTransactionService(ctx context.Context, repo repository.RepoPort, pub publisher.PublisherPort) TransactionPort {
	s := &TransactionService{
		ctx:  ctx,
		repo: repo,
		pub:  pub,
	}
	return s
}

type NotificationBroker struct {
	// Map of user ID to their notification channels
	userClients map[string]map[chan domain.NotificationSnapshot]bool
	mu          sync.RWMutex
	trx         TransactionPort
	ch          *amqp.Channel
}

func NewNotificationBroker(trx TransactionPort, pub publisher.PublisherPort, ch *amqp.Channel) *NotificationBroker {
	b := &NotificationBroker{
		userClients: make(map[string]map[chan domain.NotificationSnapshot]bool),
		trx:         trx,
		ch:          ch,
	}
	return b
}

func logError(code, mainFunc, subFunc string, err error) {
	fmt.Printf("%s - %s - %s: %s\n", mainFunc, subFunc, code, err.Error())
}
