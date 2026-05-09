package consumer

import (
	"context"
	"encoding/json"
	"log"
	"quest1/internal/client/rabbitmq/publisher"
	"quest1/internal/constant"
	"quest1/internal/domain"
	"quest1/internal/service"
	"quest1/internal/util"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

// Consumer reads from the transaction queues and drives the service layer.

type Consumer struct {
	conn *amqp.Connection
	pub  publisher.PublisherPort
	svc  service.TransactionPort
}

func NewConsumer(

	conn *amqp.Connection,

	svc service.TransactionPort,
	pub publisher.PublisherPort,
) *Consumer {
	return &Consumer{conn: conn, svc: svc, pub: pub}

}

// Start launches consumers partition and event queue
func (c *Consumer) Start(ctx context.Context) {
	// consume trx
	for _, q := range []domain.ConsumerQueue{
		{Name: constant.TrxQueueP0, Pretech: 15},
		{Name: constant.TrxQueueP1, Pretech: 15},
		{Name: constant.RetryQueue5s, Pretech: 40},
		{Name: constant.RetryQueue15s, Pretech: 35},
		{Name: constant.RetryQueue1m, Pretech: 25},
		{Name: constant.RetryQueue5m, Pretech: 15},
		{Name: constant.RetryQueue30m, Pretech: 10},
	} {
		go c.runConsumer(ctx, q)
	}
}

func (c *Consumer) runConsumer(ctx context.Context, q domain.ConsumerQueue) {
	ch1, err := c.conn.Channel()
	if err != nil {
		log.Fatalf("worker: failed to create channel:  %s: %v", q.Name, err)
	}
	defer ch1.Close()

	if err := ch1.Qos(q.Pretech, 0, false); err != nil {
		log.Fatalf("worker: failed to set qos:  %s: %v", q.Name, err)
	}

	msgs, err := ch1.ConsumeWithContext(ctx, q.Name, q.Name, false, false, false, false, nil)
	if err != nil {
		log.Fatalf("worker: consume %s: %v", q.Name, err)
	}

	c.consumeWorkerTransaction(ctx, msgs)
}

func (c *Consumer) consumeWorkerTransaction(ctx context.Context, msgs <-chan amqp.Delivery) {
	for {
		select {
		case <-ctx.Done():
			log.Println("consumeWorkerTransaction: context cancelled")
			return
		case d, ok := <-msgs:
			if !ok {
				log.Println("consumeWorkerTransaction: delivery channel closed")
				return
			}
			c.processSendMoneyWorker(ctx, d)
		case <-ctx.Done():
			log.Println("consumeWorkerTransaction: context cancelled")
			return
		}
	}
}

func (c *Consumer) processSendMoneyWorker(ctx context.Context, d amqp.Delivery) {
	var (
		msg domain.MessageTrx
	)

	if err := json.Unmarshal(d.Body, &msg); err != nil {
		logError(d.MessageId, "ProcessSendMoneyWorker", "Unmarshal", err)
		msg.FailReason = err.Error()
		c.pub.PublishDLQ(ctx, msg, d.MessageId)
		d.Ack(false)
		return
	}

	err, isRetry := c.svc.ProcessSendMoney(ctx, msg)
	if isRetry {
		if msg.RetryCount >= constant.MaxRetryConsumer {
			if err != nil {
				msg.FailReason = err.Error()
			}
			logError(d.MessageId, "ProcessSendMoneyWorker", "MaxRetries", err)
			if pubErr := c.pub.PublishDLQ(ctx, msg, d.MessageId); pubErr != nil {
				logError(d.MessageId, "ProcessSendMoneyWorker", "DLQPublish", pubErr)
				d.Nack(false, false)
				return
			}
			d.Ack(false)
			return
		}

		msg.RetryCount++
		publishedRetry := false
		for i := 1; i <= constant.MaxRetryPublish; i++ {
			if pubErr := c.pub.PublishRetrySendMoney(ctx, msg); pubErr == nil {
				publishedRetry = true
				break
			}

			if i < constant.MaxRetryPublish {
				time.Sleep(util.Backoff(i))
			}
		}

		if !publishedRetry {
			logError(d.MessageId, "ProcessSendMoneyWorker", "CannotPublishRetry", err)
			msg.FailReason = "failed to publish to retry exchange"
			if pubErr := c.pub.PublishDLQ(ctx, msg, d.MessageId); pubErr != nil {
				logError(d.MessageId, "ProcessSendMoneyWorker", "DLQAlsoFailed", pubErr)
				d.Nack(false, false)
				return
			}
		}

		d.Ack(false)
		return
	}

	// isRetry = false
	if err != nil {
		d.Ack(false)
		return
	}

	// publish event
	if err := c.pub.PublishEvent(ctx, msg); err != nil {
		logError(d.MessageId, "ProcessSendMoneyWorker", "PublishEvent", err)
	}

	d.Ack(false)
}

func logError(code, mainFunc, subFunc string, err error) {
	log.Printf("%s - %s - %s: %v\n", code, mainFunc, subFunc, err)
}
