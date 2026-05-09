package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"quest1/internal/constant"
	"quest1/internal/domain"
	"quest1/internal/util"
	"time"

	"github.com/rabbitmq/amqp091-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

type PublisherPort interface {
	PublishDLQ(ctx context.Context, message any, externalID string) error
	PublishRetrySendMoney(ctx context.Context, req domain.MessageTrx) error
	PublishSendMoney(ctx context.Context, req domain.MessageTrx) error
	PublishEvent(ctx context.Context, req domain.MessageTrx) error
}

type Publisher struct {
	ch *amqp.Channel
}

func NewPublisher(ch *amqp.Channel) PublisherPort {
	return &Publisher{
		ch: ch,
	}
}
func (p *Publisher) PublishSendMoney(ctx context.Context, req domain.MessageTrx) error {
	partition := util.GetPartition(req.Data.SenderID)
	body, err := json.Marshal(req)
	if err != nil {
		logError(req.ExternalID, "PublishSendMoney", "Marshal", err)
		return err
	}

	ctxPub, cancelPub := context.WithTimeout(ctx, time.Duration(constant.TimeoutRabbitMQ))
	defer cancelPub()
	if err := p.ch.PublishWithContext(ctxPub, constant.TrxDirectExchange, util.GetTrxQueue(partition), false, false, amqp091.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp091.Persistent,
		Timestamp:    util.NowUTC(),
		MessageId:    req.ExternalID,
	}); err != nil {
		logError(req.ExternalID, "PublishSendMoney", "PublishWithContext", err)
		return err
	}
	return nil
}

func (p *Publisher) PublishDLQ(ctx context.Context, message any, externalID string) error {
	ctxDLQ, cancelDLQ := context.WithTimeout(ctx, time.Duration(constant.TimeoutRabbitMQ))
	defer cancelDLQ()
	body, err := json.Marshal(message)
	if err != nil {
		logError(externalID, "PublishDLQ", "Marshal", err)
		return err
	}
	if err := p.ch.PublishWithContext(ctxDLQ, "", constant.TrxQueueDLQ, false, false, amqp091.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp091.Persistent,
		Timestamp:    util.NowUTC(),
		MessageId:    externalID,
	}); err != nil {
		logError(externalID, "PublishDLQ", "PublishWithContext", err)
		return err
	}
	return nil
}

func (p *Publisher) PublishRetrySendMoney(ctx context.Context, req domain.MessageTrx) error {
	body, err := json.Marshal(req)
	if err != nil {
		logError(req.ExternalID, "PublishRetry", "Marshal", err)
		return err
	}

	ctxPub, cancelPub := context.WithTimeout(ctx, time.Duration(constant.TimeoutRabbitMQ))
	defer cancelPub()
	if err := p.ch.PublishWithContext(ctxPub, constant.TrxRetryDirectExchange, util.GetRetryQueueName(req.RetryCount), false, false, amqp091.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp091.Persistent,
		Timestamp:    util.NowUTC(),
		MessageId:    req.ExternalID,
	}); err != nil {
		logError(req.ExternalID, "PublishRetry", "PublishWithContext", err)
		return err
	}
	return nil
}

func logError(code, mainFunc, subFunc string, err error) {
	fmt.Printf("%s - %s - %s: %s\n", mainFunc, subFunc, code, err.Error())
}

func (p *Publisher) PublishEvent(ctx context.Context, req domain.MessageTrx) error {
	body, err := json.Marshal(req)
	if err != nil {
		logError(req.ExternalID, "PublishEvent", "Marshal", err)
		return err
	}

	ctxPub, cancelPub := context.WithTimeout(ctx, time.Duration(constant.TimeoutRabbitMQ))
	defer cancelPub()
	if err := p.ch.PublishWithContext(ctxPub, constant.EventFanoutExchange, "", false, false, amqp091.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp091.Persistent,
		Timestamp:    util.NowUTC(),
		MessageId:    req.ExternalID,
	}); err != nil {
		logError(req.ExternalID, "PublishEvent", "PublishWithContext", err)
		return err
	}
	return nil
}
