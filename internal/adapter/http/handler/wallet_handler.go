package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/spacehourse/wallet-api/internal/adapter/http/middleware"
	"github.com/spacehourse/wallet-api/internal/pkg/response"
	"github.com/spacehourse/wallet-api/internal/usecase"
)

// ... (структура WalletHandler и NewWalletHandler остаются без изменений)

type WalletHandler struct {
	walletUC *usecase.WalletUseCase
}

func NewWalletHandler(walletUC *usecase.WalletUseCase) *WalletHandler {
	return &WalletHandler{walletUC: walletUC}
}

// CreateWallet создаёт новый кошелёк
// @Summary Создание кошелька
// @Description Создаёт новый кошелёк для аутентифицированного пользователя
// @Tags wallets
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body usecase.CreateWalletInput true "Данные кошелька"
// @Success 201 {object} response.Response{data=domain.Wallet}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 401 {object} response.Response{error=response.ErrorObj}
// @Router /wallets [post]

func (h *WalletHandler) CreateWallet(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	var input usecase.CreateWalletInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	input.UserID = userID

	wallet, err := h.walletUC.CreateWallet(r.Context(), input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusCreated, wallet)
}

// GetWallets возвращает все кошельки пользователя
// @Summary Список кошельков
// @Description Возвращает все кошельки аутентифицированного пользователя
// @Tags wallets
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]domain.Wallet}
// @Failure 401 {object} response.Response{error=response.ErrorObj}
// @Router /wallets [get]

func (h *WalletHandler) GetWallets(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	wallets, err := h.walletUC.GetWalletsByUserID(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, wallets)
}

// GetWallet возвращает кошелёк по ID
// @Summary Получить кошелёк
// @Description Возвращает кошелёк по ID
// @Tags wallets
// @Produce json
// @Security BearerAuth
// @Param id path int true "ID кошелька"
// @Success 200 {object} response.Response{data=domain.Wallet}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 404 {object} response.Response{error=response.ErrorObj}
// @Router /wallets/{id} [get]

func (h *WalletHandler) GetWallet(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid wallet ID")
		return
	}

	wallet, err := h.walletUC.GetWalletByID(r.Context(), id)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, wallet)
}
