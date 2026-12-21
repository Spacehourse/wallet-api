package handler

import (
	"net/http"

	"github.com/spacehourse/wallet-api/internal/pkg/response"
	"github.com/spacehourse/wallet-api/internal/usecase"
)

type AuthHandler struct {
	authUC *usecase.AuthUseCase
}

func NewAuthHandler(authUC *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUC: authUC}
}

// Register регистрирует нового пользователя
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя и возвращает JWT токены
// @Tags auth
// @Accept json
// @Produce json
// @Param input body usecase.RegisterInput true "Данные для регистрации"
// @Success 201 {object} response.Response{data=object{access_token=string,refresh_token=string,expires_in=number}}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 409 {object} response.Response{error=response.ErrorObj}
// @Router /auth/register [post]

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input usecase.RegisterInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	tokens, err := h.authUC.Register(r.Context(), input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusCreated, map[string]interface{}{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn.Seconds(),
	})
}

// Login аутентифицирует пользователя
// @Summary Вход в систему
// @Description Проверяет email/password и возвращает JWT токены
// @Tags auth
// @Accept json
// @Produce json
// @Param input body usecase.LoginInput true "Данные для входа"
// @Success 200 {object} response.Response{data=object{access_token=string,refresh_token=string,expires_in=number}}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 401 {object} response.Response{error=response.ErrorObj}
// @Router /auth/login [post]

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input usecase.LoginInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	tokens, err := h.authUC.Login(r.Context(), input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]interface{}{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"expires_in":    tokens.ExpiresIn.Seconds(),
	})
}
