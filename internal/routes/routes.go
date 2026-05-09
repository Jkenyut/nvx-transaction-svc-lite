package routes

import (
	"net/http"
	"quest1/internal/handler"
	"quest1/internal/middleware"
)

func SetupRoutes(mux *http.ServeMux, h handler.HandlerPort) {
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	mux.HandleFunc("POST /transactions", middleware.LoggingMiddleware(h.CreateTransactionRequest))
	mux.HandleFunc("GET /transactions/stream", middleware.LoggingMiddlewareSSE(h.GetStreamSnapshotSSE))
	mux.HandleFunc("GET /accounts", middleware.LoggingMiddleware(h.GetAllAccount))
}
