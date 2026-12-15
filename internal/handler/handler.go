package handler

import (
	"Payment-Ledger/internal/domain"
	"Payment-Ledger/internal/service"
	"encoding/json"
	"errors"
	"net/http"
	"uuid"
)

type Handler struct {
	svc *service.LedgerService
}

func NewHandler(svc *service.LedgerService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /accounts", h.CreateAccount)
	mux.HandleFunc("GET /accounts/{id}", h.GetAccount)
	mux.HandleFunc("POST /transfers", h.Transfer)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func handleDomainError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrAccountNotFound):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInsufficientFunds):
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
	case errors.Is(err, domain.ErrInvalidTransfer):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
	}

}

type createAccountRequest struct {
	OwnerName string `json:"owner_name"`
	Balance   int64  `json:"balance"`
	Currency  string `json:"currency"`
}

type transferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	acc, err := h.svc.CreateAccount(r.Context(), req.OwnerName, req.Balance, req.Currency)

	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
	return
}

func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid UUID format"})
		return
	}

	acc, entries, err := h.svc.GetAccountDetails(r.Context(), id)

	if err != nil {
		handleDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account":        acc,
		"ledger_entries": entries,
	})
}

func (h *Handler) Transfer(w http.ResponseWriter, r *http.Request) {
	var req transferRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	fromID, err := uuid.Parse(req.FromAccountID)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid from_account_id UUID"})
		return
	}

	toID, err := uuid.Parse(req.ToAccountID)

	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid to_account_id UUID"})
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")

	txn, cached, err := h.svc.Transfer(r.Context(), fromID, toID, req.Amount, idempotencyKey)

	if err != nil {
		handleDomainError(w, err)
		return
	}
	if cached != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(cached.ResponseStatus)
		_, _ = w.Write(cached.ResponseBody)
		return
	}
	writeJSON(w, http.StatusCreated, txn)
}
