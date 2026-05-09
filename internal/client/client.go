package client

import (
	"context"
	"log"
	"quest1/config"
	"quest1/internal/client/postgres"
	"quest1/internal/client/rabbitmq"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Client struct {
	Postgres *pgxpool.Pool
	RabbitMQ *rabbitmq.Client
}

func NewClient(ctx context.Context, cfg config.Config) (*Client, error) {
	postgres, err := postgres.NewPoolManager(ctx, cfg.SQL)
	if err != nil {
		return nil, err
	}

	rabbitmq, err := rabbitmq.NewClient(cfg.RabbitMQ)
	if err != nil {
		return nil, err
	}

	return &Client{
		Postgres: postgres.GetDB(),
		RabbitMQ: rabbitmq,
	}, nil
}

func (a *Client) Close(ctx context.Context) {

	done := make(chan struct{})

	go func() {
		defer close(done)
		if a.Postgres != nil {
			if db := a.GetPostgres(); db != nil {
				db.Close()
				log.Println("Database connection closed")
			}
		}

		if a.RabbitMQ != nil {
			if err := a.RabbitMQ.Close(); err != nil {
				log.Println("RabbitMQ connection closed")
			}
		}
	}()

	select {
	case <-ctx.Done():
		log.Println("Shutdown timed out, context canceled")
	case <-done:
		log.Println("All client closed gracefully")
	}
}

func (a *Client) GetPostgres() *pgxpool.Pool {
	return a.Postgres
}

func (a *Client) GetRabbitMQ() *rabbitmq.Client {
	return a.RabbitMQ
}
