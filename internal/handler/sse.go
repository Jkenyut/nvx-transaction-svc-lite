package handler

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"quest1/internal/domain"
	"strconv"
	"time"
)

func (h *Handler) GetStreamSnapshotSSE(w http.ResponseWriter, r *http.Request) {
	// Get account ID from query parameter
	accountID := r.URL.Query().Get("account_id")
	n := r.URL.Query().Get("limit")
	nInt, _ := strconv.Atoi(n)

	// Set headers required for SSE
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Get the flusher interface for streaming responses
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	ch, err := h.srvNotif.GetStreamTransactionsSSE(r.Context(), domain.StreamSnapshotRequest{
		AccountID: accountID,
		Limit:     nInt,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	defer h.srvNotif.Unsubscribe(accountID, ch)

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			log.Println("Client disconnected")
			return
		case notification := <-ch:
			data, _ := json.Marshal(notification)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		case <-ticker.C:
			fmt.Fprintf(w, ": keep-alive\n\n")
			flusher.Flush()
		}
	}
}
