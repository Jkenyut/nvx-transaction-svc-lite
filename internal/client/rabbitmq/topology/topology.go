package topology

import (
	"fmt"
	"quest1/internal/constant"
	"quest1/internal/domain"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Topology struct {
	ch *amqp.Channel
}

func NewTopology(ch *amqp.Channel) *Topology {
	return &Topology{
		ch: ch,
	}
}

func (t *Topology) Declare() error {
	exchanges := []domain.ExchangeDeclare{
		{Name: constant.TrxDirectExchange, Type: constant.ExchangeTypeDirect},      // Main
		{Name: constant.TrxRetryDirectExchange, Type: constant.ExchangeTypeDirect}, // Wait/Retry
		{Name: constant.TrxDLXDirectExchange, Type: constant.ExchangeTypeDirect},   // Final Grave
		{Name: constant.EventFanoutExchange, Type: constant.ExchangeTypeFanout},
	}
	for _, ex := range exchanges {
		if err := t.ch.ExchangeDeclare(ex.Name, ex.Type, true, false, false, false, nil); err != nil {
			return fmt.Errorf("declare exchange %s: %w", ex.Name, err)
		}
	}

	// 2. Main Transaction Queues (P0 & P1)
	for _, key := range []domain.TrxQueue{
		{Queue: constant.TrxQueueP0, RoutingKey: constant.RouteP0},
		{Queue: constant.TrxQueueP1, RoutingKey: constant.RouteP1},
	} {
		if _, err := t.ch.QueueDeclare(key.Queue, true, false, false, false, amqp.Table{
			"x-dead-letter-exchange": constant.TrxDLXDirectExchange, // final grave
		}); err != nil {
			return err
		}
		if err := t.ch.QueueBind(key.Queue, key.RoutingKey, constant.TrxDirectExchange, false, nil); err != nil {
			return fmt.Errorf("bind %s: %w", key.Queue, err)
		}
	}

	// 3. Retry Queues (Wait Queues)
	retryQueues := []domain.RetryQueue{
		{Name: constant.RetryQueue5s, TTL: 5000},
		{Name: constant.RetryQueue15s, TTL: 15000},
		{Name: constant.RetryQueue1m, TTL: 60000},
		{Name: constant.RetryQueue5m, TTL: 300000},
		{Name: constant.RetryQueue30m, TTL: 1800000},
	}

	for _, rq := range retryQueues {
		if _, err := t.ch.QueueDeclare(rq.Name, true, false, false, false, amqp.Table{
			"x-message-ttl":          rq.TTL,
			"x-dead-letter-exchange": constant.TrxDirectExchange, // back to trx queue
		}); err != nil {
			return err
		}
		if err := t.ch.QueueBind(rq.Name, rq.Name, constant.TrxRetryDirectExchange, false, nil); err != nil {
			return fmt.Errorf("bind %s: %w", rq.Name, err)
		}
	}

	// 4. Final Dead Letter Queue
	if _, err := t.ch.QueueDeclare(constant.TrxQueueDLQ, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %s: %w", constant.TrxQueueDLQ, err)
	}

	if err := t.ch.QueueBind(constant.TrxQueueDLQ, "", constant.TrxDLXDirectExchange, false, nil); err != nil {
		return fmt.Errorf("bind %s: %w", constant.TrxQueueDLQ, err)
	}

	// 5. Event Fanout Queue
	if _, err := t.ch.QueueDeclare(constant.EventQueue, true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %s: %w", constant.EventQueue, err)
	}

	if _, err := t.ch.QueueDeclare("", true, false, false, false, nil); err != nil {
		return fmt.Errorf("declare queue %s: %w", constant.EventQueue, err)
	}

	if err := t.ch.QueueBind(constant.EventQueue, "", constant.EventFanoutExchange, false, nil); err != nil {
		return fmt.Errorf("bind %s: %w", constant.EventQueue, err)
	}

	return nil
}
