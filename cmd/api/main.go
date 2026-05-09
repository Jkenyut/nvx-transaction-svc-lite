package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	stdHttp "net/http"
	"os"
	"os/signal"
	"quest1/config"
	"quest1/internal/client"
	"quest1/internal/client/rabbitmq/publisher"
	"quest1/internal/client/rabbitmq/topology"
	"quest1/internal/handler"
	"quest1/internal/middleware"
	"quest1/internal/repository"
	"quest1/internal/routes"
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

	pub := publisher.NewPublisher(ch)

	repository := repository.NewRepository(client.GetPostgres())

	srv := service.NewTransactionService(ctx, repository, pub)
	go srv.BackgroundPublishSendMoney(ctx)
	broker := service.NewNotificationBroker(srv, pub, ch)
	go broker.ConsumeEventsStart(ctx)

	hdlr := handler.NewHandler(srv, broker)

	mux := http.NewServeMux()
	corsMux := middleware.CORSMiddleware(mux)

	server := &http.Server{
		Handler:      corsMux,
		Addr:         fmt.Sprintf("%s:%d", cfg.GetConfig().Listener.Listen, cfg.GetConfig().Listener.Port),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 0, // SSE requires no write timeout — connections stay open.
		IdleTimeout:  120 * time.Second,
	}

	routes.SetupRoutes(mux, hdlr)

	// 3. Start server
	go func() {
		if err := server.ListenAndServe(); err != nil && err != stdHttp.ErrServerClosed {
			log.Println("Server failed to start", err)
		}
	}()

	fmt.Println("Server is running on ", server.Addr)

	// gracefully shutdown within 10 seconds
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Print("Shutting down server...")

	ctxShutdown, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctxShutdown); err != nil {
		log.Println("Server forced to shutdown")
	}

	log.Println("Server exited properly")
}
