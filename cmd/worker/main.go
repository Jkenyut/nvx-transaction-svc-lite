package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"quest1/config"
	"quest1/internal/client"
	"quest1/internal/client/rabbitmq/consumer"
	"quest1/internal/client/rabbitmq/publisher"
	"quest1/internal/client/rabbitmq/topology"
	"quest1/internal/repository"
	"quest1/internal/service"
	"syscall"
	"time"
)

func main() {
	cfg := config.NewConfig("config.yaml")
	ctx := context.Background()
	// Database

	client, err := client.NewClient(ctx, cfg.GetConfig())
	if err != nil {
		log.Fatalf("api: failed to create db pool: %v", err)
	}
	defer client.Close(ctx)

	// RabbitMQ
	ch, err := client.RabbitMQ.GetChannel()
	if err != nil {
		log.Fatalf("api: failed to create rabbitmq channel: %v", err)
	}

	if err := topology.NewTopology(ch).Declare(); err != nil {
		log.Fatalf("api: failed to declare topology: %v", err)
	}

	conn, err := client.RabbitMQ.GetConnection()
	if err != nil {
		log.Fatalf("api: failed to get rabbitmq connection: %v", err)
	}

	pub := publisher.NewPublisher(ch)

	repository := repository.NewRepository(client.GetPostgres())
	srv := service.NewTransactionService(ctx, repository, pub)

	consumer.NewConsumer(conn, srv, pub).Start(ctx)
	log.Println("worker: started")

	// Wait for shutdown signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctxShutdown, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	select {
	case <-ctxShutdown.Done():
		log.Println("worker: shutting down...")
	default:
	}
}
