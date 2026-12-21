package usecase

import (
	"context"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/spacehourse/wallet-api/internal/domain"
)

type CategoryUseCase struct {
	categoryRepo domain.CategoryRepository
	validate     *validator.Validate
}

func NewCategoryUseCase(categoryRepo domain.CategoryRepository) *CategoryUseCase {
	return &CategoryUseCase{
		categoryRepo: categoryRepo,
		validate:     validator.New(),
	}
}

// CreateCategory создаёт новую категорию.
func (uc *CategoryUseCase) CreateCategory(ctx context.Context, input CreateCategoryInput) (*domain.Category, error) {
	// Валидация
	if err := uc.validate.Struct(input); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	category := &domain.Category{
		UserID: input.UserID,
		Name:   input.Name,
		Type:   domain.TransactionType(input.Type),
	}

	if err := uc.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

// GetCategoriesByUserID возвращает все категории пользователя.
func (uc *CategoryUseCase) GetCategoriesByUserID(ctx context.Context, userID int64) ([]*domain.Category, error) {
	return uc.categoryRepo.GetByUserID(ctx, userID)
}

// DeleteCategory удаляет категорию.
func (uc *CategoryUseCase) DeleteCategory(ctx context.Context, id int64, userID int64) error {
	// Проверяем, что категория принадлежит пользователю
	category, err := uc.categoryRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if category.UserID != userID {
		return domain.ErrUnauthorized
	}

	return uc.categoryRepo.Delete(ctx, id)
}
