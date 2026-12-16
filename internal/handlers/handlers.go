package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"wallet-api/internal/db"
)

type Handler struct{}

func New() *Handler {
	return &Handler{}
}

type OperationRequest struct {
	WalletID      string `json:"walletId"`
	OperationType string `json:"operationType"`
	Amount        float32  `json:"amount"`
}

// WalletOperation обрабатывает POST /api/v1/wallet
func (h *Handler) WalletOperation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var req OperationRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "некорректный JSON: "+err.Error())
		return
	}

	if req.WalletID == "" {
		writeError(w, http.StatusBadRequest, "walletuuId обязателен")
		return
	}

	if req.Amount <= 0 {
		writeError(w, http.StatusBadRequest, "сумма должна быть больше нуля")
		return
	}

	operationType := strings.ToUpper(req.OperationType)
	if operationType != "DEPOSIT" && operationType != "WITHDRAW" {
		writeError(w, http.StatusBadRequest, "operationType должен быть DEPOSIT или WITHDRAW")
		return
	}

	err := db.SetWalletOperation(req.WalletID, operationType, req.Amount)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// WalletItem обрабатывает GET /api/v1/wallets/{uuid}
func (h *Handler) WalletItem(w http.ResponseWriter, r *http.Request) {
	uuid := r.PathValue("uuid")
	if uuid == "" {
		writeError(w, http.StatusBadRequest, "uuid обязателен")
		return
	}

	wallet, err := db.GetWalletInfo(uuid)
	if err != nil {
		handleDBError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, wallet)
}

func handleDBError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, fmt.Errorf("not found")):
		writeError(w, http.StatusNotFound, "кошелёк не найден")
	case errors.Is(err, fmt.Errorf("not enought amount %w", err)):
		writeError(w, http.StatusUnprocessableEntity, "недостаточно средств")
	default:
		writeError(w, http.StatusInternalServerError, "внутренняя ошибка сервера")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{
		"error": message,
	})
}