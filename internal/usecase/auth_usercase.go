package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spacehourse/wallet-api/internal/config"
	"github.com/spacehourse/wallet-api/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type AuthUseCase struct {
	userRepo domain.UserRepository
	cfg      config.JWTConfig
	validate *validator.Validate
}

func NewAuthUseCase(userRepo domain.UserRepository, cfg config.JWTConfig) *AuthUseCase {
	return &AuthUseCase{
		userRepo: userRepo,
		cfg:      cfg,
		validate: validator.New(),
	}
}

// Register регистрирует нового пользователя.
func (uc *AuthUseCase) Register(ctx context.Context, input RegisterInput) (*TokenOutput, error) {
	// Валидация входных данных
	if err := uc.validate.Struct(input); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Хешируем пароль
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Создаём пользователя
	user := &domain.User{
		Email:        input.Email,
		PasswordHash: string(passwordHash),
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	// Генерируем токены
	return uc.generateTokens(user.ID)
}

// Login аутентифицирует пользователя.
func (uc *AuthUseCase) Login(ctx context.Context, input LoginInput) (*TokenOutput, error) {
	// Валидация
	if err := uc.validate.Struct(input); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidInput, err)
	}

	// Ищем пользователя по email
	user, err := uc.userRepo.GetByEmail(ctx, input.Email)
	if err != nil {
		// Не раскрываем, существует ли пользователь
		return nil, domain.ErrInvalidCredentials
	}

	// Проверяем пароль
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	// Генерируем токены
	return uc.generateTokens(user.ID)
}

// generateTokens создаёт access и refresh токены.
func (uc *AuthUseCase) generateTokens(userID int64) (*TokenOutput, error) {
	// Access token
	accessClaims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(uc.cfg.AccessTTL).Unix(),
		"iat":     time.Now().Unix(),
		"type":    "access",
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString([]byte(uc.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign access token: %w", err)
	}

	// Refresh token
	refreshClaims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(uc.cfg.RefreshTTL).Unix(),
		"iat":     time.Now().Unix(),
		"type":    "refresh",
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString([]byte(uc.cfg.Secret))
	if err != nil {
		return nil, fmt.Errorf("sign refresh token: %w", err)
	}

	return &TokenOutput{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    uc.cfg.AccessTTL,
	}, nil
}

// ValidateToken проверяет и парсит JWT токен.
func (uc *AuthUseCase) ValidateToken(tokenString string) (int64, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Проверяем алгоритм подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(uc.cfg.Secret), nil
	})

	if err != nil {
		return 0, domain.ErrUnauthorized
	}

	if !token.Valid {
		return 0, domain.ErrUnauthorized
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, domain.ErrUnauthorized
	}

	userID, ok := claims["user_id"].(float64)
	if !ok {
		return 0, domain.ErrUnauthorized
	}

	return int64(userID), nil
}
