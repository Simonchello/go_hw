package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"hw3/domain"
	"hw3/service"
)

// Balance
type HTTPHandler struct {
	service *service.BalanceService
}

func NewHTTPHandler(service *service.BalanceService) *HTTPHandler {
	return &HTTPHandler{
		service: service,
	}
}

	// Deposit
type DepositRequest struct {
	Amount int `json:"amount"`
}

// Transfer
type TransferRequest struct {
	From   int `json:"from"`
	To     int `json:"to"`
	Amount int `json:"amount"`
}

// Error
type ErrorResponse struct {
	Error string `json:"error"`
}

// Deposit
func (h *HTTPHandler) DepositHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract id
	userID, err := h.extractUserID(r.URL.Path, "/balance/", "/deposit")
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Parse req
	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Deposit
	balance, err := h.service.Deposit(r.Context(), userID, req.Amount)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Answer
	h.sendJSON(w, balance, http.StatusOK)
}

// GetBalance
func (h *HTTPHandler) GetBalanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract id
	userID, err := h.extractUserID(r.URL.Path, "/balance/", "")
	if err != nil {
		h.sendError(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	// Get Balance
	balance, err := h.service.GetBalance(r.Context(), userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Answer
	h.sendJSON(w, balance, http.StatusOK)
}

// Transfer
func (h *HTTPHandler) TransferHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse req
	var req TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Transfer
	err := h.service.Transfer(r.Context(), req.From, req.To, req.Amount)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Answer
	h.sendJSON(w, map[string]string{"status": "success"}, http.StatusOK)
}

// extractID
func (h *HTTPHandler) extractUserID(path, prefix, suffix string) (int, error) {
	// Remove prefix if not needed
	if !strings.HasPrefix(path, prefix) {
		return 0, errors.New("invalid path")
	}
	path = strings.TrimPrefix(path, prefix)

	if suffix != "" {
		if !strings.HasSuffix(path, suffix) {
			return 0, errors.New("invalid path")
		}
		path = strings.TrimSuffix(path, suffix)
	}

	// Parse id
	userID, err := strconv.Atoi(path)
	if err != nil {
		return 0, err
	}

	return userID, nil
}

// Error
func (h *HTTPHandler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInsufficientFunds):
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrNegativeAmount):
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrSameUser):
		h.sendError(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, domain.ErrUserNotFound):
		h.sendError(w, err.Error(), http.StatusNotFound)
	default:
		h.sendError(w, "Internal server error", http.StatusInternalServerError)
	}
}

// Answer
func (h *HTTPHandler) sendJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// Error
func (h *HTTPHandler) sendError(w http.ResponseWriter, message string, statusCode int) {
	h.sendJSON(w, ErrorResponse{Error: message}, statusCode)
}
