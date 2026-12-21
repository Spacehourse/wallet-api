package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/spacehourse/wallet-api/internal/adapter/http/middleware"
	"github.com/spacehourse/wallet-api/internal/pkg/response"
	"github.com/spacehourse/wallet-api/internal/usecase"
)

// ... (структура TransactionHandler и NewTransactionHandler без изменений)

type TransactionHandler struct {
	txUC *usecase.TransactionUseCase
}

func NewTransactionHandler(txUC *usecase.TransactionUseCase) *TransactionHandler {
	return &TransactionHandler{txUC: txUC}
}

// CreateTransaction создаёт транзакцию
// @Summary Создание транзакции
// @Description Создаёт транзакцию (доход или расход)
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body usecase.CreateTransactionInput true "Данные транзакции"
// @Success 201 {object} response.Response{data=domain.Transaction}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 401 {object} response.Response{error=response.ErrorObj}
// @Router /transactions [post]

func (h *TransactionHandler) CreateTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	var input usecase.CreateTransactionInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	input.UserID = userID

	tx, err := h.txUC.CreateTransaction(r.Context(), input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusCreated, tx)
}

// Transfer выполняет перевод между кошельками
// @Summary Перевод между кошельками
// @Description Выполняет перевод средств между двумя кошельками
// @Tags transactions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body usecase.TransferInput true "Данные перевода"
// @Success 200 {object} response.Response{data=object{message=string}}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 401 {object} response.Response{error=response.ErrorObj}
// @Router /transactions/transfer [post]

func (h *TransactionHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	var input usecase.TransferInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	input.UserID = userID

	if err := h.txUC.Transfer(r.Context(), input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "Transfer successful"})
}

// GetTransactions возвращает транзакции кошелька
// @Summary Список транзакций
// @Description Возвращает транзакции кошелька с пагинацией
// @Tags transactions
// @Produce json
// @Security BearerAuth
// @Param wallet_id path int true "ID кошелька"
// @Param limit query int false "Лимит" default(20)
// @Param offset query int false "Смещение" default(0)
// @Success 200 {object} response.Response{data=[]domain.Transaction}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Router /wallets/{wallet_id}/transactions [get]

func (h *TransactionHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	walletIDStr := chi.URLParam(r, "wallet_id")
	walletID, err := strconv.ParseInt(walletIDStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid wallet ID")
		return
	}

	limit := 20
	offset := 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	transactions, err := h.txUC.GetTransactionsByWalletID(r.Context(), walletID, limit, offset)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, transactions)
}
