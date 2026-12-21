# 💰 Wallet API

**Production-ready REST API для управления личными финансами на Go**

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![Swagger](https://img.shields.io/badge/Swagger-OpenAPI-85EA2D?style=for-the-badge&logo=swagger&logoColor=black)](https://swagger.io/)
[![Prometheus](https://img.shields.io/badge/Prometheus-Monitoring-E6522C?style=for-the-badge&logo=prometheus&logoColor=white)](https://prometheus.io/)
[![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)](LICENSE)

---

## 📋 Описание

Wallet API — это backend-сервис для учёта личных финансов с поддержкой множественных кошельков, категорий расходов/доходов, переводов между кошельками и полной аутентификацией через JWT.

Проект реализован с применением **чистой (гексагональной) архитектуры**, что обеспечивает высокую тестируемость, масштабируемость и независимость бизнес-логики от инфраструктуры.

---

## ✨ Особенности

### 🔐 Безопасность
- **JWT аутентификация** с access и refresh токенами
- **Хеширование паролей** через bcrypt
- **Middleware авторизации** для защищённых маршрутов

### 💵 Финансовая точность
- **Деньги хранятся в копейках** (int64), а не во float64 — никаких ошибок округления
- **Атомарные переводы** между кошельками через транзакции БД
- **Контроль валют** — нельзя смешивать RUB и USD

### 🏗 Архитектура
- **Чистая архитектура** (Ports & Adapters) — бизнес-логика не зависит от БД и HTTP
- **Dependency Injection** — все зависимости внедряются через конструкторы
- **Интерфейсы** — легко заменить PostgreSQL на MongoDB, не трогая use-case

### 🚀 Production-ready
- **Graceful Shutdown** — корректное завершение активных запросов
- **Structured Logging** (slog) — JSON-логи для продакшена
- **Prometheus метрики** — мониторинг запросов и производительности
- **Docker Compose** — развёртывание в одну команду
- **Swagger/OpenAPI** — интерактивная документация API

---

## 🛠 Технологический стек

| Компонент | Технология |
|-----------|------------|
| **Язык** | Go 1.21+ |
| **HTTP роутер** | chi v5 |
| **База данных** | PostgreSQL 16 |
| **Драйвер БД** | pgx v5 |
| **Миграции** | golang-migrate v4 |
| **Кэш** | Redis 7 |
| **Аутентификация** | JWT (golang-jwt v5) |
| **Валидация** | go-playground/validator v10 |
| **Хеширование** | bcrypt |
| **Документация** | Swagger (swaggo) |
| **Метрики** | Prometheus client_golang |
| **Мониторинг** | Grafana 10 |
| **Контейнеризация** | Docker + Docker Compose |

---

## 🏛 Архитектура

```mermaid
graph TB
    subgraph "HTTP Layer"
        A[Client] --> B[chi Router]
        B --> C[Middleware: Auth, Logging, Metrics]
        C --> D[Handlers]
    end
    
    subgraph "Use Case Layer"
        D --> E[Auth UseCase]
        D --> F[Wallet UseCase]
        D --> G[Transaction UseCase]
        D --> H[Category UseCase]
    end
    
    subgraph "Domain Layer"
        E --> I[User Repository Interface]
        F --> J[Wallet Repository Interface]
        G --> K[Transaction Repository Interface]
        H --> L[Category Repository Interface]
        G --> M[Transaction Manager Interface]
    end
    
    subgraph "Infrastructure Layer"
        I --> N[PostgreSQL Adapter]
        J --> N
        K --> N
        L --> N
        M --> N
    end
    
    subgraph "External Services"
        N --> O[(PostgreSQL)]
        N --> P[(Redis)]
        Q[Prometheus] --> R[Metrics Endpoint]
        S[Grafana] --> Q
    end
```

### Структура проекта

```
wallet-api/
├── cmd/api/                    # Точка входа (main.go)
├── internal/
│   ├── domain/                 # Сущности и интерфейсы (без зависимостей!)
│   │   ├── entity.go          # User, Wallet, Transaction, Category, Money
│   │   ├── errors.go          # Доменные ошибки
│   │   └── repository.go      # Интерфейсы репозиториев
│   ├── usecase/               # Бизнес-логика
│   │   ├── auth_usecase.go    # Регистрация, логин, JWT
│   │   ├── wallet_usecase.go  # Создание кошельков
│   │   ├── transaction_usecase.go  # Транзакции, переводы
│   │   ├── category_usecase.go     # Категории
│   │   └── dto.go             # Входные/выходные данные
│   ├── adapter/
│   │   ├── http/              # HTTP слой
│   │   │   ├── handler/       # Обработчики запросов
│   │   │   ├── middleware/    # Auth, Logging, Metrics, Recovery
│   │   │   └── router.go      # Chi роутер
│   │   └── postgres/          # PostgreSQL адаптеры
│   │       ├── user_repository.go
│   │       ├── wallet_repository.go
│   │       ├── transaction_repository.go
│   │       ├── category_repository.go
│   │       ├── transaction_manager.go
│   │       └── connection.go
│   ├── config/                # Загрузка конфигурации
│   └── pkg/
│       └── response/          # Утилиты для HTTP-ответов
├── migrations/                # SQL миграции
├── deployments/               # Docker Compose файлы
├── docs/                      # Swagger документация (автогенерация)
└── api/                       # Proto файлы (для будущего gRPC)
```

---

## 🚀 Быстрый старт

### Предварительные требования

- [Go 1.21+](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [Git](https://git-scm.com/)

### Установка и запуск

1. **Клонируйте репозиторий:**
   ```bash
   git clone https://github.com/spacehourse/wallet-api.git
   cd wallet-api
   ```

2. **Скопируйте файл окружения:**
   ```bash
   cp .env.example .env
   ```

3. **Запустите инфраструктуру (PostgreSQL, Redis, Prometheus, Grafana):**
   ```bash
   docker compose -f deployments/docker-compose.yml up -d
   ```

4. **Примените миграции базы данных:**
   ```bash
   docker compose -f deployments/docker-compose.yml run --rm migrate
   ```

5. **Установите зависимости Go:**
   ```bash
   go mod download
   ```

6. **Запустите приложение:**
   ```bash
   go run ./cmd/api
   ```

Приложение будет доступно по адресу: **http://localhost:8080**

---

## 📚 API Документация

После запуска откройте интерактивную Swagger-документацию:

```
http://localhost:8080/swagger/index.html
```

Здесь вы можете:
- Просмотреть все доступные эндпоинты
- Протестировать API прямо в браузере
- Скачать OpenAPI спецификацию

### Основные эндпоинты

#### Аутентификация
- `POST /auth/register` — регистрация нового пользователя
- `POST /auth/login` — вход в систему, получение JWT

#### Кошельки (требуют авторизации)
- `POST /wallets` — создать кошелёк
- `GET /wallets` — получить все кошельки пользователя
- `GET /wallets/{id}` — получить кошелёк по ID

#### Транзакции (требуют авторизации)
- `POST /transactions` — создать транзакцию (доход/расход)
- `POST /transactions/transfer` — перевод между кошельками
- `GET /wallets/{wallet_id}/transactions` — история транзакций

#### Категории (требуют авторизации)
- `POST /categories` — создать категорию
- `GET /categories` — получить все категории
- `DELETE /categories/{id}` — удалить категорию

### Пример запроса

**Регистрация:**
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "securepassword123"
  }'
```

**Ответ:**
```json
{
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIs...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
    "expires_in": 900
  }
}
```

**Создание кошелька (с токеном):**
```bash
curl -X POST http://localhost:8080/wallets \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "name": "Основной рублёвый",
    "currency": "RUB"
  }'
```

---

## 📊 Мониторинг

### Prometheus

Метрики приложения доступны по адресу:
```
http://localhost:8080/metrics
```

Prometheus UI:
```
http://localhost:9090
```

### Grafana

Дашборды Grafana с визуализацией метрик:
```
http://localhost:3000
```

**Логин:** `admin`  
**Пароль:** `admin`

Доступные метрики:
- `http_requests_total` — общее количество HTTP запросов
- `http_request_duration_seconds` — время выполнения запросов
- `http_requests_in_flight` — количество запросов в обработке

---

## 🧪 Тестирование

### Запуск тестов
```bash
go test ./...
```

### Проверка кода
```bash
go vet ./...
golangci-lint run
```

---

## 🗺 Roadmap

### Реализовано ✅
- [x] REST API с chi роутером
- [x] JWT аутентификация
- [x] PostgreSQL с миграциями
- [x] Чистая архитектура
- [x] Graceful shutdown
- [x] Structured logging
- [x] Swagger документация
- [x] Prometheus метрики
- [x] Docker Compose

### Планируется 🚧
- [ ] gRPC API (второй транспорт)
- [ ] Redis rate limiting (защита от брутфорса)
- [ ] Интеграционные тесты с testcontainers
- [ ] GitHub Actions CI/CD
- [ ] Unit-тесты для use-case слоя
- [ ] Кеширование в Redis
- [ ] Фоновые задачи (ежедневные срезы баланса)

---

## 📝 Лицензия

MIT License — см. файл [LICENSE](LICENSE)

---

## 👤 Автор

**Ваше Имя**  
GitHub: [@spacehourse](https://github.com/spacehourse)

---

## 🙏 Благодарности

- [Go](https://go.dev/) — отличный язык для backend
- [chi](https://github.com/go-chi/chi) — лёгкий и идиоматичный роутер
- [pgx](https://github.com/jackc/pgx) — быстрый драйвер PostgreSQL
- [swaggo](https://github.com/swaggo/swag) — генератор Swagger из комментариев

---

<div align="center">

**Если проект был полезен — поставьте ⭐ на GitHub!**

</div>