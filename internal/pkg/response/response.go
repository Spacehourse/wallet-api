// internal/pkg/response/response.go
package response

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/spacehourse/wallet-api/internal/domain"
)

type Response struct {
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorObj   `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
}

type ErrorObj struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := Response{Data: data}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}

func Error(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	resp := Response{
		Error: &ErrorObj{
			Code:    code,
			Message: message,
		},
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("failed to encode error response", "error", err)
	}
}

func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	slog.Error("handler error", "error", err, "path", r.URL.Path)

	switch {
	case errors.Is(err, domain.ErrNotFound),
		errors.Is(err, domain.ErrWalletNotFound):
		Error(w, http.StatusNotFound, "NOT_FOUND", "Resource not found")

	case errors.Is(err, domain.ErrInvalidInput),
		errors.Is(err, domain.ErrInvalidMoney),
		errors.Is(err, domain.ErrInvalidCurrency):
		Error(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())

	case errors.Is(err, domain.ErrEmailAlreadyExists):
		Error(w, http.StatusConflict, "EMAIL_EXISTS", "Email already registered")

	case errors.Is(err, domain.ErrInvalidCredentials):
		Error(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")

	case errors.Is(err, domain.ErrUnauthorized),
		errors.Is(err, domain.ErrTokenExpired):
		Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")

	case errors.Is(err, domain.ErrInsufficientFunds):
		Error(w, http.StatusBadRequest, "INSUFFICIENT_FUNDS", "Insufficient funds")

	case errors.Is(err, domain.ErrCurrencyMismatch):
		Error(w, http.StatusBadRequest, "CURRENCY_MISMATCH", "Currency mismatch")

	default:
		Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

func DecodeJSON(r *http.Request, v interface{}) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return domain.ErrInvalidInput
	}
	return nil
}
