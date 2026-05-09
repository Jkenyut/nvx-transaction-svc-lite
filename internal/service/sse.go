package service

import (
	"context"
	"encoding/json"
	"log"
	"quest1/internal/constant"
	"quest1/internal/domain"

	amqp "github.com/rabbitmq/amqp091-go"
	"golang.org/x/sync/errgroup"
)

type NotificationBrokerPort interface {
	GetStreamTransactionsSSE(ctx context.Context, req domain.StreamSnapshotRequest) (chan domain.NotificationSnapshot, error)
	Unsubscribe(userID string, ch chan domain.NotificationSnapshot)
}

// Subscribe registers a client
func (b *NotificationBroker) Subscribe(userID string) chan domain.NotificationSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan domain.NotificationSnapshot, 10)

	if b.userClients[userID] == nil {
		b.userClients[userID] = make(map[chan domain.NotificationSnapshot]bool)
	}
	b.userClients[userID][ch] = true

	return ch
}

// Unsubscribe removes a client from notifications
func (b *NotificationBroker) Unsubscribe(userID string, ch chan domain.NotificationSnapshot) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if clients, ok := b.userClients[userID]; ok {
		delete(clients, ch)
		close(ch)

		//cleap up empty user entries
		if len(clients) == 0 {
			delete(b.userClients, userID)
		}
	}
}

// NotifyUser sends a notification to account
func (b *NotificationBroker) notifyUser(accountID string, notification domain.NotificationSnapshot) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if clients, ok := b.userClients[accountID]; ok {
		for ch := range clients {
			select {
			case ch <- notification:
			default:
				// Channel full, skip
			}
		}
	}
}

func (b *NotificationBroker) GetStreamTransactionsSSE(ctx context.Context, req domain.StreamSnapshotRequest) (chan domain.NotificationSnapshot, error) {
	getSnapShot, err := b.trx.GetSnapShot(ctx, req)
	if err != nil {
		return nil, err
	}

	// Subscribe this client
	ch := b.Subscribe(req.AccountID)

	select {
	case ch <- getSnapShot:
	default:
		// skip
	}

	return ch, nil
}

// event
func (b *NotificationBroker) ConsumeEventsStart(ctx context.Context) {
	eventMsgs, err := b.ch.ConsumeWithContext(ctx, constant.EventQueue, "", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("worker: consume event_q: %v", err)

	}
	go b.consumeEvents(ctx, eventMsgs)
}

// auto ack
func (c *NotificationBroker) consumeEvents(ctx context.Context, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			log.Println("consumeEvents: context cancelled")
			return
		case d, ok := <-msgs:
			if !ok {
				log.Println("consumeEvents: delivery channel closed")
				return
			}
			c.consumeNotifyUser(ctx, d)
		case <-ctx.Done():
			log.Println("consumeEvents: context cancelled")
			return
		}
	}
}

func (c *NotificationBroker) consumeNotifyUser(ctx context.Context, d amqp.Delivery) {
	var (
		msg              domain.MessageTrx
		snapshotSender   domain.NotificationSnapshot
		snapshotReceiver domain.NotificationSnapshot
	)

	if err := json.Unmarshal(d.Body, &msg); err != nil {
		logError(d.MessageId, "notifyUser", "Unmarshal", err)
		return
	}

	// Gunakan errgroup untuk fetch data secara paralel
	g, gCtx := errgroup.WithContext(ctx)

	// Fetch Sender
	g.Go(func() error {
		s, err := c.trx.GetSnapShot(gCtx, domain.StreamSnapshotRequest{
			AccountID: msg.Data.SenderID,
		})
		snapshotSender = s
		return err
	})

	// Fetch Receiver
	g.Go(func() error {
		r, err := c.trx.GetSnapShot(gCtx, domain.StreamSnapshotRequest{
			AccountID: msg.Data.ReceiverID,
		})
		snapshotReceiver = r
		return err
	})

	if err := g.Wait(); err != nil {
		logError(d.MessageId, "notifyUser", "ParallelGetSnapShot", err)
		return
	}

	c.notifyUser(msg.Data.SenderID, snapshotSender)
	c.notifyUser(msg.Data.ReceiverID, snapshotReceiver)
}
