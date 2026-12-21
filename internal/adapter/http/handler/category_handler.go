package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/spacehourse/wallet-api/internal/adapter/http/middleware"
	"github.com/spacehourse/wallet-api/internal/pkg/response"
	"github.com/spacehourse/wallet-api/internal/usecase"
)

// ... (структура CategoryHandler и NewCategoryHandler без изменений)

type CategoryHandler struct {
	categoryUC *usecase.CategoryUseCase
}

func NewCategoryHandler(categoryUC *usecase.CategoryUseCase) *CategoryHandler {
	return &CategoryHandler{categoryUC: categoryUC}
}

// CreateCategory создаёт категорию
// @Summary Создание категории
// @Description Создаёт новую категорию для транзакций
// @Tags categories
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param input body usecase.CreateCategoryInput true "Данные категории"
// @Success 201 {object} response.Response{data=domain.Category}
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Router /categories [post]

func (h *CategoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	var input usecase.CreateCategoryInput
	if err := response.DecodeJSON(r, &input); err != nil {
		response.HandleError(w, r, err)
		return
	}

	input.UserID = userID

	category, err := h.categoryUC.CreateCategory(r.Context(), input)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusCreated, category)
}

// GetCategories возвращает все категории
// @Summary Список категорий
// @Description Возвращает все категории аутентифицированного пользователя
// @Tags categories
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.Response{data=[]domain.Category}
// @Router /categories [get]

func (h *CategoryHandler) GetCategories(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	categories, err := h.categoryUC.GetCategoriesByUserID(r.Context(), userID)
	if err != nil {
		response.HandleError(w, r, err)
		return
	}

	response.JSON(w, http.StatusOK, categories)
}

// DeleteCategory удаляет категорию
// @Summary Удаление категории
// @Description Удаляет категорию по ID
// @Tags categories
// @Security BearerAuth
// @Param id path int true "ID категории"
// @Success 204 "No Content"
// @Failure 400 {object} response.Response{error=response.ErrorObj}
// @Failure 404 {object} response.Response{error=response.ErrorObj}
// @Router /categories/{id} [delete]

func (h *CategoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "User not authenticated")
		return
	}

	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Invalid category ID")
		return
	}

	if err := h.categoryUC.DeleteCategory(r.Context(), id, userID); err != nil {
		response.HandleError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
