package handler

import (
	"encoding/json"
	"fmt"
	"net/http"

	"quest1/internal/constant"
	"quest1/internal/domain"
	"quest1/internal/service"
	"quest1/internal/util"
)

type HandlerPort interface {
	CreateTransactionRequest(w http.ResponseWriter, r *http.Request)
	GetStreamSnapshotSSE(w http.ResponseWriter, r *http.Request)
	GetAllAccount(w http.ResponseWriter, r *http.Request)
}

type Handler struct {
	srvTransaction service.TransactionPort
	srvNotif       service.NotificationBrokerPort
}

func NewHandler(srvTransaction service.TransactionPort, srvNotif service.NotificationBrokerPort) HandlerPort {
	return &Handler{
		srvTransaction: srvTransaction,
		srvNotif:       srvNotif,
	}
}

func (h *Handler) CreateTransactionRequest(w http.ResponseWriter, r *http.Request) {
	var resp domain.Response
	defer func() {
		writeJson(w, resp)
	}()

	var req domain.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logError("CreateTransactionRequest", "NewDecoder", err)
		resp = util.BadRequest(r.Context(), err.Error())
		return
	}
	req.ExternalID = r.Header.Get(constant.HeaderExternalID)
	resp = h.srvTransaction.CreateTransactionRequest(r.Context(), req)
}

func (h *Handler) GetAllAccount(w http.ResponseWriter, r *http.Request) {
	var resp domain.Response
	defer func() {
		writeJson(w, resp)
	}()

	resp, err := h.srvTransaction.GetAllAccount(r.Context())
	if err != nil {
		logError("GetAllAccount", "GetAccountAll", err)
		return
	}
}

// writeJson writes a JSON response.
func writeJson(w http.ResponseWriter, resp domain.Response) {
	// Pastikan status code valid (tidak boleh 0)
	if resp.Meta.StatusCode == 0 {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.Meta.StatusCode)
	json.NewEncoder(w).Encode(resp)
}

func logError(mainFunc, subFunc string, err error) {
	fmt.Printf("%s.%s: %v\n", mainFunc, subFunc, err)
}
