package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/spacehourse/wallet-api/internal/adapter/http/handler"
	"github.com/spacehourse/wallet-api/internal/adapter/http/middleware"
	"github.com/spacehourse/wallet-api/internal/pkg/response"
	"github.com/spacehourse/wallet-api/internal/usecase"

	// ВАЖНО: этот импорт нужен, чтобы Swagger-документация подхватилась.
	// Пакет docs генерируется командой `swag init -g cmd/api/main.go`
	_ "github.com/spacehourse/wallet-api/docs"
)

// NewRouter создаёт и настраивает chi роутер.
func NewRouter(
	authUC *usecase.AuthUseCase,
	walletUC *usecase.WalletUseCase,
	txUC *usecase.TransactionUseCase,
	categoryUC *usecase.CategoryUseCase,
) http.Handler {
	r := chi.NewRouter()

	// ============================================
	// 1. ГЛОБАЛЬНЫЕ MIDDLEWARE (применяются ко всем запросам)
	// ============================================
	r.Use(middleware.Recovery)  // Перехват паник
	r.Use(middleware.RequestID) // Уникальный ID для каждого запроса
	r.Use(middleware.Logging)
	r.Use(middleware.Metrics)   // Логирование запросов
	r.Use(chimiddleware.RealIP) // Получение реального IP клиента

	// ============================================
	// 2. CORS (для фронтенда)
	// ============================================
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type, X-Request-ID")

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next.ServeHTTP(w, r)
		})
	})

	// ============================================
	// 3. ПУБЛИЧНЫЕ МАРШРУТЫ (не требуют авторизации)
	// ============================================

	// Health check — для мониторинга (k8s, prometheus)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Handle("/metrics", promhttp.Handler())

	// 👇 👇 👇 ВОТ ЗДЕСЬ ДОБАВЛЯЕМ SWAGGER 👇 👇 👇
	// Swagger UI — доступен по адресу /swagger/index.html
	// ВАЖНО: этот маршрут ДОЛЖЕН быть ДО группы с авторизацией,
	// иначе Swagger будет требовать токен и не откроется.
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Аутентификация (регистрация и логин)
	authHandler := handler.NewAuthHandler(authUC)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// ============================================
	// 4. ЗАЩИЩЁННЫЕ МАРШРУТЫ (требуют JWT токен)
	// ============================================
	r.Group(func(r chi.Router) {
		// Middleware авторизации — проверяет JWT
		r.Use(middleware.Auth(authUC.ValidateToken))

		// Создаём хендлеры (они нужны только внутри защищённой группы)
		walletHandler := handler.NewWalletHandler(walletUC)
		txHandler := handler.NewTransactionHandler(txUC)
		categoryHandler := handler.NewCategoryHandler(categoryUC)

		// Кошельки
		r.Route("/wallets", func(r chi.Router) {
			r.Post("/", walletHandler.CreateWallet)
			r.Get("/", walletHandler.GetWallets)
			r.Get("/{id}", walletHandler.GetWallet)

			// Транзакции конкретного кошелька
			r.Get("/{wallet_id}/transactions", txHandler.GetTransactions)
		})

		// Транзакции
		r.Route("/transactions", func(r chi.Router) {
			r.Post("/", txHandler.CreateTransaction)
			r.Post("/transfer", txHandler.Transfer)
		})

		// Категории
		r.Route("/categories", func(r chi.Router) {
			r.Post("/", categoryHandler.CreateCategory)
			r.Get("/", categoryHandler.GetCategories)
			r.Delete("/{id}", categoryHandler.DeleteCategory)
		})
	})

	return r
}
